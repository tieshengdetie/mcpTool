package vo

import "time"

// Class 班级结构体
type Class struct {
	ClassID   string `json:"class_id"`
	ClassName string `json:"class_name"`
}

// Grade 结构体
type Grade struct {
	GradeID     string  `json:"grade_id"`
	GradeCode   string  `json:"grade_code"`
	GradeName   string  `json:"grade_name"`
	GradeNum    int     `json:"grade_num"`
	SectionCode string  `json:"section_code"`
	ClassList   []Class `json:"class_list"`
}

// 学校结构体
type School struct {
	SchoolID   string  `json:"school_id"`
	SchoolName string  `json:"school_name"`
	GradeList  []Grade `json:"grade_list"`
}

// TargetPracticeRes 定义了学生表现的数据结构
type TargetPracticeRes struct {
	StudentID             string  `json:"student_id"`              // 学生id
	StudentScoreRate      float64 `json:"student_score_rate"`      // 学生得分率
	SumQuestion           int     `json:"sum_question"`            // 总题目数
	HomeworkScoreRate     float64 `json:"homework_score_rate"`     // 作业得分率
	HomeworkQuestionCount int     `json:"homework_question_count"` // 作业题数
	ExamScore             float64 `json:"exam_score"`              // 最近一次考试总分
	Rank                  int     `json:"exam_rank"`               // 最近一次考试排名
	StudentName           string  `json:"student_name"`            // 学生姓名
	GradeName             string  `json:"grade_name"`              // 年级名称
	SexName               string  `json:"sex_name"`                // 性别名称
	ClassName             string  `json:"class_name"`              // 班级名称
}

// TargetPracticeByScoreRateRes 定义了学生表现的数据结构
type TargetPracticeByScoreRateRes struct {
	StudentID   string  `json:"student_id"`   // 学生id
	ScoreRate   float64 `json:"score_rate"`   // 得分率
	StudentName string  `json:"student_name"` // 学生姓名
	GradeName   string  `json:"grade_name"`   // 年级名称
	SexName     string  `json:"sex_name"`     // 性别名称
	ClassName   string  `json:"class_name"`   // 班级名称
}
type LayeredStudentListRes struct {
	StudentID   string  `json:"student_id"`   // 学生id
	ScoreRate   float64 `json:"score_rate"`   // 得分率
	StudentName string  `json:"student_name"` // 学生姓名
	GradeName   string  `json:"grade_name"`   // 年级名称
	SexName     string  `json:"sex_name"`     // 性别名称
	ClassName   string  `json:"class_name"`   // 班级名称
}

// PersonalizedDataRes 结构体来包含各个层次的学生信息
type PersonalizedDataRes struct {
	Students []LayeredStudentListRes `json:"students"` // 原始排序的学生列表
	//ALayer         []LayeredStudentListRes `json:"a_layer"`          // A层学生列表
	//BLayer         []LayeredStudentListRes `json:"b_layer"`          // B层学生列表
	//CLayer         []LayeredStudentListRes `json:"c_layer"`          // C层学生列表
	//CLayerAccuracy float32                 `json:"c_layer_accuracy"` // 分层C准确度
	//BLayerAccuracy float32                 `json:"b_layer_accuracy"` // 分层B准确度
	//TaskSource     string                  `json:"task_source"`      // 任务来源
}
type TieredInfoRes struct {
	ClassID        int64   `json:"class_id"`
	SchoolID       int64   `json:"school_id"`
	TeacherID      int64   `json:"teacher_id"`
	CLayerAccuracy float32 `json:"c_layer_accuracy"`
	BLayerAccuracy float32 `json:"b_layer_accuracy"`
	TaskSource     string  `json:"task_source"`
}
type TaskRankingResponse struct {
	TaskSource string           `json:"task_from"`
	Rankings   []TaskRankingRes `json:"rankings"`
}
type StudentsResponse struct {
	TaskSource string               `json:"task_source"`
	Students   []MinimalStudentInfo `json:"students"`
	AStudents  []MinimalStudentInfo `json:"a_students"`
	BStudents  []MinimalStudentInfo `json:"b_students"`
	CStudents  []MinimalStudentInfo `json:"c_students"`
	ALayerID   int64                `json:"a_layer_id"`
	BLayerID   int64                `json:"b_layer_id"`
	CLayerID   int64                `json:"c_layer_id"`
}

type MinimalStudentInfo struct {
	StudentID   string `json:"student_id"`
	StudentName string `json:"student_name"`
	GradeName   string `json:"grade_name"`
	SexName     string `json:"sex_name"`
	ClassName   string `json:"class_name"`
}
type TaskRankingRes struct {
	StudentID   string  `json:"student_id"` // 学生id
	TotalScore  float64 `json:"total_score"`
	StudentName string  `json:"student_name"` // 学生姓名
	GradeName   string  `json:"grade_name"`   // 年级名称
	SexName     string  `json:"sex_name"`     // 性别名称
	ClassName   string  `json:"class_name"`   // 班级名称
}

