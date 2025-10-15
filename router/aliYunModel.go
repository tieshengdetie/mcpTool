package router

import (
	"DreamSyncTool/api/aliYunModel"
	"DreamSyncTool/middleware"
	"github.com/gin-gonic/gin"
)

func InitAliYunModelRouter(Router *gin.RouterGroup) {

	registerRouter := Router.Group("aliYunModel")
	aliYunModelApi := aliYunModel.NewAliYunModel()
	registerRouter.GET("askQuestion", aliYunModelApi.AskQuestion)
	registerRouter.GET("askQuestionByStream", aliYunModelApi.AskQuestionByStream)
	registerRouter.GET("pagePay", aliYunModelApi.PagePay)
	registerRouter.GET("qrCodePay", aliYunModelApi.QrCodePay)
	registerRouter.GET("returnUrl", aliYunModelApi.ReturnUrl)
	registerRouter.POST("callBack", aliYunModelApi.CallBack)

	registerRouter.POST("generateDecryptKey", aliYunModelApi.GenerateDecryptKey)
	registerRouter.POST("login", aliYunModelApi.Login)
	registerRouter.POST("getData", middleware.DecryptParam(), aliYunModelApi.GetData)
	registerRouter.GET("testGet", middleware.DecryptParam(), aliYunModelApi.TestGet)

	registerRouter.POST("testLlmWorkFlow", aliYunModelApi.TestLlmWorkFlow)
}
