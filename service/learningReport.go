package service

import (
	"context"
	"dreamEbagCommand/api/syncPractice/dto"
	"dreamEbagCommand/api/syncPractice/vo"
	"dreamEbagCommand/dao/sync_dao"
	"dreamEbagCommand/model/mongo/dev"
	"dreamEbagCommand/model/sync_model"
	"dreamEbagCommand/utils"
	"errors"
	"fmt"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"sort"
	"strings"
	"sync"
)

// ILearningReportService defines the interface for challenge mode services
type ILearningReportService interface {
	UpdateQuestion(ctx context.Context, req dto.UpdateQuestionRequest) error
	GetLearningReport(ctx context.Context, recordID int64) (*vo.LearningReportResponse, error)
	GenerateLearningReport(ctx context.Context, req dto.GenerateLearningReportRequest) (*vo.LearningReportResponse, error)
}

// LearningReportService implements the ILearningReportService interface
type LearningReportService struct{}

func NewLearningReportService() ILearningReportService {
	return &LearningReportService{}
}

func (s *LearningReportService) UpdateQuestion(ctx context.Context, req dto.UpdateQuestionRequest) error {
	//TODO implement me
	panic("implement me")
}

func (s *LearningReportService) GetLearningReport(ctx context.Context, recordID int64) (*vo.LearningReportResponse, error) {
	// 获取学习报告记录
	report, err := sync_dao.SyncLearningReportsEntity.WithContext(ctx).Where(sync_dao.SyncLearningReportsEntity.RecordID.Eq(recordID)).First()
	if err != nil {
		return nil, err
	}
	if report == nil {
		return nil, errors.New("learning report not found")
	}

	// 获取问题详细记录
	questions, err := sync_dao.SyncQuestionsEntity.WithContext(ctx).
		Where(sync_dao.SyncQuestionsEntity.RecordID.Eq(recordID)).
		Order(sync_dao.SyncQuestionsEntity.Sequence).
		Find()
	if err != nil {
		return nil, err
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
			// 初始化 small_questions 字段为 nil
			var smallQuestions []bson.M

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

								// 获取问题详细记录
								smallQuestionID := utils.Strval(filteredSmallQuestions[j]["id"])
								smallQuestionData, err := sync_dao.SyncSubQuestionsEntity.WithContext(ctx).
									Where(sync_dao.SyncSubQuestionsEntity.SubQuestionID.Eq(smallQuestionID)).First()
								if err != nil {
									fmt.Println(err)
								} else if smallQuestionData != nil {
									// 将 SyncSubQuestionsEntity 表中的数据添加到 filteredSmallQuestions[j]
									filteredSmallQuestions[j]["answer_status"] = smallQuestionData.AnswerStatus
									filteredSmallQuestions[j]["student_answer"] = strings.Split(smallQuestionData.Answer, ",")
									filteredSmallQuestions[j]["level"] = question.Level
									filteredSmallQuestions[j]["response_time"] = smallQuestionData.ResponseTime
									filteredSmallQuestions[j]["correct_rate"] = smallQuestionData.CorrectRate * 100 // 乘以100
									filteredSmallQuestions[j]["option_answer_status"], err = utils.StringToInt64Slice(smallQuestionData.OptionAnswerStatus)
									if err != nil {
										fmt.Println(err)
									}
									// 添加到 smallQuestions 列表
									smallQuestions = append(smallQuestions, filteredSmallQuestions[j])
								}
							}
							// 对小题按 id 进行升序排序，处理不同类型的 id
							sort.Slice(smallQuestions, func(a, b int) bool {
								idA := smallQuestions[a]["id"]
								idB := smallQuestions[b]["id"]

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
	var questionDetails []vo.AnsweredQuestionSimpleInfo
	for _, result := range results {
		q := questions[result.idx]

		// 将 Answer 从 string 转换为 []string
		studentAnswer := strings.Split(q.Answer, ",")

		// 将 OptionAnswerStatus 从 string 转换为 []int64
		optionAnswerStatus, err := utils.StringToInt64Slice(q.OptionAnswerStatus)
		if err != nil {
			fmt.Println("Error converting option answer status:", err)
			continue
		}

		questionDetails = append(questionDetails, vo.AnsweredQuestionSimpleInfo{
			ID:                 q.QuestionID,
			AnswerStatus:       q.AnswerStatus,
			StudentAnswer:      studentAnswer,
			CorrectRate:        q.CorrectRate * 100, // 乘以100
			OtherInfo:          result.question,
			ResponseTime:       q.ResponseTime,
			Level:              q.Level,
			OptionAnswerStatus: optionAnswerStatus,
		})
	}

	// 获取薄弱知识点记录
	kps, err := sync_dao.SyncKnowledgePointsEntity.WithContext(ctx).
		Where(sync_dao.SyncKnowledgePointsEntity.RecordID.Eq(recordID)).
		Find()
	if err != nil {
		return nil, err
	}

	var weakKnowledgePoints []vo.WeakKnowledgePoint
	for _, kp := range kps {
		if kp.MasteryPercentage < 0.6 {
			weakKnowledgePoints = append(weakKnowledgePoints, vo.WeakKnowledgePoint{
				KnowledgePointName: kp.KnowledgePointName,
				MasteryPercentage:  kp.MasteryPercentage * 100, // 乘以100
			})
		}
	}

	// 按掌握程度排序薄弱知识点
	sort.Slice(weakKnowledgePoints, func(i, j int) bool {
		return weakKnowledgePoints[i].MasteryPercentage > weakKnowledgePoints[j].MasteryPercentage
	})

	response := &vo.LearningReportResponse{
		RecordID:                report.RecordID,
		CorrectRate:             report.CorrectRate * 100, // 乘以100
		TotalQuestions:          report.TotalQuestions,
		CorrectAnswers:          report.CorrectAnswers,
		KnowledgePointsMastered: report.KnowledgePointsMastered,
		StudyDuration:           report.StudyDuration,
		WeakKnowledgePoints:     weakKnowledgePoints,
		QuestionDetails:         questionDetails,
	}

	return response, nil
}

func (s *LearningReportService) GenerateLearningReport(ctx context.Context, req dto.GenerateLearningReportRequest) (*vo.LearningReportResponse, error) {
	totalQuestions := len(req.Questions)
	if totalQuestions == 0 {
		return nil, errors.New("no questions found")
	}

	const defaultFullScore = float32(2.0) // 单个题目的总满分默认都是2

	QuestionModel := dev.NewQuestionTrunk()
	correctAnswers := 0
	totalScore := float32(0.0)
	totalSrcScore := float32(totalQuestions) * defaultFullScore
	totalResponseTime := int64(0)
	knowledgePointStats := make(map[int64]float32)
	knowledgePointCounts := make(map[int64]int64)
	var questionDetails []vo.AnsweredQuestionSimpleInfo

	tx := sync_dao.Q.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback()
			panic(r)
		}
	}()

	for _, question := range req.Questions {
		id := utils.Int64Id(question.ID)
		keypoints, err := getKeypoints(id, QuestionModel)
		if err != nil {
			_ = tx.Rollback()
			return nil, err
		}

		mainCorrectRate, isMainQuestionFullyCorrect, correctedAnswerStatus := calculateCorrectRateWithOptions(question.OptionAnswerStatus, question.AnswerStatus)

		questionTotalScore := float32(0.0)

		if len(question.SmallQuestions) > 0 {
			allSubQuestionsCorrect := true // 标记所有小题是否全对
			allSubQuestionsWrong := true   // 标记所有小题是否全错
			subQuestionTotalResponseTime := int64(0)

			for _, subQuestion := range question.SmallQuestions {
				subCorrectRate, isSubQuestionFullyCorrect, subCorrectedAnswerStatus := calculateCorrectRateWithOptions(subQuestion.OptionAnswerStatus, subQuestion.AnswerStatus)

				if isSubQuestionFullyCorrect {
					allSubQuestionsWrong = false
				} else {
					allSubQuestionsCorrect = false
					if subCorrectRate > 0 {
						allSubQuestionsWrong = false
					}
				}

				subQuestionTotalResponseTime += subQuestion.ResponseTime

				err = upsertSyncSubQuestions(ctx, tx, subQuestion, question.ID, req.RecordID, subCorrectRate, subCorrectedAnswerStatus)
				if err != nil {
					_ = tx.Rollback()
					return nil, err
				}

				subQuestionID := utils.Int64Id(subQuestion.ID)
				subKeypoints, err := getKeypoints(subQuestionID, QuestionModel)
				if err != nil {
					_ = tx.Rollback()
					return nil, err
				}
				for _, kp := range subKeypoints {
					kpMap := kp.(primitive.M)
					kpID := utils.Int64Id(kpMap["id"])
					knowledgePointStats[kpID] += subCorrectRate
					knowledgePointCounts[kpID]++
				}
			}

			if allSubQuestionsCorrect {
				questionTotalScore = defaultFullScore
			} else if !allSubQuestionsWrong {
				questionTotalScore = defaultFullScore / 2
			}

			totalScore += questionTotalScore
			totalResponseTime += subQuestionTotalResponseTime

			if allSubQuestionsCorrect {
				correctAnswers++
			}
		} else {
			questionTotalScore = mainCorrectRate * defaultFullScore // 学生得分为正确率与题目总分的乘积
			totalScore += questionTotalScore
			if isMainQuestionFullyCorrect {
				correctAnswers++
			}
			totalResponseTime += question.ResponseTime

			for _, kp := range keypoints {
				kpMap := kp.(primitive.M)
				kpID := utils.Int64Id(kpMap["id"])
				knowledgePointStats[kpID] += mainCorrectRate
				knowledgePointCounts[kpID]++
			}
		}

		// 存储主问题的正确率及修正后的 answerStatus
		err = updateSyncQuestionsEntity(tx, question, req.RecordID, mainCorrectRate, correctedAnswerStatus, questionTotalScore, defaultFullScore)
		if err != nil {
			_ = tx.Rollback()
			return nil, err
		}

		questionDetails = append(questionDetails, vo.AnsweredQuestionSimpleInfo{
			ID:           question.ID,
			AnswerStatus: correctedAnswerStatus, // 使用修正后的值
		})
	}

	accuracy := totalScore / (defaultFullScore * float32(totalQuestions))

	err := deletePreviousKnowledgePointsRecords(ctx, tx, req.RecordID)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	masteryPoints, weakKnowledgePoints, err := calculateKnowledgePointMastery(tx, ctx, req, knowledgePointStats, knowledgePointCounts, QuestionModel)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	newReport := &sync_model.SyncLearningReportsEntity{
		RecordID:                req.RecordID,
		CorrectRate:             accuracy,
		TotalQuestions:          int64(totalQuestions),
		CorrectAnswers:          int64(correctAnswers),
		KnowledgePointsMastered: int64(masteryPoints),
		StudyDuration:           totalResponseTime,
		Score:                   totalScore,
		SrcScore:                totalSrcScore,
	}

	err = upsertLearningReportRecord(ctx, tx, newReport)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	err = updatePracticeRecord(ctx, tx, req.RecordID, accuracy)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	sort.Slice(weakKnowledgePoints, func(i, j int) bool {
		return weakKnowledgePoints[i].MasteryPercentage > weakKnowledgePoints[j].MasteryPercentage
	})

	response := &vo.LearningReportResponse{
		RecordID:                req.RecordID,
		CorrectRate:             accuracy * 100,
		TotalQuestions:          int64(totalQuestions),
		CorrectAnswers:          int64(correctAnswers),
		KnowledgePointsMastered: int64(masteryPoints),
		StudyDuration:           totalResponseTime,
		WeakKnowledgePoints:     weakKnowledgePoints,
		QuestionDetails:         questionDetails,
	}
	return response, nil
}

