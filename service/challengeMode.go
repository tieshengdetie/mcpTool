package service

import (
	"context"
	"dreamEbagCommand/api/syncPractice/dto"
	"dreamEbagCommand/api/syncPractice/vo"
	"dreamEbagCommand/common/sendHttp"
	"dreamEbagCommand/dao/sync_dao"
	"dreamEbagCommand/model/mongo/dev"
	"dreamEbagCommand/model/sync_model"
	"dreamEbagCommand/utils"
	"errors"
	"fmt"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"gorm.io/gorm"
	"log"
	"sort"
	"sync"
)

// IChallengeModeService defines the interface for challenge mode services
type IChallengeModeService interface {
	EnterChallengeMode(ctx context.Context, req dto.ChallengeModeRequest) (interface{}, error)
	EnterNewChallengeMode(ctx context.Context, req dto.ChallengeModeRequest) (interface{}, error)
}

// ChallengeModeService implements the IChallengeModeService interface
type ChallengeModeService struct{}

func NewChallengeModeService() IChallengeModeService {
	return &ChallengeModeService{}
}

// EnterChallengeMode 进入挑战模式
func (s *ChallengeModeService) EnterChallengeMode(ctx context.Context, req dto.ChallengeModeRequest) (interface{}, error) {
	queryPracticeRecordsBuilder := sync_dao.Q.WithContext(ctx).SyncPracticeRecordsEntity
	record, err := queryPracticeRecordsBuilder.Where(
		sync_dao.SyncPracticeRecordsEntity.RecordID.Eq(req.RecordID),
	).First()
	record.IsChallenged = 1

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil // 返回nil表示未找到记录
	} else if err != nil {
		return nil, err
	}
	filteredResults := GetKeyPointQuestionLists(record.SubchapterID, record.KnowledgePointID)
	req.Questions = utils.ConvertToQuestions(filteredResults)
	var (
		syncQuestions []*sync_model.SyncQuestionsEntity
		actualCounts  map[string]int64
	)
	if len(req.Questions) < 20 {
		questions, actualBasic, actualIntermediate, actualAdvanced, _ := utils.SelectQuestionsWithoutSupplement(record.RecordID, record.TotalQuestions, record.BasicQuestions, record.IntermediateQuestions, record.AdvancedQuestions, req.Questions)
		syncQuestions = questions
		record.BasicQuestions = actualBasic
		record.IntermediateQuestions = actualIntermediate
		record.AdvancedQuestions = actualAdvanced
		record.TotalQuestions = actualBasic + actualIntermediate + actualAdvanced
	} else {
		syncQuestions, actualCounts, err = utils.SelectChallengeQuestions(record.RecordID, req.DifficultyLevel, req.Questions)
		// 转换题目数情况
		convertedCounts := utils.ConvertActualCounts(actualCounts)

		record.TotalQuestions = int64(int(convertedCounts["basic"] + convertedCounts["intermediate"] + convertedCounts["advanced"]))
		record.BasicQuestions = int64(int(convertedCounts["basic"]))
		record.IntermediateQuestions = int64(convertedCounts["intermediate"])
		record.AdvancedQuestions = int64(int(convertedCounts["advanced"]))
	}
	if err != nil {
		return nil, err
	}
	// 转换题目的难度等级
	syncQuestions = utils.ConvertSyncDifficultyLevels(syncQuestions)
	// 将 user_id 添加到每个 syncQuestion 实例中
	for _, question := range syncQuestions {
		question.UserID = record.UserID
	}
	// 开始事务
	tx := sync_dao.Q.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			err := tx.Rollback()
			if err != nil {
				return
			}
			panic(r)
		}
	}()

	// 删除旧的题目
	_, err = tx.SyncQuestionsEntity.Where(sync_dao.SyncQuestionsEntity.RecordID.Eq(record.RecordID)).Delete(&sync_model.SyncQuestionsEntity{})
	if err != nil {
		err := tx.Rollback()
		if err != nil {
			return nil, err
		}
		return nil, err
	}

	// 插入新的题目
	if len(syncQuestions) > 0 { // 如果有题目需要插入
		err := tx.SyncQuestionsEntity.CreateInBatches(syncQuestions, len(syncQuestions))
		if err != nil {
			err := tx.Rollback()
			if err != nil {
				return nil, err
			}
			return nil, err // 插入失败返回错误
		}
	}

	// 更新记录
	_, err = tx.SyncPracticeRecordsEntity.Where(sync_dao.SyncPracticeRecordsEntity.RecordID.Eq(record.RecordID)).
		Select(sync_dao.SyncPracticeRecordsEntity.TotalQuestions, sync_dao.SyncPracticeRecordsEntity.BasicQuestions,
			sync_dao.SyncPracticeRecordsEntity.IntermediateQuestions, sync_dao.SyncPracticeRecordsEntity.AdvancedQuestions,
			sync_dao.SyncPracticeRecordsEntity.IsChallenged).
		Updates(record)
	if err != nil {
		err := tx.Rollback()
		if err != nil {
			return nil, err
		}
		return nil, err
	}

	// 提交事务
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// 将结果返回给前端
	response := &vo.GetSinglePracticeRecordResponse{
		Record:    record,
		Questions: make([]bson.M, len(syncQuestions)),
	}
	QuestionModel := dev.NewQuestionTrunk()

	// 定义需要保留的字段
	requiredFields := bson.M{
		"ability":        1,
		"accessory":      1,
		"answer":         1,
		"category":       1,
		"content":        1,
		"correct_answer": 1,
		"course_id":      1,
		"difficulty":     1,
		"exam_type":      1,
		"from":           1,
		"grade":          1,
		"id":             1,
		"idea":           1,
		"keypoint":       1,
		"origin":         1,
		"region":         1,
		"solution":       1,
		"step":           1,
		"subject":        1,
		"summary":        1,
		"testpoint":      1,
		"type":           1,
		"update_time":    1,
		"version":        1,
		"opinion":        1,
		"role":           1,
	}

	var wg sync.WaitGroup
	results := make([]struct {
		idx      int
		question bson.M
	}, len(syncQuestions))

	for i, question := range syncQuestions {
		wg.Add(1)
		go func(i int, question sync_model.SyncQuestionsEntity) {
			defer wg.Done()
			id := utils.Int64Id(question.QuestionID)
			questionFilter := bson.M{"id": id}
			questionResult := QuestionModel.QueryOne(questionFilter, nil)

			// 保留需要的字段，并转换键为蛇形命名
			questionData := utils.ConvertMapKeysToSnakeCase(questionResult)
			filteredData := FilterFields(questionData, requiredFields)

			// 初始化 small_questions 字段为 nil
			filteredData["relation"] = nil

			// 检查并转换 role 字段的类型
			if role, exists := questionResult["role"]; exists {
				roleInt, ok := role.(int)
				if !ok {
					// 尝试将其他类型转换为 int
					switch v := role.(type) {
					case int32:
						roleInt = int(v)
					case int64:
						roleInt = int(v)
					case float64:
						roleInt = int(v)
					default:
						roleInt = 0 // 如果无法转换，则设为 0，表示非大题
					}
				}

				if roleInt == 1 {
					if ids, exists := questionResult["relation"]; exists {
						if relationIDs, ok := ids.(primitive.A); ok {
							smallQuestionsFilter := bson.M{"id": bson.M{"$in": relationIDs}}
							smallQuestionsResults := QuestionModel.QueryList(smallQuestionsFilter, nil)
							filteredSmallQuestions := utils.ConvertMapKeysToSnakeCaseArray(smallQuestionsResults)
							for j := range filteredSmallQuestions {
								filteredSmallQuestions[j] = FilterFields(filteredSmallQuestions[j], requiredFields)
							}
							// 对小题按 id 进行升序排序，处理不同类型的 id
							sort.Slice(filteredSmallQuestions, func(a, b int) bool {
								idA := filteredSmallQuestions[a]["id"]
								idB := filteredSmallQuestions[b]["id"]

								switch idA := idA.(type) {
								case int:
									switch idB := idB.(type) {
									case int:
										return idA < idB
									case int64:
										return int64(idA) < idB
									case float64:
										return float64(idA) < idB
									}
								case int64:
									switch idB := idB.(type) {
									case int:
										return idA < int64(idB)
									case int64:
										return idA < idB
									case float64:
										return float64(idA) < idB
									}
								case float64:
									switch idB := idB.(type) {
									case int:
										return idA < float64(idB)
									case int64:
										return idA < float64(idB)
									case float64:
										return idA < idB
									}
								}
								return false
							})
							filteredData["relation"] = filteredSmallQuestions
						}
					}
				}
			}
			results[i] = struct {
				idx      int
				question bson.M
			}{i, filteredData}
		}(i, *question)
	}
	wg.Wait()

	// 按照原顺序将结果填充回 response.Questions
	for _, result := range results {
		response.Questions[result.idx] = result.question
	}

	return response, nil
}

