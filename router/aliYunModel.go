package router

import (
	"DreamSyncTool/api/aliYunModel"
	"github.com/gin-gonic/gin"
)

func InitAliYunModelRouter(Router *gin.RouterGroup) {

	registerRouter := Router.Group("aliYunModel")
	aliYunModelApi := aliYunModel.NewAliYunModel()
	registerRouter.GET("askQuestion", aliYunModelApi.AskQuestion)
	registerRouter.GET("askQuestionByStream", aliYunModelApi.AskQuestionByStream)
}
