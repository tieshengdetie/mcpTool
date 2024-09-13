package service

import (
	"context"
	"dreamEbagCommand/api/questionBasket/dto"
	"dreamEbagCommand/common/sendHttp"
	"dreamEbagCommand/common/sendHttp/types"
	"dreamEbagCommand/global"
	"dreamEbagCommand/model/sync_model"
	"encoding/json"
	"errors"

	"gorm.io/gorm"
)

type QuestionBasketService struct{}

// InsertQuestionToBasket
//
//	@Description: 将试题插入试题篮(也可用作更新和清空试题篮)
//	@receiver s
//	@param ctx
//	@param request
//	@return err
func (s *QuestionBasketService) InsertQuestionToBasket(ctx context.Context, request dto.InsertQuestionToBasketReq) (err error) {

	// 先查一下当前人当前学段当前学科有无试题篮
	var basket sync_model.TaskQuestionBasketEntity

	err = global.DB.WithContext(ctx).Model(sync_model.TaskQuestionBasketEntity{}).
		Where("user_id = ? AND stage = ? AND subject_id = ?", request.UserID, request.Stage, request.SubjectID).First(&basket).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return
	}
	strQuestion, _ := json.Marshal(request.QuestionIDs)
	// 如果有，则直接更新
	if basket.ID > 0 {

		err = global.DB.WithContext(ctx).Model(sync_model.TaskQuestionBasketEntity{}).
			Where("id = ?", basket.ID).Update("question_ids", string(strQuestion)).Error
		if err != nil {
			return
		}
	} else {
		// 如果没有，则插入
		basket = sync_model.TaskQuestionBasketEntity{
			UserID:      request.UserID,
			Stage:       request.Stage,
			SubjectID:   request.SubjectID,
			QuestionIds: string(strQuestion),
		}
		err = global.DB.WithContext(ctx).Model(sync_model.TaskQuestionBasketEntity{}).Create(&basket).Error
		if err != nil {
			return
		}
	}
	return
}
func (s *QuestionBasketService) UpdateQuestionToBasket(ctx context.Context, request dto.UpdateQuestionToBasketReq) (err error) {

	return
}

// GetBasketQuestion
//
//	@Description: 获取试题篮中的试题
//	@receiver s
//	@param ctx
//	@param request
//	@return resp
//	@return err
func (s *QuestionBasketService) GetBasketQuestion(ctx context.Context, request dto.GetBasketQuestionReq) (resp interface{}, err error) {
	// 先查一下当前人当前学段当前学科有无试题篮
	var basket sync_model.TaskQuestionBasketEntity

	err = global.DB.WithContext(ctx).Model(sync_model.TaskQuestionBasketEntity{}).
		Where("user_id = ? AND stage = ? AND subject_id = ?", request.UserID, request.Stage, request.SubjectID).First(&basket).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return
	}
	if basket.ID == 0 {
		return nil, nil
	}
	var questionIds = make([]int64, 0)
	err = json.Unmarshal([]byte(basket.QuestionIds), &questionIds)
	if err != nil {
		return nil, errors.New("解析试题篮id字段失败")
	}
	// 获取题目信息
	var questionListInfo types.QuestionData
	questionListInfo, err = sendHttp.DreamQuestionBankClient.GetQuestionInfo(ctx, questionIds)
	if err != nil {
		return
	}
	resp = questionListInfo.List
	return
}
