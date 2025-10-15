package article

import (
	"DreamSyncTool/api/article/dto"
	"DreamSyncTool/api/article/vo"
	"DreamSyncTool/service"
	"DreamSyncTool/utils"

	"github.com/gin-gonic/gin"
)

// Article 文章控制器

type Article struct{}

// NewArticle 创建文章控制器实例
func NewArticle() *Article {
	return &Article{}
}

// SaveArticleApi 保存文章接口
func (a *Article) SaveArticleApi(ctx *gin.Context) {
	var createArticleDto dto.CreateArticleDto
	if err := ctx.ShouldBindJSON(&createArticleDto); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	// 创建文章服务
	articleService := service.NewArticleService()

	// 调用服务层保存文章
	id, err := articleService.SaveArticle(createArticleDto.Title, createArticleDto.Content)
	if err != nil {
		utils.Fail(ctx, "保存文章失败: "+err.Error())
		return
	}

	// 返回成功响应
	result := vo.CreateArticleVo{
		ID: id,
	}
	utils.Success(ctx, result)
}
