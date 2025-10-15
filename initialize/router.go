package initialize

import (
	"DreamSyncTool/middleware"
	"DreamSyncTool/router"
	"github.com/gin-gonic/gin"
)

func Routers() *gin.Engine {
	Router := gin.Default()
	// 注册中间件
	Router.Use(
		middleware.CorsMiddleWare(),    // 跨域的
		middleware.LoggerMiddleWare(),  // 日志
		middleware.RecoverMiddleWare(), // 异常的
	)
	//// 配置全局路径
	ApiGroup := Router.Group("/api/v1")
	//// 注册路由
	//router.InitAccountRouter(ApiGroup)        // 账号中心
	//router.InitSyncPracticeRouter(ApiGroup)   // 同步天天练
	//router.InitTargetPracticeRouter(ApiGroup) // 靶向练习
	//router.InitTaskCenterRouter(ApiGroup)     //任务中心
	//router.InitQuestionBasketRouter(ApiGroup) // 试题篮
	//router.InitAliYunModelRouter(ApiGroup) // 阿里云模型
	router.InitDreamQwenRouter(ApiGroup)
	router.InitArticleRouter(ApiGroup) // 文章管理
	return Router
}
