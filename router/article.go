package router

import (
	"DreamSyncTool/api/article"

	"github.com/gin-gonic/gin"
)

// InitArticleRouter 初始化文章相关路由
func InitArticleRouter(Router *gin.RouterGroup) {
	articleRouter := Router.Group("article")
	// 不需要登录的接口
	newArticle := article.NewArticle()
	articleRouter.POST("save", newArticle.SaveArticleApi) // 保存文章

	// 需要登录的接口可以添加中间件
	//articleRouter.POST("save", middleware.AuthMiddleWare(), newArticle.SaveArticleApi)
}
