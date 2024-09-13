package vo

import (
	"dreamEbagCommand/common/sendHttp/types"
	"time"
)

// SubjectSituationResp  学科学情返回结构体
type SubjectSituationResp struct {
	AccuracyRate      float64 `json:"correct_rate"`       //练习正确率
	QuestionTotal     int     `json:"question_total"`     //题目总数
	WrongTotal        int     `json:"wrong_total"`        //错题总数
	HomeWorkTimes     int     `json:"home_work_times"`    //作业次数
	SubmitRate        float64 `json:"submit_rate"`        //提交率
	TakeTime          string  `json:"take_time"`          //作业耗时
	EdgeKnowledge     int     `json:"edge_knowledge"`     //优势知识点
	WeakKnowledge     int     `json:"weak_knowledge"`     //劣势知识点
	LevelDistribution string  `json:"level_distribution"` //等级分布
}

// SubjectWeakKnowledgeResp 薄弱知识点返回结构体
type SubjectWeakKnowledgeResp struct {
	StudentID         string  `json:"student_id"`
	KnowledgeID       int     `json:"knowledge_id"`
	KnowledgeName     string  `json:"knowledge_name"`
	TotalQuestion     int64   `json:"total_question"`
	IncorrectQuestion int64   `json:"incorrect_question"`
	CorrectRate       float64 `json:"correct_rate"`
	Children          []int   `json:"-"`
}

// KnowledgePointDescResp 知识点详情
type KnowledgePointDescResp struct {
	KnowledgePointAccuracy float64          `json:"knowledge_point_accuracy"` // 知识点正确率
	HomeworkAccuracy       float64          `json:"homework_accuracy"`        // 作业正确率
	ExamAccuracy           float64          `json:"exam_accuracy"`            // 考试正确率
	QuizAccuracy           float64          `json:"quiz_accuracy"`            // 测验正确率
	ClassAverage           float64          `json:"class_average"`            // 班级平均
	PracticeVolume         float64          `json:"practice_volume"`          // 习题量
	PracticeRecord         []PracticeRecord `json:"practice_record"`          // 练习记录
	WrongQuestion          []WrongQuestion  `json:"wrong_question"`           // 错题数据
}

// PracticeRecord 练习记录结构体
type PracticeRecord struct {
	PracticeName         string  `json:"practice_name"`          // 练习名称
	PracticeAccuracy     float64 `json:"practice_accuracy"`      // 练习正确率
	PracticeTime         string  `json:"practice_time"`          // 练习时间
	QuestionCount        int     `json:"question_count"`         // 题目数量
	CompareScopeAccuracy float64 `json:"compare_scope_accuracy"` // 比较范围正确率
}

// WrongQuestion 错题数据
type WrongQuestion struct {
	QuestionName     string  `json:"question_name"`     // 题目名称
	QuestionType     string  `json:"question_type"`     // 题目类型
	AnswerCount      int     `json:"answer_count"`      // 作答次数
	ClassAccuracy    float64 `json:"class_accuracy"`    // 班级正确率
	PersonalAccuracy float64 `json:"personal_accuracy"` // 个人正确率
}

// TargetPracticeTaskListResp 靶向练习返回结构体
type TargetPracticeTaskListResp struct {
	TaskList []TargetPracticeTask `json:"task_list"` // 靶向练习任务列表
	Total    int64                `json:"total"`     // 总数
}

type TargetPracticeTask struct {
	TaskName          string `json:"task_name"`           // 任务名称
	TaskType          string `json:"task_type"`           // 任务类型
	PracticeStartTime string `json:"practice_start_time"` // 练习开始时间
	PracticeEndTime   string `json:"practice_end_time"`   // 练习结束时间
	IsCompleted       bool   `json:"is_completed"`        // 是否完成
}

// OriginFromRateResp 知识点下不同来源的正确率和习题量
type OriginFromRateResp struct {
	OriginFrom    int     `json:"origin_from"`
	ScoreRate     float64 `json:"score_rate"`
	QuestionCount int     `json:"question_count"`
}

// Recent20Record 最近20次的联系记录
type Recent20Record struct {
	TaskID        string           `json:"task_id"`
	Title         string           `json:"title"`
	ScoreRate     float64          `json:"score_rate"`
	QuestionCount int              `json:"question_count"`
	CreateAt      time.Time        `json:"create_at"`
	CompareScope  CompareScopeRate `gorm:"-" json:"compare_scope"`
}
type CompareScopeRate struct {
	ScoreRate     float64 `json:"score_rate"`
	QuestionCount int     `json:"question_count"`
}

type SubmitWeakPracticeResp struct {
	KnowledgeID int64   `json:"knowledge_id"`
	ScoreRate   float64 `json:"score_rate"`
	TaskId      int64   `json:"task_id"`
}

type SelectQuestionInfoResp struct {
	CompletedAt     int64           `json:"completed_at"`
	ResourceID      int64           `json:"resource_id"`
	Response        string          `json:"response"`
	Score           int             `json:"score"`
	Submit          int             `json:"submit"`
	TotalScore      int             `json:"total_score"`
	StudentID       int64           `json:"student_id"`
	SubTopicInfo    []ChildrenTopic `json:"sub_topic_info" gorm:"-"` // 可以根据实际情况修改类型
	TeacherCorrect  int             `json:"teacher_correct"`
	TeacherEvaluate string          `json:"teacher_evaluate"`
	TopicID         int64           `json:"topic_id"`
	TopicType       int             `json:"topic_type"`

	QuestionDetail types.QuestionList `json:"question_detail" gorm:"-"`
}
type ChildrenTopic struct {
	CompletedAt     int64  `json:"completed_at"`
	ResourceID      int64  `json:"resource_id"`
	Response        string `json:"response"`
	Score           int    `json:"score"`
	Submit          int    `json:"submit"`
	TotalScore      int    `json:"total_score"`
	StudentID       int64  `json:"student_id"`
	TeacherCorrect  int    `json:"teacher_correct"`
	TeacherEvaluate string `json:"teacher_evaluate"`
	TopicID         int64  `json:"topic_id"`
	TopicType       int    `json:"topic_type"`
}

type TaskStudyReportKnowledgeResp struct {
	KnowledgeID   int     `json:"knowledge_id"`
	KnowledgeName string  `json:"knowledge_name"`
	ScoreRate     float64 `json:"score_rate"`
}
