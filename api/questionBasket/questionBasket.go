package questionBasket

import (
	"dreamEbagCommand/api/questionBasket/dto"
	"dreamEbagCommand/service"
	"dreamEbagCommand/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type QuestionBasket struct {
}

func NewQuestionBasket() *QuestionBasket { return &QuestionBasket{} }

func (tc *QuestionBasket) InsertQuestionToBasket(ctx *gin.Context) {
	var request dto.InsertQuestionToBasketReq
	if err := ctx.ShouldBindJSON(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Err(ctx, http.StatusBadRequest, message)
		return
	}

	questionBasketService := service.QuestionBasketService{}
	err := questionBasketService.InsertQuestionToBasket(ctx.Request.Context(), request)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, nil)
}

func (tc *QuestionBasket) UpdateQuestionToBasket(ctx *gin.Context) {
	var request dto.UpdateQuestionToBasketReq
	if err := ctx.ShouldBindJSON(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Err(ctx, http.StatusBadRequest, message)
		return
	}

	questionBasketService := service.QuestionBasketService{}
	err := questionBasketService.UpdateQuestionToBasket(ctx.Request.Context(), request)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, nil)
}

func (tc *QuestionBasket) GetBasketQuestion(ctx *gin.Context) {
	var request dto.GetBasketQuestionReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Err(ctx, http.StatusBadRequest, message)
		return
	}

	questionBasketService := service.QuestionBasketService{}
	resp, err := questionBasketService.GetBasketQuestion(ctx.Request.Context(), request)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, resp)
}
