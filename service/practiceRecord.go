package service

import (
	"context"
	"dreamEbagCommand/api/syncPractice/dto"
	"dreamEbagCommand/api/syncPractice/vo"
	"dreamEbagCommand/common/sendHttp"
	"dreamEbagCommand/common/sendHttp/types"
	"dreamEbagCommand/constants"
	"dreamEbagCommand/dao/sync_dao"
	"dreamEbagCommand/global"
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
	"strconv"
	"sync"
)

type IPracticeRecordService interface {
	GetPracticeRecords(ctx context.Context, req dto.GetPracticeRecordsRequest) ([]vo.ChapterWithQuestions, error)
	GetSingleSyncPracticeRecord(ctx context.Context, recordID int64) (*vo.GetSinglePracticeRecordResponse, error)
	GetNewSingleSyncPracticeRecord(ctx context.Context, recordID int64) (*vo.GetSinglePracticeRecordResponse, error)
	GetExistingSyncPracticeRecord(ctx context.Context, req dto.GetExistingPracticeRecordRequest) (*vo.GetSinglePracticeRecordResponse, error)
	CreateSyncPracticeRecord(ctx context.Context, req dto.CreatePracticeRecordRequest) (*vo.KnowledgePointQuestions, error)
	CreatePracticeRecords(ctx context.Context, req dto.CreatePracticeRecordsRequest) ([]vo.ChapterWithQuestions, error)
	CreateNewPracticeRecords(ctx context.Context, req dto.CreateNewPracticeRecordsRequest) ([]vo.ChapterWithQuestions, error)
	FetchOrCreatePracticeRecords(ctx context.Context, req dto.CreatePracticeRecordsRequest) ([]vo.ChapterWithQuestions, error)
	FetchOrCreatePracticeRecordsWithExtras(ctx context.Context, req dto.CreatePracticeRecordsRequest) (vo.PracticeRecordsResponse, error)
	NewFetchOrCreatePracticeRecordsWithExtras(ctx context.Context, req dto.CreateNewPracticeRecordsRequest) (vo.PracticeRecordsResponse, error)
	GetTextbookContent(ctx context.Context, textbookID int64) (bson.M, error)
	GetNewTextbookContent(ctx context.Context, textbookID int64) (*Response, error)
}

type practiceRecordService struct{}

func (s *practiceRecordService) NewFetchOrCreatePracticeRecordsWithExtras(ctx context.Context, req dto.CreateNewPracticeRecordsRequest) (vo.PracticeRecordsResponse, error) {
	records, err := s.NewFetchOrCreatePracticeRecords(ctx, req)
	if err != nil {
		return vo.PracticeRecordsResponse{}, err
	}
	if len(records) == 0 {
		return vo.PracticeRecordsResponse{}, errors.New("no records found")
	}

	var latestRecordID int64

	// 使用原始 SQL 查询最新记录并判断 is_practiced 和 is_challenged 字段
	query := `
		SELECT record_id
		FROM sync_practice_records
		WHERE user_id = ? AND subject_id = ? AND (is_practiced = 1 OR is_challenged = 1)
		ORDER BY updated_at DESC
		LIMIT 1
	`
	if err := global.DB.Raw(query, req.UserID, req.SubjectID).Scan(&latestRecordID).Error; err != nil {
		return vo.PracticeRecordsResponse{}, err
	}

	return vo.PracticeRecordsResponse{
		Records:        records,
		LatestRecordID: latestRecordID,
	}, nil

}

func (s *practiceRecordService) NewFetchOrCreatePracticeRecords(ctx context.Context, req dto.CreateNewPracticeRecordsRequest) ([]vo.ChapterWithQuestions, error) {
	// 查询指定用户和科目的记录数量
	count, err := sync_dao.SyncPracticeRecordsEntity.WithContext(ctx).Where(
		sync_dao.SyncPracticeRecordsEntity.UserID.Eq(req.UserID),
		sync_dao.SyncPracticeRecordsEntity.SubjectID.Eq(req.SubjectID),
	).Count()

	if err != nil {
		return nil, err
	}

	if count > 0 {
		// 如果存在记录且记录数大于0，调用 GetPracticeRecords 方法
		getReq := dto.GetPracticeRecordsRequest{
			UserID:    req.UserID,
			SubjectID: req.SubjectID,
		}
		return s.GetPracticeRecords(ctx, getReq)
	} else {
		textbookContent, err := s.GetNewTextbookContent(ctx, req.BookID)
		if err != nil {
			return nil, err
		}
		// 更新 req.Children
		req.Children = textbookContent.Children
		// 调用 CreateNewPracticeRecords 方法并记录结束时间
		result, err := s.CreateNewPracticeRecords(ctx, req)
		if err != nil {
			fmt.Println("Error:", err)
		}
		return result, nil
	}
}

