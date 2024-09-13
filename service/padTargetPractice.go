package service

import (
	"context"
	"dreamEbagCommand/api/targetPractice/dto"
	"dreamEbagCommand/api/targetPractice/vo"
	"dreamEbagCommand/common/sendHttp"
	"dreamEbagCommand/common/sendHttp/types"
	"dreamEbagCommand/constants"
	"dreamEbagCommand/global"
	"dreamEbagCommand/model/dws_model"
	"dreamEbagCommand/model/sync_model"
	"dreamEbagCommand/utils"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"
)

type PadTargetPracticeService struct{}

// GetSubjectSituation
//
//	@Description: 获取学科学情
//	@receiver s
//	@param ctx
//	@param request
//	@return resp
//	@return err
func (s *PadTargetPracticeService) GetSubjectSituation(ctx context.Context, request dto.StudyStatusReq) (resp vo.SubjectSituationResp, err error) {

	return resp, nil
}

// GetSubjectWeakKnowledge
//
//	@Description: 获取学科薄弱知识点
//	@receiver s
//	@param ctx
//	@param request
//	@return resp
//	@return err
func (s *PadTargetPracticeService) GetSubjectWeakKnowledge(ctx context.Context, request dto.SubjectWeakKnowledgeReq) (resp interface{}, err error) {

	//练习范围
	practiceScopeInt := constants.PracticeScopeMap[request.PracticeScope]
	var table string
	if practiceScopeInt > 0 {
		//子查询
		table = fmt.Sprintf("(SELECT * FROM dws_student_answer WHERE student_id = '%s' ORDER BY create_at DESC LIMIT %d) AS dsa", request.StudentId, practiceScopeInt)
	} else {
		table = "dws_student_answer AS dsa"
	}
	db := global.DwsDB.Table(table).
		Select(`
			COUNT(*) as total_question,
            dsa.student_id,
			dqk.knowledge_id,
			SUM(CASE WHEN dsa.score < dsa.src_score THEN 1 ELSE 0 END) AS incorrect_question,
			ROUND(SUM(dsa.score)/SUM(dsa.src_score),3) AS correct_rate`).
		Joins("left join dws_question_knowledge as dqk ON dsa.question_id = dqk.question_id").
		Where("dsa.create_at BETWEEN ? AND ?", time.Unix(request.StartTime, 0), time.Unix(request.EndTime, 0)).
		Where("dsa.school_id=? AND dsa.grade_id=? AND dsa.subject_id = ?", request.SchoolId, request.GradeId, request.SubjectId).
		Where("dqk.knowledge_id>0")

	if practiceScopeInt == 0 {
		db.Where("dsa.student_id = ?", request.StudentId)
	}
	if len(request.PracticeType) > 0 {
		var sliceHomework, sliceExam, sliceQuiz, sliceSelfStudy []int
		if utils.Contains(request.PracticeType, constants.HomeWorkReq) {
			sliceHomework = []int{constants.Homework}
		}
		if utils.Contains(request.PracticeType, constants.ExamReq) {
			sliceExam = []int{constants.Exam}
		}
		if utils.Contains(request.PracticeType, constants.QuizReq) {
			sliceQuiz = constants.QuizTypeSlice
		}
		if utils.Contains(request.PracticeType, constants.SelfStudyReq) {
			sliceSelfStudy = constants.SelfStudyTypeSlice
		}
		targetSlice := utils.MergeSlices(sliceHomework, sliceExam, sliceQuiz, sliceSelfStudy)
		db.Where("dsa.task_from IN (?)", targetSlice)
	}
	db.Group("dqk.knowledge_id").Order("correct_rate ASC,dqk.knowledge_id desc")
	var result = make([]vo.SubjectWeakKnowledgeResp, 0)
	if err := db.Scan(&result).Error; err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return result, nil
	}
	// 获取知识点树
	//处理知识点树数据
	var keyPointMap = make(map[int]Point)
	var oldTree types.Keypoint
	var newTree types.Point
	if request.SubjectId == 2 {
		newTree, err = sendHttp.DreamQuestionBankClient.GetPointTree(ctx, request.SubjectId, request.Stage)

		if err != nil {
			return nil, err
		}
		dealNewKnowledgeTree(newTree, keyPointMap)
	} else {
		oldTree, err = sendHttp.QuestionBankClient.GetKeypointTree(ctx, request.SubjectId, request.Stage)

		if err != nil {
			return nil, err
		}
		dealKnowledgeTree(oldTree, keyPointMap)

	}
	var knowledgeRate = map[int]vo.SubjectWeakKnowledgeResp{}
	var dealResult = make([]vo.SubjectWeakKnowledgeResp, 0)
	// 第一次循环获得想要的数据结构
	for _, knowledge := range result {

		knowledgeRate[knowledge.KnowledgeID] = knowledge
		var childrenId []int
		if point, ok := keyPointMap[knowledge.KnowledgeID]; ok {
			knowledge.KnowledgeName = point.Name
			if request.SubjectId == 2 {
				getNewKnowledgeId(newTree, knowledge.KnowledgeID, &childrenId)

			} else {
				getOldKnowledgeId(oldTree, knowledge.KnowledgeID, &childrenId)
			}
			knowledge.Children = childrenId
			dealResult = append(dealResult, knowledge)
		} else {
			// 在知识点树中不存在的知识点不处理
			continue
			//result[key].KnowledgeName = strconv.Itoa(val.KnowledgeID)
		}

	}
	// 最终结果
	var respResult = make([]vo.SubjectWeakKnowledgeResp, 0)
	// 第二次循环，计算父级知识点的正确率
	for key, val := range dealResult {
		if len(val.Children) > 0 {
			var sum, childRate float64
			for _, childId := range val.Children {
				if rate, ok := knowledgeRate[childId]; ok {
					childRate = rate.CorrectRate
				} else {
					childRate = 0
				}
				sum += childRate
			}
			parentRate := sum / float64(len(val.Children))
			if parentRate < 0.6 {
				dealResult[key].CorrectRate = parentRate
				respResult = append(respResult, dealResult[key])
			}
		} else {
			if val.CorrectRate < 0.6 {
				respResult = append(respResult, dealResult[key])
			}
		}

	}
	return respResult, nil
}

