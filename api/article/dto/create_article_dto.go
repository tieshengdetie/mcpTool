package dto

// CreateArticleDto 创建文章请求参数
type CreateArticleDto struct {
	Title   string `json:"title" binding:"required,max=1000"`
	Content string `json:"content" binding:"required"`
}
