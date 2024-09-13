package vo

import "go.mongodb.org/mongo-driver/bson"

type AnsweredQuestionSimpleInfo struct {
	ID                 string   `json:"id"`                       // 题目ID
	AnswerStatus       int64    `json:"answer_status"`            // 答题状态 (0,1,2)
	StudentAnswer      []string `json:"student_answer,omitempty"` // 用户答案
	Level              string   `json:"level,omitempty"`          // 题目难度
	ResponseTime       int64    `json:"response_time"`            // 作答时长
	CorrectRate        float32  `json:"correct_rate,omitempty"`   // 作答正确率
	OptionAnswerStatus []int64  `json:"option_answer_status"`     // 选项答案状态
	OtherInfo          bson.M   `json:"other_info"`               // 题目信息列表
}

type WeakKnowledgePoint struct {
	KnowledgePointName string  `json:"knowledge_point_name"`
	MasteryPercentage  float32 `json:"mastery_percentage"`
}

type LearningReportResponse struct {
	RecordID                int64                        `json:"record_id"`
	CorrectRate             float32                      `json:"correct_rate"`
	TotalQuestions          int64                        `json:"total_questions"`
	CorrectAnswers          int64                        `json:"correct_answers"`
	KnowledgePointsMastered int64                        `json:"knowledge_points_mastered"`
	StudyDuration           int64                        `json:"study_duration"`
	WeakKnowledgePoints     []WeakKnowledgePoint         `json:"weak_knowledge_points"`
	QuestionDetails         []AnsweredQuestionSimpleInfo `json:"question_details"`
}
