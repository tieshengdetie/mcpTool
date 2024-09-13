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
	"dreamEbagCommand/utils"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"gorm.io/gorm"
)

type PcTargetPracticeService struct{}

func (p *PcTargetPracticeService) GetCommonData(ctx context.Context) (res interface{}, err error) {

	return res, nil
}

// GetPersonalizedData 获取个性化靶向数据统计
func (p *PcTargetPracticeService) GetPersonalizedData(ctx context.Context, request dto.TargetPracticeReq) ([]vo.TargetPracticeRes, error) {
	var baseResults []struct {
		StudentID             string  `json:"student_id"`
		StudentScoreRate      float64 `json:"student_score_rate"`
		SumQuestion           int     `json:"sum_question"`
		HomeworkScoreRate     float64 `json:"homework_score_rate"`
		HomeworkQuestionCount int     `json:"homework_question_count"`
	}
	var results []vo.TargetPracticeRes

	// 定义时间段
	startTime := time.Unix(request.StartTime, 0)
	endTime := time.Unix(request.EndTime, 0)

	// 找到最近一次考试任务的 task_id
	var latestTask struct {
		TaskID string `json:"task_id"`
	}

	taskQuery := global.DwsDB.Table("dws_task_student_status").
		Select("task_id").
		Where("task_from = 2").
		Where("create_at BETWEEN ? AND ?", startTime, endTime).
		Order("create_at DESC").
		Limit(1)

	if request.SubjectID != "all" {
		taskQuery = taskQuery.Where("subject_id = ?", request.SubjectID)
	} else {
		taskQuery = taskQuery.Where("subject_id IN (?)", constants.SubjectIDs)
	}

	var studentInfoRes vo.ApiResponse
	studentInfoMap := make(map[string]vo.GetStudentInfo)
	var studentIDs []string

	if request.ClassID != "" {
		data := map[string]interface{}{
			"targeted_class_id": request.ClassID,
		}

		err := sendHttp.MiddleWareTestRequest(ctx, utils.GET, data, "getTargetedStudentList", &studentInfoRes)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch student info: %w", err)
		}
		for _, info := range studentInfoRes.Data.List {
			studentInfoMap[info.StudentID] = info
			studentIDs = append(studentIDs, info.StudentID)
		}

		if len(studentIDs) <= 0 {
			var studentIds []string
			studentList, _ := sendHttp.MiddleClient.GetStudentsList(ctx, request.SchoolID, request.ClassID, sendHttp.AdminisClass)
			for _, s := range studentList {
				studentIds = append(studentIds, s.StudentId)
				convertedStudentInfo := ConvertToGetStudentInfo(s)
				studentInfoMap[s.StudentId] = convertedStudentInfo
			}
			studentIDs = studentIds
		}

		if len(studentIDs) <= 0 {
			var studentIds []string
			studentList, _ := sendHttp.MiddleClient.GetStudentsList(ctx, request.SchoolID, request.ClassID, sendHttp.TeachingClass)
			for _, s := range studentList {
				studentIds = append(studentIds, s.StudentId)
				convertedStudentInfo := ConvertToGetStudentInfo(s)
				studentInfoMap[s.StudentId] = convertedStudentInfo
			}
			studentIDs = studentIds
		}

	}

	if len(studentIDs) > 0 {
		request.StudentIDs = strings.Join(studentIDs, ",")
	} else {
		return []vo.TargetPracticeRes{}, fmt.Errorf("failed to fetch student info")
	}

	if len(request.StudentIDs) > 0 {
		studentIDs = strings.Split(request.StudentIDs, ",")
		taskQuery = taskQuery.Where("student_id IN (?)", studentIDs)
	} else {
		return nil, nil
	}

	if err := taskQuery.Scan(&latestTask).Error; err != nil {
		return nil, fmt.Errorf("failed to find latest exam task: %w", err)
	}

	// 基础查询
	db := global.DwsDB.Table("dws_student_answer").
		Select(`
			IFNULL(SUM(score) / NULLIF(SUM(src_score), 0), 0) AS student_score_rate,
            COUNT(question_id) AS sum_question,
            student_id,
            IFNULL(SUM(CASE WHEN task_from = 1 THEN score ELSE 0 END) / SUM(CASE WHEN task_from = 1 THEN src_score ELSE NULL END), 0) AS homework_score_rate,
            COUNT(CASE WHEN task_from = 1 THEN question_id ELSE NULL END) AS homework_question_count`).
		Where("create_at BETWEEN ? AND ?", startTime, endTime).
		Where("FIND_IN_SET(CAST(task_from AS CHAR), ?) > 0", request.TaskFrom)

	if request.SubjectID != "all" {
		db = db.Where("subject_id = ?", request.SubjectID)
	} else {
		db = db.Where("subject_id IN (?)", constants.SubjectIDs)
	}

	if len(studentIDs) > 0 {
		db = db.Where("student_id IN (?)", studentIDs)
	}

	// 添加分组以获取每个学生的数据
	db = db.Group("student_id")

	// 扫描基础查询结果
	if err := db.Scan(&baseResults).Error; err != nil {
		return nil, err
	}

	// 查询最近一次考试的总分及排名
	var examResults []struct {
		StudentID string  `json:"student_id"`
		ExamScore float64 `json:"exam_score"`
	}

	// 调整后的动态构建查询语句以命中复合索引
	examSubquery := `
			SELECT 
				student_id,
				score AS exam_score
			FROM dws_task_student_status
			WHERE task_id = ?
			AND task_status = 1
		`

	if request.SubjectID != "all" {
		examSubquery += "AND subject_id = ? "
	} else {
		// 动态生成 OR 条件
		var orConditions []string
		for _, id := range constants.SubjectIDs {
			orConditions = append(orConditions, fmt.Sprintf("subject_id = %d", id))
		}
		examSubquery += "AND (" + strings.Join(orConditions, " OR ") + ") "
	}

	if len(studentIDs) > 0 {
		examSubquery += "AND student_id IN ('" + strings.Join(studentIDs, "', '") + "') "
	}

	examSubquery += `
    	GROUP BY student_id
    	ORDER BY exam_score DESC
		`

	var rawParams []interface{}
	rawParams = append(rawParams, latestTask.TaskID)
	if request.SubjectID != "all" {
		rawParams = append(rawParams, request.SubjectID)
	}

	if err := global.DwsDB.Raw(examSubquery, rawParams...).Scan(&examResults).Error; err != nil {
		return nil, fmt.Errorf("failed to query exam results: %w", err)
	}

	// 合并基础查询结果和考试结果
	examMap := make(map[string]float64)

	for _, result := range examResults {
		examMap[result.StudentID] = result.ExamScore
	}

	// 异步请求学生信息
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var err error
	if len(studentInfoMap) <= 0 {
		studentInfoMap, err = sendHttp.FetchStudentInfo(ctx, request.StudentIDs)
		if err != nil {
			return nil, err
		}
	}

	// Ensure all students in the list are included in the results, even if they don't have homework or exam data.
	for _, studentID := range studentIDs {
		baseResult := struct {
			StudentID             string
			StudentScoreRate      float64
			SumQuestion           int
			HomeworkScoreRate     float64
			HomeworkQuestionCount int
		}{StudentID: studentID}

		for _, br := range baseResults {
			if br.StudentID == studentID {
				baseResult = struct {
					StudentID             string
					StudentScoreRate      float64
					SumQuestion           int
					HomeworkScoreRate     float64
					HomeworkQuestionCount int
				}{
					StudentID:             br.StudentID,
					StudentScoreRate:      br.StudentScoreRate,
					SumQuestion:           br.SumQuestion,
					HomeworkScoreRate:     br.HomeworkScoreRate,
					HomeworkQuestionCount: br.HomeworkQuestionCount,
				}
				break
			}
		}

		examScore := 0.0
		if score, ok := examMap[studentID]; ok {
			examScore = score
		}

		// 获取学生信息
		info, exists := studentInfoMap[studentID]
		if !exists {
			continue // 如果学生信息不存在，跳过这个学生
		}

		results = append(results, vo.TargetPracticeRes{
			StudentID:             baseResult.StudentID,
			StudentScoreRate:      baseResult.StudentScoreRate,
			SumQuestion:           baseResult.SumQuestion,
			HomeworkScoreRate:     baseResult.HomeworkScoreRate,
			HomeworkQuestionCount: baseResult.HomeworkQuestionCount,
			ExamScore:             examScore,
			StudentName:           info.StudentName,
			GradeName:             info.TeachInfo.GradeName,
			SexName:               info.SexName,
			ClassName:             info.TeachInfo.ClassName,
		})
	}

	// 按照考试分数降序排列并手动计算排名
	sort.Slice(results, func(i, j int) bool {
		return results[i].ExamScore > results[j].ExamScore
	})

	// 手动设置排名
	rank := 1
	for i := range results {
		if i > 0 && results[i].ExamScore < results[i-1].ExamScore {
			rank = i + 1
		}
		results[i].Rank = rank
	}

	return results, nil
}

func (p *PcTargetPracticeService) GetTieredInfoByClassID(ctx context.Context, classID int64) (vo.TieredInfoRes, error) {
	var result vo.TieredInfoRes
	db := global.DB.Table("tiered_info").
		Select(`class_id, school_id, teacher_id, c_layer_accuracy, b_layer_accuracy, task_source`).
		Where("class_id = ?", classID)

	if err := db.Scan(&result).Error; err != nil {
		return result, fmt.Errorf("failed to fetch tiered info: %w", err)
	}

	// 设置默认值
	if result.ClassID == 0 {
		result.CLayerAccuracy = 0.6
		result.BLayerAccuracy = 0.8
		result.TaskSource = "1,2,3"
	}

	return result, nil
}

// fetchStudentIDs retrieves the list of student IDs and a map containing student information.
func (p *PcTargetPracticeService) fetchStudentIDs(ctx context.Context, classID int64, schoolID int64, taskSource string, startTime int64, endTime int64) ([]string, map[string]vo.GetStudentInfo, error) {
	var studentInfoRes vo.ApiResponse
	studentInfoMap := make(map[string]vo.GetStudentInfo)
	var studentIDs []string

	if classID != 0 {
		data := map[string]interface{}{
			"targeted_class_id": utils.Strval(classID),
		}

		err := sendHttp.MiddleWareTestRequest(ctx, utils.GET, data, "getTargetedStudentList", &studentInfoRes)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to fetch student info: %w", err)
		}
		for _, info := range studentInfoRes.Data.List {
			studentInfoMap[info.StudentID] = info
			studentIDs = append(studentIDs, info.StudentID)
		}

		if len(studentIDs) <= 0 {
			var studentIds []string
			studentList, _ := sendHttp.MiddleClient.GetStudentsList(ctx, utils.Strval(schoolID), utils.Strval(classID), sendHttp.AdminisClass)
			for _, s := range studentList {
				studentIds = append(studentIds, s.StudentId)
				convertedStudentInfo := ConvertToGetStudentInfo(s)
				studentInfoMap[s.StudentId] = convertedStudentInfo
			}
			studentIDs = studentIds
		}

		if len(studentIDs) <= 0 {
			var studentIds []string
			studentList, _ := sendHttp.MiddleClient.GetStudentsList(ctx, utils.Strval(schoolID), utils.Strval(classID), sendHttp.TeachingClass)
			for _, s := range studentList {
				studentIds = append(studentIds, s.StudentId)
				convertedStudentInfo := ConvertToGetStudentInfo(s)
				studentInfoMap[s.StudentId] = convertedStudentInfo
			}
			studentIDs = studentIds
		}

		//if len(studentIDs) <= 0 {
		//	var queriedStudentIDs []string
		//	db := global.DwsDB.Table("dws_student_answer").
		//		Select("DISTINCT student_id").
		//		Where("class_id = ?", classID).
		//		Where("create_at BETWEEN ? AND ?", time.Unix(startTime, 0), time.Unix(endTime, 0))
		//
		//	if err := db.Pluck("student_id", &queriedStudentIDs).Error; err != nil {
		//		return nil, nil, fmt.Errorf("failed to fetch student ids from class_id: %w", err)
		//	}
		//	studentIDs = queriedStudentIDs
		//}
	}

	return studentIDs, studentInfoMap, nil
}
func ConvertToGetStudentInfo(s types.StudentInfo) vo.GetStudentInfo {
	return vo.GetStudentInfo{
		StudentID:     s.StudentId,
		StudentIDCode: s.StudentIdCode,
		StudentName:   s.Username,
		SexCode:       s.GenderCode,
		SexName:       s.GenderName,
		CardNumber:    s.CardNumber,
		Phone:         s.Phone,
		Avatar:        "", // 如果没有与Avatar对应的字段，可以根据实际情况填充
	}
}
func (p *PcTargetPracticeService) GetPersonalizedDataByScoreRate(ctx context.Context, request dto.GetLayeredStudentListReq) (vo.PersonalizedDataRes, error) {
	var results []vo.LayeredStudentListRes
	//
	//TieredInfo, err := p.GetTieredInfoByClassID(ctx, request.ClassID)
	//if err != nil {
	//	return vo.PersonalizedDataRes{}, fmt.Errorf("failed to fetch tiered info: %w", err)
	//}

	studentIDs, studentInfoMap, err := p.fetchStudentIDs(ctx, request.ClassID, request.SchoolID, request.TaskFrom, request.StartTime, request.EndTime)
	if err != nil {
		return vo.PersonalizedDataRes{}, err
	}
	if len(studentIDs) > 0 {
		request.StudentIDs = strings.Join(studentIDs, ",")
	} else {
		return vo.PersonalizedDataRes{}, fmt.Errorf("failed to fetch student info: %w", err)
	}

	if len(request.StudentIDs) > 0 && len(studentInfoMap) <= 0 {
		studentInfoMap, err = sendHttp.FetchStudentInfo(ctx, request.StudentIDs)
		if err != nil {
			return vo.PersonalizedDataRes{}, fmt.Errorf("failed to fetch student info: %w", err)
		}
	}

	db := global.DwsDB.Table("dws_student_answer").
		Select(`
			student_id,
			IFNULL(SUM(score) / SUM(src_score), 0) AS score_rate`).
		Where("create_at BETWEEN ? AND ?", time.Unix(request.StartTime, 0), time.Unix(request.EndTime, 0)).
		Where("FIND_IN_SET(CAST(task_from AS CHAR), ?) > 0", request.TaskFrom)

	if len(request.StudentIDs) > 0 {
		studentIDs = strings.Split(request.StudentIDs, ",")
		db = db.Where("student_id IN (?)", studentIDs)
	} else {
		return vo.PersonalizedDataRes{
			Students: []vo.LayeredStudentListRes{},
			//CLayerAccuracy: TieredInfo.CLayerAccuracy,
			//BLayerAccuracy: TieredInfo.BLayerAccuracy,
			//TaskSource:     TieredInfo.TaskSource,
		}, nil
	}

	db = db.Group("student_id")

	if err := db.Scan(&results).Error; err != nil {
		return vo.PersonalizedDataRes{}, err
	}

	// 创建一个映射以便快速查找得分率
	scoreRateMap := make(map[string]float32)
	for _, result := range results {
		scoreRateMap[result.StudentID] = float32(result.ScoreRate)
	}

	// 创建一个新的结果列表并填充信息
	var updatedResults []vo.LayeredStudentListRes
	for _, info := range studentInfoMap {
		updatedResults = append(updatedResults, vo.LayeredStudentListRes{
			StudentID:   info.StudentID,
			StudentName: info.StudentName,
			GradeName:   info.TeachInfo.GradeName,
			SexName:     info.SexName,
			ClassName:   info.TeachInfo.ClassName,
			ScoreRate:   float64(scoreRateMap[info.StudentID]), // 从 scoreRateMap 中获取得分率
		})
	}

	// 再次排序 updatedResults，确保按 ScoreRate 排序
	sort.Slice(updatedResults, func(i, j int) bool {
		if updatedResults[i].ScoreRate == updatedResults[j].ScoreRate {
			return updatedResults[i].StudentID < updatedResults[j].StudentID
		}
		return updatedResults[i].ScoreRate > updatedResults[j].ScoreRate
	})
	//
	//var aLayer, bLayer, cLayer []vo.LayeredStudentListRes
	//for _, student := range updatedResults {
	//	if float32(student.ScoreRate) >= TieredInfo.BLayerAccuracy {
	//		aLayer = append(aLayer, student)
	//	} else if float32(student.ScoreRate) >= TieredInfo.CLayerAccuracy {
	//		bLayer = append(bLayer, student)
	//	} else {
	//		cLayer = append(cLayer, student)
	//	}
	//}

	return vo.PersonalizedDataRes{
		Students: updatedResults,
		//ALayer:         aLayer,
		//BLayer:         bLayer,
		//CLayer:         cLayer,
		//CLayerAccuracy: TieredInfo.CLayerAccuracy,
		//BLayerAccuracy: TieredInfo.BLayerAccuracy,
		//TaskSource:     TieredInfo.TaskSource,
	}, nil
}

