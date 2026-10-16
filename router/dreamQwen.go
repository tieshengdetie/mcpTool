package router

import (
	"DreamSyncTool/api/dreamQwen"

	"github.com/gin-gonic/gin"
)

func InitDreamQwenRouter(Router *gin.RouterGroup) {
	registerRouter := Router.Group("dreamQwen")
	newController := dreamQwen.NewDreamQwen()
	registerRouter.GET("getQuestionPreprocessData", newController.GetQuestionPreprocessData) // 获取试题篮题目
	registerRouter.POST("uploadFileToOssByStream", newController.UploadFileToOssByStream)    // 获取试题篮题目

}