func (s *practiceRecordService) FetchOrCreatePracticeRecordsWithExtras(ctx context.Context, req dto.CreatePracticeRecordsRequest) (vo.PracticeRecordsResponse, error) {
	records, err := s.FetchOrCreatePracticeRecords(ctx, req)
	if err != nil {
		return vo.PracticeRecordsResponse{}, err
	}
	if len(records) == 0 {
		return vo.PracticeRecordsResponse{}, errors.New("no records found")
	}

	var latestRecordID int64

	// 使用原始 SQL 查询最新记录并判断 is_practiced 和 is_challenged 字段
	query := `
		SELECT record_id
		FROM sync_practice_records
		WHERE user_id = ? AND subject_id = ? AND (is_practiced = 1 OR is_challenged = 1)
		ORDER BY updated_at DESC
		LIMIT 1
	`
	if err := global.DB.Raw(query, req.UserID, req.SubjectID).Scan(&latestRecordID).Error; err != nil {
		return vo.PracticeRecordsResponse{}, err
	}

	return vo.PracticeRecordsResponse{
		Records:        records,
		LatestRecordID: latestRecordID,
	}, nil
}

func (s *practiceRecordService) FetchOrCreatePracticeRecords(ctx context.Context, req dto.CreatePracticeRecordsRequest) ([]vo.ChapterWithQuestions, error) {
	// 查询指定用户和科目的记录数量
	count, err := sync_dao.SyncPracticeRecordsEntity.WithContext(ctx).Where(
		sync_dao.SyncPracticeRecordsEntity.UserID.Eq(req.UserID),
		sync_dao.SyncPracticeRecordsEntity.SubjectID.Eq(req.SubjectID),
	).Count()

	if err != nil {
		return nil, err
	}

	if count > 0 {
		// 如果存在记录且记录数大于0，调用 GetPracticeRecords 方法
		getReq := dto.GetPracticeRecordsRequest{
			UserID:    req.UserID,
			SubjectID: req.SubjectID,
		}
		return s.GetPracticeRecords(ctx, getReq)
	} else {
		textbookContent, err := s.GetTextbookContent(ctx, req.BookID)
		if err != nil {
			return nil, err
		}
		// 更新 req.Children
		req.Children, _ = utils.ConvertToChapters(textbookContent["children"])
		// 否则调用 CreatePracticeRecords 方法
		return s.CreatePracticeRecords(ctx, req)
	}
}

func NewPracticeRecordService() IPracticeRecordService {
	return &practiceRecordService{}
}

func (s *practiceRecordService) GetExistingSyncPracticeRecord(ctx context.Context, req dto.GetExistingPracticeRecordRequest) (*vo.GetSinglePracticeRecordResponse, error) {
	queryPracticeRecordsBuilder := sync_dao.SyncPracticeRecordsEntity.WithContext(ctx)
	record, err := queryPracticeRecordsBuilder.Where(
		sync_dao.SyncPracticeRecordsEntity.UserID.Eq(req.UserID),
		sync_dao.SyncPracticeRecordsEntity.ChapterID.Eq(req.ChapterID),
		sync_dao.SyncPracticeRecordsEntity.SubjectID.Eq(req.SubjectID),
		sync_dao.SyncPracticeRecordsEntity.SubchapterID.Eq(req.SubchapterID),
		sync_dao.SyncPracticeRecordsEntity.KnowledgePointID.Eq(req.KnowledgePointID),
	).First()

	if err == gorm.ErrRecordNotFound {
		return nil, nil // 返回nil表示未找到记录
	} else if err != nil {
		return nil, err
	}

	questions, err := sync_dao.SyncQuestionsEntity.WithContext(ctx).
		Where(sync_dao.SyncQuestionsEntity.RecordID.Eq(record.RecordID)).
		Order(sync_dao.SyncQuestionsEntity.Sequence).
		Find()

	if err != nil {
		return nil, err
	}
	QuestionModel := dev.NewQuestionTrunk()

	// 将结果返回给前端
	response := &vo.GetSinglePracticeRecordResponse{
		Record:    record,
		Questions: make([]bson.M, len(questions)),
	}
	for i, q := range questions {
		id := utils.Int64Id(q.QuestionID)
		questionFilter := bson.M{"id": id}
		questionProjection := bson.M{"projection": bson.M{"contentMd5": 0, "_id": 0}}
		questionResult := QuestionModel.QueryOne(questionFilter, questionProjection)
		response.Questions[i] = questionResult
	}

	return response, nil
}