type Point struct {
	Id   int
	Name string
}

// 获取所有新子知识点的id
func getNewKnowledgeId(node types.Point, knowledgeId int, childrenId *[]int) {
	if node.Data.Id == knowledgeId {
		if len(node.Children) > 0 {
			log.Printf("当前知识点id：%d,子知识点长度为: %d", knowledgeId, len(node.Children))
			for _, child := range node.Children {
				*childrenId = append(*childrenId, child.Data.Id)
				getNewKnowledgeId(child, child.Data.Id, childrenId)
			}

		} else {
			log.Printf("当前知识点id：%d,无子知识点", knowledgeId)
		}
	} else {
		if len(node.Children) > 0 {
			for _, child := range node.Children {
				getNewKnowledgeId(child, knowledgeId, childrenId)
			}

		}

	}
	return
}

// 获取所有旧子知识点的id
func getOldKnowledgeId(node types.Keypoint, knowledgeId int, childrenId *[]int) {
	if node.Id == knowledgeId {
		if len(node.Children) > 0 {
			log.Printf("当前知识点id：%d,子知识点长度为: %d", knowledgeId, len(node.Children))
			for _, child := range node.Children {
				*childrenId = append(*childrenId, child.Id)
				getOldKnowledgeId(child, child.Id, childrenId)
			}

		} else {
			log.Printf("当前知识点id：%d,无子知识点", knowledgeId)
		}
	} else {
		if len(node.Children) > 0 {
			for _, child := range node.Children {
				getOldKnowledgeId(child, knowledgeId, childrenId)
			}

		}
	}
	return
}

// 处理旧知识点树结构
func dealKnowledgeTree(node types.Keypoint, pointMap map[int]Point) {
	if _, ok := pointMap[node.Id]; node.Id > 0 && !ok {
		pointMap[node.Id] = Point{
			Id:   node.Id,
			Name: node.Name,
		}
	}
	if len(node.Children) > 0 {
		for _, children := range node.Children {
			dealKnowledgeTree(children, pointMap)
		}

	}

}

// 处理新知识点树结构
func dealNewKnowledgeTree(node types.Point, pointMap map[int]Point) {
	if _, ok := pointMap[node.Data.Id]; node.Data.Id > 0 && !ok {
		pointMap[node.Data.Id] = Point{
			Id:   node.Data.Id,
			Name: node.Data.Name,
		}
	}
	if len(node.Children) > 0 {
		for _, children := range node.Children {
			dealNewKnowledgeTree(children, pointMap)
		}

	}
}

