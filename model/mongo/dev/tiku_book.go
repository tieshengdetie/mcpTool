package dev

import "dreamEbagCommand/model/base"

//BOSN解析包

// TikuBook 任务
type TikuBook struct {
	base.BaseMongo
}

// @title       GetNextID
// @description 获取下一个ID
// @auth        zzw
// @param       courseId   int64    "课程Id"
// @return      返回参数名   参数类型    "解释"
// @return      返回参数名   参数类型    "解释"
func (TikuBook *TikuBook) GetNextID(courseId int64) int64 {
	maxID := TikuBook.GetMaxID()
	var nextID int64
	if maxID != 0 {
		nextID = maxID + 1000
	} else {
		//低位
		nextID = courseId + 1*100 + 1000
	}
	return nextID
}

// NewTikuBook 构造函数
func NewTikuBook() *TikuBook {
	TikuBookModel := new(TikuBook)
	TikuBookModel.Conn = "default"
	TikuBookModel.DbName = "tiku"
	TikuBookModel.ColName = "book"
	TikuBookModel.PK = "id"
	//TikuBookModel.BaseMongo.GetNextID = TikuBookModel.GetNextID
	TikuBookModel.Initialize()
	return TikuBookModel
}
