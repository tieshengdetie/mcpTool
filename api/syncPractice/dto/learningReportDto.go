package dto

import "github.com/shopspring/decimal"

type UpdateQuestionRequest struct {
	QuestionID     string          `json:"question_id" binding:"required"`
	RecordID       int64           `json:"record_id" binding:"required"`
	Level          string          `json:"level"`
	Sequence       int64           `json:"sequence"`
	Structure      string          `json:"structure"`
	Type           string          `json:"type"`
	KnowledgePoint string          `json:"knowledge_point"`
	Score          decimal.Decimal `json:"score"`
	TotalScore     decimal.Decimal `json:"total_score"`
	ResponseTime   int64           `json:"response_time"`
}

type GenerateLearningReportRequest struct {
	RecordID  int64                  `json:"record_id" binding:"required"`
	Questions []AnsweredQuestionInfo `json:"questions"` // 题目作答信息列表
}

type AnsweredQuestionInfo struct {
	ID                 string            `json:"id"`                   // 题目ID
	AnswerStatus       int64             `json:"answer_status"`        // 答题状态 (1,2,3)
	ResponseTime       int64             `json:"response_time"`        // 作答时长
	Answer             []string          `json:"answer"`               // 用户答案
	OptionAnswerStatus []int64           `json:"option_answer_status"` // 选项答案状态(1,2)
	SmallQuestions     []SubQuestionInfo `json:"small_questions"`      // 小题列表
}

type SubQuestionInfo struct {
	ID                 string   `json:"id"`                   // 题目ID
	AnswerStatus       int64    `json:"answer_status"`        // 答题状态 (1,2,3)
	ResponseTime       int64    `json:"response_time"`        // 作答时长
	Answer             []string `json:"answer"`               // 用户答案
	OptionAnswerStatus []int64  `json:"option_answer_status"` // 选项答案状态(1,2)
}