// GetKnowledgePointDesc
//
//	@Description: 获取知识点详情
//	@receiver s
//	@param ctx
//	@param request
//	@return resp
//	@return err
func (s *PadTargetPracticeService) GetKnowledgePointDesc(ctx context.Context, request dto.KnowledgePointDescReq) (map[string]interface{}, error) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	resp := make(map[string]interface{})

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	handleDBQuery := func(query func() error, resultKey string, result interface{}) {
		defer wg.Done()
		if err := query(); err != nil {
			mu.Lock()
			resp["error"] = err.Error()
			mu.Unlock()
		} else {
			mu.Lock()
			resp[resultKey] = result
			mu.Unlock()
		}
	}

	wg.Add(3)

	// 获取不同来源的正确率和习题量
	go func() {
		var allTaskForm = make([]vo.OriginFromRateResp, 0)

		handleDBQuery(func() error {
			var originForm = make([]vo.OriginFromRateResp, 0)
			err := global.DwsDB.Table("dws_student_answer AS dsa").
				Select(`
                    COUNT(dsa.question_id) as question_count,
                    dsa.task_from as origin_from,
                   ROUND(SUM(dsa.score)/SUM(dsa.src_score),3) AS score_rate`).
				Joins("left join dws_question_knowledge as dqk ON dsa.question_id = dqk.question_id").
				Where("dsa.school_id = ?", request.SchoolId).
				Where("dsa.student_id = ?", request.StudentId).
				Where("dsa.subject_id = ?", request.SubjectId).
				Where("dqk.knowledge_id IN (?)", request.KnowledgePointId).
				Where("dsa.create_at BETWEEN ? AND ?", time.Unix(request.StartTime, 0), time.Unix(request.EndTime, 0)).
				Group("dsa.task_from").
				Scan(&originForm).Error
			//处理数据
			var (
				quizNum, selfStudyNum float64
			)
			var (
				quizTotalScore, quizScore           float64
				selfStudyTotalScore, selfStudyScore float64
			)

			for _, origin := range originForm {
				if _, ok := constants.TaskTypeMap[origin.OriginFrom]; ok {
					allTaskForm = append(allTaskForm, origin)
				}
				if _, ok := constants.QuizTypeMap[origin.OriginFrom]; ok {
					quizNum++
					quizTotalScore += origin.ScoreRate
				}
				if _, ok := constants.SelfStudyTypeMap[origin.OriginFrom]; ok {
					selfStudyNum++
					selfStudyTotalScore += origin.ScoreRate
				}
			}
			// 增加测验的准确率
			if quizNum > 0 {
				quizScore = quizTotalScore / quizNum
				allTaskForm = append(allTaskForm, vo.OriginFromRateResp{
					OriginFrom:    constants.QuizReq,
					ScoreRate:     utils.Round(quizScore, 3),
					QuestionCount: int(quizNum),
				})
			}
			// 增加自主学习的准确率
			if selfStudyNum > 0 {
				selfStudyScore = selfStudyTotalScore / selfStudyNum
				allTaskForm = append(allTaskForm, vo.OriginFromRateResp{
					OriginFrom:    constants.SelfStudyReq,
					ScoreRate:     utils.Round(selfStudyScore, 3),
					QuestionCount: int(selfStudyNum),
				})
			}

			return err
		}, "originFromDetail", &allTaskForm)
	}()

	// 获取当前知识点下最近20次任务
	go func() {
		var recent20Task []vo.Recent20Record
		//var err1 error
		handleDBQuery(func() error {
			err := global.DwsDB.Table("dws_student_answer AS dsa").
				Select(`
                    dt.task_id,
                    dt.origin_name as title,
                   	dt.create_at,
                    COUNT(dsa.question_id) as question_count,
                    ROUND(SUM(dsa.score)/SUM(dsa.src_score),3) AS score_rate`).
				Joins("left join dws_question_knowledge as dqk ON dsa.question_id = dqk.question_id").
				Joins("left join dws_task as dt ON dt.task_id = dsa.task_id").
				Where("dsa.student_id = ?", request.StudentId).
				Where("dsa.school_id = ?", request.SchoolId).
				Where("dsa.subject_id = ?", request.SubjectId).
				Where("dqk.knowledge_id IN (?)", request.KnowledgePointId).
				Where("dsa.create_at BETWEEN ? AND ?", time.Unix(request.StartTime, 0), time.Unix(request.EndTime, 0)).
				Group("dsa.task_id").
				Limit(20).
				Order("dt.create_at DESC").
				Scan(&recent20Task).Error
			//处理任务数据
			var taskIds = make([]string, 0)
			for key, task := range recent20Task {
				taskIds = append(taskIds, task.TaskID)
				var compareScope vo.CompareScopeRate
				compareScope, err = getCompareScoreRate(ctx, request, task.TaskID)
				recent20Task[key].CompareScope = compareScope

			}
			return err
		}, "recent20Record", &recent20Task)
	}()

	// 获取比较范围的正确率
	go func() {
		var compareScopeRate vo.CompareScopeRate
		handleDBQuery(func() error {
			var err error
			compareScopeRate, err = getCompareScoreRate(ctx, request, "")
			return err
		}, "classScore", &compareScopeRate)
	}()

	wg.Wait()

	if err, ok := resp["error"]; ok {
		return resp, fmt.Errorf("%v", err)
	}

	return resp, nil
}