// calculateCorrectRateWithOptions 根据 optionAnswerStatus 或 answerStatus 计算正确率，并返回修正后的 answerStatus 和是否全对
func calculateCorrectRateWithOptions(optionAnswerStatus []int64, answerStatus int64) (float32, bool, int64) {
	fullyCorrect := false

	// 若 optionAnswerStatus 不为空，则使用它进行计算和判断
	if len(optionAnswerStatus) > 0 {
		allCorrect := true
		allIncorrect := true

		for _, status := range optionAnswerStatus {
			if status != 1 { // 如果不是全对，则标记为非全对
				allCorrect = false
			}
			if status != 2 { // 如果不是全错，则标记为非全错
				allIncorrect = false
			}
		}

		// 根据分析的结果设置 answerStatus
		if allCorrect {
			answerStatus = 2 // 全对
		} else if allIncorrect {
			answerStatus = 0 // 全错
		} else {
			answerStatus = 1 // 半对
		}
	}

	correctAnswers := 0
	switch answerStatus {
	case 2: // 全对
		correctAnswers = 2
		fullyCorrect = true
	case 1: // 半对
		correctAnswers = 1
	case 0: // 全错
		correctAnswers = 0
	}

	totalPoints := 2 // 单个问题的总分是2分
	return float32(correctAnswers) / float32(totalPoints), fullyCorrect, answerStatus
}

