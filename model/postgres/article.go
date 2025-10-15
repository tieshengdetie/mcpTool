package postgres

import (
	"DreamSyncTool/model"
)

// Article 文章实体
// 表结构: id(主键), title, content, img_urls, create_time

type Article struct {
	ID         int             `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Title      string          `gorm:"column:title" json:"title"`
	Content    string          `gorm:"column:content" json:"content"`
	ImgUrls    []string        `gorm:"column:img_urls;type:jsonb" json:"img_urls"`
	CreateTime model.LocalTime `gorm:"column:create_time;type:timestamp with time zone" json:"create_time"`
}

// TableName 表名
func (a *Article) TableName() string {
	return "article"
}