// getCompareScoreRate
//
//	@Description: 获取不同管理范围下的正确率
//	@param ctx
//	@param request
//	@param taskId
//	@return compareScopeRate
//	@return err
func getCompareScoreRate(ctx context.Context, request dto.KnowledgePointDescReq, taskId string) (compareScopeRate vo.CompareScopeRate, err error) {

	db := global.DwsDB.Table("dws_student_answer AS dsa").
		Select(`
			COUNT(*) as question_count,
			ROUND(SUM(dsa.score)/SUM(dsa.src_score),3) AS score_rate`).
		Joins("left join dws_question_knowledge as dqk ON dsa.question_id = dqk.question_id").
		Where("dqk.knowledge_id IN (?)", request.KnowledgePointId).
		Where("dsa.school_id = ?", request.SchoolId)

	if taskId != "" {
		db.Where("dsa.task_id = ?", taskId)
	}
	switch request.CompareScope {
	case constants.ClassAverage:
		db.Where("dsa.class_id = ?", request.ClassId).Group("dsa.class_id")
	case constants.GradeAverage:
		db.Where("dsa.grade_id = ?", request.GradeId).Group("dsa.grade_id")
	case constants.GradeTop10, constants.GradeTop30:
		studentIds, _ := getGradeTop(ctx, request)
		db.Where("dsa.grade_id = ?", request.GradeId).Where("dsa.student_id in (?)", studentIds).Group("dsa.grade_id")
	}
	db.Where("dsa.create_at BETWEEN ? AND ?", time.Unix(request.StartTime, 0), time.Unix(request.EndTime, 0))
	err = db.Scan(&compareScopeRate).Error
	if err != nil {
		return
	}
	return
}

// getGradeTop
//
//	@Description: 获取年级前10或者30的学生ID
//	@param ctx
//	@param request
func getGradeTop(ctx context.Context, request dto.KnowledgePointDescReq) ([]string, error) {
	limit := constants.CompareScopeMap[request.CompareScope]
	type StudentScore struct {
		StudentID string  `gorm:"column:student_id"`
		ScoreRate float64 `gorm:"column:score_rate"`
	}
	var StudentData = make([]StudentScore, 0)
	var studentIds []string
	// 加上
	db := global.DwsDB.Table("dws_student_answer AS dsa").
		Select(`
            dsa.student_id ,
			SUM(dsa.score)/SUM(dsa.src_score) AS score_rate`).
		Joins("left join dws_question_knowledge as dqk ON dsa.question_id = dqk.question_id").
		Where("dqk.knowledge_id = ?", request.KnowledgePointId).
		Where("dsa.school_id = ?", request.SchoolId).
		Where("dsa.grade_id = ?", request.GradeId).
		Where("dsa.subject_id = ?", request.SubjectId).
		Where("dsa.create_at BETWEEN ? AND ?", time.Unix(request.StartTime, 0), time.Unix(request.EndTime, 0)).
		Group("dsa.student_id").
		Order("score_rate desc").Limit(limit)
	err := db.Scan(&StudentData).Error
	if err != nil {
		return nil, err
	}
	for _, value := range StudentData {
		studentIds = append(studentIds, value.StudentID)
	}
	return studentIds, nil
}

func (s *PadTargetPracticeService) GetKnowledgeWrongQuestion(ctx context.Context, request dto.GetKnowledgeWrongQuestionReq) (interface{}, error) {
	// 获取错题数据
	wrongQuestion, err := sendHttp.GetKnowledgeWrongQuestion(ctx, request)
	if err != nil {
		return nil, err
	}
	return wrongQuestion, nil
}

// GetTargetPracticeTaskList
//
//	@Description: 获取靶向练习任务列表
//	@receiver s
//	@param ctx
//	@param request
//	@return resp
//	@return err
func (s *PadTargetPracticeService) GetTargetPracticeTaskList(ctx context.Context, request dto.TargetPracticeTaskListReq) (resp vo.TargetPracticeTaskListResp, err error) {

	// todo 调用接口
	return resp, nil
}

// GetQuestionByTaskId
//
//	@Description: 获取任务下的题目
//	@receiver s
//	@param ctx
//	@param request
//	@return resp
//	@return err

func (s *PadTargetPracticeService) GetQuestionByTaskId(ctx context.Context, request dto.GetQuestionByTaskIdReq) (resp vo.TargetPracticeTaskListResp, err error) {

	// todo 调用接口
	return resp, nil
}