// 用于插入或更新小题数据
func upsertSyncSubQuestions(ctx context.Context, tx *sync_dao.QueryTx, subQuestion dto.SubQuestionInfo, questionID string, recordID int64, correctRate float32, correctedAnswerStatus int64) error {
	count, err := tx.SyncSubQuestionsEntity.
		Where(sync_dao.SyncSubQuestionsEntity.SubQuestionID.Eq(subQuestion.ID), sync_dao.SyncSubQuestionsEntity.RecordID.Eq(recordID), sync_dao.SyncSubQuestionsEntity.QuestionID.Eq(questionID)).
		Count()
	if err != nil {
		return err
	}

	if count > 0 {
		_, err := tx.SyncSubQuestionsEntity.Where(sync_dao.SyncSubQuestionsEntity.SubQuestionID.Eq(subQuestion.ID), sync_dao.SyncSubQuestionsEntity.RecordID.Eq(recordID), sync_dao.SyncSubQuestionsEntity.QuestionID.Eq(questionID)).
			Select(sync_dao.SyncSubQuestionsEntity.ResponseTime, sync_dao.SyncSubQuestionsEntity.AnswerStatus,
				sync_dao.SyncSubQuestionsEntity.Answer, sync_dao.SyncSubQuestionsEntity.CorrectRate, sync_dao.SyncSubQuestionsEntity.OptionAnswerStatus).
			Updates(&sync_model.SyncQuestionsEntity{
				ResponseTime:       subQuestion.ResponseTime,
				AnswerStatus:       correctedAnswerStatus, // 使用修正后的值
				Answer:             strings.Join(subQuestion.Answer, ","),
				CorrectRate:        correctRate,
				OptionAnswerStatus: strings.Join(utils.Int64SliceToStringSlice(subQuestion.OptionAnswerStatus), ","),
			})
		if err != nil {
			return err
		}
	} else {
		// 记录不存在，执行插入
		newSubQuestion := &sync_model.SyncSubQuestionsEntity{
			SubQuestionID:      subQuestion.ID,
			QuestionID:         questionID,
			RecordID:           recordID,
			ResponseTime:       subQuestion.ResponseTime,
			AnswerStatus:       correctedAnswerStatus, // 使用修正后的值
			Answer:             strings.Join(subQuestion.Answer, ","),
			CorrectRate:        correctRate,
			OptionAnswerStatus: strings.Join(utils.Int64SliceToStringSlice(subQuestion.OptionAnswerStatus), ","),
		}
		err = tx.SyncSubQuestionsEntity.Create(newSubQuestion)
		if err != nil {
			return err
		}
	}

	return nil
}

