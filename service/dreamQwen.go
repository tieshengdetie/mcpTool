package service

import (
	"DreamSyncTool/api/dreamQwen/dto"
	"DreamSyncTool/global"
	"DreamSyncTool/model/qwen_model"
	"context"
	"errors"
	"gorm.io/gorm"
)

type DreamQwenService struct{}

func (d *DreamQwenService) GetQuestionPreprocessData(ctx context.Context, req dto.GetQuestionPreprocessDataReq) (resp interface{}, err error) {

	var preData = qwen_model.ProcessedDataEntity{}
	err = global.QwenDB.Model(qwen_model.ProcessedDataEntity{}).Where("question_id =?", req.QuestionId).First(&preData).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return
	}
	if preData.ID == 0 {
		return "", nil
	}
	return preData, nil

}