func (s *PadTargetPracticeService) TestRate(ctx context.Context, request dto.TargetPracticeRecordReq) (resp interface{}, err error) {
	rate, err := GetKnowledgeRate(ctx, request)
	return rate, nil
}

// SubmitWeakPractice
//
//	@Description: 薄弱天天练记录回写
//	@receiver s
//	@param ctx
//	@param request
//	@return resp
//	@return err
func (s *PadTargetPracticeService) SubmitWeakPractice(ctx context.Context, request dto.TargetPracticeRecordReq) (resp interface{}, err error) {
	//rate, err := GetKnowledgeRate(ctx, request)
	var taskId int64
	txDb := global.DB.WithContext(ctx).Begin()
	if request.TaskId == 0 {
		now := time.Now()
		formattedDate := now.Format("20060102")
		var useTime int64
		taskName := fmt.Sprintf("%v-%v", constants.PracticeTypeMap[constants.WeakPointPractice], formattedDate)
		// 计算总耗时
		for _, record := range request.QuestionInfo {
			useTime += record.UseTime
		}
		var insertTask = sync_model.TargetWeakTaskEntity{
			TaskName:  taskName,
			SubjectID: request.SubjectID,
			StudentID: request.StudentID,
			SchoolID:  request.SchoolID,
			ClassID:   request.ClassID,
			GradeID:   request.GradeID,
			UseTime:   useTime,
		}

		if err := txDb.Create(&insertTask).Error; err != nil {
			txDb.Rollback()
			return nil, err
		}
		taskId = insertTask.ID
	} else {
		taskId = request.TaskId
	}
	// 如果是最后一题需要更新任务的总耗时
	if request.IsLast > 0 {
		err = txDb.Model(sync_model.TargetWeakTaskEntity{}).Where("id = ?", taskId).Update("use_time", request.UseTime).Error
		if err != nil {
			txDb.Rollback()
			return nil, err
		}
	}

	//构造待插入的数据
	var insertData = make([]sync_model.TargetWeakPracticeRecordsEntity, 0)
	var totalSrcScore, totalScore float32
	for _, record := range request.QuestionInfo {
		// 计算总分和得分
		var score, srcScore float32
		if length := len(record.SmallQuestionUserAnswer); length > 0 {
			srcScore = float32(constants.EveryScore * length)
			for _, smallRecord := range record.SmallQuestionUserAnswer {
				score += constants.AnswerStatusScoreMap[smallRecord.Status]
			}

		} else {
			srcScore = 2
			score = constants.AnswerStatusScoreMap[record.Status]
		}

		byteAnswer, _ := json.Marshal(record.UserAnswer)
		byteOptionStatus, _ := json.Marshal(record.OptionStatus)
		byteSmallQuestion, _ := json.Marshal(record.SmallQuestionUserAnswer)
		byteSection, _ := json.Marshal(record.Section)
		byteKeyPoint, _ := json.Marshal(record.KeyPoint)
		insertData = append(insertData, sync_model.TargetWeakPracticeRecordsEntity{
			StudentID:        request.StudentID,
			SchoolID:         request.SchoolID,
			SubjectID:        request.SubjectID,
			ClassID:          request.ClassID,
			GradeID:          request.GradeID,
			UseTime:          record.UseTime,
			KnowledgeID:      request.KnowledgeID,
			Section:          string(byteSection),
			QuestionID:       record.QuestionID,
			QuestionCategory: record.QuestionCategory,
			Difficulty:       record.Difficulty,
			Source:           record.Source,
			QuestionWebsite:  0,
			Status:           record.Status,
			Answer:           string(byteAnswer),
			OptionStatus:     string(byteOptionStatus),
			SmallQuestion:    string(byteSmallQuestion),
			KeyPoint:         string(byteKeyPoint),
			Score:            score,
			SrcScore:         srcScore,
			TaskID:           taskId,
		})
		// 统计本次答题的总得分
		totalSrcScore += srcScore
		totalScore += score

	}

	if err := txDb.Create(insertData).Error; err != nil {
		txDb.Rollback()
		return nil, err
	}
	txDb.Commit()
	// 插入统计数据库
	//err = InsertRecordIntoDws(ctx, insertTask.ID, request, insertData)
	//if err != nil {
	//	return nil, err
	//}
	// 获取最新的知识点正确率
	//rate, err := GetKnowledgeRate(ctx, request)
	//if err != nil {
	//	return nil, err
	//}
	// 如果是最后一次计算本次任务的正确率
	var scoreRate float64
	//if request.IsLast > 0 {
	//
	//	scoreRate, _ = getTaskScoreRate(ctx, taskId)
	//} else {
	//	scoreRate = utils.Round(float64(totalScore)/float64(totalSrcScore), 3)
	//}
	scoreRate, _ = getTaskScoreRate(ctx, taskId)
	// 返回本次答题知识点的正确率
	rate := vo.SubmitWeakPracticeResp{
		KnowledgeID: request.KnowledgeID,
		ScoreRate:   scoreRate,
		TaskId:      taskId,
	}
	return rate, nil
}
func getTaskScoreRate(ctx context.Context, taskId int64) (scoreRate float64, err error) {
	var taskScoreRate = struct {
		ScoreRate float64 `json:"score_rate"`
	}{}
	err = global.DB.WithContext(ctx).Model(sync_model.TargetWeakPracticeRecordsEntity{}).Select(`
		SUM(score)/SUM(src_score) as score_rate
	`).Where("task_id = ?", taskId).Group("task_id").Scan(&taskScoreRate).Error
	if err != nil {
		return
	}
	return taskScoreRate.ScoreRate, nil
}