// getKeypoints 获取题目的关键点
func getKeypoints(questionID int64, questionModel *dev.QuestionTrunk) (primitive.A, error) {
	questionFilter := bson.M{"id": questionID}
	questionProjection := bson.M{"projection": bson.M{"keypoint": 1, "_id": 0}}
	questionResult := questionModel.QueryOne(questionFilter, questionProjection)

	// 检查 keypoint 是否存在且不为 nil
	keypoints, ok := questionResult["keypoint"]
	if !ok || keypoints == nil {
		return nil, nil
	}

	// 类型断言
	kpArray, ok := keypoints.(primitive.A)
	if !ok {
		return nil, nil
	}

	return kpArray, nil
}

// 更新同步问题实体记录
func updateSyncQuestionsEntity(tx *sync_dao.QueryTx, question dto.AnsweredQuestionInfo, recordID int64, correctRate float32, correctedAnswerStatus int64, score float32, srcScore float32) error {
	_, err := tx.SyncQuestionsEntity.Where(sync_dao.SyncQuestionsEntity.QuestionID.Eq(question.ID), sync_dao.SyncQuestionsEntity.RecordID.Eq(recordID)).
		Select(sync_dao.SyncQuestionsEntity.ResponseTime, sync_dao.SyncQuestionsEntity.AnswerStatus, sync_dao.SyncQuestionsEntity.Answer, sync_dao.SyncQuestionsEntity.CorrectRate, sync_dao.SyncQuestionsEntity.OptionAnswerStatus, sync_dao.SyncQuestionsEntity.Score, sync_dao.SyncQuestionsEntity.SrcScore).
		Updates(&sync_model.SyncQuestionsEntity{
			ResponseTime:       question.ResponseTime,
			AnswerStatus:       correctedAnswerStatus, // 使用修正后的值
			Answer:             strings.Join(question.Answer, ","),
			CorrectRate:        correctRate,
			OptionAnswerStatus: strings.Join(utils.Int64SliceToStringSlice(question.OptionAnswerStatus), ","),
			Score:              score,    // 添加学生得分字段
			SrcScore:           srcScore, // 添加题目总分字段
		})
	return err
}

