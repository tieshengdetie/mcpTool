package dto

type AskQuestionReq struct {
	Question string `form:"question"`
	Type     int64  `form:"type"`
}
type PayReq struct{}

type CallBackReq struct{}

type OrCodePayReq struct{}