// TaskRankingDataRes  结构体来包含各个层次的学生信息
type TaskRankingDataRes struct {
	Students []TaskRankingRes `json:"students"` // 原始排序的学生列表
	//ALayer         []TaskRankingRes `json:"a_layer"`          // A层学生列表
	//BLayer         []TaskRankingRes `json:"b_layer"`          // B层学生列表
	//CLayer         []TaskRankingRes `json:"c_layer"`          // C层学生列表
	//CLayerAccuracy float32          `json:"c_layer_accuracy"` // 分层C准确度
	//BLayerAccuracy float32          `json:"b_layer_accuracy"` // 分层B准确度
	//TaskSource     string           `json:"task_source"`      // 任务来源
}

type StudentTaskStatisticsRes struct {
	TaskID          string `json:"task_id"`
	TaskDate        string `json:"task_date"`
	SubjectID       int    `json:"subject_id"`
	TaskName        string `json:"task_name"`
	QuestionCount   int    `json:"question_count"`
	KnowledgeCount  int    `json:"knowledge_count"`
	TaskPersonCount int    `json:"task_person_count"`
}

type KnowledgeTreeResp struct {
	Id            int                 `json:"id"`
	Name          string              `json:"name"`
	Children      []KnowledgeTreeResp `json:"children"`
	PersonalRate  float32             `json:"personal_rate"`
	PersonalCount int                 `json:"personal_count"`
	ClassRate     float32             `json:"class_rate"`
	ClassCount    int                 `json:"class_count"`
	GradeRate     float32             `json:"grade_rate"`
	GradeCount    int                 `json:"grade_count"`
	TaskInfo      []TaskInfo          `json:"task_info"`
}

// KnowledgeTree 转换成新的知识点树
type KnowledgeTree struct {
	Id       int             `json:"id"`   // 知识点ID
	Name     string          `json:"name"` // 知识点名称
	Children []KnowledgeTree `json:"children"`
	ScoreInfo
	TaskInfo []TaskInfo `json:"task_info"`

	RecordNum   []int         `json:"record_num"`   // 学生答题记录数，下标对应得分率，0->[0%,10%)
	TrainRecord []TrainRecord `json:"train_record"` // 学生训练详情
	StudentRate []StudentRate `json:"student_rate"` // 单个学生详情
}

type TaskInfo struct {
	TaskFrom int `json:"task_from"`
	ScoreInfo
}

// KnowledgeRate 处理好的知识点数据，和
type KnowledgeRate struct {
	KnowledgeID int
	ScoreInfo
	TaskInfo map[int]ScoreInfo // task_type->

	RecordNum   []int                  // 学生答题记录数，下标对应得分率，0->[0%,10%)
	TrainRecord map[string]TrainRecord // 练习记录，task_id->

	StudentRate map[string]StudentRate // 单个学生得分率情况，student_id->
}

type ScoreRate struct {
	KnowledgeID int
	TaskType    int
	Rate        float64
	Count       int
	TrainTime   string
	StudentID   string
	TaskID      string
	TaskName    string
}

type KnowledgeRecordRes struct {
	StudentSituation []int         `json:"student_situation"`
	TrainRecord      []TrainRecord `json:"train_record"`
}

type TrainRecord struct {
	TaskID      string      `json:"task_id"`
	TaskName    string      `json:"task_name"`
	TaskFrom    int         `json:"task_from"`
	TrainTime   string      `json:"train_time"`
	Rate        float64     `json:"rate"`
	Count       int         `json:"count"`
	AnswerCount int         `json:"-"`                      // 作答次数，用于计算得分率
	CompareRate CompareRate `json:"compare_rate,omitempty"` // 对比信息
}

type CompareRate struct {
	Rate        float64 `json:"rate"`
	Count       int     `json:"count"`
	AnswerCount int     `json:"-"` // 作答次数，用于计算得分率
}

type StudentRate struct {
	StudentID     string  `json:"student_id"`
	StudentName   string  `json:"student_name"`
	Rate          float64 `json:"rate"`
	QuestionCount int     `json:"count"` // 题目数量，去掉重复作答的数量
	AnswerCount   int     `json:"-"`     // 作答次数，用于计算得分率
}

type ScoreInfo struct {
	PersonalRate        float64 `json:"personal_rate"`
	PersonalCount       int     `json:"personal_count"`
	ClassRate           float64 `json:"class_rate"`
	ClassCount          int     `json:"class_count"`
	GradeRate           float64 `json:"grade_rate"`
	GradeCount          int     `json:"grade_count"`
	PersonalAnswerCount int     `json:"-"` // 个人作答次数，用于计算得分率
	ClassAnswerCount    int     `json:"-"` // 班级作答次数，用于计算得分率
	GradeAnswerCount    int     `json:"-"` // 年级作答次数，用于计算得分率
}

type KnowledgePracticeResp struct {
	KnowledgePractice KnowledgePractice `json:"knowledge_practice"`
	TargetPractice    TargetPractice    `json:"target_practice"`
}

type KnowledgePractice struct {
	PracticeCount  int `json:"practice_count"`
	AdvantageCount int `json:"advantage_count"`
	WeakCount      int `json:"weak_count"`
}