// 删除之前的知识点记录
func deletePreviousKnowledgePointsRecords(ctx context.Context, tx *sync_dao.QueryTx, recordID int64) error {
	_, err := tx.SyncKnowledgePointsEntity.Where(sync_dao.SyncKnowledgePointsEntity.RecordID.Eq(recordID)).Delete(&sync_model.SyncKnowledgePointsEntity{})
	return err
}

// 插入新的知识点记录
func insertNewKnowledgePointRecord(ctx context.Context, tx *sync_dao.QueryTx, recordID int64, kpID int64, kpName string, masteryPercentage float32) error {
	newEntity := &sync_model.SyncKnowledgePointsEntity{
		RecordID:           recordID,
		KnowledgePointID:   kpID,
		KnowledgePointName: kpName,
		MasteryPercentage:  masteryPercentage,
	}
	return tx.SyncKnowledgePointsEntity.WithContext(ctx).Create(newEntity)
}

// 更新或创建学习报告记录
func upsertLearningReportRecord(ctx context.Context, tx *sync_dao.QueryTx, report *sync_model.SyncLearningReportsEntity) error {
	count, err := sync_dao.SyncLearningReportsEntity.WithContext(ctx).Where(
		sync_dao.SyncLearningReportsEntity.RecordID.Eq(report.RecordID)).Count()
	if err != nil {
		return err
	}

	if count > 0 {
		_, err = tx.SyncLearningReportsEntity.Where(sync_dao.SyncLearningReportsEntity.RecordID.Eq(report.RecordID)).
			Select(sync_dao.SyncLearningReportsEntity.CorrectAnswers, sync_dao.SyncLearningReportsEntity.TotalQuestions,
				sync_dao.SyncLearningReportsEntity.KnowledgePointsMastered, sync_dao.SyncLearningReportsEntity.StudyDuration,
				sync_dao.SyncLearningReportsEntity.CorrectRate, sync_dao.SyncLearningReportsEntity.Score, sync_dao.SyncLearningReportsEntity.SrcScore).
			Updates(report)
	} else {
		// 需要新建数据时，先通过 RecordID 查找 user_id 和 subject_id
		practiceRecord, err := tx.SyncPracticeRecordsEntity.WithContext(ctx).
			Where(sync_dao.SyncPracticeRecordsEntity.RecordID.Eq(report.RecordID)).
			First()
		if err != nil {
			return err
		}

		if practiceRecord.UserID == "" {
			return errors.New("user_id not found for the given record_id")
		}

		// 将查找到的 user_id 和 subject_id 添加到 report 中
		report.UserID = practiceRecord.UserID
		report.SubjectID = practiceRecord.SubjectID

		// 插入新的学习报告记录
		err = tx.SyncLearningReportsEntity.WithContext(ctx).Create(report)
	}
	return err
}

