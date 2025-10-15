package dto

type AskQuestionReq struct {
	Question string `form:"question"`
	Type     int64  `form:"type"`
}
type PayReq struct{}

type CallBackReq struct{}

type OrCodePayReq struct{}

// 定义子问题信息结构体
type SubQuestionInfo struct {
	// 根据需要填充字段
}

// 定义问题信息结构体
type QuestionInfo struct {
	CompletedAt     int               `json:"completed_at" form:"completed_at"`
	ResponseURL     []string          `json:"response_url" form:"response_url"`
	QuestionID      int64             `json:"question_id" form:"question_id"`
	QuestionStruct  int               `json:"question_struct" form:"question_struct"`
	QuestionType    int               `json:"question_type" form:"question_type"`
	ResourceID      int64             `json:"resource_id" form:"resource_id"`
	Response        string            `json:"response" form:"response"`
	Score           int               `json:"score" form:"score"`
	StudentID       int64             `json:"student_id" form:"student_id"`
	StudentName     string            `json:"student_name" form:"student_name"`
	SubQuestionInfo []SubQuestionInfo `json:"sub_question_info" form:"sub_question_info"`
}

// 定义主数据结构体
type GetDataReq struct {
	ClassID      int64          `json:"class_id" form:"class_id"`
	IsRetrain    int            `json:"is_retrain" form:"is_retrain"`
	ResourceID   int64          `json:"resource_id" form:"resource_id"`
	SchoolID     int64          `json:"school_id" form:"school_id"`
	StudentID    int64          `json:"student_id" form:"student_id"`
	TaskID       int64          `json:"task_id" form:"task_id"`
	QuestionInfo []QuestionInfo `json:"question_info" form:"question_info"`
}

type TestGetReq struct {
	ClassID int64  `json:"class_id" form:"class_id"`
	TaskID  int64  `json:"task_id" form:"task_id"`
	Desc    string `json:"desc" form:"desc"`
}

type TestDifyWorkFlowReq struct {
	QuestionId string `json:"question_id"`
}