//插入到数据统计的数据库

func InsertRecordIntoDws(ctx context.Context, taskId int64, request dto.TargetPracticeRecordReq, recordData []sync_model.TargetWeakPracticeRecordsEntity) (err error) {
	//查任务数据
	log.Printf("加入统计数据库，开始\n")
	var taskModle = sync_model.TargetWeakTaskEntity{}
	err = global.DB.WithContext(ctx).First(&taskModle, taskId).Error
	if err != nil {
		return
	}
	strTaskId := fmt.Sprintf("%d-%d", constants.WeakPointPractice, taskId)
	//构造数据
	var taskData = dws_model.DwsTaskEntity{
		TaskID:     strTaskId,
		OriginID:   taskId,
		OriginName: taskModle.TaskName,
		OriginFrom: constants.WeakPointPractice,
	}
	// 计算总分和得分
	var score, srcScore float32
	var studentAnswer = make([]dws_model.DwsStudentAnswerEntity, 0)
	var questionSection = make([]dws_model.DwsQuestionSectionEntity, 0)
	var questionKnow = make([]dws_model.DwsQuestionKnowledgeEntity, 0)
	var sectionIds = make([]int64, 0)

	for _, record := range recordData {
		score += record.Score
		srcScore += record.SrcScore
		isWrong := utils.If(record.Score < record.SrcScore, 1, 0)
		isWrongInt64, _ := utils.InterfaceToInt64(isWrong)
		studentAnswer = append(studentAnswer, dws_model.DwsStudentAnswerEntity{
			SchoolID:         record.SchoolID,
			GradeID:          record.GradeID,
			TaskID:           strTaskId,
			SubjectID:        record.SubjectID,
			ClassID:          record.ClassID,
			StudentID:        record.StudentID,
			QuestionID:       record.QuestionID,
			QuestionCategory: record.QuestionCategory,
			Difficulty:       record.Difficulty,
			QuestionWebsite:  record.QuestionWebsite,
			Score:            record.Score,
			SrcScore:         record.SrcScore,
			IsWrong:          isWrongInt64,
			TaskFrom:         constants.WeakPointPractice,
		})
		var sectionData = make([]dto.SectionStruct, 0)
		_ = json.Unmarshal([]byte(record.Section), &sectionData)
		for _, sec := range sectionData {
			// 查看章节和题目的关系是否存在
			var sectionQuestionIs = dws_model.DwsQuestionSectionEntity{}
			global.DwsDB.Model(sectionQuestionIs).
				Where("question_id = ? AND section_id = ?", record.QuestionID, sec.Id).First(&sectionQuestionIs)
			if sectionQuestionIs.ID > 0 {
				continue
			}
			questionSection = append(questionSection, dws_model.DwsQuestionSectionEntity{
				QuestionID: record.QuestionID,
				SectionID:  sec.Id,
			})
			sectionIds = append(sectionIds, sec.Id)
		}
		isNewInterface := utils.If(request.SubjectID == 2, 1, 0)
		toInt64, err := utils.InterfaceToInt64(isNewInterface)
		if err != nil {
			return err
		}
		var keyPointStruct = make([]dto.KeyPointStruct, 0)
		_ = json.Unmarshal([]byte(record.KeyPoint), &keyPointStruct)
		for _, keyPoint := range keyPointStruct {
			//查看知识点和题目的关系是否存在
			var questionKnowIs = dws_model.DwsQuestionKnowledgeEntity{}
			global.DwsDB.Model(dws_model.DwsQuestionKnowledgeEntity{}).
				Where("question_id = ? AND knowledge_id = ?", record.QuestionID, keyPoint.Id).First(&questionKnowIs)
			if questionKnowIs.ID > 0 {
				continue
			}
			questionKnow = append(questionKnow, dws_model.DwsQuestionKnowledgeEntity{
				QuestionID:  record.QuestionID,
				KnowledgeID: keyPoint.Id,
				IsNew:       toInt64,
			})
		}

	}

	//处理章节和书本的关系(请求题库的接口)
	var dearmQuestionBankCurl = sendHttp.DreamQuestionBankCurl{}
	bookSection, err := dearmQuestionBankCurl.GetSectionBook(ctx, sectionIds)
	var bookSectionMap = map[int64]types.ListItem{}
	for _, book := range bookSection {
		bookSectionMap[book.SectionID] = book
	}
	// 在处理questionSection数据
	for key, section := range questionSection {
		questionSection[key].BookID = bookSectionMap[section.SectionID].BookID
	}
	if err != nil {
		return
	}
	var taskStuStatusData = dws_model.DwsTaskStudentStatusEntity{
		SchoolID:   request.SchoolID,
		GradeID:    request.GradeID,
		ClassID:    request.ClassID,
		StudentID:  request.StudentID,
		SubjectID:  request.SubjectID,
		TaskID:     strTaskId,
		Score:      score,
		SrcScore:   srcScore,
		UseTime:    taskModle.UseTime,
		TaskStatus: 1, //已提交
		TaskFrom:   constants.WeakPointPractice,
	}
	var dbErr error
	//开启事务
	log.Printf("加入统计数据库，开启事务\n")
	txDb := global.DwsDB.WithContext(ctx).Begin()
	defer func() {
		if dbErr != nil {
			log.Printf("加入统计数据库失败：%s\n", dbErr.Error())
			txDb.Rollback()
		}
	}()

	defer func() {
		if r := recover(); r != nil {
			log.Printf("加入统计数据库出现异常：%s\n", r)
			txDb.Rollback()
		}
	}()
	dbErr = txDb.Create(&taskData).Error
	if dbErr != nil {
		return
	}
	dbErr = txDb.Create(&studentAnswer).Error
	if dbErr != nil {
		return
	}
	if len(questionSection) > 0 {
		dbErr = txDb.Create(&questionSection).Error
		if dbErr != nil {
			return
		}
	}

	if len(questionKnow) > 0 {
		dbErr = txDb.Create(&questionKnow).Error
		if dbErr != nil {
			return
		}
	}

	dbErr = txDb.Create(&taskStuStatusData).Error
	if dbErr != nil {
		return
	}
	err = dbErr

	txDb.Commit()
	log.Printf("加入统计数据库，执行成功，提交事务\n")
	return
}

