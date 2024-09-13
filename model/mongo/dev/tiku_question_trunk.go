package dev

import (
	"dreamEbagCommand/model/base"
)

type QuestionTrunk struct {
	base.BaseMongo
}

func NewQuestionTrunk() *QuestionTrunk {
	model := new(QuestionTrunk)
	model.Conn = "default"
	model.DbName = "tiku"
	model.ColName = "question_trunk"
	model.PK = "id"
	model.Initialize()
	return model
}