func (p *PcTargetPracticeService) GetStudentsByClassID(ctx context.Context, req dto.GetLayeredStudentListReq) (vo.StudentsResponse, error) {
	response := vo.StudentsResponse{}
	//TieredInfo, err := p.GetTieredInfoByClassID(ctx, req.ClassID)
	//if err != nil {
	//	return response, fmt.Errorf("failed to fetch tiered info: %w", err)
	//}

	studentIDs, studentInfoMap, err := p.fetchStudentIDs(ctx, req.ClassID, req.SchoolID, req.TaskFrom, req.StartTime, req.EndTime)
	if err != nil {
		return response, err
	}
	if len(studentIDs) > 0 && len(studentInfoMap) <= 0 {
		studentInfoMap, err = sendHttp.FetchStudentInfo(ctx, strings.Join(studentIDs, ","))
		if err != nil {
			return vo.StudentsResponse{}, fmt.Errorf("failed to fetch student info: %w", err)
		}
	}
	if len(studentIDs) > 0 {
		req.StudentIDs = strings.Join(studentIDs, ",")
	}

	getLayerReq := dto.GetLayerReq{
		TeacherId: req.TeacherID,
		ClassId:   req.ClassID,
	}
	layers, err := GetLayerSer(ctx, getLayerReq)
	if err != nil {
		return response, fmt.Errorf("failed to fetch layers: %w", err)
	}

	layerIDs := []int64{}
	for _, layer := range layers {
		layerID := gconv.Int64(layer["layer_id"])
		layerIDs = append(layerIDs, layerID)
	}

	getStudentListLayerReq := dto.GetStudentListLayerReq{
		LayerId: layerIDs,
	}
	layeredStudents, err := GetStudentListLayerSer(ctx, getStudentListLayerReq)
	if err != nil {
		return response, fmt.Errorf("failed to fetch students for layers: %w", err)
	}

	processedStudentIDs := make(map[string]struct{})

	for _, layerData := range layeredStudents {
		layerName := ""
		layerID := gconv.Int64(layerData["layer_id"]) // 获取层id
		for _, layer := range layers {
			if gconv.Int(layer["layer_id"]) == gconv.Int(layerData["layer_id"]) {
				layerName = gconv.String(layer["name"])
				break
			}
		}

		students := extractStudentInfos(layerData["students"])

		switch layerName {
		case "A":
			response.AStudents = append(response.AStudents, students...)
			response.ALayerID = layerID // 设置A层的层id
		case "B":
			response.BStudents = append(response.BStudents, students...)
			response.BLayerID = layerID // 设置B层的层id
		case "C":
			response.CStudents = append(response.CStudents, students...)
			response.CLayerID = layerID // 设置C层的层id
		default:
			continue
		}

		// 将本层级的学生ID添加到已处理的集合中
		for _, student := range students {
			processedStudentIDs[student.StudentID] = struct{}{}
		}
	}

	var minimalStudentList []vo.MinimalStudentInfo
	for _, info := range studentInfoMap {
		// 检查是否已经在某个层级中存在
		if _, found := processedStudentIDs[info.StudentID]; found {
			continue
		}

		minimalStudentList = append(minimalStudentList, vo.MinimalStudentInfo{
			StudentID:   info.StudentID,
			StudentName: info.StudentName,
			GradeName:   info.TeachInfo.GradeName,
			SexName:     info.SexName,
			ClassName:   info.TeachInfo.ClassName,
		})
	}

	//response.TaskSource = TieredInfo.TaskSource
	response.Students = minimalStudentList

	return response, nil
}

func (p *PcTargetPracticeService) GetLatestTaskRanking(ctx context.Context, request dto.GetLayeredStudentListReq) (vo.TaskRankingDataRes, error) {
	var results []vo.TaskRankingRes
	var latestTask struct {
		TaskID string `json:"task_id"`
	}
	//TieredInfo, err := p.GetTieredInfoByClassID(ctx, request.ClassID)
	//if err != nil {
	//	return vo.TaskRankingDataRes{}, fmt.Errorf("failed to fetch tiered info: %w", err)
	//}

	studentIDs, studentInfoMap, err := p.fetchStudentIDs(ctx, request.ClassID, request.SchoolID, request.TaskFrom, request.StartTime, request.EndTime)
	if err != nil {
		return vo.TaskRankingDataRes{}, err
	}

	if len(studentIDs) > 0 {
		request.StudentIDs = strings.Join(studentIDs, ",")
	} else {
		return vo.TaskRankingDataRes{Students: []vo.TaskRankingRes{}}, nil
	}

	taskQuery := global.DwsDB.Table("dws_student_answer").
		Select("task_id").
		Where("create_at BETWEEN ? AND ?", time.Unix(request.StartTime, 0), time.Unix(request.EndTime, 0)).
		Where("FIND_IN_SET(CAST(task_from AS CHAR), ?) > 0", request.TaskFrom).
		Where("class_id = ?", utils.Strval(request.ClassID)).
		Order("create_at DESC").
		Limit(1)

	err = taskQuery.Scan(&latestTask).Error
	if err != nil {
		return vo.TaskRankingDataRes{}, err
	}

	scoreQuery := global.DwsDB.Table("dws_student_answer").
		Select(`
			student_id,
			SUM(score) as total_score`).
		Where("task_id = ?", latestTask.TaskID).
		Group("student_id")

	if len(studentIDs) > 0 {
		scoreQuery = scoreQuery.Where("student_id IN (?)", studentIDs)
	}

	if err := scoreQuery.Scan(&results).Error; err != nil {
		return vo.TaskRankingDataRes{}, err
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].TotalScore == results[j].TotalScore {
			return results[i].StudentID < results[j].StudentID // 次级排序条件：按学生ID升序排列
		}
		return results[i].TotalScore > results[j].TotalScore
	})
	// 直接使用 fmt.Printf 打印 studentInfoMap
	fmt.Printf("Student Info Map: %+v\n", results)

	if len(request.StudentIDs) > 0 && len(studentInfoMap) <= 0 {
		studentInfoMap, err = sendHttp.FetchStudentInfo(ctx, request.StudentIDs)
		if err != nil {
			return vo.TaskRankingDataRes{}, fmt.Errorf("failed to fetch student info: %w", err)
		}
	}

	for i, result := range results {
		if info, exists := studentInfoMap[result.StudentID]; exists {
			results[i].StudentName = info.StudentName
			results[i].GradeName = info.TeachInfo.GradeName
			results[i].SexName = info.SexName
			results[i].ClassName = info.TeachInfo.ClassName
		}
	}

	//totalStudents := len(results)
	//aLayerEnd := int(float64(totalStudents) * 0.1)
	//bLayerEnd := int(float64(totalStudents) * 0.3)
	//
	//var aLayer, bLayer, cLayer []vo.TaskRankingRes
	//
	//for i, student := range results {
	//	if i < aLayerEnd {
	//		aLayer = append(aLayer, student)
	//	} else if i < bLayerEnd {
	//		bLayer = append(bLayer, student)
	//	} else {
	//		cLayer = append(cLayer, student)
	//	}
	//}

	return vo.TaskRankingDataRes{
		Students: results,
		//ALayer:         aLayer,
		//BLayer:         bLayer,
		//CLayer:         cLayer,
		//CLayerAccuracy: TieredInfo.CLayerAccuracy,
		//BLayerAccuracy: TieredInfo.BLayerAccuracy,
		//TaskSource:     TieredInfo.TaskSource,
	}, nil
}

func extractStudentInfos(studentData interface{}) []vo.MinimalStudentInfo {
	var studentList []vo.MinimalStudentInfo
	students := gconv.SliceMap(studentData)
	for _, student := range students {
		studentList = append(studentList, vo.MinimalStudentInfo{
			StudentID:   gconv.String(student["student_id"]),
			StudentName: gconv.String(student["student_name"]),
			GradeName:   "", // Replace with actual grade name if available
			SexName:     "", // Replace with actual sex name if available
			ClassName:   "", // Replace with actual class name if available
		})
	}
	return studentList
}

//// UpdatePersonalizedDataByScoreRate 更新个性化数据
//func (p *PcTargetPracticeService) UpdatePersonalizedDataByScoreRate(ctx context.Context, req dto.UpdateLayeredStudentListReq) error {
//	// TieredInfo 表示 tiered_info 数据库表结构
//	type TieredInfo struct {
//		ClassID        int64   `gorm:"primaryKey;column:class_id"`
//		SchoolID       int64   `gorm:"column:school_id"`
//		TeacherID      int64   `gorm:"column:teacher_id"`
//		CLayerAccuracy float64 `gorm:"column:c_layer_accuracy"`
//		BLayerAccuracy float64 `gorm:"column:b_layer_accuracy"`
//		TaskSource     string  `gorm:"column:task_source"`
//	}
//	tieredInfo := TieredInfo{
//		ClassID:        req.ClassID,
//		SchoolID:       req.SchoolID,
//		TeacherID:      req.TeacherID,
//		CLayerAccuracy: req.CLayerAccuracy,
//		BLayerAccuracy: req.BLayerAccuracy,
//		TaskSource:     req.TaskFrom,
//	}
//
//	if err := global.DB.WithContext(ctx).Save(&tieredInfo).Error; err != nil {
//		return err
//	}
//
//	return nil
//}

// UpdateStudentsByClassID 根据班级ID更新学生信息
func (p *PcTargetPracticeService) UpdateStudentsByClassID(ctx context.Context, req dto.UpdateLayeredStudentListReq) error {
	// Step 1: 获取分层数据
	getLayerReq := dto.GetLayerReq{
		TeacherId: utils.Int64Id(req.TeacherID),
		ClassId:   utils.Int64Id(req.ClassID),
	}
	layers, err := GetLayerSer(ctx, getLayerReq)
	if err != nil {
		return fmt.Errorf("failed to fetch layers: %w", err)
	}

	// 判断是否需要创建新的分层
	if len(layers) == 0 {
		createLayerReq := dto.CreateLayerReq{
			TeacherId: utils.Int64Id(req.TeacherID),
			SchoolId:  utils.Int64Id(req.SchoolID),
			ClassId:   utils.Int64Id(req.ClassID),
		}
		layers, err = CreateLayerSer(ctx, createLayerReq)
		if err != nil {
			return fmt.Errorf("failed to create layers: %w", err)
		}
	}

	layerStudents := make([]dto.LayerStudent, 0)

	// Step 2: 向每个分层添加学生列表
	for _, layer := range layers {
		layerName := layer["name"].(string)
		var studentIDsStr string

		switch layerName {
		case "A":
			studentIDsStr = req.ALayerStudentIDs
		case "B":
			studentIDsStr = req.BLayerStudentIDs
		case "C":
			studentIDsStr = req.CLayerStudentIDs
		default:
			continue
		}

		// 拆分并转换学生ID字符串到[]int64
		studentIDs, err := parseStudentIDs(studentIDsStr)
		if err != nil {
			return fmt.Errorf("failed to parse student IDs for layer %s: %w", layerName, err)
		}

		// 将 json.Number 或其他可能的类型转换为 int64
		var layerID int64
		switch v := layer["layer_id"].(type) {
		case json.Number:
			layerID, _ = strconv.ParseInt(v.String(), 10, 64)
		case string:
			layerID, _ = strconv.ParseInt(v, 10, 64)
		case float64:
			layerID = int64(v)
		default:
			return fmt.Errorf("unexpected type %T for layer_id", v)
		}

		layerStudents = append(layerStudents, dto.LayerStudent{
			LayerId:    layerID,
			StudentIds: studentIDs,
		})
	}

	addStudentRelationReq := dto.AddStudentRelationReq{
		ClassId:       utils.Int64Id(req.ClassID),
		LayerStudents: layerStudents,
	}

	err = CreateStudentLayerRelationSer(ctx, addStudentRelationReq)
	if err != nil {
		return fmt.Errorf("failed to update student layers: %w", err)
	}

	return nil // 如果成功返回nil，否则返回错误
}

