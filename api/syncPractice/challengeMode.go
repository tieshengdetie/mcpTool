package syncPractice

import (
	"dreamEbagCommand/api/syncPractice/dto"
	"dreamEbagCommand/constants"
	"dreamEbagCommand/service"
	"dreamEbagCommand/utils"
	"github.com/gin-gonic/gin"
	"net/http"
)

type IChallengeMode interface {
	EnterChallengeModeApi(ctx *gin.Context)    // 进入挑战模式
	EnterNewChallengeModeApi(ctx *gin.Context) // 进入挑战模式
}

type ChallengeMode struct {
	service service.IChallengeModeService
}

func NewChallengeMode(service service.IChallengeModeService) IChallengeMode {
	return &ChallengeMode{service: service}
}

// EnterChallengeModeApi
//
//	@Description: 进入挑战模式
//	@receiver c
//	@param ctx
func (c *ChallengeMode) EnterChallengeModeApi(ctx *gin.Context) {
	var req dto.ChallengeModeRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	if _, ok := constants.DifficultyLevels[req.DifficultyLevel]; !ok {
		utils.SyncErr(ctx, http.StatusBadRequest, "难度参数不正确")
		return
	}

	response, err := c.service.EnterChallengeMode(ctx.Request.Context(), req)
	if err != nil {
		utils.SyncErr(ctx, http.StatusInternalServerError, "进入挑战模式失败")
		return
	}

	utils.SyncSuccess(ctx, response)
}

// EnterNewChallengeModeApi
//
//	@Description: 进入挑战模式
//	@receiver c
//	@param ctx
func (c *ChallengeMode) EnterNewChallengeModeApi(ctx *gin.Context) {
	var req dto.ChallengeModeRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	if _, ok := constants.DifficultyLevels[req.DifficultyLevel]; !ok {
		utils.SyncErr(ctx, http.StatusBadRequest, "难度参数不正确")
		return
	}

	response, err := c.service.EnterNewChallengeMode(ctx.Request.Context(), req)
	if err != nil {
		utils.SyncErr(ctx, http.StatusInternalServerError, "进入挑战模式失败")
		return
	}

	utils.SyncSuccess(ctx, response)
}
