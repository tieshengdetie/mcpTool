package cron

import (
	"context"
	"dreamEbagCommand/api/targetPractice/dto"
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
)

func SyncTargetRecord() {
	//查任务数据
	ctx := context.Background()
	var taskModle = make([]sync_model.TargetWeakTaskEntity, 0)

	err := global.DB.WithContext(ctx).Find(&taskModle).Error
	if err != nil {
		return
	}
	for _, task := range taskModle {

		strTaskId := fmt.Sprintf("%d-%d", constants.WeakPointPractice, task.ID)
		//构造数据
		var taskData = dws_model.DwsTaskEntity{
			TaskID:     strTaskId,
			OriginID:   task.ID,
			OriginName: task.TaskName,
			OriginFrom: constants.WeakPointPractice,
		}
		//取出该任务下的记录
		var recordData = make([]sync_model.TargetWeakPracticeRecordsEntity, 0)
		err = global.DB.WithContext(ctx).Where("task_id = ?", task.ID).Find(&recordData).Error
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
				questionSection = append(questionSection, dws_model.DwsQuestionSectionEntity{
					QuestionID: record.QuestionID,
					SectionID:  sec.Id,
				})
				sectionIds = append(sectionIds, sec.Id)
			}
			isNewInterface := utils.If(record.SubjectID == 2, 1, 0)
			toInt64, err := utils.InterfaceToInt64(isNewInterface)
			if err != nil {
				return
			}
			questionKnow = append(questionKnow, dws_model.DwsQuestionKnowledgeEntity{
				QuestionID:  record.QuestionID,
				KnowledgeID: record.KnowledgeID,
				IsNew:       toInt64,
			})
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
			SchoolID:   task.SchoolID,
			GradeID:    task.GradeID,
			ClassID:    task.ClassID,
			StudentID:  task.StudentID,
			SubjectID:  task.SubjectID,
			TaskID:     strTaskId,
			Score:      score,
			SrcScore:   srcScore,
			UseTime:    task.UseTime,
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
		dbErr = txDb.Create(&questionSection).Error
		if dbErr != nil {
			return
		}
		dbErr = txDb.Create(&questionKnow).Error
		if dbErr != nil {
			return
		}
		dbErr = txDb.Create(&taskStuStatusData).Error
		if dbErr != nil {
			return
		}
		txDb.Commit()
		log.Printf("加入统计数据库，执行成功，提交事务\n")
	}

	return
}
