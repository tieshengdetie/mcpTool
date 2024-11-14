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
	registerRouter.GET("pagePay", aliYunModelApi.PagePay)
	registerRouter.GET("qrCodePay", aliYunModelApi.QrCodePay)
	registerRouter.GET("returnUrl", aliYunModelApi.ReturnUrl)
	registerRouter.POST("callBack", aliYunModelApi.CallBack)
}