// parseStudentIDs 将用逗号隔开的学生ID字符串解析为 []int64
func parseStudentIDs(idsStr string) ([]int64, error) {
	if idsStr == "" {
		return []int64{}, nil // 返回长度为0的空切片
	}
	idStrs := strings.Split(idsStr, ",")
	var ids []int64
	for _, idStr := range idStrs {
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("failed to parse student ID '%s': %w", idStr, err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func CreateLayerSer(ctx context.Context, req dto.CreateLayerReq) ([]map[string]interface{}, error) {
	addLayerUrl := global.ServerConfig.MiddleWareTest.BaseUrl + "/api/ai/v1/school/class/layer/add"
	var datas []map[string]interface{}
	//建立三层
	param1 := map[string]interface{}{
		"layer_name": "A",
		"teacher_id": req.TeacherId,
		"school_id":  req.SchoolId,
		"class_id":   req.ClassId,
	}
	get1, err := g.Client().Post(ctx, addLayerUrl, param1)

	content1, err := gjson.LoadContent(get1.ReadAllString())
	fmt.Println(content1)
	responseData1 := content1.Get("data").Int64()
	data1 := make(map[string]interface{})
	data1["layer_id"] = responseData1
	data1["name"] = "A"
	datas = append(datas, data1)
	param2 := map[string]interface{}{
		"layer_name": "B",
		"teacher_id": req.TeacherId,
		"school_id":  req.SchoolId,
		"class_id":   req.ClassId,
	}
	get2, err := g.Client().Post(ctx, addLayerUrl, param2)
	content2, err := gjson.LoadContent(get2.ReadAllString())
	responseData2 := content2.Get("data").Int64()
	data2 := make(map[string]interface{})
	data2["layer_id"] = responseData2
	data2["name"] = "B"
	datas = append(datas, data2)
	param3 := map[string]interface{}{
		"layer_name": "C",
		"teacher_id": req.TeacherId,
		"school_id":  req.SchoolId,
		"class_id":   req.ClassId,
	}
	get3, err := g.Client().Post(ctx, addLayerUrl, param3)
	content3, err := gjson.LoadContent(get3.ReadAllString())
	responseData3 := content3.Get("data").Int64()
	data3 := make(map[string]interface{})
	data3["layer_id"] = responseData3
	data3["name"] = "C"
	datas = append(datas, data3)
	return datas, err
}

// GetLayerSer 根据班级id和老师id获取分层列表
func GetLayerSer(ctx context.Context, req dto.GetLayerReq) ([]map[string]interface{}, error) {
	getLayerUrl := global.ServerConfig.MiddleWareTest.BaseUrl + "/api/ai/v1/school/class/layer/list"
	param := map[string]int64{
		"class_id":   req.ClassId,
		"teacher_id": req.TeacherId,
	}
	get, err := g.Client().Get(ctx, getLayerUrl, param)
	if err != nil {
		return nil, err
	}
	content, err := gjson.LoadContent(get.ReadAllString())
	responseData := content.Get("data").Array()
	var datas []map[string]interface{}
	//将layer_id整理出来给前端
	for _, datum := range responseData {
		value := gconv.Map(datum)
		data := make(map[string]interface{})
		data["layer_id"] = value["layer_id"]
		data["name"] = value["name"]
		datas = append(datas, data)
	}
	return datas, err
}

// CreateStudentLayerRelationSer 建立学生和分层的关系
func CreateStudentLayerRelationSer(ctx context.Context, req dto.AddStudentRelationReq) error {
	addStudentRelationUrl := global.ServerConfig.MiddleWareTest.BaseUrl + "/api/ai/v1/school/class/layer/update/student/all"

	// 将 req 转换为 JSON 数据
	paramBytes, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	// 发送请求
	_, err = g.Client().Post(ctx, addStudentRelationUrl, paramBytes)
	return err
}

// GetStudentListLayerSer 根据分层id获取学生列表
func GetStudentListLayerSer(ctx context.Context, req dto.GetStudentListLayerReq) (resData []map[string]interface{}, err error) {
	getStudentListUrl := global.ServerConfig.MiddleWareTest.BaseUrl + "/api/ai/v1/school/class/layer/student"
	var datas []map[string]interface{}
	for _, layId := range req.LayerId {
		data := make(map[string]interface{})
		param := map[string]interface{}{
			"layer_id":  layId,
			"page":      0,
			"page_size": 10000,
		}
		get, err := g.Client().Get(ctx, getStudentListUrl, param)
		if err != nil {
			return nil, err
		}
		data["layer_id"] = layId
		content, err := gjson.LoadContent(get.ReadAllString())
		responseData := content.Get("data.list").Array()
		data["total"] = len(responseData)
		var students []map[string]interface{}
		for _, value := range responseData {
			student := make(map[string]interface{})
			student["student_id"] = gconv.Map(value)["student_id"]
			student["student_name"] = gconv.Map(value)["student_name"]
			students = append(students, student)
		}
		data["students"] = students
		datas = append(datas, data)
	}
	return datas, err
}

// CalculateGradeAndStudentAvgScores 计算年级平均成绩及学生各科平均得分率
func (p *PcTargetPracticeService) CalculateGradeAndStudentAvgScores(ctx context.Context, request dto.PersonalizedStudentDetailsReq) (vo.GradeAndStudentAvgScoresResponse, error) {
	// 初始化返回结构体
	var response vo.GradeAndStudentAvgScoresResponse

	// 时间范围
	startTime := time.Unix(request.StartTime, 0)
	endTime := time.Unix(request.EndTime, 0)

	// 获取学生信息
	var studentInfo struct {
		GradeID  int `json:"grade_id"`
		SchoolID int `json:"school_id"`
	}
	if err := global.DwsDB.Table("dws_task_student_status").
		Select("grade_id, school_id").
		Where("student_id = ?", request.StudentID).
		Limit(1).
		Scan(&studentInfo).Error; err != nil {
		return response, err
	}

	if studentInfo.GradeID == 0 || studentInfo.SchoolID == 0 {
		return response, fmt.Errorf("unable to find grade_id or school_id for student_id %s", request.StudentID)
	}

	// 计算年级平均成绩
	var gradeResults []struct {
		SubjectID      int     `json:"subject_id"`
		TotalScore     float64 `json:"total_score"`
		TotalFullScore float64 `json:"total_full_score"`
	}

	gradeSubQuery := global.DwsDB.Table("dws_task_student_status AS sa").
		Select("sa.subject_id, SUM(sa.score) as total_score, SUM(sa.src_score) as total_full_score").
		Where("sa.grade_id = ?", studentInfo.GradeID).
		Where("sa.school_id = ?", studentInfo.SchoolID).
		Where("sa.task_status = 1").
		Where("sa.create_at BETWEEN ? AND ?", startTime, endTime).
		Group("sa.subject_id")

	if err := gradeSubQuery.Scan(&gradeResults).Error; err != nil {
		return response, err
	}

	// 计算各科目的得分率
	for _, result := range gradeResults {
		if result.TotalFullScore == 0 {
			continue // 跳过此条目
		}

		gradeAvgRate := result.TotalScore / result.TotalFullScore

		response.GradeAvgScores = append(response.GradeAvgScores, vo.GradeAvgScore{
			SubjectID:    result.SubjectID,
			GradeAvgRate: gradeAvgRate,
		})
	}

	// 计算学生各科平均得分率
	var taskScores []struct {
		TaskID     string  `json:"task_id"`
		SubjectID  int     `json:"subject_id"`
		TotalScore float64 `json:"total_score"`
		SrcScore   float64 `json:"src_score"` // 满分
	}

	subQuery := global.DwsDB.Table("dws_task_student_status AS sa").
		Select("sa.task_id, sa.subject_id, SUM(sa.score) as total_score, SUM(sa.src_score) as src_score").
		Where("sa.student_id = ?", request.StudentID).
		Where("sa.task_status = 1").
		Where("sa.create_at BETWEEN ? AND ?", startTime, endTime).
		Group("sa.task_id, sa.subject_id")

	if err := subQuery.Scan(&taskScores).Error; err != nil {
		return response, err
	}

	var results []struct {
		SubjectID      int     `json:"subject_id"`
		TotalScore     float64 `json:"total_score"`
		TotalFullScore float64 `json:"total_full_score"`
		TaskCount      int     `json:"task_count"`
	}

	finalQuery := global.DwsDB.Table("(?) as ts", subQuery).
		Select("ts.subject_id, SUM(ts.total_score) as total_score, SUM(ts.src_score) as total_full_score, COUNT(ts.task_id) as task_count").
		Group("ts.subject_id")

	if err := finalQuery.Scan(&results).Error; err != nil {
		return response, err
	}

	for _, result := range results {
		if result.TaskCount == 0 || result.TotalFullScore == 0 {
			continue
		}
		avgScoreRate := result.TotalScore / result.TotalFullScore

		response.SubjectScores = append(response.SubjectScores, vo.SubjectScore{
			SubjectID:    result.SubjectID,
			AvgScoreRate: avgScoreRate,
		})
	}

	return response, nil
}

// GetPersonalizedStudentDetails 获取个性化靶向学生详情
func (p *PcTargetPracticeService) GetPersonalizedStudentDetails(ctx context.Context, request dto.PersonalizedStudentDetailsReq) (interface{}, error) {
	// 1. 转换时间戳为时间对象
	startTime := time.Unix(request.StartTime, 0)
	endTime := time.Unix(request.EndTime, 0)
	// 定义默认空值返回结果
	emptyResult := vo.PersonalizedStudentDetailsRes{
		SubjectScores: []vo.SubjectScore{},
		ExamTotalScore: vo.ExamTotalScore{
			AvgScore:          0,
			MaxScore:          0,
			RecentTotal:       0,
			TotalFullScore:    0,
			TotalScoreRate:    0,
			AvgScoreRank:      0,
			MaxScoreRank:      0,
			RecentScoreRank:   0,
			QuestionScoreRate: 0,
			SumQuestion:       0,
		},
	}

	var taskScores []struct {
		TaskID     string  `json:"task_id"`
		SubjectID  int     `json:"subject_id"`
		TotalScore float64 `json:"total_score"`
		SrcScore   float64 `json:"src_score"`
	}

	// 3. 子查询获取任务分数明细
	subQuery := global.DwsDB.Table("dws_task_student_status AS sa").
		Select("sa.task_id, sa.subject_id, sa.score as total_score, sa.src_score as src_score").
		Where("sa.student_id = ?", request.StudentID).
		Where("sa.task_from = ?", 2).
		Where("sa.task_status = ?", 1).
		Where("sa.create_at BETWEEN ? AND ?", startTime, endTime).
		Where("sa.subject_id IN (?)", constants.SubjectIDs).
		Group("sa.task_id, sa.subject_id")

	if err := subQuery.Scan(&taskScores).Error; err != nil {
		return nil, err
	}

	var results []struct {
		SubjectID      int     `json:"subject_id"`
		AvgScore       float64 `json:"avg_score"`
		TotalScore     float64 `json:"total_score"`
		MaxScore       float64 `json:"max_score"`
		TotalFullScore float64 `json:"total_full_score"`
		TaskCount      int     `json:"task_count"`
	}

	// 4. 最终查询，计算不同科目的平均分、总分等
	finalQuery := global.DwsDB.Table("(?) as ts", subQuery).
		Select(`
            ts.subject_id, 
            AVG(ts.total_score) as avg_score, 
            SUM(ts.total_score) as total_score, 
            MAX(ts.total_score) as max_score, 
            SUM(ts.src_score) as total_full_score, 
            COUNT(ts.task_id) as task_count
        `).
		Group("ts.subject_id")

	if err := finalQuery.Scan(&results).Error; err != nil {
		return nil, err
	}

	var questionResults []struct {
		SubjectID         int     `json:"subject_id"`
		SumQuestion       int     `json:"sum_question"`
		QuestionScoreRate float64 `json:"question_score_rate"`
	}

	// 5. 查询问题得分率和总问题数
	questionQuery := global.DwsDB.Table("dws_student_answer AS sa").
		Select(`
            sa.subject_id,
            COUNT(sa.question_id) as sum_question,
            IFNULL(SUM(sa.score) / NULLIF(SUM(sa.src_score), 0), 0) AS question_score_rate
        `).
		Where("sa.student_id = ?", request.StudentID).
		Where("sa.create_at BETWEEN ? AND ?", startTime, endTime).
		Where("sa.subject_id IN (?)", constants.SubjectIDs).
		Group("sa.subject_id")

	if err := questionQuery.Scan(&questionResults).Error; err != nil {
		return nil, err
	}

	// 6. 创建学科分数映射
	subjectScoresMap := make(map[int]*vo.SubjectScore)
	for _, result := range results {
		avgFullScore := result.TotalFullScore / float64(result.TaskCount)
		avgScoreRate := result.AvgScore / avgFullScore

		subjectScoresMap[result.SubjectID] = &vo.SubjectScore{
			SubjectID:    result.SubjectID,
			AvgScore:     result.AvgScore,
			TotalScore:   result.TotalScore,
			MaxScore:     result.MaxScore,
			AvgFullScore: avgFullScore,
			AvgScoreRate: avgScoreRate,
		}
	}

	// 7. 整合问题得分率和总问题数到学科分数映射中
	for _, qResult := range questionResults {
		if score, exists := subjectScoresMap[qResult.SubjectID]; exists {
			score.QuestionScoreRate = qResult.QuestionScoreRate
			score.SumQuestion = qResult.SumQuestion
		} else {
			subjectScoresMap[qResult.SubjectID] = &vo.SubjectScore{
				SubjectID:         qResult.SubjectID,
				QuestionScoreRate: qResult.QuestionScoreRate,
				SumQuestion:       qResult.SumQuestion,
			}
		}
	}

	var subjectScores []vo.SubjectScore
	for _, score := range subjectScoresMap {
		subjectScores = append(subjectScores, *score)
	}

	var studentInfo struct {
		StudentID string `json:"student_id"`
		GradeID   int    `json:"grade_id"`
		SchoolID  int    `json:"school_id"`
	}

	// 8. 查询学生基本信息
	if err := global.DwsDB.Table("dws_task_student_status").
		Select("student_id, grade_id, school_id").
		Where("student_id = ?", request.StudentID).
		Limit(1).
		Scan(&studentInfo).Error; err != nil {
		return nil, err
	}

	if studentInfo.GradeID == 0 || studentInfo.SchoolID == 0 {
		return nil, fmt.Errorf("unable to find grade_id or school_id for student_id %s", request.StudentID)
	}

	// 9. 计算每个学科的平均分排名和最高分排名
	for i, subj := range subjectScores {
		// 定义用于存储平均分数据的结构体
		var avgSubjectScores []struct {
			StudentID string  `json:"student_id"`
			AvgScore  float64 `json:"avg_score"`
		}

		// 构建带有科目筛选的子查询和外部查询，用于计算平均分
		avgSubjQuery := `
			SELECT subquery.student_id, AVG(subquery.total_score) as avg_score
			FROM (
				SELECT sa.student_id, sa.task_id, sa.score as total_score
				FROM dws_task_student_status AS sa
				WHERE sa.school_id = ? 
				AND sa.subject_id = ? 
				AND sa.grade_id = ?
				AND sa.create_at BETWEEN ? AND ?
				AND sa.task_from = ?
				AND sa.task_status = 1
				GROUP BY sa.student_id, sa.task_id
			) as subquery
			GROUP BY subquery.student_id
			ORDER BY avg_score DESC;
		`

		// 执行查询并将结果存储到 avgSubjectScores
		if err := global.DwsDB.Raw(avgSubjQuery, studentInfo.SchoolID, subj.SubjectID, studentInfo.GradeID, startTime, endTime, 2).Scan(&avgSubjectScores).Error; err != nil {
			return nil, err
		}

		// 查找特定学生的平均分
		var currentStudentAvgScore float64
		for _, scoreData := range avgSubjectScores {
			if scoreData.StudentID == studentInfo.StudentID {
				currentStudentAvgScore = scoreData.AvgScore
				break
			}
		}

		// 根据平均分找到排名
		for rank, scoreData := range avgSubjectScores {
			if scoreData.AvgScore == currentStudentAvgScore {
				subjectScores[i].AvgScoreRank = rank + 1
				break
			}
		}

		// 查询最高分排名
		var maxSubjectScores []struct {
			StudentID string  `json:"student_id"`
			MaxScore  float64 `json:"max_score"`
		}

		// 构建带有科目筛选的子查询和外部查询，用于计算最高分
		maxSubjQuery := `
			SELECT subquery.student_id, MAX(subquery.total_score) as max_score
			FROM (
				SELECT sa.student_id, sa.task_id, sa.score as total_score
				FROM dws_task_student_status AS sa
				WHERE sa.school_id = ? 
				AND sa.subject_id = ? 
				AND sa.grade_id = ?
				AND sa.create_at BETWEEN ? AND ?
				AND sa.task_from = ?
				AND sa.task_status = 1
				GROUP BY sa.student_id, sa.task_id
			) as subquery
			GROUP BY subquery.student_id
			ORDER BY max_score DESC;
		`

		// 执行查询并将结果存储到 maxSubjectScores
		if err := global.DwsDB.Raw(maxSubjQuery, studentInfo.SchoolID, subj.SubjectID, studentInfo.GradeID, startTime, endTime, 2).Scan(&maxSubjectScores).Error; err != nil {
			return nil, err
		}

		// 查找特定学生的最高分
		var currentStudentMaxScore float64
		for _, scoreData := range maxSubjectScores {
			if scoreData.StudentID == studentInfo.StudentID {
				currentStudentMaxScore = scoreData.MaxScore
				break
			}
		}

		// 根据最高分找到排名
		for rank, scoreData := range maxSubjectScores {
			if scoreData.MaxScore == currentStudentMaxScore {
				subjectScores[i].MaxScoreRank = rank + 1
				break
			}
		}

		// 10. 查询最近一次考试的平均分排名
		recentTaskID, _, _ := getRecentTaskID(global.DwsDB, request.StudentID, startTime, endTime)

		var recentSubjectScores []struct {
			StudentID       string  `json:"student_id"`
			RecentExamScore float64 `json:"recent_exam_score"`
		}

		// 构建查询，计算最近一次任务的总分
		recentSubjQuery := global.DwsDB.Table("dws_task_student_status AS sa").
			Select("sa.student_id,SUM(sa.score) as recent_exam_score").
			Where("sa.subject_id = ?", subj.SubjectID).
			Where("sa.task_id = ?", recentTaskID).
			Group("sa.student_id").
			Order("recent_exam_score DESC")

		if err := recentSubjQuery.Scan(&recentSubjectScores).Error; err != nil {
			return nil, err
		}

		// 查找特定学生的最近考试的平均分
		var currentStudentRecentExamScore float64
		for _, scoreData := range recentSubjectScores {
			if scoreData.StudentID == studentInfo.StudentID {
				currentStudentRecentExamScore = scoreData.RecentExamScore
				break
			}
		}

		// 根据最近考试的平均分找到排名
		for rank, scoreData := range recentSubjectScores {
			if scoreData.RecentExamScore == currentStudentRecentExamScore {
				subjectScores[i].RecentExamScoreRank = rank + 1
				break
			}
		}
	}

	// 11. 计算总分和满分总和等
	var examTotalScores []struct {
		TaskID     string  `json:"task_id"`
		TotalScore float64 `json:"total_score"`
		SrcScore   float64 `json:"src_score"` // 满分
	}
	examTotalQuery := global.DwsDB.Table("(?) as ts", subQuery).
		Select("ts.task_id, ts.total_score as total_score, ts.src_score as src_score").
		Group("ts.task_id")

	if err := examTotalQuery.Scan(&examTotalScores).Error; err != nil {
		return nil, err
	}

	var totalSum float64
	var totalFullScoreSum float64
	var maxTotalScore float64
	for _, score := range examTotalScores {
		totalSum += score.TotalScore
		totalFullScoreSum += score.SrcScore
		if score.TotalScore > maxTotalScore {
			maxTotalScore = score.TotalScore
		}
	}

	avgTotalScore := totalSum / float64(len(examTotalScores))
	totalScoreRate := totalSum / totalFullScoreSum

	// 12. 查询最近一次考试的任务ID
	var recentTask struct {
		TaskID string `json:"task_id"`
	}
	recentTaskQuery := global.DwsDB.Table("dws_task_student_status AS sa").
		Select("sa.task_id").
		Where("sa.student_id = ?", request.StudentID).
		Where("sa.task_from = ?", 2).
		Where("sa.create_at BETWEEN ? AND ?", startTime, endTime).
		Order("sa.create_at DESC").
		Limit(1)

	if err := recentTaskQuery.Scan(&recentTask).Error; err != nil {
		return nil, err
	}

	// 13. 查询最近一次考试的各科目得分
	var recentExamScoresMap map[int]float64 = make(map[int]float64)
	var recentExamTotal float64

	if recentTask.TaskID != "" {
		recentExamQuery := global.DwsDB.Table("dws_task_student_status AS sa").
			Select("sa.subject_id, SUM(sa.score) as score").
			Where("sa.task_id = ?", recentTask.TaskID).
			Where("sa.student_id = ?", request.StudentID).
			Where("sa.subject_id IN (?)", constants.SubjectIDs).
			Group("sa.subject_id")

		var tempRecentExamScores []struct {
			SubjectID int     `json:"subject_id"`
			Score     float64 `json:"score"`
		}

		if err := recentExamQuery.Scan(&tempRecentExamScores).Error; err != nil {
			return nil, err
		}

		for _, res := range tempRecentExamScores {
			recentExamScoresMap[res.SubjectID] = res.Score
			recentExamTotal += res.Score
		}

		for i, subj := range subjectScores {
			if score, ok := recentExamScoresMap[subj.SubjectID]; ok {
				subjectScores[i].RecentExamScore = score
			}
		}
	}

	// 14. 初始化并计算学生排名的映射
	avgScoreRankings := make(map[string]int)
	maxScoreRankings := make(map[string]int)
	recentExamScoreRankings := make(map[string]int)

	dwsDB := global.DwsDB

	type StudentAvgScore struct {
		StudentID     string  `json:"student_id"`
		AvgTotalScore float64 `json:"avg_score"`
	}

	var avgScores []StudentAvgScore

	avgQuery := `
		SELECT subquery.student_id, AVG(subquery.total_score) as avg_total_score
		FROM (
			SELECT sa.student_id, sa.task_id, sa.score as total_score
			FROM dws_task_student_status AS sa
			WHERE sa.school_id = ? 
			AND sa.grade_id = ? 
			AND sa.create_at BETWEEN ? AND ?
			AND sa.task_from = ?
			AND sa.task_status = 1
			GROUP BY sa.student_id, sa.task_id
		) as subquery
		GROUP BY subquery.student_id
		ORDER BY avg_total_score DESC;
	`

	// 执行查询并排序
	if err := dwsDB.Raw(avgQuery, studentInfo.SchoolID, studentInfo.GradeID, startTime, endTime, 2).Scan(&avgScores).Error; err != nil {
		return nil, err
	}

	// 查找特定学生的最近考试的平均分
	var currentStudentAvgScore float64
	for _, scoreData := range avgScores {
		if scoreData.StudentID == studentInfo.StudentID {
			currentStudentAvgScore = scoreData.AvgTotalScore
			break
		}
	}

	// 根据最近考试的平均分找到排名
	for rank, scoreData := range avgScores {
		if scoreData.AvgTotalScore == currentStudentAvgScore {
			avgScoreRankings["avg_score"] = rank + 1
			break
		}
	}

	type StudentMaxScore struct {
		StudentID     string  `json:"student_id"`
		MaxTotalScore float64 `json:"max_score"`
	}

	var maxScores []StudentMaxScore

	maxQuery := `
		SELECT subquery.student_id, MAX(subquery.total_score) as max_total_score
		FROM (
			SELECT sa.student_id, sa.task_id, sa.score as total_score
			FROM dws_task_student_status AS sa
			WHERE sa.grade_id = ? 
			AND sa.school_id = ? 
			AND sa.task_from = ? 
			AND sa.task_status = 1
			AND sa.create_at BETWEEN ? AND ?
			GROUP BY sa.student_id, sa.task_id
		) as subquery
		GROUP BY subquery.student_id
		ORDER BY max_total_score DESC;
		`

	// 执行查询并排序
	if err := dwsDB.Raw(maxQuery, studentInfo.GradeID, studentInfo.SchoolID, 2, startTime, endTime).Scan(&maxScores).Error; err != nil {
		return nil, err
	}
	// 查找特定学生的最高分
	var currentStudentMaxScore float64
	for _, scoreData := range maxScores {
		if scoreData.StudentID == studentInfo.StudentID {
			currentStudentMaxScore = scoreData.MaxTotalScore
			break
		}
	}

	// 根据最高分找到排名
	for rank, scoreData := range maxScores {
		if scoreData.MaxTotalScore == currentStudentMaxScore {
			maxScoreRankings["max_score"] = rank + 1
			break
		}
	}

	// 获取最近一次考试的 task_id
	recentTaskID, _, _ := getRecentTaskID(dwsDB, request.StudentID, startTime, endTime)

	// 定义结果结构体
	type RecentExamScore struct {
		StudentID       string  `json:"student_id"`
		RecentExamScore float64 `json:"recent_exam_score"`
	}

	var recentExamScores []RecentExamScore

	// 构建查询
	recentQuery := dwsDB.Table("dws_task_student_status AS sa").
		Select(" sa.student_id,sa.score as recent_exam_score").
		Where("sa.grade_id = ?", studentInfo.GradeID).
		Where("sa.school_id = ?", studentInfo.SchoolID).
		Where("sa.subject_id IN (?)", constants.SubjectIDs).
		Where("sa.task_id = ?", recentTaskID).
		Where("sa.task_status = 1").
		Group("sa.student_id").
		Order("recent_exam_score DESC") // 添加排序

	// 执行查询并排序
	if err := recentQuery.Scan(&recentExamScores).Error; err != nil {
		return nil, err
	}
	// 查找特定学生的最近考试的平均分
	var currentStudentRecentExamScore float64
	for _, scoreData := range recentExamScores {
		if scoreData.StudentID == studentInfo.StudentID {
			currentStudentRecentExamScore = scoreData.RecentExamScore
			fmt.Println(currentStudentRecentExamScore)
			break
		}
	}

	// 根据最近考试的平均分找到排名
	for rank, scoreData := range recentExamScores {
		if scoreData.RecentExamScore == currentStudentRecentExamScore {
			recentExamScoreRankings["recent_exam_score"] = rank + 1
			break
		}
	}

	var totalStats struct {
		StudentScoreRate float64 `json:"student_score_rate"`
		SumQuestion      int     `json:"sum_question"`
	}

	db := global.DwsDB.Table("dws_student_answer").
		Select(`
            IFNULL(SUM(score) / NULLIF(SUM(src_score), 0), 0) AS student_score_rate,
            COUNT(question_id) AS sum_question`).
		Where("student_id = ?", request.StudentID).
		Where("create_at BETWEEN ? AND ?", startTime, endTime).
		Where("subject_id IN (?)", constants.SubjectIDs)

	if err := db.Scan(&totalStats).Error; err != nil {
		return nil, err
	}

	// 15. 返回最终结果
	finalResult := vo.PersonalizedStudentDetailsRes{
		SubjectScores: subjectScores,
		ExamTotalScore: vo.ExamTotalScore{
			AvgScore:          avgTotalScore,
			MaxScore:          maxTotalScore,
			RecentTotal:       recentExamTotal,
			TotalFullScore:    totalFullScoreSum,
			TotalScoreRate:    totalScoreRate,
			AvgScoreRank:      avgScoreRankings["avg_score"],
			MaxScoreRank:      maxScoreRankings["max_score"],
			RecentScoreRank:   recentExamScoreRankings["recent_exam_score"],
			QuestionScoreRate: totalStats.StudentScoreRate,
			SumQuestion:       totalStats.SumQuestion,
		},
	}
	// 检查并替换 NaN 值
	sanitizeResult(&finalResult)
	// 将 finalResult 序列化为 JSON
	jsonResult, err := json.MarshalIndent(finalResult, "", "    ")
	if err != nil {
		log.Fatalf("JSON Marshal error: %v", err)
	}

	// 打印到控制台
	fmt.Println(string(jsonResult))

	// 如果最终结果为零值（即所有字段都为零值），则返回空结构体
	if len(finalResult.SubjectScores) == 0 &&
		finalResult.ExamTotalScore.AvgScore == 0 &&
		finalResult.ExamTotalScore.MaxScore == 0 &&
		finalResult.ExamTotalScore.RecentTotal == 0 &&
		finalResult.ExamTotalScore.TotalFullScore == 0 &&
		finalResult.ExamTotalScore.TotalScoreRate == 0 &&
		finalResult.ExamTotalScore.AvgScoreRank == 0 &&
		finalResult.ExamTotalScore.MaxScoreRank == 0 &&
		finalResult.ExamTotalScore.RecentScoreRank == 0 &&
		finalResult.ExamTotalScore.QuestionScoreRate == 0 &&
		finalResult.ExamTotalScore.SumQuestion == 0 {

		return emptyResult, nil
	}

	return finalResult, nil

}

// 替换 NaN 值函数
func replaceNaNWithZero(f float64) float64 {
	if math.IsNaN(f) {
		return 0
	}
	return f
}

// 检查并替换 NaN 值的函数
func sanitizeResult(result *vo.PersonalizedStudentDetailsRes) {
	for i := range result.SubjectScores {
		result.SubjectScores[i].AvgScore = replaceNaNWithZero(result.SubjectScores[i].AvgScore)
		result.SubjectScores[i].TotalScore = replaceNaNWithZero(result.SubjectScores[i].TotalScore)
		result.SubjectScores[i].MaxScore = replaceNaNWithZero(result.SubjectScores[i].MaxScore)
		result.SubjectScores[i].AvgFullScore = replaceNaNWithZero(result.SubjectScores[i].AvgFullScore)
		result.SubjectScores[i].AvgScoreRate = replaceNaNWithZero(result.SubjectScores[i].AvgScoreRate)
	}

	result.ExamTotalScore.AvgScore = replaceNaNWithZero(result.ExamTotalScore.AvgScore)
	result.ExamTotalScore.MaxScore = replaceNaNWithZero(result.ExamTotalScore.MaxScore)
	result.ExamTotalScore.RecentTotal = replaceNaNWithZero(result.ExamTotalScore.RecentTotal)
	result.ExamTotalScore.TotalFullScore = replaceNaNWithZero(result.ExamTotalScore.TotalFullScore)
	result.ExamTotalScore.TotalScoreRate = replaceNaNWithZero(result.ExamTotalScore.TotalScoreRate)
	result.ExamTotalScore.QuestionScoreRate = replaceNaNWithZero(result.ExamTotalScore.QuestionScoreRate)
}

// getRecentTaskID 获取最近一次考试的 task_id
func getRecentTaskID(db *gorm.DB, studentID string, startTime, endTime time.Time) (string, int64, error) {
	var recentTask struct {
		TaskID    string `json:"task_id"`
		SubjectID int64  `json:"subject_id"`
	}

	recentTaskQuery := db.Table("dws_task_student_status AS sa").
		Select("sa.task_id, sa.subject_id").
		Where("sa.student_id = ?", studentID).
		Where("sa.task_from = ?", 2).
		Where("sa.create_at BETWEEN ? AND ?", startTime, endTime).
		Order("sa.create_at DESC").
		Limit(1)

	if err := recentTaskQuery.Scan(&recentTask).Error; err != nil {
		return "", 0, err
	}

	return recentTask.TaskID, recentTask.SubjectID, nil
}

// GetStudentAccuracyByDate 获取学生在时间范围内各个科目习题的正确率，并显示时间段内的周次或每天的数据
func (p *PcTargetPracticeService) GetStudentAccuracyByDate(ctx context.Context, request dto.StudentAccuracyByDateReq) (interface{}, error) {
	startTime := time.Unix(request.StartTime, 0)
	endTime := time.Unix(request.EndTime, 0)

	var dateFormat string
	var isWeekly bool
	dateDiff := endTime.Sub(startTime).Hours() / 24

	if dateDiff < 7 {
		dateFormat = "DATE_FORMAT(sa.create_at, '%Y-%m-%d')" // 显示每天
		isWeekly = false
	} else {
		dateFormat = "YEARWEEK(sa.create_at)" // 显示周次
		isWeekly = true
	}

	var accuracyResults []struct {
		Date        string  `json:"date"`
		SubjectID   int     `json:"subject_id"`
		CorrectRate float64 `json:"correct_rate"`
		SumScore    float64 `json:"sum_score"`
		SumSrcScore float64 `json:"sum_src_score"`
	}

	accuracyQuery := global.DwsDB.Table("dws_task_student_status AS sa").
		Select(fmt.Sprintf(`
            %s as date,
            sa.subject_id,
            IFNULL(SUM(sa.score) / NULLIF(SUM(sa.src_score), 0), 0) AS correct_rate,
            SUM(sa.score) AS sum_score,
            SUM(sa.src_score) AS sum_src_score
        `, dateFormat)).
		Where("sa.student_id = ?", request.StudentID).
		Where("sa.create_at BETWEEN ? AND ?", startTime, endTime).
		Where("sa.subject_id IN (?)", constants.SubjectIDs).
		Where("sa.task_status = 1").
		Where("FIND_IN_SET(CAST(task_from AS CHAR), ?) > 0", request.TaskFrom).
		Group(fmt.Sprintf("%s, sa.subject_id", dateFormat))

	if err := accuracyQuery.Scan(&accuracyResults).Error; err != nil {
		return nil, err
	}

	type AccuracyData struct {
		Date             string          `json:"date"`
		StartDate        string          `json:"start_date"`
		EndDate          string          `json:"end_date"`
		SubjectData      map[int]float64 `json:"subject_data"`       // key: SubjectID, value: CorrectRate
		TotalCorrectRate float64         `json:"total_correct_rate"` // 总分正确率
	}

	dateAccuracyMap := make(map[string]AccuracyData)
	totalSumScores := make(map[string]float64)
	totalSumSrcScores := make(map[string]float64)

	for _, result := range accuracyResults {
		accData, exists := dateAccuracyMap[result.Date]
		if !exists {
			if isWeekly {
				year, week := parseYearWeek(result.Date)
				startOfWeek := getStartOfWeek(year, week)
				endOfWeek := startOfWeek.AddDate(0, 0, 6)
				accData = AccuracyData{
					Date:        result.Date,
					StartDate:   startOfWeek.Format("2006-01-02"),
					EndDate:     endOfWeek.Format("2006-01-02"),
					SubjectData: make(map[int]float64),
				}
			} else {
				accData = AccuracyData{
					Date:        result.Date,
					StartDate:   result.Date,
					EndDate:     result.Date,
					SubjectData: make(map[int]float64),
				}
			}
		}
		accData.SubjectData[result.SubjectID] = result.CorrectRate
		dateAccuracyMap[result.Date] = accData

		// 累加总分
		totalSumScores[result.Date] += result.SumScore
		totalSumSrcScores[result.Date] += result.SumSrcScore
	}

	for date, data := range dateAccuracyMap {
		totalSumScore := totalSumScores[date]
		totalSumSrcScore := totalSumSrcScores[date]

		if totalSumSrcScore != 0 {
			data.TotalCorrectRate = totalSumScore / totalSumSrcScore
		} else {
			data.TotalCorrectRate = 0
		}
		dateAccuracyMap[date] = data
	}

	var accuracies []AccuracyData
	for _, accuracy := range dateAccuracyMap {
		accuracies = append(accuracies, accuracy)
	}

	sort.Slice(accuracies, func(i, j int) bool {
		return accuracies[i].Date < accuracies[j].Date
	})

	result := struct {
		IsWeekly   bool           `json:"is_weekly"`
		Accuracies []AccuracyData `json:"accuracies"`
	}{
		IsWeekly:   isWeekly,
		Accuracies: accuracies,
	}

	return result, nil
}

// parseYearWeek 解析 YEARWEEK 格式的日期表示，返回年份和周次
func parseYearWeek(yearWeek string) (int, int) {
	year, _ := strconv.Atoi(yearWeek[:4])
	week, _ := strconv.Atoi(yearWeek[4:])
	return year, week
}

// getStartOfWeek 获取指定年份和周次对应的周一日期
func getStartOfWeek(year, week int) time.Time {
	jan1 := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	offset := (int(time.Monday) - int(jan1.Weekday()) + 7) % 7
	weekStart := jan1.AddDate(0, 0, offset+(week-1)*7)
	return weekStart
}

// GetStudentExamDetails 获取学生在指定时间范围内的所有考试成绩及排名
func (p *PcTargetPracticeService) GetStudentExamDetails(ctx context.Context, request dto.PersonalizedStudentDetailsReq) (interface{}, error) {
	startTime := time.Unix(request.StartTime, 0)
	endTime := time.Unix(request.EndTime, 0)

	// 查询学生在指定时间范围内的所有考试成绩
	var examDetails []struct {
		TaskID    string    `json:"task_id"`
		SubjectID int       `json:"subject_id"`
		Score     float64   `json:"score"`
		SrcScore  float64   `json:"src_score"` // 满分
		CreateAt  time.Time `json:"create_at"`
	}
	examQuery := global.DwsDB.Table("dws_task_student_status AS sa").
		Select("sa.task_id, sa.subject_id, sa.score as score, sa.src_score as src_score, sa.create_at").
		Where("sa.student_id = ?", request.StudentID).
		Where("sa.task_from = ?", 2).
		Where("sa.create_at BETWEEN ? AND ?", startTime, endTime).
		Where("sa.task_status = 1").
		Where("sa.subject_id IN (?)", constants.SubjectIDs).
		Group("sa.task_id, sa.subject_id, sa.create_at")

	if err := examQuery.Scan(&examDetails).Error; err != nil {
		return nil, err
	}

	// 存储每个任务的总分和各科成绩
	examResultsMap := make(map[string]*vo.ExamResult)
	subjectSet := make(map[int]struct{}) // 用于存储科目ID的集合
	for _, detail := range examDetails {
		if _, exists := examResultsMap[detail.TaskID]; !exists {
			examResultsMap[detail.TaskID] = &vo.ExamResult{
				TaskID:        detail.TaskID,
				CreateAt:      detail.CreateAt,
				SubjectScores: make(map[int]vo.SubjectScore),
			}
		}
		examResult := examResultsMap[detail.TaskID]
		examResult.TotalScore.RecentTotal += detail.Score
		examResult.TotalScore.TotalFullScore += detail.SrcScore
		examResult.SubjectScores[detail.SubjectID] = vo.SubjectScore{
			SubjectID:    detail.SubjectID,
			TotalScore:   detail.Score,
			AvgFullScore: detail.SrcScore,
		}
		subjectSet[detail.SubjectID] = struct{}{} // 添加到科目集合
	}

	// 查询总成绩以及各科成绩排名
	for taskID, examResult := range examResultsMap {
		var totalScores []struct {
			Score float64 `json:"score"` // 总得分
		}

		query := global.DwsDB.Table("dws_task_student_status AS sa").
			Select(fmt.Sprintf("sa.score as score")).
			Where("sa.subject_id IN (?)", constants.SubjectIDs).
			Where("sa.task_id = ?", taskID).
			Where("sa.task_status = 1").
			Where("sa.create_at BETWEEN ? AND ?", startTime, endTime).
			Group("sa.student_id").
			Order("score DESC, sa.student_id ASC")

		if err := query.Scan(&totalScores).Error; err != nil {
			return nil, err
		}
		for rank, scoreData := range totalScores {
			if scoreData.Score == examResult.TotalScore.RecentTotal {
				examResult.TotalScore.TotalRank = rank + 1
				break
			}
		}

		// 计算总分得分率
		examResult.TotalScore.TotalScoreRate = examResult.TotalScore.RecentTotal / examResult.TotalScore.TotalFullScore

		// 查询各科成绩排名并计算各科得分率
		for subjectID, subjectScore := range examResult.SubjectScores {
			subjectQuery := global.DwsDB.Table("dws_task_student_status AS sa").
				Select(fmt.Sprintf("sa.score as score")).
				Where("sa.subject_id = ?", subjectID).
				Where("sa.task_id = ?", taskID).
				Where("sa.task_status = 1").
				Where("sa.create_at BETWEEN ? AND ?", startTime, endTime).
				Group("sa.student_id").
				Order("score DESC")

			var subjectScores []struct {
				Score float64 `json:"score"`
			}

			if err := subjectQuery.Scan(&subjectScores).Error; err != nil {
				return nil, err
			}

			for rank, scoreData := range subjectScores {
				if scoreData.Score == subjectScore.TotalScore {
					subjectScore.TotalRank = rank + 1
					break
				}
			}

			// 计算各科得分率
			subjectScore.AvgScoreRate = subjectScore.TotalScore / subjectScore.AvgFullScore
			examResult.SubjectScores[subjectID] = subjectScore
		}
	}

	// 添加任务名称信息
	var taskIDs []string
	for taskID := range examResultsMap {
		taskIDs = append(taskIDs, taskID)
	}

	var taskNames []struct {
		TaskID     string `json:"task_id"`
		OriginName string `json:"origin_name"`
	}

	taskNameQuery := global.DwsDB.Table("dws_task").
		Select("task_id, origin_name").
		Where("task_id IN (?)", taskIDs)

	if err := taskNameQuery.Scan(&taskNames).Error; err != nil {
		return nil, err
	}

	// 将任务名称添加到结果中
	taskNameMap := make(map[string]string)
	for _, taskName := range taskNames {
		taskNameMap[taskName.TaskID] = taskName.OriginName
	}

	for taskID, examResult := range examResultsMap {
		if name, exists := taskNameMap[taskID]; exists {
			examResult.TaskName = name
		}
	}

	// 将结果转化为切片形式返回
	var finalResults []vo.ExamResult
	for _, result := range examResultsMap {
		finalResults = append(finalResults, *result)
	}

	// 创建科目列表并排序
	var subjectList []int
	for subjectID := range subjectSet {
		subjectList = append(subjectList, subjectID)
	}
	sort.Ints(subjectList)

	// 包装最终结果
	response := vo.StudentExamDetailsResponse{
		Exams:       finalResults,
		SubjectList: subjectList,
	}

	return response, nil
}

// GetStudentTaskStatistics 获取单个学生行为靶向数据统计
func (p *PcTargetPracticeService) GetStudentTaskStatistics(ctx context.Context, request dto.StudentTaskStatisticsReq) (interface{}, error) {
	var taskData []struct {
		TaskID     string    `json:"task_id"`
		SubjectID  int       `json:"subject_id"`
		QuestionID string    `json:"question_id"`
		CreateAt   time.Time `json:"create_at"`
	}

	startTime := time.Unix(request.StartTime, 0)
	endTime := time.Unix(request.EndTime, 0)

	// 查询 dws_student_answer 表
	query := global.DwsDB.Table("dws_student_answer AS sa").
		Select("sa.task_id, sa.subject_id, sa.question_id, sa.create_at").
		Where("sa.student_id = ?", request.StudentID).
		Where("sa.create_at BETWEEN ? AND ?", startTime, endTime)

	if request.SubjectID != "all" {
		query = query.Where("sa.subject_id = ?", request.SubjectID)
	}

	start := time.Now()
	if err := query.Scan(&taskData).Error; err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	log.Printf("Step 1: Query dws_student_answer took %v\n", time.Since(start))

	if len(taskData) == 0 {
		return []vo.StudentTaskStatisticsRes{}, nil // 返回空结果
	}

	taskIDSet := make(map[string]struct{})
	subjectIDMap := make(map[string]int)
	for _, data := range taskData {
		taskIDSet[data.TaskID] = struct{}{}
		subjectIDMap[data.TaskID] = data.SubjectID
	}

	taskIDs := make([]string, 0, len(taskIDSet))
	for id := range taskIDSet {
		taskIDs = append(taskIDs, id)
	}

	// 第二步：查询 dws_task 表（不再需要 subject_id）
	var taskInfo []struct {
		TaskID   string    `json:"task_id"`
		TaskDate time.Time `json:"task_date"`
		TaskName string    `json:"task_name"`
	}
	start = time.Now()
	if err := global.DwsDB.Table("dws_task AS t").
		Select("t.task_id, t.create_at AS task_date, t.origin_name AS task_name").
		Where("t.task_id IN (?)", taskIDs).
		Scan(&taskInfo).Error; err != nil {
		return nil, fmt.Errorf("query dws_task failed: %w", err)
	}
	log.Printf("Step 2: Query dws_task took %v\n", time.Since(start))

	// 第三步：查询 dws_question_knowledge 表
	var knowledgeCount []struct {
		TaskID      string `json:"task_id"`
		KnowledgeID string `json:"knowledge_id"`
	}
	start = time.Now()
	knowledgeQuery := global.DwsDB.Table("dws_question_knowledge AS qk").
		Select("sa.task_id, qk.knowledge_id").
		Joins("JOIN dws_student_answer AS sa ON sa.question_id = qk.question_id").
		Where("sa.task_id IN (?)", taskIDs).
		Group("sa.task_id, qk.knowledge_id")

	if request.SubjectID != "all" {
		knowledgeQuery = knowledgeQuery.Where("sa.subject_id = ?", request.SubjectID)
	} else {
		knowledgeQuery = knowledgeQuery.Where("sa.subject_id IN (?)", uniqueSubjectIDs(subjectIDMap))
	}

	if err := knowledgeQuery.Scan(&knowledgeCount).Error; err != nil {
		return nil, fmt.Errorf("query dws_question_knowledge failed: %w", err)
	}
	log.Printf("Step 3: Query dws_question_knowledge took %v\n", time.Since(start))

	// 第四步：查询 dws_student_answer 表，用于计算任务人数，分页处理
	const batchSize = 1000
	var taskPersonCount []struct {
		TaskID    string `json:"task_id"`
		StudentID string `json:"student_id"`
		SubjectID int    `json:"subject_id"`
	}

	start = time.Now()
	for offset := 0; ; offset += batchSize {
		var batch []struct {
			TaskID    string `json:"task_id"`
			StudentID string `json:"student_id"`
			SubjectID int    `json:"subject_id"`
		}
		personCountQuery := global.DwsDB.Table("dws_student_answer AS tas").
			Select("tas.task_id, tas.student_id, tas.subject_id").
			Where("tas.task_id IN (?)", taskIDs).
			Group("tas.task_id, tas.student_id, tas.subject_id").
			Limit(batchSize).
			Offset(offset)

		if request.SubjectID != "all" {
			personCountQuery = personCountQuery.Where("tas.subject_id = ?", request.SubjectID)
		} else {
			personCountQuery = personCountQuery.Where("tas.subject_id IN (?)", uniqueSubjectIDs(subjectIDMap))
		}

		if err := personCountQuery.Scan(&batch).Error; err != nil {
			return nil, fmt.Errorf("query dws_student_answer for task_person_count failed: %w", err)
		}
		log.Printf("Step 4: Batch query dws_student_answer for task_person_count took %v\n", time.Since(start))

		if len(batch) == 0 {
			break
		}

		taskPersonCount = append(taskPersonCount, batch...)
	}

	// 整合结果
	taskMap := make(map[string]*vo.StudentTaskStatisticsRes)
	for _, data := range taskInfo {
		taskMap[data.TaskID] = &vo.StudentTaskStatisticsRes{
			TaskID:          data.TaskID,
			TaskDate:        data.TaskDate.Format("2006-01-02 15:04:05"), // 将时间转换为字符串格式
			TaskName:        data.TaskName,
			SubjectID:       -1, // 初始化为 -1，后续会更新
			QuestionCount:   0,
			KnowledgeCount:  0,
			TaskPersonCount: 0,
		}
	}

	for _, data := range taskData {
		if taskMap[data.TaskID] != nil {
			taskMap[data.TaskID].QuestionCount++
			taskMap[data.TaskID].SubjectID = data.SubjectID // 更新 SubjectID
		}
	}

	for _, data := range knowledgeCount {
		if taskMap[data.TaskID] != nil {
			taskMap[data.TaskID].KnowledgeCount++
		}
	}

	for _, data := range taskPersonCount {
		if taskEntry, exists := taskMap[data.TaskID]; exists && taskEntry.SubjectID == data.SubjectID {
			taskEntry.TaskPersonCount++
		}
	}

	results := make([]vo.StudentTaskStatisticsRes, 0, len(taskMap))
	for _, res := range taskMap {
		results = append(results, *res)
	}

	// 对结果按照 TaskDate 进行降序排序
	sort.SliceStable(results, func(i, j int) bool {
		timeI, _ := time.Parse("2006-01-02 15:04:05", results[i].TaskDate)
		timeJ, _ := time.Parse("2006-01-02 15:04:05", results[j].TaskDate)
		return timeI.After(timeJ)
	})

	return results, nil
}

// uniqueSubjectIDs 将 subjectIDMap 转换为唯一 subjectID 的 slice
func uniqueSubjectIDs(subjectIDMap map[string]int) []int {
	subjectIDSet := make(map[int]struct{})
	for _, subjectID := range subjectIDMap {
		subjectIDSet[subjectID] = struct{}{}
	}
	uniqueIDs := make([]int, 0, len(subjectIDSet))
	for id := range subjectIDSet {
		uniqueIDs = append(uniqueIDs, id)
	}
	return uniqueIDs
}

// GetKnowledgeTree 获取班级学生的知识点列表
// task_type 数据库表中 task_from 聚合修改，1作业，2阅卷，3测试(task_from 3,4)，4自习(task_from>=5)
func (p *PcTargetPracticeService) GetKnowledgeTree(ctx context.Context, request dto.KnowledgeTreeReq) (data interface{}, err error) {

	startTime := time.Unix(request.StartTime, 0)
	endTime := time.Unix(request.EndTime, 0)

	var wg sync.WaitGroup
	wg.Add(2)

	// 获取学生列表，通过中台学生列表筛选班级
	var studentIds []string
	studentList, er := sendHttp.MiddleClient.GetStudentsList(ctx, request.SchoolID, request.ClassID, request.ClassType)
	if er != nil {
		return nil, errors.New("error 获取中台学生列表失败")
	}
	for _, s := range studentList {
		studentIds = append(studentIds, s.StudentId)
	}

	var lastTasks []string
	// 异步获取最近几次任务
	go func() {
		defer wg.Done()
		lastTasks = getLastTasks(ctx, request.SchoolID, studentIds, request.LastFrequency, request.GradeID, request.SubjectID, startTime, endTime)
	}()

	// 异步获取年级前几的学生，1~10对应10%~100%
	var screenStudent []string
	go func() {
		defer wg.Done()
		if request.Compare >= 1 && request.Compare <= 10 {
			// 获取年级前%的学生进行对比
			screenStudent = getGradeTopStudents(ctx, request.SchoolID, request.SubjectID, request.GradeID, request.Compare, startTime, endTime)
		}
	}()

	wg.Wait()

	var rateMap = make(map[int]vo.KnowledgeRate)
	var classRate, gradeRate []vo.ScoreRate
	// 查询班级得分率
	classStrategy := getClassRateQueryStrategy(request, lastTasks, studentIds)
	classStrategy(request, startTime, endTime, lastTasks, studentIds).Find(&classRate)
	// 查询年级得分率
	gradeStrategy := getGradeRateQueryStrategy(request, lastTasks, screenStudent)
	gradeStrategy(request, startTime, endTime, lastTasks, screenStudent).Find(&gradeRate)

	// 合并班级和年级数据
	mergeScoreRateToKnowledgeRate(classRate, rateMap, "class")
	mergeScoreRateToKnowledgeRate(gradeRate, rateMap, "grade")

	// 个人对比
	if request.StudentID != "" {
		var personalRate []vo.ScoreRate
		personalQuery := global.DwsDB.Table("dws_question_knowledge as qk").
			Select("knowledge_id,SUM(score) / SUM(src_score) AS rate,1 AS count,(CASE WHEN task_from = 1 THEN 1 WHEN task_from = 2 THEN 2 WHEN task_from = 3 or task_from =4 THEN 3 WHEN task_from > 4 THEN 4 END) as task_type").
			Joins("left join dws_student_answer as sa on sa.question_id = qk.question_id").
			Where("school_id = ? and subject_id = ? and student_id = ?", request.SchoolID, request.SubjectID, request.StudentID).
			Where("create_at BETWEEN ? AND ?", startTime, endTime).
			Where("knowledge_id is not null")
		if request.LastFrequency > 0 && len(lastTasks) > 0 {
			personalQuery = personalQuery.Where("task_id in (?)", lastTasks)
		}
		personalQuery.Group("sa.question_id,knowledge_id,task_type").Find(&personalRate)

		mergeScoreRateToKnowledgeRate(personalRate, rateMap, "personal")
	}

	var resp vo.KnowledgeTreeResp
	var knowledgeTree vo.KnowledgeTree
	var points types.TreeNode

	points, err = sendHttp.DreamQuestionBankClient.GetPointTree(ctx, request.SubjectID, request.StageID)
	if err != nil {
		return nil, errors.New("error 获取题库知识点列表失败")
	}
	knowledgeTree = convertAndAssignRates(points, rateMap, "")

	str, err := json.Marshal(&knowledgeTree)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(str, &resp)
	if err != nil {
		return nil, errors.New("error json 反序列化失败")
	}

	return resp, nil
}

// 获取年级前%几的学生
func getGradeTopStudents(ctx context.Context, schoolID string, subjectID, gradeID, compare int, startTime, endTime time.Time) (screenStudent []string) {
	if compare <= 0 {
		return
	}
	var sIds []struct {
		StudentID string
	}
	global.DwsDB.Model(&dws_model.DwsTaskStudentStatusEntity{}).
		Select("student_id,SUM(score) / SUM(src_score) AS rate,COUNT(*) AS count").
		Where("school_id = ? and subject_id = ? and grade_id = ?", schoolID, subjectID, gradeID).
		Where("create_at BETWEEN ? AND ?", startTime, endTime).
		Group("student_id").Order("rate DESC").Find(&sIds)
	// 获取前几的学生
	length := len(sIds) / 10 * compare
	for _, s := range sIds {
		if len(screenStudent) >= length {
			break
		}
		screenStudent = append(screenStudent, s.StudentID)
	}
	return
}

// RateQueryStrategy 策略选择函数
type RateQueryStrategy func(request dto.KnowledgeTreeReq, startTime, endTime time.Time, lastTasks []string, screenStudent []string) *gorm.DB

// 最近几次任务和靶向班调用该方法
func classRateWithTaskOrTarget(request dto.KnowledgeTreeReq, startTime, endTime time.Time, lastTasks []string, screenStudent []string) *gorm.DB {
	baseQuery := global.DwsDB.Table("dws_question_knowledge as qk").
		Select("knowledge_id,SUM(score) / SUM(src_score) AS rate,count(*) AS count,(CASE WHEN task_from = 1 THEN 1 WHEN task_from = 2 THEN 2 WHEN task_from = 3 or task_from =4 THEN 3 WHEN task_from > 4 THEN 4 END) as task_type").
		Joins("left join dws_student_answer as sa on sa.question_id = qk.question_id").
		Where("subject_id = ?", request.SubjectID).
		Where("create_at BETWEEN ? AND ?", startTime, endTime)
	if request.LastFrequency > 0 && len(lastTasks) > 0 {
		baseQuery = baseQuery.Where("task_id in (?)", lastTasks)
	}
	if request.ClassType != 3 {
		baseQuery = baseQuery.Where("class_id = ?", request.ClassID)
	} else {
		baseQuery = baseQuery.Where("student_id in (?)", screenStudent)
	}
	return baseQuery.Group("sa.question_id,knowledge_id,task_type")
}

// 计算班级全部的得分率，通过查询中间表
func classRateWithoutTaskTarget(request dto.KnowledgeTreeReq, startTime, endTime time.Time, lastTasks []string, screenStudent []string) *gorm.DB {
	return global.DwsDB.Table("dws_question_knowledge as qk").
		Select("knowledge_id,task_type,SUM(score) / SUM(total_score) AS rate,count(*) AS count").
		Joins("left join stat_class_question_score as scqs on scqs.question_id = qk.question_id").
		Where("class_id = ? and subject_id = ?", request.ClassID, request.SubjectID).
		Where("`date` BETWEEN ? AND ?", startTime, endTime).
		Group("scqs.question_id,knowledge_id,task_type")
}

// 策略选择函数，筛选条件为 最近几次任务 或者 靶向班。screenStudent 为靶向班学生
func getClassRateQueryStrategy(request dto.KnowledgeTreeReq, lastTasks []string, screenStudent []string) RateQueryStrategy {
	if (request.LastFrequency > 0 && len(lastTasks) > 0) || request.ClassType == 3 {
		return classRateWithTaskOrTarget
	}
	return classRateWithoutTaskTarget
}

// 最近几次任务和年级前几调用该方法
func gradeRateWithTasksOrStudents(request dto.KnowledgeTreeReq, startTime, endTime time.Time, lastTasks []string, screenStudent []string) *gorm.DB {
	baseQuery := global.DwsDB.Table("dws_question_knowledge as qk").
		Select("knowledge_id,SUM(score) / SUM(src_score) AS rate,count(*) AS count,(CASE WHEN task_from = 1 THEN 1 WHEN task_from = 2 THEN 2 WHEN task_from = 3 or task_from =4 THEN 3 WHEN task_from > 4 THEN 4 END) as task_type").
		Joins("left join dws_student_answer as sa on sa.question_id = qk.question_id").
		Where("school_id = ? and subject_id = ? and grade_id = ?", request.SchoolID, request.SubjectID, request.GradeID).
		Where("create_at BETWEEN ? AND ?", startTime, endTime)

	if len(screenStudent) > 0 {
		baseQuery = baseQuery.Where("student_id in (?)", screenStudent)
	}
	if request.LastFrequency > 0 && len(lastTasks) > 0 {
		baseQuery = baseQuery.Where("task_id in (?)", lastTasks)
	}

	return baseQuery.Group("sa.question_id,knowledge_id,task_type")
}

// 计算年级全部得分率，通过中间表查询
func gradeRateWithoutTasksOrStudents(request dto.KnowledgeTreeReq, startTime, endTime time.Time, lastTasks []string, screenStudent []string) *gorm.DB {
	return global.DwsDB.Table("dws_question_knowledge as qk").
		Select("knowledge_id,task_type,SUM(score) / SUM(total_score) AS rate,count(*) AS count").
		Joins("left join stat_grade_question_score as sgqs on sgqs.question_id = qk.question_id").
		Where("school_id = ? and grade_id = ? and subject_id = ?", request.SchoolID, request.GradeID, request.SubjectID).
		Where("`date` BETWEEN ? AND ?", startTime, endTime).
		Group("sgqs.question_id,knowledge_id,task_type")
}

// 策略选择函数，筛选条件为 最近几次任务 或者 年级前几学生。screenStudent 为年级前几学生
func getGradeRateQueryStrategy(request dto.KnowledgeTreeReq, lastTasks []string, screenStudent []string) RateQueryStrategy {
	if (request.LastFrequency > 0 && len(lastTasks) > 0) || len(screenStudent) > 0 {
		return gradeRateWithTasksOrStudents
	}
	return gradeRateWithoutTasksOrStudents
}

// getLastTasks 获取最近几次任务的id
func getLastTasks(ctx context.Context, schoolID string, studentIds []string, lastFrequency, gradeID, subjectID int, startTime, endTime time.Time) []string {
	var LastTasks []string
	if lastFrequency != 0 {
		global.DwsDB.Table("dws_task as t").
			Select("t.task_id").
			Joins("left join dws_task_student_status ts on ts.task_id = t.task_id").
			Where("school_id = ? ", schoolID).
			//Where("grade_id = ? ", gradeID).
			Where("subject_id = ?", subjectID).
			Where("student_id in (?)", studentIds).
			Where("ts.create_at BETWEEN ? AND ?", startTime, endTime).
			Group("t.task_id").
			Order("MAX(ts.create_at) desc").
			Limit(lastFrequency).Scan(&LastTasks)
	}
	return LastTasks
}

// mergeScoreRateKnowledgeRate 设置vo.KnowledgeRate 里面的ScoreRate值,包括task_info里面的值
// rateType 的值为class,grade,personal
func mergeScoreRateToKnowledgeRate(rates []vo.ScoreRate, rateMap map[int]vo.KnowledgeRate, rateType string) {
	// 一条记录对应一道题，r.Count不为零
	for _, r := range rates {

		if val, ok := rateMap[r.KnowledgeID]; ok && r.KnowledgeID != 0 {
			switch rateType {
			case "class":
				val.ClassRate = (val.ClassRate*float64(val.ClassAnswerCount) + r.Rate*float64(r.Count)) / float64(val.ClassAnswerCount+r.Count)
				val.ClassAnswerCount += r.Count
				val.ClassCount++

				if val1, ok := val.TaskInfo[r.TaskType]; ok {
					val1.ClassRate = (val1.ClassRate*float64(val1.ClassAnswerCount) + r.Rate*float64(r.Count)) / float64(val1.ClassAnswerCount+r.Count)
					val1.ClassAnswerCount += r.Count
					val1.ClassCount++
					val.TaskInfo[r.TaskType] = val1
				} else {
					val.TaskInfo[r.TaskType] = vo.ScoreInfo{ClassCount: 1, ClassAnswerCount: r.Count, ClassRate: r.Rate}
				}
			case "grade":
				val.GradeRate = (val.GradeRate*float64(val.GradeAnswerCount) + r.Rate*float64(r.Count)) / float64(val.GradeAnswerCount+r.Count)
				val.GradeAnswerCount += r.Count
				val.GradeCount++

				if val1, ok := val.TaskInfo[r.TaskType]; ok {
					val1.GradeRate = (val1.GradeRate*float64(val1.GradeAnswerCount) + r.Rate*float64(r.Count)) / float64(val1.GradeAnswerCount+r.Count)
					val1.GradeAnswerCount += r.Count
					val1.GradeCount++
					val.TaskInfo[r.TaskType] = val1

				} else {
					val.TaskInfo[r.TaskType] = vo.ScoreInfo{GradeCount: 1, GradeAnswerCount: r.Count, GradeRate: r.Rate}
				}
			case "personal":
				val.PersonalRate = (val.PersonalRate*float64(val.PersonalAnswerCount) + r.Rate*float64(r.Count)) / float64(val.PersonalAnswerCount+r.Count)
				val.PersonalAnswerCount += r.Count
				val.PersonalCount++

				if val1, ok := val.TaskInfo[r.TaskType]; ok {
					val1.PersonalRate = (val1.PersonalRate*float64(val1.PersonalAnswerCount) + r.Rate*float64(r.Count)) / float64(val1.PersonalAnswerCount+r.Count)
					val1.PersonalAnswerCount += r.Count
					val1.PersonalCount++
					val.TaskInfo[r.TaskType] = val1
				} else {
					val.TaskInfo[r.TaskType] = vo.ScoreInfo{PersonalCount: 1, PersonalAnswerCount: r.Count, PersonalRate: r.Rate}
				}
			}
			rateMap[r.KnowledgeID] = val
		} else {
			newRate := vo.KnowledgeRate{
				KnowledgeID: r.KnowledgeID,
				TaskInfo:    make(map[int]vo.ScoreInfo),
			}
			switch rateType {
			case "class":
				newRate.ClassCount = 1
				newRate.ClassAnswerCount = r.Count
				newRate.ClassRate = r.Rate
				newRate.TaskInfo[r.TaskType] = vo.ScoreInfo{ClassCount: 1, ClassAnswerCount: r.Count, ClassRate: r.Rate}
			case "grade":
				newRate.GradeCount = 1
				newRate.GradeAnswerCount = r.Count
				newRate.GradeRate = r.Rate
				newRate.TaskInfo[r.TaskType] = vo.ScoreInfo{GradeCount: 1, GradeAnswerCount: r.Count, GradeRate: r.Rate}
			case "personal":
				newRate.PersonalCount = 1
				newRate.PersonalAnswerCount = r.Count
				newRate.PersonalRate = r.Rate
				newRate.TaskInfo[r.TaskType] = vo.ScoreInfo{PersonalCount: 1, PersonalAnswerCount: r.Count, PersonalRate: r.Rate}
			}
			rateMap[r.KnowledgeID] = newRate
		}
	}
}

// mergeRecordNumToKnowledgeRate 设置vo.KnowledgeRate 里面的RecordNum值
func mergeRecordNumToKnowledgeRate(rates []vo.ScoreRate, rateMap map[int]vo.KnowledgeRate) {
	for _, s := range rates {
		var index int
		index = int(s.Rate * 10)
		if index > 9 {
			index = 9
		}
		if val, ok := rateMap[s.KnowledgeID]; ok {
			val.RecordNum[index]++
			rateMap[s.KnowledgeID] = val
		} else {
			val.RecordNum = make([]int, 10)
			val.RecordNum[index] = 1
			rateMap[s.KnowledgeID] = val
		}
	}
}

// mergeTrainRecordToKnowledgeRate 设置vo.KnowledgeRate 里面的TrainRecord值，rateType为common,compare
func mergeTrainRecordToKnowledgeRate(rates []vo.ScoreRate, rateMap map[int]vo.KnowledgeRate, rateType string) {
	for _, c := range rates {
		trainRecordKey := c.TaskID
		if val, ok := rateMap[c.KnowledgeID]; ok {
			if val1, ok := val.TrainRecord[trainRecordKey]; ok {
				switch rateType {
				case "common":
					val1.Rate = (val1.Rate*float64(val1.AnswerCount) + c.Rate*float64(c.Count)) / float64(val1.AnswerCount+c.Count)
					val1.AnswerCount += c.Count
					val1.Count++
				case "compare":
					val1.CompareRate.Rate = (val1.CompareRate.Rate*float64(val1.CompareRate.AnswerCount) + c.Rate*float64(c.Count)) / float64(val1.CompareRate.AnswerCount+c.Count)
					val1.CompareRate.AnswerCount += c.Count
					val1.CompareRate.Count++
				}

				val.TrainRecord[trainRecordKey] = val1
			} else {
				if val.TrainRecord == nil {
					val.TrainRecord = make(map[string]vo.TrainRecord)
				}
				trainRecord := vo.TrainRecord{
					TrainTime: c.TrainTime,
					TaskFrom:  c.TaskType,
					TaskID:    c.TaskID,
					TaskName:  c.TaskName,
				}
				switch rateType {
				case "common":
					trainRecord.AnswerCount = c.Count
					trainRecord.Count = 1
					trainRecord.Rate = c.Rate
				case "compare":
					trainRecord.CompareRate.AnswerCount = c.Count
					trainRecord.CompareRate.Count = 1
					trainRecord.CompareRate.Rate = c.Rate
				}
				val.TrainRecord[trainRecordKey] = trainRecord
			}
			rateMap[c.KnowledgeID] = val
		} else {
			trainRecord := vo.TrainRecord{
				TaskFrom:  c.TaskType,
				TrainTime: c.TrainTime,
				TaskID:    c.TaskID,
				TaskName:  c.TaskName,
			}
			switch rateType {
			case "common":
				trainRecord.AnswerCount = c.Count
				trainRecord.Count = 1
				trainRecord.Rate = c.Rate
			case "compare":
				trainRecord.CompareRate.AnswerCount = c.Count
				trainRecord.CompareRate.Count = 1
				trainRecord.CompareRate.Rate = c.Rate
			}
			rateMap[c.KnowledgeID] = vo.KnowledgeRate{
				KnowledgeID: c.KnowledgeID,
				TrainRecord: map[string]vo.TrainRecord{
					trainRecordKey: trainRecord,
				},
			}
		}
	}
}

// mergeStudentRateToKnowledgeRate 设置vo.KnowledgeRate 里面的StudentRate值
func mergeStudentRateToKnowledgeRate(rates []vo.ScoreRate, rateMap map[int]vo.KnowledgeRate, studentMap map[string]types.StudentInfo) {
	for _, c := range rates {
		studentName := studentMap[c.StudentID].Username
		if val, ok := rateMap[c.KnowledgeID]; ok {
			if val1, ok := val.StudentRate[c.StudentID]; ok {
				val1.Rate = (val1.Rate*float64(val1.AnswerCount) + c.Rate*float64(c.Count)) / float64(val1.AnswerCount+c.Count)
				val1.AnswerCount += c.Count
				val1.QuestionCount++

				val.StudentRate[c.StudentID] = val1
			} else {
				if val.StudentRate == nil {
					val.StudentRate = make(map[string]vo.StudentRate)
				}
				val.StudentRate[c.StudentID] = vo.StudentRate{
					QuestionCount: 1,
					AnswerCount:   c.Count,
					Rate:          c.Rate,
					StudentID:     c.StudentID,
					StudentName:   studentName,
				}
			}
			rateMap[c.KnowledgeID] = val
		} else {
			rateMap[c.KnowledgeID] = vo.KnowledgeRate{
				KnowledgeID: c.KnowledgeID,
				StudentRate: map[string]vo.StudentRate{
					c.StudentID: {
						Rate:          c.Rate,
						QuestionCount: 1,
						AnswerCount:   c.Count,
						StudentID:     c.StudentID,
						StudentName:   studentName,
					},
				},
			}
		}
	}
}

// convertAndAssignRates 将知识点树转换为带有评分的新的结构，prefix 序号前缀
func convertAndAssignRates(node types.TreeNode, scores map[int]vo.KnowledgeRate, prefix string) vo.KnowledgeTree {
	newNode := vo.KnowledgeTree{
		Id:          node.GetID(),
		Name:        node.GetName(),
		Children:    []vo.KnowledgeTree{},
		TaskInfo:    []vo.TaskInfo{},
		TrainRecord: []vo.TrainRecord{},
		StudentRate: []vo.StudentRate{},
	}
	newNode.RecordNum = make([]int, 10)

	// 获取节点深度和顺序,更新当前节点的名称
	depth, ordinal := node.GetDepthAndOrdinal()
	if depth <= 2 && depth != 0 {
		prefix += strconv.Itoa(ordinal + 1)
		newNode.Name = prefix + " " + node.GetName()
		prefix += "."
	}
	// 排序
	node.Sort()

	// 当前节点信息
	var parentRate vo.KnowledgeRate
	parentRate.RecordNum = make([]int, 10)

	for _, child := range node.GetChildren() {
		childNode := convertAndAssignRates(child, scores, prefix)
		newNode.Children = append(newNode.Children, childNode)
		// 合并子节点信息
		parentRate.ScoreInfo = aggregateScoreRates(parentRate.ScoreInfo, childNode.ScoreInfo)
		if len(childNode.TaskInfo) > 0 {
			for _, t := range childNode.TaskInfo {
				if val, ok := parentRate.TaskInfo[t.TaskFrom]; ok {
					parentRate.TaskInfo[t.TaskFrom] = aggregateScoreRates(val, t.ScoreInfo)
				} else {
					if parentRate.TaskInfo == nil {
						parentRate.TaskInfo = make(map[int]vo.ScoreInfo)
					}
					parentRate.TaskInfo[t.TaskFrom] = aggregateScoreRates(val, t.ScoreInfo)
				}
			}
		}

		if len(parentRate.RecordNum) == len(childNode.RecordNum) {
			for i := 0; i < len(childNode.RecordNum); i++ {
				parentRate.RecordNum[i] = parentRate.RecordNum[i] + childNode.RecordNum[i]
			}
		}

		if len(childNode.TrainRecord) > 0 {
			for _, t := range childNode.TrainRecord {
				trainRecordKey := t.TaskID
				if val, ok := parentRate.TrainRecord[trainRecordKey]; ok {
					val.Rate += t.Rate * float64(t.AnswerCount)
					val.AnswerCount += t.AnswerCount
					val.Count += t.Count
					val.CompareRate.Rate += t.CompareRate.Rate * float64(t.CompareRate.AnswerCount)
					val.CompareRate.AnswerCount += t.CompareRate.AnswerCount
					val.CompareRate.Count += t.CompareRate.Count
					parentRate.TrainRecord[trainRecordKey] = val
				} else {
					if parentRate.TrainRecord == nil {
						parentRate.TrainRecord = make(map[string]vo.TrainRecord)
					}
					t.Rate = t.Rate * float64(t.AnswerCount)
					t.CompareRate.Rate = t.CompareRate.Rate * float64(t.CompareRate.AnswerCount)
					parentRate.TrainRecord[trainRecordKey] = t
				}
			}
		}

		if len(childNode.StudentRate) > 0 {
			for _, t := range childNode.StudentRate {
				if val, ok := parentRate.StudentRate[t.StudentID]; ok {
					val.Rate += t.Rate * float64(t.AnswerCount)
					val.QuestionCount += t.QuestionCount
					val.AnswerCount += t.AnswerCount
					val.StudentID = t.StudentID
					val.StudentName = t.StudentName
					parentRate.StudentRate[t.StudentID] = val
				} else {
					if parentRate.StudentRate == nil {
						parentRate.StudentRate = make(map[string]vo.StudentRate)
					}
					t.Rate = t.Rate * float64(t.AnswerCount)
					parentRate.StudentRate[t.StudentID] = t
				}
			}
		}
	}

	// Sort the children by ClassCount
	//sort.Slice(newNode.Children, func(i, j int) bool {
	//	return newNode.Children[i].ClassCount > newNode.Children[j].ClassCount
	//})

	if s, found := scores[newNode.Id]; found {
		parentRate.ScoreInfo = aggregateScoreRates(parentRate.ScoreInfo, s.ScoreInfo)

		for k, v := range s.TaskInfo {
			if val, ok := parentRate.TaskInfo[k]; ok {
				parentRate.TaskInfo[k] = aggregateScoreRates(val, v)
			} else {
				if parentRate.TaskInfo == nil {
					parentRate.TaskInfo = make(map[int]vo.ScoreInfo)
				}
				parentRate.TaskInfo[k] = aggregateScoreRates(val, v)
			}
		}

		if len(parentRate.RecordNum) == len(s.RecordNum) {
			for i := 0; i < len(s.RecordNum); i++ {
				parentRate.RecordNum[i] = parentRate.RecordNum[i] + s.RecordNum[i]
			}
		}

		for k, v := range s.TrainRecord {
			if val, ok := parentRate.TrainRecord[k]; ok {
				val.Rate += v.Rate * float64(v.AnswerCount)
				val.AnswerCount += v.AnswerCount
				val.Count += v.Count
				val.CompareRate.Rate += v.CompareRate.Rate * float64(v.CompareRate.AnswerCount)
				val.CompareRate.AnswerCount += v.CompareRate.AnswerCount
				val.CompareRate.Count += v.CompareRate.Count
				parentRate.TrainRecord[k] = val
			} else {
				if parentRate.TrainRecord == nil {
					parentRate.TrainRecord = make(map[string]vo.TrainRecord)
				}
				v.Rate = v.Rate * float64(v.AnswerCount)
				v.CompareRate.Rate = v.CompareRate.Rate * float64(v.CompareRate.AnswerCount)
				parentRate.TrainRecord[k] = v
			}
		}

		for k, v := range s.StudentRate {
			if val, ok := parentRate.StudentRate[k]; ok {
				val.Rate += v.Rate * float64(v.AnswerCount)
				val.QuestionCount += v.QuestionCount
				val.AnswerCount += v.AnswerCount
				val.StudentID = v.StudentID
				val.StudentName = v.StudentName
				parentRate.StudentRate[k] = val
			} else {
				if parentRate.StudentRate == nil {
					parentRate.StudentRate = make(map[string]vo.StudentRate)
				}
				v.Rate = v.Rate * float64(v.AnswerCount)
				parentRate.StudentRate[k] = v
			}
		}

	}

	if parentRate.PersonalAnswerCount > 0 {
		parentRate.PersonalRate = parentRate.PersonalRate / float64(parentRate.PersonalAnswerCount)
	}

	if parentRate.ClassAnswerCount > 0 {
		parentRate.ClassRate = parentRate.ClassRate / float64(parentRate.ClassAnswerCount)
	}

	if parentRate.GradeAnswerCount > 0 {
		parentRate.GradeRate = parentRate.GradeRate / float64(parentRate.GradeAnswerCount)
	}
	newNode.ScoreInfo = parentRate.ScoreInfo

	if len(parentRate.TaskInfo) > 0 {
		newNode.TaskInfo = make([]vo.TaskInfo, 4)
		for i := 0; i < 4; i++ {
			newNode.TaskInfo[i].TaskFrom = i + 1
		}
	}
	for k, v := range parentRate.TaskInfo {
		if v.PersonalAnswerCount > 0 {
			v.PersonalRate = v.PersonalRate / float64(v.PersonalAnswerCount)
		}
		if v.ClassAnswerCount > 0 {
			v.ClassRate = v.ClassRate / float64(v.ClassAnswerCount)
		}
		if v.GradeAnswerCount > 0 {
			v.GradeRate = v.GradeRate / float64(v.GradeAnswerCount)
		}
		newNode.TaskInfo[k-1] = vo.TaskInfo{
			TaskFrom:  k,
			ScoreInfo: v,
		}
	}

	for _, v := range parentRate.TrainRecord {
		if v.AnswerCount > 0 {
			v.Rate = v.Rate / float64(v.AnswerCount)
		}
		if v.CompareRate.AnswerCount > 0 {
			v.CompareRate.Rate = v.CompareRate.Rate / float64(v.CompareRate.AnswerCount)
		}
		newNode.TrainRecord = append(newNode.TrainRecord, v)
	}

	for _, v := range parentRate.StudentRate {
		if v.AnswerCount > 0 {
			v.Rate = v.Rate / float64(v.AnswerCount)
		}
		newNode.StudentRate = append(newNode.StudentRate, vo.StudentRate{
			Rate:          v.Rate,
			QuestionCount: v.QuestionCount,
			AnswerCount:   v.AnswerCount,
			StudentID:     v.StudentID,
			StudentName:   v.StudentName,
		})
	}

	newNode.RecordNum = parentRate.RecordNum

	return newNode
}

// 汇总评分
func aggregateScoreRates(dest, src vo.ScoreInfo) vo.ScoreInfo {
	if src.ClassCount > 0 {
		dest.ClassRate += src.ClassRate * float64(src.ClassAnswerCount)
		dest.ClassAnswerCount += src.ClassAnswerCount
		dest.ClassCount += src.ClassCount
	}
	if src.GradeCount > 0 {
		dest.GradeRate += src.GradeRate * float64(src.GradeAnswerCount)
		dest.GradeAnswerCount += src.GradeAnswerCount
		dest.GradeCount += src.GradeCount
	}
	if src.PersonalCount > 0 {
		dest.PersonalRate += src.PersonalRate * float64(src.PersonalAnswerCount)
		dest.PersonalAnswerCount += src.PersonalAnswerCount
		dest.PersonalCount += src.PersonalCount
	}
	return dest
}

// 获取特定子节点
func findNodeById(node *vo.KnowledgeTree, knowledgeID int) *vo.KnowledgeTree {
	if node.Id == knowledgeID {
		return node
	}
	for _, child := range node.Children {
		if found := findNodeById(&child, knowledgeID); found != nil {
			return found
		}
	}
	return nil
}

func (p *PcTargetPracticeService) GetKnowledgeRecord(ctx context.Context, request dto.KnowledgeRecordReq) (data interface{}, err error) {

	startTime := time.Unix(request.StartTime, 0)
	endTime := time.Unix(request.EndTime, 0)

	var wg sync.WaitGroup
	wg.Add(1)
	// 异步获取年级前几的学生，1~10对应10%~100%
	var screenStudent []string
	go func() {
		defer wg.Done()
		compare := constants.CompareScopeMap[request.Compare] / 10
		screenStudent = getGradeTopStudents(ctx, request.SchoolID, request.SubjectID, request.GradeID, compare, startTime, endTime)
	}()

	// 获取学生列表，通过中台学生列表筛选班级
	var studentIds []string
	studentList, err := sendHttp.MiddleClient.GetStudentsList(ctx, request.SchoolID, request.ClassID, request.ClassType)
	if err != nil {
		return nil, errors.New("error 获取中台学生列表失败")
	}
	for _, s := range studentList {
		studentIds = append(studentIds, s.StudentId)
	}

	// 最近几次任务id
	lastTasks := getLastTasks(ctx, request.SchoolID, studentIds, request.LastFrequency, request.GradeID, request.SubjectID, startTime, endTime)

	var numRecord, trainRecord, compareRecord []vo.ScoreRate

	wg.Add(1)
	go func() {
		defer wg.Done()
		numQuery := global.DwsDB.Table("dws_question_knowledge as qk").
			Select("knowledge_id,SUM(score) / SUM(src_score) AS rate,COUNT(*) AS count,DATE_FORMAT(create_at , '%Y-%m-%d') AS train_time,(CASE WHEN task_from = 1 THEN 1 WHEN task_from = 2 THEN 2 WHEN task_from = 3 or task_from =4 THEN 3 WHEN task_from > 4 THEN 4 END) as task_type").
			Joins("left join dws_student_answer sa on sa.question_id = qk.question_id").
			Where("school_id = ?", request.SchoolID).
			Where("subject_id = ?", request.SubjectID).
			Where("create_at BETWEEN ? AND ?", startTime, endTime)
		if request.StudentID != "" {
			numQuery = numQuery.Where("student_id = ?", request.StudentID)
		} else {
			numQuery = numQuery.Where("student_id in (?)", studentIds)
		}
		if request.LastFrequency > 0 && len(lastTasks) > 0 {
			numQuery = numQuery.Where("task_id in (?)", lastTasks)
		}
		numQuery.Group("knowledge_id,student_id").Scan(&numRecord)
	}()

	tempM := make(map[string]bool)
	var taskIds []string
	wg.Add(1)
	go func() {
		defer wg.Done()
		trainQuery := global.DwsDB.Table("dws_question_knowledge as qk").
			Select("knowledge_id,t.task_id,origin_name as task_name,SUM(score) / SUM(src_score) AS rate,count(*) AS count,DATE_FORMAT(t.create_at , '%Y-%m-%d') AS train_time,(CASE WHEN task_from = 1 THEN 1 WHEN task_from = 2 THEN 2 WHEN task_from = 3 or task_from =4 THEN 3 WHEN task_from > 4 THEN 4 END) as task_type").
			Joins("left join dws_student_answer as sa on sa.question_id = qk.question_id").
			Joins("left join dws_task as t on t.task_id = sa.task_id").
			Where("school_id = ?", request.SchoolID).
			Where("subject_id = ?", request.SubjectID).
			Where("t.create_at BETWEEN ? AND ?", startTime, endTime)
		if request.StudentID != "" {
			trainQuery = trainQuery.Where("student_id = ?", request.StudentID)
		} else {
			trainQuery = trainQuery.Where("student_id in (?)", studentIds)
		}
		trainQuery.Group("knowledge_id,t.task_id,task_type,sa.question_id").Order("knowledge_id").Scan(&trainRecord)
		// 筛选出任务信息
		for _, t := range trainRecord {
			if !tempM[t.TaskID] {
				taskIds = append(taskIds, t.TaskID)
				tempM[t.TaskID] = true
			}
		}
	}()

	wg.Wait()

	// 比较信息，班级平均，年级平均、年级前十，年级前30
	compareTrainQuery := global.DwsDB.Table("dws_question_knowledge as qk").
		Select("knowledge_id,sa.task_id,SUM(score) / SUM(src_score) AS rate,count(*) AS count,DATE_FORMAT(sa.create_at , '%Y-%m-%d') AS train_time,(CASE WHEN task_from = 1 THEN 1 WHEN task_from = 2 THEN 2 WHEN task_from = 3 or task_from =4 THEN 3 WHEN task_from > 4 THEN 4 END) as task_type").
		Joins("left join dws_student_answer as sa on sa.question_id = qk.question_id").
		Where("school_id = ?", request.SchoolID).
		Where("subject_id = ?", request.SubjectID).
		Where("sa.create_at BETWEEN ? AND ?", startTime, endTime).
		Where("sa.task_id in (?)", taskIds)
	switch request.Compare {
	case constants.ClassAverage:
		compareTrainQuery = compareTrainQuery.Where("student_id in (?)", studentIds)
	case constants.GradeTop10, constants.GradeTop30:
		compareTrainQuery = compareTrainQuery.Where("student_id in (?)", screenStudent)
	}
	if request.StudentID == "" && request.Compare == constants.ClassAverage {
		compareRecord = trainRecord
	} else {
		compareTrainQuery.Group("knowledge_id,task_id,task_type,sa.question_id").Order("knowledge_id").Scan(&compareRecord)
	}

	var rateMap = make(map[int]vo.KnowledgeRate)

	// 一条记录一个学生作答情况
	mergeRecordNumToKnowledgeRate(numRecord, rateMap)

	mergeTrainRecordToKnowledgeRate(trainRecord, rateMap, "common")
	mergeTrainRecordToKnowledgeRate(compareRecord, rateMap, "compare")

	var knowledgeTree vo.KnowledgeTree
	var points types.TreeNode

	points, err = sendHttp.DreamQuestionBankClient.GetPointTree(ctx, request.SubjectID, request.StageID)
	if err != nil {
		return nil, errors.New("error 获取题库知识点列表失败")
	}
	knowledgeTree = convertAndAssignRates(points, rateMap, "")

	node := findNodeById(&knowledgeTree, request.KnowledgeID)
	var res vo.KnowledgeRecordRes
	if node != nil {
		// 按时间和得分率排序
		sort.Slice(node.TrainRecord, func(i, j int) bool {
			if node.TrainRecord[i].TrainTime == node.TrainRecord[j].TrainTime {
				return node.TrainRecord[i].Rate > node.TrainRecord[j].Rate
			}
			return node.TrainRecord[i].TrainTime > node.TrainRecord[j].TrainTime
		})
		// 返回近30条练习记录
		if len(node.TrainRecord) > 30 {
			node.TrainRecord = node.TrainRecord[0:30]
		}
		res.TrainRecord = node.TrainRecord
		res.StudentSituation = node.RecordNum
	}

	return res, err
}

func (p *PcTargetPracticeService) GetKnowledgeStudent(ctx context.Context, request dto.KnowledgeStudentReq) (data interface{}, err error) {

	startTime := time.Unix(request.StartTime, 0)
	endTime := time.Unix(request.EndTime, 0)

	// 获取学生列表
	var studentIds []string
	var studentMap = make(map[string]types.StudentInfo)
	studentList, err := sendHttp.MiddleClient.GetStudentsList(ctx, request.SchoolID, request.ClassID, request.ClassType)
	if err != nil {
		return nil, errors.New("error 获取中台学生列表失败")
	}

	for _, s := range studentList {
		studentIds = append(studentIds, s.StudentId)
		studentMap[s.StudentId] = s
	}

	// 最近几次任务id
	lastTasks := getLastTasks(ctx, request.SchoolID, studentIds, request.LastFrequency, request.GradeID, request.SubjectID, startTime, endTime)

	var record []vo.ScoreRate

	// 一条记录为一道题，count(*)获取的是作答次数
	query := global.DwsDB.Table("dws_question_knowledge as qk").
		Select("knowledge_id,student_id,SUM(score) / SUM(src_score) AS rate,COUNT(*) AS count").
		Joins("left join dws_student_answer sa on sa.question_id = qk.question_id").
		Where("school_id = ?", request.SchoolID).
		Where("subject_id = ?", request.SubjectID).
		Where("student_id in (?)", studentIds).
		Where("create_at BETWEEN ? AND ?", startTime, endTime)
	if request.LastFrequency > 0 && len(lastTasks) > 0 {
		query = query.Where("task_id in (?)", lastTasks)
	}
	query.Group("knowledge_id,student_id,sa.question_id").Scan(&record)

	var rateMap = make(map[int]vo.KnowledgeRate)
	mergeStudentRateToKnowledgeRate(record, rateMap, studentMap)

	var result []vo.StudentRate
	var node *vo.KnowledgeTree
	var points types.TreeNode

	points, err = sendHttp.DreamQuestionBankClient.GetPointTree(ctx, request.SubjectID, request.StageID)
	if err != nil {
		return nil, errors.New("error 获取题库知识点列表失败")
	}

	newPoints := convertAndAssignRates(points, rateMap, "")
	node = findNodeById(&newPoints, request.KnowledgeID)

	if node != nil {
		for _, val := range node.StudentRate {
			if request.StudentName != "" && request.StudentName != val.StudentName {
				continue
			}
			if request.ThanRate != 0 && int(val.Rate*100) < request.ThanRate {
				continue
			}
			if request.ThanCount != 0 && val.QuestionCount < request.ThanCount {
				continue
			}
			result = append(result, val)

		}

	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].QuestionCount == result[j].QuestionCount {
			return result[i].Rate > result[j].Rate
		}
		return result[i].QuestionCount > result[j].QuestionCount
	})

	return result, nil
}

func (p *PcTargetPracticeService) GetPracticeInfo(ctx context.Context, req dto.PracticeInfoReq) (data interface{}, err error) {

	startTime, endTime := utils.GetStartAndEndTime(req.PracticeTime)

	var personalRate []vo.ScoreRate
	personalQuery := global.DwsDB.Table("dws_question_knowledge as qk").
		Select("knowledge_id,SUM(score) / SUM(src_score) AS rate,1 AS count,(CASE WHEN task_from = 1 THEN 1 WHEN task_from = 2 THEN 2 WHEN task_from = 3 or task_from =4 THEN 3 WHEN task_from > 4 THEN 4 END) as task_type").
		Joins("left join dws_student_answer as sa on sa.question_id = qk.question_id").
		Where("school_id = ?", req.SchoolID).
		Where("subject_id = ?", req.SubjectID).
		Where("student_id = ?", req.StudentID).
		Where("create_at BETWEEN ? AND ?", startTime, endTime).
		Where("knowledge_id is not null")

	personalQuery.Group("sa.question_id,knowledge_id,task_type").Find(&personalRate)

	var rateMap = make(map[int]vo.KnowledgeRate)
	mergeScoreRateToKnowledgeRate(personalRate, rateMap, "personal")

	var knowledgeTree vo.KnowledgeTree
	var points types.TreeNode

	points, err = sendHttp.DreamQuestionBankClient.GetPointTree(ctx, req.SubjectID, req.StageID)
	if err != nil {
		return nil, errors.New("error 获取题库知识点列表失败")
	}
	knowledgeTree = convertAndAssignRates(points, rateMap, "")

	var res vo.KnowledgePracticeResp
	comparePersonalKnowledge(knowledgeTree, &res)

	// 获取薄弱练次数
	global.DwsDB.Table("dws_task as t").
		Select("count(*)").
		Joins("left join dws_task_student_status ts on ts.task_id = t.task_id").
		Where("school_id = ?", req.SchoolID).
		Where("subject_id = ?", req.SubjectID).
		Where("student_id = ?", req.StudentID).
		Where("ts.task_from = ?", constants.WeakPointPractice).
		Where("ts.create_at BETWEEN ? AND ?", startTime, endTime).
		Scan(&res.KnowledgePractice.PracticeCount)

	// 获取靶向练总数
	targetQuery := global.DB.Table("student_task").
		Select("count(*)").
		Where("student_id = ?", req.StudentID).
		Where("subject= ?", req.SubjectID).
		Where("create_time BETWEEN ? AND ?", startTime, endTime).
		Group("task_id")
	targetQuery.Find(&res.TargetPractice.PracticeTotal)
	targetQuery.Where("task_status = 1").Find(&res.TargetPractice.CompleteCount)
	if res.TargetPractice.PracticeTotal != 0 {
		res.TargetPractice.CompleteRate = float64(res.TargetPractice.CompleteCount / res.TargetPractice.PracticeTotal)
	}

	return res, err
}

// comparePersonalKnowledge 比较个人的知识点优劣，高于60%为优势
func comparePersonalKnowledge(knowledgeTree vo.KnowledgeTree, res *vo.KnowledgePracticeResp) {
	if knowledgeTree.Id != 0 && knowledgeTree.PersonalRate >= 0.6 {
		res.KnowledgePractice.AdvantageCount++
	}
	if knowledgeTree.Id != 0 && knowledgeTree.PersonalCount > 0 && knowledgeTree.PersonalRate < 0.6 {
		res.KnowledgePractice.WeakCount++
	}
	for _, k := range knowledgeTree.Children {
		comparePersonalKnowledge(k, res)
	}
}

func (p *PcTargetPracticeService) GetLearningSituation(ctx context.Context, req dto.LearningSituationReq) (data interface{}, err error) {
	if req.PracticeTime == "" {
		req.PracticeTime = constants.ThisSemester
	}
	var res vo.LearningSituationResp
	startTime, endTime := utils.GetStartAndEndTime(req.PracticeTime)

	correctQuery := global.DwsDB.Table("dws_student_question_label sq").
		Select("count(distinct(sq.question_id))").
		Joins("left join dws_student_answer sa on sq.student_id = sa.student_id and sq.question_id = sa.question_id").
		Where("sq.student_id = ?", req.StudentID).
		Where("sa.school_id = ?", req.SchoolID).
		Where("sq.grasp_at is not null").
		Where("sa.create_at BETWEEN ? AND ?", startTime, endTime)

	// 获取靶向专练
	targetQuery := global.DB.Table("student_task").
		Select("count(distinct(task_id))").
		Where("student_id = ?", req.StudentID).
		Where("task_classification = 2").
		Where("task_status = 1").
		Where("create_time BETWEEN ? AND ?", startTime, endTime)
	// 推荐任务统计
	taskQuery := global.DB.Table("student_task").
		Select("count(distinct(task_id))").
		Where("student_id = ?", req.StudentID).
		Where("task_classification = 1").
		Where("task_status = 1").
		Where("create_time BETWEEN ? AND ?", startTime, endTime)

	if req.SubjectID > 0 {
		correctQuery = correctQuery.Where("sa.subject_id = ?", req.SubjectID)
		targetQuery = targetQuery.Where("subject = ?", req.SubjectID)
		taskQuery = taskQuery.Where("subject = ?", req.SubjectID)
	}

	correctQuery.Scan(&res.CorrectCount)
	taskQuery.Scan(&res.TaskCount)
	targetQuery.Scan(&res.TargetCount)

	return res, err
}