func (s *practiceRecordService) GetSingleSyncPracticeRecord(ctx context.Context, recordID int64) (*vo.GetSinglePracticeRecordResponse, error) {
	queryPracticeRecordsBuilder := sync_dao.SyncPracticeRecordsEntity.WithContext(ctx)
	record, err := queryPracticeRecordsBuilder.Where(
		sync_dao.SyncPracticeRecordsEntity.RecordID.Eq(recordID),
	).First()

	if err == gorm.ErrRecordNotFound {
		return nil, nil // 返回nil表示未找到记录
	} else if err != nil {
		return nil, err
	}

	questions, err := sync_dao.SyncQuestionsEntity.WithContext(ctx).
		Where(sync_dao.SyncQuestionsEntity.RecordID.Eq(record.RecordID)).
		Order(sync_dao.SyncQuestionsEntity.Sequence).
		Find()

	if err != nil {
		return nil, err
	}
	QuestionModel := dev.NewQuestionTrunk()

	// 将结果返回给前端
	response := &vo.GetSinglePracticeRecordResponse{
		Record:    record,
		Questions: make([]bson.M, len(questions)),
	}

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
	}, len(questions))

	for i, question := range questions {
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

func (s *practiceRecordService) GetNewSingleSyncPracticeRecord(ctx context.Context, recordID int64) (*vo.GetSinglePracticeRecordResponse, error) {
	queryPracticeRecordsBuilder := sync_dao.SyncPracticeRecordsEntity.WithContext(ctx)
	record, err := queryPracticeRecordsBuilder.Where(
		sync_dao.SyncPracticeRecordsEntity.RecordID.Eq(recordID),
	).First()

	if err == gorm.ErrRecordNotFound {
		return nil, nil // 返回nil表示未找到记录
	} else if err != nil {
		return nil, err
	}

	questions, err := sync_dao.SyncQuestionsEntity.WithContext(ctx).
		Where(sync_dao.SyncQuestionsEntity.RecordID.Eq(record.RecordID)).
		Order(sync_dao.SyncQuestionsEntity.Sequence).
		Find()

	if err != nil {
		return nil, err
	}
	// 将结果返回给前端
	response := &vo.GetSinglePracticeRecordResponse{
		Record:    record,
		Questions: make([]bson.M, len(questions)),
	}

	// 收集所有 questionIds
	var questionIds []int64
	for _, question := range questions {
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

// FilterFields 用于过滤只保留所需字段，并对缺失的字段赋值为 nil
func FilterFields(data bson.M, fields bson.M) bson.M {
	filteredData := bson.M{}

	for key := range fields {
		if val, exists := data[key]; exists {
			filteredData[key] = val
		} else {
			filteredData[key] = nil
		}
	}

	return filteredData
}

func (s *practiceRecordService) CreateSyncPracticeRecord(ctx context.Context, req dto.CreatePracticeRecordRequest) (*vo.KnowledgePointQuestions, error) {
	existingRecord, err := s.GetExistingSyncPracticeRecord(ctx, dto.GetExistingPracticeRecordRequest{UserID: req.UserID, TextbookID: req.TextbookID, ChapterID: req.ChapterID, SubjectID: req.SubjectID, SubchapterID: req.SubchapterID, KnowledgePointID: req.KnowledgePointID})
	if err != nil {
		return nil, err
	}

	var response *vo.KnowledgePointQuestions
	if existingRecord == nil {
		newRecord := &sync_model.SyncPracticeRecordsEntity{
			UserID:                req.UserID,
			TextbookID:            req.TextbookID,
			ChapterID:             req.ChapterID,
			ChapterName:           req.ChapterName,
			SubjectID:             req.SubjectID,
			CorrectRate:           req.CorrectRate,
			TotalQuestions:        req.TotalQuestions,
			BasicQuestions:        req.BasicQuestions,
			IntermediateQuestions: req.IntermediateQuestions,
			AdvancedQuestions:     req.AdvancedQuestions,
			SubchapterID:          req.SubchapterID,
			SubchapterName:        req.SubchapterName,
			KnowledgePointID:      req.KnowledgePointID,
			KnowledgePointName:    req.KnowledgePointName,
			IsPracticed:           req.IsPracticed,
			IsChallenged:          req.IsChallenged,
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

		err = tx.SyncPracticeRecordsEntity.WithContext(ctx).Create(newRecord)
		if err != nil {
			err := tx.Rollback()
			if err != nil {
				return nil, err
			}
			return nil, err
		}

		var (
			syncQuestions                                   []*sync_model.SyncQuestionsEntity
			actualBasic, actualIntermediate, actualAdvanced int64
		)
		if len(req.Questions) < int(req.TotalQuestions) {
			syncQuestions, actualBasic, actualIntermediate, actualAdvanced, err = utils.SelectQuestionsWithoutSupplement(newRecord.RecordID, req.TotalQuestions, req.BasicQuestions, req.IntermediateQuestions, req.AdvancedQuestions, req.Questions)
		} else {
			syncQuestions, actualBasic, actualIntermediate, actualAdvanced, err = utils.SelectQuestions(newRecord.RecordID, req.TotalQuestions, req.BasicQuestions, req.IntermediateQuestions, req.AdvancedQuestions, req.Questions)
		}

		if err != nil {
			err := tx.Rollback()
			if err != nil {
				return nil, err
			}
			return nil, err
		}
		// 将 user_id 添加到每个 syncQuestion 实例中
		for _, question := range syncQuestions {
			question.UserID = newRecord.UserID
		}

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

		// 检查是否需要更新记录
		if newRecord.BasicQuestions != actualBasic ||
			newRecord.IntermediateQuestions != actualIntermediate ||
			newRecord.AdvancedQuestions != actualAdvanced {

			newRecord.BasicQuestions = actualBasic
			newRecord.IntermediateQuestions = actualIntermediate
			newRecord.AdvancedQuestions = actualAdvanced
			newRecord.TotalQuestions = actualBasic + actualIntermediate + actualAdvanced

			_, err = tx.SyncPracticeRecordsEntity.WithContext(ctx).Where(sync_dao.SyncPracticeRecordsEntity.RecordID.Eq(newRecord.RecordID)).
				Select(sync_dao.SyncPracticeRecordsEntity.TotalQuestions, sync_dao.SyncPracticeRecordsEntity.BasicQuestions, sync_dao.SyncPracticeRecordsEntity.IntermediateQuestions, sync_dao.SyncPracticeRecordsEntity.AdvancedQuestions).
				Updates(&sync_model.SyncPracticeRecordsEntity{
					TotalQuestions:        newRecord.TotalQuestions,
					BasicQuestions:        newRecord.BasicQuestions,
					IntermediateQuestions: newRecord.IntermediateQuestions,
					AdvancedQuestions:     newRecord.AdvancedQuestions,
				}) // 更新记录
			if err != nil {
				err := tx.Rollback()
				if err != nil {
					return nil, err
				}
				return nil, err
			}
		}

		// 提交事务
		if err := tx.Commit(); err != nil {
			return nil, err
		}

		response = &vo.KnowledgePointQuestions{
			KnowledgePointID:      req.KnowledgePointID,
			KnowledgePointName:    req.KnowledgePointName,
			TotalQuestions:        newRecord.TotalQuestions,
			BasicQuestions:        newRecord.BasicQuestions,
			IntermediateQuestions: newRecord.IntermediateQuestions,
			AdvancedQuestions:     newRecord.AdvancedQuestions,
			CorrectRate:           0,
			IsPracticed:           newRecord.IsPracticed,
			IsChallenged:          newRecord.IsChallenged,
			RecordID:              newRecord.RecordID,
		}
	} else {
		response = &vo.KnowledgePointQuestions{
			KnowledgePointID:      existingRecord.Record.KnowledgePointID,
			KnowledgePointName:    existingRecord.Record.KnowledgePointName,
			TotalQuestions:        existingRecord.Record.TotalQuestions,
			BasicQuestions:        existingRecord.Record.BasicQuestions,
			IntermediateQuestions: existingRecord.Record.IntermediateQuestions,
			AdvancedQuestions:     existingRecord.Record.AdvancedQuestions,
			CorrectRate:           existingRecord.Record.CorrectRate * 100,
			IsPracticed:           existingRecord.Record.IsPracticed,
			IsChallenged:          existingRecord.Record.IsChallenged,
			RecordID:              existingRecord.Record.RecordID,
		}
	}

	return response, nil
}

func (s *practiceRecordService) CreatePracticeRecords(ctx context.Context, req dto.CreatePracticeRecordsRequest) ([]vo.ChapterWithQuestions, error) {
	var response []vo.ChapterWithQuestions
	chapterChan := make(chan vo.ChapterWithQuestions)
	errChan := make(chan error)
	defer close(chapterChan)
	defer close(errChan)

	for _, chapter := range req.Children {
		go func(chapter dto.Chapter) {
			chapterResponse := vo.ChapterWithQuestions{
				ID:   chapter.ID,
				Name: chapter.Name,
			}

			subChapterChan := make(chan vo.SubChapterWithQuestions)
			defer close(subChapterChan)

			for _, subChapter := range chapter.Children {
				go func(subChapter dto.SubChapter) {
					subChapterResponse := vo.SubChapterWithQuestions{
						ID:   subChapter.ID,
						Name: subChapter.Name,
					}

					kpChan := make(chan vo.KnowledgePointQuestions)
					defer close(kpChan)

					for _, knowledgePoint := range subChapter.KnowledgePoints {
						knowledgePoint := knowledgePoint // 创建副本
						recordReq := dto.CreatePracticeRecordRequest{
							UserID:                req.UserID,
							SubjectID:             req.SubjectID,
							TextbookID:            req.BookID,
							ChapterID:             chapter.ID,
							ChapterName:           chapter.Name,
							SubchapterID:          subChapter.ID,
							SubchapterName:        subChapter.Name,
							KnowledgePointID:      knowledgePoint.ID,
							KnowledgePointName:    knowledgePoint.Name,
							Questions:             knowledgePoint.Questions,
							TotalQuestions:        constants.TotalQuestions,
							BasicQuestions:        constants.BasicQuestions,
							IntermediateQuestions: constants.IntermediateQuestions,
							AdvancedQuestions:     constants.AdvancedQuestions,
						}

						go func(recordReq dto.CreatePracticeRecordRequest) {
							questions, err := s.CreateSyncPracticeRecord(ctx, recordReq)
							if err != nil {
								errChan <- err
								return
							}
							if questions != nil {
								questions.KnowledgePointName = knowledgePoint.Name
								kpChan <- *questions
							}
						}(recordReq)
					}

					for range subChapter.KnowledgePoints {
						select {
						case kp := <-kpChan:
							subChapterResponse.KnowledgePoints = append(subChapterResponse.KnowledgePoints, kp)
						case err := <-errChan:
							// 如果出现错误，立即返回
							log.Println("Error:", err)
							return
						}
					}
					subChapterChan <- subChapterResponse
				}(subChapter)
			}

			for range chapter.Children {
				select {
				case sc := <-subChapterChan:
					chapterResponse.Children = append(chapterResponse.Children, sc)
				case err := <-errChan:
					// 如果出现错误，立即返回
					log.Println("Error:", err)
					return
				}
			}
			chapterChan <- chapterResponse
		}(chapter)
	}

	for range req.Children {
		select {
		case ch := <-chapterChan:
			response = append(response, ch)
		case err := <-errChan:
			// 如果出现错误，立即返回
			return nil, err
		}
	}
	// 对 response 进行排序
	sort.Slice(response, func(i, j int) bool {
		return response[i].ID < response[j].ID
	})

	for i := range response {
		sort.Slice(response[i].Children, func(m, n int) bool {
			return response[i].Children[m].ID < response[i].Children[n].ID
		})
		for j := range response[i].Children {
			sort.Slice(response[i].Children[j].KnowledgePoints, func(x, y int) bool {
				return response[i].Children[j].KnowledgePoints[x].KnowledgePointID < response[i].Children[j].KnowledgePoints[y].KnowledgePointID
			})
		}
	}
	return response, nil
}

func (s *practiceRecordService) CreateNewPracticeRecords(ctx context.Context, req dto.CreateNewPracticeRecordsRequest) ([]vo.ChapterWithQuestions, error) {
	var response []vo.ChapterWithQuestions
	errChan := make(chan error, len(req.Children))
	var wg sync.WaitGroup

	// 定义递归函数，以处理不同层次的结构体
	var processChapter func(chapter dto.NewSubChapter, chapterResp *vo.ChapterWithQuestions)
	processChapter = func(chapter dto.NewSubChapter, chapterResp *vo.ChapterWithQuestions) {
		subChapterResponse := vo.SubChapterWithQuestions{
			ID:   chapter.ID,
			Name: chapter.Name,
		}

		// 如果当前章节有子章节，则递归处理每个子章节
		if len(chapter.Children) > 0 {
			for _, subChapter := range chapter.Children {
				// 递归调用
				processChapter(subChapter, chapterResp)
			}
		} else {
			// 当前章节没有子章节，处理知识点
			for _, knowledgePoint := range chapter.KnowledgePoints {
				wg.Add(1)
				go func(kp dto.NewKnowledgePoint) {
					defer wg.Done()
					recordReq := dto.CreatePracticeRecordRequest{
						UserID:                req.UserID,
						SubjectID:             req.SubjectID,
						TextbookID:            req.BookID,
						ChapterID:             chapterResp.ID,
						ChapterName:           chapterResp.Name,
						SubchapterID:          subChapterResponse.ID,
						SubchapterName:        subChapterResponse.Name,
						KnowledgePointID:      kp.ID,
						KnowledgePointName:    kp.Name,
						Questions:             convertToOldQuestionFormat(kp.Questions),
						TotalQuestions:        constants.TotalQuestions,
						BasicQuestions:        constants.BasicQuestions,
						IntermediateQuestions: constants.IntermediateQuestions,
						AdvancedQuestions:     constants.AdvancedQuestions,
					}

					questions, err := s.CreateSyncPracticeRecord(ctx, recordReq)
					if err != nil {
						errChan <- err
						return
					}
					if questions != nil {
						questions.KnowledgePointName = kp.Name
						subChapterResponse.KnowledgePoints = append(subChapterResponse.KnowledgePoints, *questions)
					}
				}(knowledgePoint)
			}
			chapterResp.Children = append(chapterResp.Children, subChapterResponse)
		}
	}

	go func() {
		defer close(errChan)

		for _, chapter := range req.Children {
			chapterResponse := vo.ChapterWithQuestions{
				ID:   chapter.ID,
				Name: chapter.Name,
			}
			processChapter(chapter, &chapterResponse)
			response = append(response, chapterResponse)
		}

		wg.Wait()
	}()

	select {
	case err := <-errChan:
		if err != nil {
			return nil, err
		}
	}

	getReq := dto.GetPracticeRecordsRequest{
		UserID:    req.UserID,
		SubjectID: req.SubjectID,
	}
	return s.GetPracticeRecords(ctx, getReq)
}

// Helper function to convert NewQuestion slice to the old question format used in CreatePracticeRecordRequest.
func convertToOldQuestionFormat(newQuestions []dto.NewQuestion) []dto.Question {
	var oldQuestions []dto.Question
	for _, newQuestion := range newQuestions {
		oldQuestions = append(oldQuestions, dto.Question{
			QuestionID: newQuestion.ID,
			Level:      newQuestion.Level,
		})
	}
	return oldQuestions
}

func (s *practiceRecordService) GetPracticeRecords(ctx context.Context, req dto.GetPracticeRecordsRequest) ([]vo.ChapterWithQuestions, error) {

	// 查询指定用户和科目的所有记录
	records, err := sync_dao.SyncPracticeRecordsEntity.WithContext(ctx).Where(
		sync_dao.SyncPracticeRecordsEntity.UserID.Eq(req.UserID),
		sync_dao.SyncPracticeRecordsEntity.SubjectID.Eq(req.SubjectID),
	).Find()

	if err != nil {
		return nil, err
	}

	// 组织记录为章节、子章节和知识点的数据结构
	chapterMap := make(map[int64]*vo.ChapterWithQuestions)
	subChapterMap := make(map[int64]map[int64]vo.SubChapterWithQuestions)

	for _, record := range records {
		chapter, exists := chapterMap[record.ChapterID]
		if !exists {
			chapter = &vo.ChapterWithQuestions{
				ID:   record.ChapterID,
				Name: record.ChapterName,
			}
			chapterMap[record.ChapterID] = chapter
		}

		if subChapterMap[record.ChapterID] == nil {
			subChapterMap[record.ChapterID] = make(map[int64]vo.SubChapterWithQuestions)
		}

		subChapter, exists := subChapterMap[record.ChapterID][record.SubchapterID]
		if !exists {
			subChapter = vo.SubChapterWithQuestions{
				ID:              record.SubchapterID,
				Name:            record.SubchapterName,
				KnowledgePoints: []vo.KnowledgePointQuestions{}, // 确保初始化
			}
			subChapterMap[record.ChapterID][record.SubchapterID] = subChapter
			chapter.Children = append(chapter.Children, subChapter) // 使用值类型
		} else {
			// 更新已有的子章节引用
			for i := range chapter.Children {
				if chapter.Children[i].ID == subChapter.ID {
					chapter.Children[i] = subChapter
					break
				}
			}
		}

		knowledgePoint := vo.KnowledgePointQuestions{
			KnowledgePointID:      record.KnowledgePointID,
			KnowledgePointName:    record.KnowledgePointName,
			TotalQuestions:        record.TotalQuestions,
			BasicQuestions:        record.BasicQuestions,
			IntermediateQuestions: record.IntermediateQuestions,
			AdvancedQuestions:     record.AdvancedQuestions,
			CorrectRate:           record.CorrectRate * 100,
			IsPracticed:           record.IsPracticed,
			IsChallenged:          record.IsChallenged,
			RecordID:              record.RecordID,
		}

		// 更新子章节的知识点列表
		subChapter.KnowledgePoints = append(subChapter.KnowledgePoints, knowledgePoint)
		subChapterMap[record.ChapterID][record.SubchapterID] = subChapter

		// 更新在章节点中的子章节
		for i := range chapter.Children {
			if chapter.Children[i].ID == subChapter.ID {
				chapter.Children[i] = subChapter
				break
			}
		}

	}

	var response []vo.ChapterWithQuestions
	for _, chapter := range chapterMap {
		sort.Slice(chapter.Children, func(i, j int) bool {
			return chapter.Children[i].ID < chapter.Children[j].ID
		})

		for idx := range chapter.Children {
			sort.Slice(chapter.Children[idx].KnowledgePoints, func(i, j int) bool {
				return chapter.Children[idx].KnowledgePoints[i].KnowledgePointID < chapter.Children[idx].KnowledgePoints[j].KnowledgePointID
			})
		}

		response = append(response, *chapter)
	}

	// 对章节排序
	sort.Slice(response, func(i, j int) bool {
		return response[i].ID < response[j].ID
	})

	return response, nil
}

type kpResult struct {
	kpID   int64
	result []bson.M
}

// Response 以下是定义返回结构使用的结构体类型
type Response struct {
	Children []dto.NewSubChapter `json:"children"`
}

func (s *practiceRecordService) GetNewTextbookContent(ctx context.Context, textbookID int64) (*Response, error) {
	// 步骤 1：调用 GetTextbookCatalog 方法获取章节目录
	catalog, err := sendHttp.DreamQuestionBankClient.GetTextbookCatalog(ctx, textbookID)
	if err != nil {
		return nil, fmt.Errorf("failed to get textbook catalog: %v", err)
	}

	allSections := collectAllSectionIDs(catalog)
	fmt.Printf("CallSections: %+v\n", allSections)

	var wg sync.WaitGroup
	resultsChan := make(chan kpResult, len(allSections)*2)
	sem := make(chan struct{}, 2) // 控制并发数
	sectionCache := &sync.Map{}   // 缓存避免冗余查询

	processSectionResult := func(sectionResult []types.KeyPoint, sectionID int) {
		for _, kp := range sectionResult {
			knowledgePointID := kp.ID
			filteredResults, err := GetKeyPointNewQuestionLists(ctx, int64(sectionID), knowledgePointID)
			if err != nil {
				fmt.Printf("Failed to get question list for knowledge point %d: %v\n", knowledgePointID, err)
				continue
			}
			resultsChan <- kpResult{
				kpID:   knowledgePointID,
				result: filteredResults,
			}
		}
	}

	for _, sectionID := range allSections {
		wg.Add(1)
		go func(sectionID int) { // 确保 sectionID 是 int 类型
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			// Check if the section result is already in cache
			if cachedResult, exists := sectionCache.Load(sectionID); exists {
				fmt.Printf("Loaded from cache for sectionID %d: %+v\n", sectionID, cachedResult)
				processSectionResult(cachedResult.([]types.KeyPoint), sectionID)
				return
			}

			// 调用 GetKeyPointsBySection 获取数据
			keyPoints, err := sendHttp.DreamQuestionBankClient.GetKeyPointsBySection(ctx, textbookID, []int64{int64(sectionID)})
			if err != nil || keyPoints == nil {
				fmt.Printf("Failed to get key points for section %d: %v\n", sectionID, err)
				return
			}

			// Store the result in cache
			fmt.Printf("Storing in cache for sectionID %d: %+v\n", sectionID, keyPoints)
			sectionCache.Store(sectionID, keyPoints)

			processSectionResult(keyPoints, sectionID)
		}(sectionID)
	}

	// Start a goroutine to close resultsChan once all data has been processed
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	kpResults := make(map[int64][]bson.M)
	for result := range resultsChan {
		kpResults[result.kpID] = result.result
	}

	// 整合结果
	finalChildren := integrateResults(catalog, kpResults, sectionCache)

	// 构造最终返回的数据结构
	response := &Response{
		Children: finalChildren,
	}

	return response, nil
}

func integrateResults(catalogs []types.CatalogData, kpResults map[int64][]bson.M, sectionCache *sync.Map) []dto.NewSubChapter {
	var result []dto.NewSubChapter
	for _, catalog := range catalogs {
		child := dto.NewSubChapter{
			ID:   int64(catalog.Data.TextbookCatalogID),
			Name: catalog.Data.Name,
		}

		if len(catalog.Children) > 0 {
			child.Children = integrateResults(catalog.Children, kpResults, sectionCache)
		} else {
			if cachedResult, exists := sectionCache.Load(catalog.Data.TextbookCatalogID); exists {
				fmt.Printf("Integrating KnowledgePoints for catalog ID %d\n", catalog.Data.TextbookCatalogID)
				knowledgePoints := make([]dto.NewKnowledgePoint, 0)

				switch sectionResult := cachedResult.(type) {
				case []types.KeyPoint:
					for _, kp := range sectionResult {
						kpMap := dto.NewKnowledgePoint{
							ID:     kp.ID,
							Name:   kp.Name,
							Status: 0, // Assuming status is always 0 as per provided schema
						}

						knowledgePointID := kp.ID
						fmt.Printf("Processing KnowledgePoint ID: %d\n", knowledgePointID)

						if questions, found := kpResults[knowledgePointID]; found {
							for _, q := range questions {
								qst := dto.NewQuestion{
									ID:    q["id"].(string),
									Level: q["level"].(string),
								}
								kpMap.Questions = append(kpMap.Questions, qst)
							}
						}

						knowledgePoints = append(knowledgePoints, kpMap)
					}
				default:
					fmt.Printf("unknown type in sectionCache: %T\n", cachedResult)
				}
				child.KnowledgePoints = knowledgePoints
			}
		}

		result = append(result, child)
	}
	return result
}

// 收集所有子章节 ID（即没有孩子节点的章节）
func collectAllSectionIDs(catalogs []types.CatalogData) []int {
	var ids []int
	for _, catalog := range catalogs {
		if len(catalog.Children) == 0 {
			ids = append(ids, catalog.Data.TextbookCatalogID)
		} else {
			ids = append(ids, collectAllSectionIDs(catalog.Children)...)
		}
	}
	return ids
}

func (s *practiceRecordService) GetTextbookContent(ctx context.Context, textbookID int64) (bson.M, error) {
	// Step 1: 初始数据查询
	BookModel := dev.NewTikuBook()
	SectionModel := dev.NewTikuSection()

	filter := bson.M{"id": textbookID}
	params := bson.M{"projection": bson.M{"children": 1}}
	result := BookModel.QueryOne(filter, params)

	if result == nil || len(result) == 0 {
		log.Printf("No record found for filter: %v", filter)
		return nil, fmt.Errorf("textbook with ID %d not found", textbookID)
	}
	log.Printf("Query Result: %v", result)

	childrenField, exists := result["children"]
	if !exists {
		log.Printf("Children field is missing")
		return nil, fmt.Errorf("children field is missing")
	}

	children, ok := childrenField.(primitive.A)
	if !ok {
		log.Printf("Children field is not of type []interface{}, actual type: %T", childrenField)
		return nil, fmt.Errorf("children field is not of correct type")
	}

	// Step 2: 收集所有 section ID
	var allSections []bson.M
	var collectSections func(children primitive.A)
	collectSections = func(children primitive.A) {
		for _, child := range children {
			childMap, ok := child.(bson.M)
			if !ok {
				continue
			}

			id := utils.IntId(childMap["id"])

			subChildren, subOk := childMap["children"].(primitive.A)
			if subOk && len(subChildren) > 0 {
				collectSections(subChildren)
			} else {
				allSections = append(allSections, bson.M{"id": id})
			}
		}
	}
	collectSections(children)

	fmt.Printf("allSections: %+v\n", allSections)
	// Step 3: 并行查询 sections 的 keypoints
	var wg sync.WaitGroup
	resultsChan := make(chan kpResult, len(allSections)*10) // Channel size adjustment.

	sem := make(chan struct{}, 10) // 控制并发数

	// A cache to store section results to avoid redundant queries
	sectionCache := sync.Map{}

	processSectionResult := func(sectionResult interface{}, sectionID int64) {
		keypoints, ok := sectionResult.(bson.M)["keypoint"].(primitive.A)
		if !ok {
			return
		}

		for _, kp := range keypoints {
			kpMap, ok := kp.(bson.M)
			if !ok {
				continue
			}

			knowledgePointID := int64(utils.IntId(kpMap["id"]))
			filteredResults := GetKeyPointQuestionLists(sectionID, knowledgePointID)
			resultsChan <- kpResult{
				kpID:   knowledgePointID,
				result: filteredResults,
			}
		}
	}

	for _, section := range allSections {
		wg.Add(1)
		sem <- struct{}{}
		go func(section bson.M) {
			defer wg.Done()
			defer func() { <-sem }()
			id := utils.IntId(section["id"])

			// Check if the section result is already in cache
			if cachedResult, exists := sectionCache.Load(id); exists {
				processSectionResult(cachedResult, int64(id))
				return
			}

			sectionFilter := bson.M{"id": id}
			sectionProjection := bson.M{"projection": bson.M{"keypoint": 1, "_id": 0}}
			sectionResult := SectionModel.QueryOne(sectionFilter, sectionProjection)
			if sectionResult == nil {
				return
			}

			// Store the result in cache
			sectionCache.Store(id, sectionResult)

			processSectionResult(sectionResult, int64(id))
		}(section)
	}

	go func() {
		wg.Wait()
		close(resultsChan)
	}()
	kpResults := make(map[int64][]bson.M)
	for res := range resultsChan {
		kpResults[res.kpID] = res.result
	}

	// Step 4: 整合结果
	var integrateResults func(children primitive.A) []bson.M
	integrateResults = func(children primitive.A) []bson.M {
		var processedChildren []bson.M
		for _, child := range children {
			childMap, ok := child.(bson.M)
			if !ok {
				continue
			}

			id := utils.IntId(childMap["id"])

			subChildren, subOk := childMap["children"].(primitive.A)
			if subOk && len(subChildren) > 0 {
				childMap["children"] = integrateResults(subChildren)
			} else {
				// Use the cached section result instead of querying again
				if cachedResult, exists := sectionCache.Load(id); exists {
					sectionResult := cachedResult.(bson.M)

					keypoints, ok := sectionResult["keypoint"].(primitive.A)
					if !ok {
						continue
					}

					var knowledgePoints []bson.M
					for _, kp := range keypoints {
						kpMap, ok := kp.(bson.M)
						if !ok {
							continue
						}

						knowledgePointID := int64(utils.IntId(kpMap["id"]))

						if questions, found := kpResults[knowledgePointID]; found {
							kpMap["questions"] = questions
						} else {
							kpMap["questions"] = []bson.M{} // 确保为空列表，而不是 null
						}

						knowledgePoints = append(knowledgePoints, kpMap)
					}

					childMap["knowledge_points"] = knowledgePoints
				}
			}
			processedChildren = append(processedChildren, childMap)

		}
		return processedChildren
	}

	finalChildren := integrateResults(children)
	result["children"] = finalChildren

	return result, nil
}

func GetKeyPointQuestionLists(id, knowledgePointID int64) []bson.M {
	QuestionModel := dev.NewQuestionTrunk()
	questionFilter := bson.M{"section.id": id}
	questionProjection := bson.M{"projection": bson.M{"id": 1, "difficulty": 1, "keypoint": 1, "status": 1, "_id": 0}}
	questionResults := QuestionModel.QueryList(questionFilter, questionProjection)

	var filteredResults []bson.M
	for i, question := range questionResults {
		statusVal := int64(utils.IntId(question["status"]))
		if statusVal != 0 {
			continue
		}

		keypoints, ok := question["keypoint"].(primitive.A)
		if !ok {
			continue
		}

		isValid := false
		for _, kp := range keypoints {
			kpMap, ok := kp.(bson.M)
			if !ok {
				continue
			}

			kpIDVal := int64(utils.IntId(kpMap["id"]))

			if kpIDVal == knowledgePointID {
				isValid = true
				break
			}
		}

		if !isValid {
			continue
		}

		// Convert id to string
		idStr := strconv.Itoa(utils.IntId(question["id"]))
		questionResults[i]["id"] = idStr

		// Convert and validate difficulty
		difficulty := utils.IntId(question["difficulty"])
		if difficulty != 4 && difficulty != 6 && difficulty != 8 {
			difficulty = 4 // default to easy if not one of the expected values
		}

		var levelStr string
		switch difficulty {
		case 4:
			levelStr = "easy"
		case 6:
			levelStr = "medium"
		case 8:
			levelStr = "hard"
		}

		questionResults[i]["level"] = levelStr
		delete(questionResults[i], "difficulty")
		delete(questionResults[i], "keypoint")
		delete(questionResults[i], "status")
		filteredResults = append(filteredResults, questionResults[i])
	}

	if filteredResults == nil {
		filteredResults = []bson.M{}
	}

	return filteredResults
}

func GetKeyPointNewQuestionLists(ctx context.Context, sectionID, knowledgePointID int64) ([]bson.M, error) {
	questionInfo, err := sendHttp.DreamQuestionBankClient.GetQuestionsBySection(ctx, sectionID, knowledgePointID)
	if err != nil {
		return nil, err
	}

	var filteredResults []bson.M
	for _, question := range questionInfo.List {
		// Check the status value (assuming 1 is valid and 0 is invalid)
		if question.ReviewState != 1 {
			continue
		}

		isValid := false
		for _, kp := range question.Keypoint {
			if kp.ID == knowledgePointID {
				isValid = true
				break
			}
		}

		if !isValid {
			continue
		}

		// Create a map to store the filtered question data
		questionMap := bson.M{
			"id":    strconv.FormatInt(question.ID, 10),
			"level": getDifficultyLevel(question.Difficulty),
		}

		filteredResults = append(filteredResults, questionMap)
	}

	if filteredResults == nil {
		filteredResults = []bson.M{}
	}

	return filteredResults, nil
}

// Convert difficulty level to corresponding string value
func getDifficultyLevel(difficulty int) string {
	switch difficulty {
	case 4:
		return "easy"
	case 6:
		return "medium"
	case 8:
		return "hard"
	default:
		return "easy" // default to easy if not one of the expected values
	}
}
