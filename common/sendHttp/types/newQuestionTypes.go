package types

import "go.mongodb.org/mongo-driver/bson"

type NewQuestionStruct struct {
	Code int          `json:"code"`
	Data QuestionData `json:"data"`
	Msg  string       `json:"msg"`
}

type NewKeypoint struct {
	Name string `json:"name"`
	ID   int64  `json:"id"`
}

type Section struct {
	Name string `json:"name"`
	ID   int    `json:"id"`
}

type Accessory struct {
	Type    int      `json:"type"`
	Options []string `json:"options"`
}

type QuestionList struct {
	ID                 int64         `json:"id"`
	ReviewState        int           `json:"review_state"`
	ReviewerID         int           `json:"reviewer_id"`
	ReviewTime         int           `json:"review_time"`
	Content            string        `json:"content"`
	CategoryName       string        `json:"category_name"`
	Category           int           `json:"category"`
	QuestionType       string        `json:"question_type"`
	Type               int           `json:"type"`
	Grade              int           `json:"grade"`
	Stage              int           `json:"stage"`
	Year               string        `json:"year"`
	Subject            int           `json:"subject"`
	CourseID           int           `json:"course_id"`
	Difficulty         int           `json:"difficulty"`
	Region             interface{}   `json:"region"`
	ExamType           []int64       `json:"exam_type"`
	Analysis           string        `json:"analysis"`
	Keypoint           []NewKeypoint `json:"keypoint"`
	Section            []Section     `json:"section"`
	Testpoint          []interface{} `json:"testpoint"`
	Ability            []interface{} `json:"ability"`
	CoreCompetencies   []interface{} `json:"core_competencies"`
	Mentality          []interface{} `json:"mentality"`
	SolutionMethods    []interface{} `json:"solution_methods"`
	QualityAnalysis    []interface{} `json:"quality_analysis"`
	Subproblem         interface{}   `json:"subproblem"`
	CorrectAnswer      []string      `json:"correct_answer"`
	AnswerOrder        int           `json:"answer_order"`
	QuestionAppendInfo string        `json:"question_append_info"`
	Accessory          []Accessory   `json:"accessory"`
	CreatedAt          int           `json:"created_at"`
	UpdatedAt          int           `json:"updated_at"`
	Source             int           `json:"source"`
	DeleteTime         int           `json:"delete_time"`
	QuestionStructure  int           `json:"question_structure"`
}

type QuestionData struct {
	List []QuestionList `json:"list"`
}

// GetCatalogResp 用于表示获取章节信息的响应
type GetCatalogResp struct {
	Code int           `json:"code"`
	Data []CatalogData `json:"data"`
	Msg  string        `json:"msg"`
}

// CatalogData 表示章节信息的数据结构
type CatalogData struct {
	Data     CatalogItem   `json:"data"`
	Children []CatalogData `json:"children"`
}

// CatalogItem 表示具体的章节条目
type CatalogItem struct {
	ID                int `json:"id"`
	TextbookCatalogID int `json:"textbook_catalog_id"`
	TextbookID        int `json:"textbook_id"`
	ParentID          int `json:"parent_id"`
	//UpdateTime        time.Time `json:"update_time"`
	//CreateTime        time.Time `json:"create_time"`
	Name            string `json:"name"`
	Type            string `json:"type"` // REAL or VIRTUAL
	Ordinal         int    `json:"ordinal"`
	KnowledgePoints []bson.M
}
type KeyPoint struct {
	Name string `json:"name"`
	ID   int64  `json:"id"`
}

type KeyPointResponse struct {
	Code int        `json:"code"`
	Data []KeyPoint `json:"data"`
	Msg  string     `json:"msg"`
}
