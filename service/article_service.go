package service

import (
	"DreamSyncTool/global"
	"DreamSyncTool/model"
	"DreamSyncTool/model/postgres"
	"time"
)

// ArticleService 文章服务

type ArticleService struct{}

// NewArticleService 创建文章服务实例
func NewArticleService() *ArticleService {
	return &ArticleService{}
}

// SaveArticle 保存文章
func (s *ArticleService) SaveArticle(title, content string) (int, error) {
	// 创建文章实体
	article := postgres.Article{
		Title:      title,
		Content:    content,
		ImgUrls:    make([]string, 0), // 默认空数组
		CreateTime: model.LocalTime{Time: time.Now()},
	}

	// 保存到数据库
	result := global.PostDB.Create(&article)
	if result.Error != nil {
		return 0, result.Error
	}

	// 返回文章ID
	return article.ID, nil
}