// 更新练习记录
func updatePracticeRecord(ctx context.Context, tx *sync_dao.QueryTx, recordID int64, accuracy float32) error {
	_, err := tx.SyncPracticeRecordsEntity.Where(sync_dao.SyncPracticeRecordsEntity.RecordID.Eq(recordID)).
		Select(sync_dao.SyncPracticeRecordsEntity.IsPracticed, sync_dao.SyncPracticeRecordsEntity.CorrectRate).
		Updates(&sync_model.SyncPracticeRecordsEntity{
			IsPracticed: 1,
			CorrectRate: accuracy,
		})
	return err
}

// 计算知识点掌握程度
func calculateKnowledgePointMastery(tx *sync_dao.QueryTx, ctx context.Context, req dto.GenerateLearningReportRequest, knowledgePointStats map[int64]float32, knowledgePointCounts map[int64]int64, questionModel *dev.QuestionTrunk) (int64, []vo.WeakKnowledgePoint, error) {
	masteryPoints := int64(0)
	var weakKnowledgePoints []vo.WeakKnowledgePoint

	for kpID, totalScore := range knowledgePointStats {
		masteryPercentage := totalScore / float32(knowledgePointCounts[kpID])
		kpName, err := getKnowledgePointName(kpID, questionModel, req.Questions)
		if err != nil {
			return 0, nil, err
		}
		err = insertNewKnowledgePointRecord(ctx, tx, req.RecordID, kpID, kpName, float32(masteryPercentage))
		if err != nil {
			return 0, nil, err
		}
		if masteryPercentage >= 0.6 {
			masteryPoints++
		} else {
			weakKnowledgePoints = append(weakKnowledgePoints, vo.WeakKnowledgePoint{
				KnowledgePointName: kpName,
				MasteryPercentage:  float32(masteryPercentage) * 100,
			})
		}
	}

	return masteryPoints, weakKnowledgePoints, nil
}

// getKnowledgePointName 获取知识点名称
func getKnowledgePointName(kpID int64, questionModel *dev.QuestionTrunk, questions []dto.AnsweredQuestionInfo) (string, error) {
	findKnowledgePointName := func(questionID string) (string, error) {
		keypoints, err := getKeypoints(utils.Int64Id(questionID), questionModel)
		if err != nil {
			return "", err
		}

		if keypoints == nil {
			return "", nil
		}

		for _, kp := range keypoints {
			kpMap, ok := kp.(primitive.M)
			if !ok {
				continue
			}

			kpIDValue, ok := kpMap["id"]
			if !ok || kpIDValue == nil {
				continue
			}

			if utils.Int64Id(kpIDValue) == kpID {
				name, ok := kpMap["name"].(string)
				if !ok {
					return "", nil
				}
				return name, nil
			}
		}

		return "", nil
	}

	for _, question := range questions {
		name, err := findKnowledgePointName(question.ID)
		if err != nil || name != "" {
			return name, err
		}

		for _, subQuestion := range question.SmallQuestions {
			name, err := findKnowledgePointName(subQuestion.ID)
			if err != nil || name != "" {
				return name, err
			}
		}
	}

	return "", nil
}
