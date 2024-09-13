package vo

import (
	"dreamEbagCommand/model/sync_model"
	"go.mongodb.org/mongo-driver/bson"
)

type KnowledgePointQuestions struct {
	KnowledgePointID      int64   `json:"knowledge_point_id"`     // 知识点ID
	KnowledgePointName    string  `json:"knowledge_point_name"`   // 知识点名称
	TotalQuestions        int64   `json:"total_questions"`        // 总题数
	BasicQuestions        int64   `json:"basic_questions"`        // 基础题数量
	IntermediateQuestions int64   `json:"intermediate_questions"` // 中级题数量
	AdvancedQuestions     int64   `json:"advanced_questions"`     // 高级题数量
	CorrectRate           float32 `json:"correct_rate"`           // 基础题数量
	IsPracticed           int64   `json:"is_practiced"`           // 中级题数量
	IsChallenged          int64   `json:"is_challenged"`          // 高级题数量
	RecordID              int64   `json:"record_id"`              // 记录id
}

type SubChapterWithQuestions struct {
	ID              int64                     `json:"id"`               // 子章节ID
	Name            string                    `json:"name"`             // 子章节名称
	KnowledgePoints []KnowledgePointQuestions `json:"knowledge_points"` // 知识点列表
}

type ChapterWithQuestions struct {
	ID       int64                     `json:"id"`       // 章节ID
	Name     string                    `json:"name"`     // 章节名称
	Children []SubChapterWithQuestions `json:"children"` // 子章节列表
}

type QuestionInfo struct {
	ID       string `json:"id"`       // 题目ID
	Level    string `json:"level"`    // 题目难度等级
	Sequence int64  `json:"sequence"` // 题目顺序
}
type PracticeRecords struct {
	Record    *sync_model.SyncPracticeRecordsEntity `json:"record"`    // 练习记录
	Questions []QuestionInfo                        `json:"questions"` // 题目信息列表
}

type GetSinglePracticeRecordResponse struct {
	Record    *sync_model.SyncPracticeRecordsEntity `json:"record"`    // 练习记录
	Questions []bson.M                              `json:"questions"` // 题目信息列表
}
type PracticeRecordsResponse struct {
	Records        interface{} `json:"records"`
	LatestRecordID int64       `json:"latest_record_id"`
}
