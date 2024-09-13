package dto

type InsertQuestionToBasketReq struct {
	UserID      string  `json:"user_id" binding:"required"`
	Stage       int64   `json:"stage" binding:"required"`
	SubjectID   int64   `json:"subject_id" binding:"required"`
	QuestionIDs []int64 `json:"question_ids"`
}

type UpdateQuestionToBasketReq struct {
	UserID      string  `json:"user_id" binding:"required"`
	Stage       int64   `json:"stage" binding:"required"`
	SubjectID   int64   `json:"subject_id" binding:"required"`
	QuestionIDs []int64 `json:"question_ids"`
}

type GetBasketQuestionReq struct {
	UserID    string `json:"user_id" form:"user_id" binding:"required"`
	Stage     int64  `json:"stage" form:"stage" binding:"required"`
	SubjectID int64  `json:"subject_id" form:"subject_id" binding:"required"`
}
