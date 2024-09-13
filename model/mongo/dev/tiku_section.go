package dev

import "dreamEbagCommand/model/base"

//BOSN解析包

// TikuSection 任务
type TikuSection struct {
	base.BaseMongo
}

// NewTikuSection 构造函数
func NewTikuSection() *TikuSection {
	TikuSectionModel := new(TikuSection)
	TikuSectionModel.Conn = "default"
	TikuSectionModel.DbName = "tiku"
	TikuSectionModel.ColName = "section"
	TikuSectionModel.PK = "id"
	TikuSectionModel.Initialize()
	return TikuSectionModel
}
