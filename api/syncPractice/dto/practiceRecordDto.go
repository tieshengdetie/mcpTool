package dto

// CreatePracticeRecordRequest represents the request payload for creating a new practice record
type CreatePracticeRecordRequest struct {
	UserID                string     `json:"user_id" binding:"required"`              // 用户ID
	TextbookID            int64      `json:"textbook_id" binding:"required"`          // 教材ID
	ChapterID             int64      `json:"chapter_id" binding:"required"`           // 章节ID
	SubjectID             int64      `json:"subject_id" binding:"required"`           // 科目ID
	CorrectRate           float32    `json:"correct_rate"`                            // 正确率
	TotalQuestions        int64      `json:"total_questions"`                         // 总题数
	BasicQuestions        int64      `json:"basic_questions"`                         // 基础题数量
	IntermediateQuestions int64      `json:"intermediate_questions"`                  // 中级题数量
	AdvancedQuestions     int64      `json:"advanced_questions"`                      // 高级题数量
	IsPracticed           int64      `json:"is_practiced"`                            // 是否已练习
	IsChallenged          int64      `json:"is_challenged"`                           // 是否已挑战
	SubchapterID          int64      `json:"subchapter_id" binding:"required"`        // 子章节ID
	KnowledgePointID      int64      `json:"knowledge_point_id" binding:"required"`   // 知识点ID
	ChapterName           string     `json:"chapter_name" binding:"required"`         // 章节名称
	SubchapterName        string     `json:"subchapter_name" binding:"required"`      // 子章节名称
	KnowledgePointName    string     `json:"knowledge_point_name" binding:"required"` // 知识点名称
	Questions             []Question `json:"questions"`                               // 题目列表
}

// GetExistingPracticeRecordRequest represents the request payload for getting a single practice record
type GetExistingPracticeRecordRequest struct {
	UserID           string `json:"user_id" binding:"required"`            // 用户ID
	TextbookID       int64  `json:"textbook_id"`                           // 教材ID
	ChapterID        int64  `json:"chapter_id" binding:"required"`         // 章节ID
	SubjectID        int64  `json:"subject_id" binding:"required"`         // 科目ID
	SubchapterID     int64  `json:"subchapter_id" binding:"required"`      // 子章节ID
	KnowledgePointID int64  `json:"knowledge_point_id" binding:"required"` // 知识点ID
}

// GetSinglePracticeRecordRequest represents the request payload for getting a single practice record
type GetSinglePracticeRecordRequest struct {
	RecordID int64 `json:"record_id" binding:"required"`
}

// Edition represents the details of a textbook edition.
type Edition struct {
	ID   int64  `json:"id"`   // 教材版本ID
	Name string `json:"name"` // 教材版本名称
}

// KnowledgePoint represents individual knowledge points with an ID and name.
type KnowledgePoint struct {
	ID        int64      `json:"id"`        // 知识点ID
	Name      string     `json:"name"`      // 知识点名称
	Questions []Question `json:"questions"` // 题目列表
}

// SubChapter represents subchapters, now including a list of knowledge points.
type SubChapter struct {
	ID              int64            `json:"id"`               // 子章节ID
	Name            string           `json:"name"`             // 子章节名称
	KnowledgePoints []KnowledgePoint `json:"knowledge_points"` // 知识点列表
}

// Chapter represents chapters that contain subchapters.
type Chapter struct {
	ID       int64        `json:"id"`       // 章节ID
	Name     string       `json:"name"`     // 章节名称
	Children []SubChapter `json:"children"` // 子章节列表
}

// CreatePracticeRecordsRequest is the root structure for creating practice records, containing UserID, SubjectID, BookID, and Chapters.
type CreatePracticeRecordsRequest struct {
	UserID    string    `json:"user_id" binding:"required"`    // 用户ID
	SubjectID int64     `json:"subject_id" binding:"required"` // 科目ID
	BookID    int64     `json:"book_id" binding:"required"`    // 教材ID
	Children  []Chapter `json:"children"`                      // 章节列表
}

// GetPracticeRecordsRequest represents the request payload for getting practice records.
type GetPracticeRecordsRequest struct {
	UserID    string `json:"user_id"`    // 用户ID
	SubjectID int64  `json:"subject_id"` // 科目ID
}

type Question struct {
	QuestionID string `json:"id"`    // 题目ID
	Level      string `json:"level"` // 题目难度等级
}

// NewQuestion represents individual questions with an ID and difficulty level.
type NewQuestion struct {
	ID    string `json:"id"`    // 题目ID
	Level string `json:"level"` // 题目难度等级
}

// NewKnowledgePoint represents individual knowledge points with an ID, name, list of questions, and status.
type NewKnowledgePoint struct {
	ID        int64         `json:"id"`        // 知识点ID
	Name      string        `json:"name"`      // 知识点名称
	Questions []NewQuestion `json:"questions"` // 题目列表
	Status    int           `json:"status"`    // 状态
}

// NewSubChapter represents subchapters that can contain a list of knowledge points or nested subchapters.
type NewSubChapter struct {
	ID              int64               `json:"id"`               // 子章节ID
	Name            string              `json:"name"`             // 子章节名称
	KnowledgePoints []NewKnowledgePoint `json:"knowledge_points"` // 知识点列表
	Children        []NewSubChapter     `json:"children"`         // 子章节列表
}

// CreateNewPracticeRecordsRequest is the root structure for creating practice records, containing UserID, SubjectID, BookID, and Chapters.
type CreateNewPracticeRecordsRequest struct {
	UserID    string          `json:"user_id" binding:"required"`    // 用户ID
	SubjectID int64           `json:"subject_id" binding:"required"` // 科目ID
	BookID    int64           `json:"book_id" binding:"required"`    // 教材ID
	Children  []NewSubChapter `json:"children"`                      // 章节列表
}

// GetNewPracticeRecordsRequest represents the request payload for getting practice records.
type GetNewPracticeRecordsRequest struct {
	UserID    string `json:"user_id"`    // 用户ID
	SubjectID int64  `json:"subject_id"` // 科目ID
}
