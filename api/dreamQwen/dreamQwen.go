package dreamQwen

import (
	"DreamSyncTool/api/dreamQwen/dto"
	"DreamSyncTool/service"
	"DreamSyncTool/utils"
	"github.com/gin-gonic/gin"
	"net/http"
)

type DreamQwen struct {
}

func NewDreamQwen() *DreamQwen { return &DreamQwen{} }

func (d *DreamQwen) GetQuestionPreprocessData(ctx *gin.Context) {

	var request dto.GetQuestionPreprocessDataReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Err(ctx, http.StatusBadRequest, message)
		return
	}

	service := service.DreamQwenService{}
	data, err := service.GetQuestionPreprocessData(ctx, request)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, data)
}