// GetKnowledgeRate 查询当前知识点的正确率
func GetKnowledgeRate(ctx context.Context, request dto.TargetPracticeRecordReq) (originForm vo.SubmitWeakPracticeResp, err error) {
	//startTime, endTime := utils.GetStartAndEndTime(constants.ThisSemester)
	var oldTree types.Keypoint
	var newTree types.Point
	var childrenId []int
	stage := constants.GradeAndStageMap[int(request.GradeID)]
	if request.SubjectID == 2 {
		newTree, err = sendHttp.DreamQuestionBankClient.GetPointTree(ctx, int(request.SubjectID), stage)
		if err != nil {
			return
		}
		getNewKnowledgeId(newTree, int(request.KnowledgeID), &childrenId)
	} else {
		oldTree, err = sendHttp.QuestionBankClient.GetKeypointTree(ctx, int(request.SubjectID), stage)
		if err != nil {
			return
		}
		getOldKnowledgeId(oldTree, int(request.KnowledgeID), &childrenId)
	}
	targetKnowledge := utils.MergeSlices(childrenId, []int{int(request.KnowledgeID)})

	err = global.DwsDB.Table("dws_student_answer AS dsa").
		Select(`
                   ROUND(SUM(dsa.score)/SUM(dsa.src_score),3) AS score_rate`).
		Joins("left join dws_question_knowledge as dqk ON dsa.question_id = dqk.question_id").
		Where("dsa.school_id = ?", request.SchoolID).
		Where("dsa.student_id = ?", request.StudentID).
		Where("dsa.subject_id = ?", request.SubjectID).
		Where("dqk.knowledge_id IN (?)", targetKnowledge).
		Where("dsa.create_at BETWEEN ? AND ?", time.Unix(request.StartTime, 0), time.Unix(request.EndTime, 0)).
		Group("dsa.student_id").Scan(&originForm).Error

	if err != nil {
		return
	}
	originForm.KnowledgeID = request.KnowledgeID
	return
}