// EnterNewChallengeMode  进入挑战模式
func (s *ChallengeModeService) EnterNewChallengeMode(ctx context.Context, req dto.ChallengeModeRequest) (interface{}, error) {
	queryPracticeRecordsBuilder := sync_dao.Q.WithContext(ctx).SyncPracticeRecordsEntity
	record, err := queryPracticeRecordsBuilder.Where(
		sync_dao.SyncPracticeRecordsEntity.RecordID.Eq(req.RecordID),
	).First()
	record.IsChallenged = 1

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil // 返回nil表示未找到记录
	} else if err != nil {
		return nil, err
	}
	filteredResults, _ := GetKeyPointNewQuestionLists(ctx, record.SubchapterID, record.KnowledgePointID)
	// 打印 filteredResults 内容

	req.Questions = utils.ConvertToQuestions(filteredResults)
	fmt.Println("Filtered Results:", req.Questions)
	var (
		syncQuestions []*sync_model.SyncQuestionsEntity
		actualCounts  map[string]int64
	)
	if len(req.Questions) < 20 {
		questions, actualBasic, actualIntermediate, actualAdvanced, _ := utils.SelectQuestionsWithoutSupplement(record.RecordID, record.TotalQuestions, record.BasicQuestions, record.IntermediateQuestions, record.AdvancedQuestions, req.Questions)
		syncQuestions = questions
		record.BasicQuestions = actualBasic
		record.IntermediateQuestions = actualIntermediate
		record.AdvancedQuestions = actualAdvanced
		record.TotalQuestions = actualBasic + actualIntermediate + actualAdvanced
	} else {
		syncQuestions, actualCounts, err = utils.SelectChallengeQuestions(record.RecordID, req.DifficultyLevel, req.Questions)
		// 转换题目数情况
		convertedCounts := utils.ConvertActualCounts(actualCounts)

		record.TotalQuestions = int64(int(convertedCounts["basic"] + convertedCounts["intermediate"] + convertedCounts["advanced"]))
		record.BasicQuestions = int64(int(convertedCounts["basic"]))
		record.IntermediateQuestions = int64(convertedCounts["intermediate"])
		record.AdvancedQuestions = int64(int(convertedCounts["advanced"]))
	}
	if err != nil {
		return nil, err
	}
	// 转换题目的难度等级
	syncQuestions = utils.ConvertSyncDifficultyLevels(syncQuestions)
	// 将 user_id 添加到每个 syncQuestion 实例中
	for _, question := range syncQuestions {
		question.UserID = record.UserID
	}
	// 开始事务
	tx := sync_dao.Q.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			err := tx.Rollback()
			if err != nil {
				return
			}
			panic(r)
		}
	}()

	// 删除旧的题目
	_, err = tx.SyncQuestionsEntity.Where(sync_dao.SyncQuestionsEntity.RecordID.Eq(record.RecordID)).Delete(&sync_model.SyncQuestionsEntity{})
	if err != nil {
		err := tx.Rollback()
		if err != nil {
			return nil, err
		}
		return nil, err
	}

	// 插入新的题目
	if len(syncQuestions) > 0 { // 如果有题目需要插入
		err := tx.SyncQuestionsEntity.WithContext(ctx).CreateInBatches(syncQuestions, len(syncQuestions))
		if err != nil {
			err := tx.Rollback()
			if err != nil {
				return nil, err
			}
			return nil, err // 插入失败返回错误
		}
	}

	// 更新记录
	_, err = tx.SyncPracticeRecordsEntity.Where(sync_dao.SyncPracticeRecordsEntity.RecordID.Eq(record.RecordID)).
		Select(sync_dao.SyncPracticeRecordsEntity.TotalQuestions, sync_dao.SyncPracticeRecordsEntity.BasicQuestions,
			sync_dao.SyncPracticeRecordsEntity.IntermediateQuestions, sync_dao.SyncPracticeRecordsEntity.AdvancedQuestions,
			sync_dao.SyncPracticeRecordsEntity.IsChallenged).
		Updates(record)
	if err != nil {
		err := tx.Rollback()
		if err != nil {
			return nil, err
		}
		return nil, err
	}

	// 提交事务
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// 将结果返回给前端
	response := &vo.GetSinglePracticeRecordResponse{
		Record:    record,
		Questions: make([]bson.M, len(syncQuestions)),
	}

	// 收集所有 questionIds
	var questionIds []int64
	for _, question := range syncQuestions {
		questionIds = append(questionIds, utils.Int64Id(question.QuestionID))
	}

	questionData, err := sendHttp.DreamQuestionBankClient.GetQuestionInfo(ctx, questionIds)
	if err != nil {
		log.Fatalf("Error getting question info: %v", err)
	}
	// 转换并过滤数据
	for i, question := range questionData.List {
		questionMap := utils.StructToBsonM(question)
		response.Questions[i] = questionMap
	}

	return response, nil
}