type TargetPractice struct {
	PracticeTotal int     `json:"practice_total"`
	CompleteCount int     `json:"complete_count"`
	CompleteRate  float64 `json:"complete_rate"`
}

type LearningSituationResp struct {
	TargetCount  int `json:"target_count"`
	TaskCount    int `json:"task_count"`
	CorrectCount int `json:"correct_count"`
}

// ApiResponse 整体 API 响应结构
type ApiResponse struct {
	Code int       `json:"code"`
	Data DataField `json:"data"`
	Msg  string    `json:"msg"`
}

// DataField 包含分页和学生信息列表
type DataField struct {
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
	Total    int              `json:"total"`
	List     []GetStudentInfo `json:"list"`
}

// GetStudentInfo 学生信息
type GetStudentInfo struct {
	StudentID     string    `json:"student_id"`
	StudentIDCode string    `json:"student_id_code"`
	StudentName   string    `json:"student_name"`
	SexCode       string    `json:"sex_code"`
	SexName       string    `json:"sex_name"`
	CardNumber    string    `json:"card_number"`
	Phone         string    `json:"phone"`
	Avatar        string    `json:"avatar"`
	TeachInfo     TeachInfo `json:"teach_info"`
}

// TeachInfo 教学信息
type TeachInfo struct {
	ClassID    string `json:"class_id"`
	ClassName  string `json:"class_name"`
	GradeID    string `json:"grade_id"`
	GradeCode  string `json:"grade_code"`
	GradeName  string `json:"grade_name"`
	GradeNum   int    `json:"grade_num"`
	SchoolID   string `json:"school_id"`
	SchoolName string `json:"school_name"`
}
type SubjectScore struct {
	SubjectID           int     `json:"subject_id"`
	AvgScore            float64 `json:"avg_score,omitempty"`
	TotalScore          float64 `json:"total_score,omitempty"`
	MaxScore            float64 `json:"max_score,omitempty"`
	AvgFullScore        float64 `json:"avg_full_score,omitempty"`         // 每次任务的平均满分
	AvgScoreRate        float64 `json:"avg_score_rate,omitempty"`         // 平均得分率
	RecentExamScore     float64 `json:"recent_exam_score,omitempty"`      // 最近一次考试得分
	AvgScoreRank        int     `json:"avg_score_rank,omitempty"`         // 平均得分排名
	MaxScoreRank        int     `json:"max_score_rank,omitempty"`         // 最高得分排名
	RecentExamScoreRank int     `json:"recent_exam_score_rank,omitempty"` // 最近一次考试得分排名
	TotalRank           int     `json:"total_rank,omitempty"`             // 添加此字段以记录排名
	QuestionScoreRate   float64 `json:"question_score_rate,omitempty"`    // 学生得分率
	SumQuestion         int     `json:"sum_question,omitempty"`           // 总题目数
}

type ExamTotalScore struct {
	AvgScore          float64 `json:"avg_score,omitempty"`
	MaxScore          float64 `json:"max_score,omitempty"`
	RecentTotal       float64 `json:"recent_total,omitempty"`
	TotalFullScore    float64 `json:"total_full_score"`              // 考试各科加起来的总满分
	TotalScoreRate    float64 `json:"total_score_rate"`              // 考试总分的得分率
	TotalRank         int     `json:"total_rank,omitempty"`          // 总得分排名
	AvgScoreRank      int     `json:"avg_score_rank,omitempty"`      // 平均得分排名
	MaxScoreRank      int     `json:"max_score_rank,omitempty"`      // 最高得分排名
	RecentScoreRank   int     `json:"recent_score_rank,omitempty"`   // 最近一次考试得分排名
	QuestionScoreRate float64 `json:"question_score_rate,omitempty"` // 学生得分率
	SumQuestion       int     `json:"sum_question,omitempty"`        // 总题目数
}

type GradeAvgScore struct {
	SubjectID    int     `json:"subject_id"`
	GradeAvgRate float64 `json:"grade_avg_rate"` // 年级平均得分率
}

type PersonalizedStudentDetailsRes struct {
	SubjectScores  []SubjectScore `json:"subject_scores"`
	ExamTotalScore ExamTotalScore `json:"exam_total_score"`
}

type GradeAndStudentAvgScoresResponse struct {
	GradeAvgScores []GradeAvgScore `json:"grade_avg_scores"`
	SubjectScores  []SubjectScore  `json:"subject_scores"`
}

// ExamResult 包含每次考试的详细信息
type ExamResult struct {
	TaskID        string               `json:"task_id"`
	TaskName      string               `json:"task_name"`
	CreateAt      time.Time            `json:"create_at"`
	TotalScore    ExamTotalScore       `json:"total_score"`
	SubjectScores map[int]SubjectScore `json:"subject_scores"`
}

// StudentExamDetailsResponse 最终返回结构体
type StudentExamDetailsResponse struct {
	Exams       []ExamResult `json:"exams"`
	SubjectList []int        `json:"subject_list"`
}