// TaskStudyReport
//
//	@Description: 任务学习报告
//	@receiver s
//	@param ctx
//	@param request
//	@return resp
//	@return err
func (s *PadTargetPracticeService) TaskStudyReport(ctx context.Context, request dto.TaskStudyReportReq) (resp interface{}, err error) {

	var (
		questionInfo                          = make([]vo.SelectQuestionInfoResp, 0)
		questionIds                           = make([]int64, 0)
		questionListMap                       = map[int64]types.QuestionList{}
		gradeRate                             float64
		allScore, allTotalScore, TotalCorrect int
		allTime                               int64
		knowLedgeRate                         = make([]vo.TaskStudyReportKnowledgeResp, 0)
		once                                  sync.Once
		globalErr                             error
		questionIdsChan                       = make(chan []int64)
	)
	wg := &sync.WaitGroup{}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer close(questionIdsChan)
	handleError := func(err error) {
		once.Do(func() {
			globalErr = err
			cancel() // Cancel all other goroutines
		})
	}
	//查询该任务下资源下的所有题目
	wg.Add(1)
	go func() {
		defer wg.Done()
		select {
		case <-ctx.Done():
			return
		default:
			db := global.DB.Model(sync_model.StudentTopicEntity{}).
				Select(`
				completed_at,
				resource_id,
				response,
				CASE WHEN score < 0 THEN 0 ELSE score END as score,
				total_score,
				student_id,
				submit,
				teacher_correct,
				teacher_evaluate,
				topic_id,
				topic_type
				`).
				Where("task_id = ? AND resource_id = ?  AND student_id = ? AND topic_type > 0", request.TaskId, request.ResourceId, request.StudentId)

			db.Where("retrain = ?", request.Retrain).Order("id DESC")

			err = db.Scan(&questionInfo).Error
			if err != nil {
				handleError(err)
				return
			}
			for _, question := range questionInfo {
				questionIds = append(questionIds, question.TopicID)

			}
			questionIdsChan <- questionIds
		}
	}()
	// 获取题目详细信息
	wg.Add(1)
	go func() {
		defer wg.Done()
		select {
		case <-ctx.Done():
			return
		case questionIdsData := <-questionIdsChan:

			if len(questionIdsData) > 0 {
				questionListInfo, err := sendHttp.DreamQuestionBankClient.GetQuestionInfo(ctx, questionIdsData)
				if err != nil {
					handleError(err)
					return
				}
				// 组和结果
				for _, questionList := range questionListInfo.List {
					questionListMap[questionList.ID] = questionList
				}
			}

		}
	}()

	//处理知识点统计
	wg.Add(1)
	go func() {
		defer wg.Done()
		select {
		case <-ctx.Done():
			return
		default:
			// 统计薄弱知识点
			table := fmt.Sprintf("%s as st", "student_topic")
			db := global.DB.Table(table).
				Select(`
				kq.knowledge_id,
				kq.knowledge_name,
				ROUND(SUM(CASE WHEN st.score > 0 AND st.teacher_correct > -1 THEN st.score ELSE 0 END)/SUM(st.total_score),3) AS score_rate`).
				Joins("left join knowledge_question kq  on kq.question_id = st.topic_id").
				Where("st.task_id = ? AND st.resource_id = ?  AND st.student_id = ? AND st.topic_type > 0", request.TaskId, request.ResourceId, request.StudentId)

			db.Where("st.retrain = ?", request.Retrain)

			err = db.Group("kq.knowledge_id").Having("score_rate < 0.6").Scan(&knowLedgeRate).Error
			if err != nil {
				handleError(err)
				return
			}
		}
	}()
	wg.Wait()
	// 如果有错误，直接返回
	if globalErr != nil {
		return nil, globalErr
	}

	for key, question := range questionInfo {

		if question.TeacherCorrect > 0 {
			allScore += question.Score
		}
		allTotalScore += question.TotalScore
		var floatGradeRate float64
		if allTotalScore > 0 {
			floatGradeRate = float64(allScore) / float64(allTotalScore)
		}
		if question.Score == 2 {
			TotalCorrect++
		}
		gradeRate = utils.Round(floatGradeRate, 3)
		allTime += question.CompletedAt
		questionInfo[key].QuestionDetail = questionListMap[question.TopicID]
	}

	taskInfo := map[string]interface{}{
		"grade_rate":     gradeRate,
		"all_time":       allTime,
		"total_correct":  TotalCorrect,
		"total_question": len(questionInfo),
	}
	resp = map[string]interface{}{
		"task_info":      taskInfo,
		"question_info":  questionInfo,
		"knowledge_info": knowLedgeRate,
	}
	return resp, err
}
