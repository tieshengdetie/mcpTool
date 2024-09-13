package vo

import (
	"dreamEbagCommand/common/sendHttp/types"
	"time"
)

// 发布课程任务
type SubmitStudyRes struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
type ChapterInfoRes struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}
type CourseGradeRes struct {
	Code    int           `json:"code"`
	Message string        `json:"message"`
	Data    []interface{} `json:"data"`
}
type SubmitTopicTaskRes struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
type StudentGetTaskRes struct {
	List       interface{} `json:"data"`
	TotalCount int         `json:"totalCount"`
}
type GetAllResourceRes struct {
	List       interface{} `json:"data"`
	TotalCount int         `json:"totalCount"`
}
type TopicRes struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    []int  `json:"data"`
}
type NotPracticeRes struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Count   int    `json:"count"`
}
type GetTaskInfoRes struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
	Total   int         `json:"total"`
}

type SelectQuestionInfoResp struct {
	CompletedAt      int64           `json:"completed_at"`
	ResourceID       int64           `json:"resource_id"`
	Response         string          `json:"response"`
	Score            int             `json:"score"`
	Submit           int             `json:"submit"`
	TotalScore       int             `json:"total_score"`
	StudentID        int64           `json:"student_id"`
	SubTopicInfo     []ChildrenTopic `json:"sub_topic_info" gorm:"-"` // 可以根据实际情况修改类型
	TeacherCorrect   int             `json:"teacher_correct"`
	TeacherEvaluate  string          `json:"teacher_evaluate"`
	TopicID          int64           `json:"topic_id"`
	TopicType        int             `json:"topic_type"`
	CompoundQuestion int64           `json:"compound_question"`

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

type TaskInfoStruct struct {
	TaskId          int64          `json:"task_id"`          //任务id
	TaskName        string         `json:"task_name"`        //任务名称
	TaskType        int64          `json:"task_type"`        //任务类型
	ReleaseTime     time.Time      `json:"release_time"`     //发布时间
	Deadline        time.Time      `json:"deadline"`         //截止时间
	CourseId        int64          `json:"course_id"`        // 课程ID
	TaskDescription string         `json:"task_description"` //任务描述
	TotalQuestion   int64          `json:"total_question"`   //题目总数
	Annex           []Annex        `json:"annex" `           //附件
	ClassInfo       []ClassStruct  `json:"class_info"`       //接收班级
	RetrainInfo     *RetrainStruct `json:"retrain_info"`     //重练信息
}
type Annex struct {
	Url  string `json:"url"`
	Name string `json:"name"`
}

type PendingTaskInfoStruct struct {
	TaskId          int64          `json:"task_id"`          //任务id
	TaskName        string         `json:"task_name"`        //任务名称
	TaskType        int64          `json:"task_type"`        //任务类型
	ReleaseTime     time.Time      `json:"release_time"`     //发布时间
	Deadline        time.Time      `json:"deadline"`         //截止时间
	TaskDescription string         `json:"task_description"` //任务描述
	TotalQuestion   int64          `json:"total_question"`   //题目总数
	Annex           []Annex        `json:"annex" `           //附件
	ClassInfo       []ClassStruct  `json:"class_info"`       //接收班级
	RetrainInfo     *RetrainStruct `json:"retrain_info"`     //重练信息
}
type RetrainStruct struct {
	ID           int       `json:"id"`          // Comment: 主任务id
	TaskID       int       `json:"task_id"`     // Comment: 推送方式,1个性错题，2共性错题
	PushMethod   int       `json:"push_method"` // Comment: 重练时间
	RetrainTime  time.Time `json:"retrain_time"`
	CreateTime   time.Time `json:"create_time"` // Comment: 重连题型 0全部题型，1主观题，2客观题 // Default: 0
	QuestionType int       `json:"question_type"`
}
type ClassStruct struct {
	Id        int64  `json:"id"`
	Name      string `json:"name"`
	GradeName string `json:"grade_name"`
	GradeId   int64  `json:"grade_id"`
}

// 获取当前任务下的所有题目id
type QuestionStruct struct {
	QuestionId  int64   `json:"question_id"`
	TotalScore  int64   `json:"total_score"`
	ScoreRate   float64 `json:"score_rate"`
	AwaitGrade  int64   `json:"await_grade"`
	Incorrect   int64   `json:"incorrect"`    //全错的人数
	PartCorrect int64   `json:"part_correct"` //半对的人数
	AllCorrect  int64   `json:"all_correct"`  //全对的人数

	QuestionDetail types.QuestionList `json:"question_detail" gorm:"-"`
}

type ResponseOfQuestion struct {
	QuestionId       int64                     `json:"question_id"`
	StudentId        int64                     `json:"student_id"`
	StudentName      string                    `json:"student_name"`
	ScoreRate        float64                   `json:"score_rate"`
	GradeId          int64                     `json:"grade_id"`
	GradeName        string                    `json:"grade_name"`
	Response         string                    `json:"response"`
	ChildrenResponse *[]ChildrenQuestionStruct `json:"children_response" gorm:"-"`
}
type GetQuestionResStudentListResp struct {
	StudentID      int64  `json:"student_id"`
	StudentName    string `json:"student_name"`
	GradeId        int64  `json:"grade_id"`
	GradeName      string `json:"grade_name"`
	Score          int64  `json:"score"`
	TotalScore     int64  `json:"total_score"`
	TeacherCorrect int64  `json:"teacher_correct"`
	Submit         int64  `json:"submit"`
	QuestionID     int64  `json:"question_id"`
}

// 获取子题目
type ChildrenQuestionStruct struct {
	StudentId int64  `json:"student_id"`
	Response  string `json:"response"`
}

// 查已提交和未提交的学生列表
type StudentList struct {
	StudentName  string `json:"student_name"`
	StudentId    string `json:"student_id"`
	UnGradeCount int64  `json:"un_grade_count"`
}
type StudentRate struct {
	StudentName    string  `json:"student_name"`
	StudentId      string  `json:"student_id"`
	Submit         int64   `json:"submit"`
	UnGradeCount   int64   `json:"un_grade_count"`
	GradeCount     int64   `json:"grade_count"`
	TeacherCorrect int64   `json:"teacher_correct"`
	ScoreRate      float64 `json:"score_rate"`
}
type StudentInfoStruct struct {
	Submit         int64          `json:"submit"`
	StudentId      int64          `json:"student_id"`
	StudentName    string         `json:"student_name"`
	SubmitTime     time.Time      `json:"submit_time"`
	ScoreRate      float64        `json:"score_rate"`
	TeacherId      int            `json:"teacher_id"`
	TeacherName    string         `json:"teacher_name"`
	TeacherCorrect int64          `json:"teacher_correct"`
	WrongQuestion  []OrderQuesMap `json:"wrong_question" gorm:"-"`
}
type QuestionInfoStruct struct {
	StudentId  int64 `json:"student_id"`
	QuestionId int64 `json:"question_id"`
	Score      int64 `json:"score"`
	TotalScore int64 `json:"total_score"`
}

type OrderQuesMap struct {
	Index        int64              `json:"index"`
	QuestionInfo QuestionInfoStruct `json:"question_info" gorm:"-"`
}

type TaskStatistics struct {
	ScoreRate     float64 `json:"score_rate"`
	SubmitRate    float64 `json:"submit_rate"`
	CompleteRate  float64 `json:"complete_rate"`
	QuestionCount int64   `json:"question_count"`
	LowRate       float64 `json:"low_rate"`
	HighRate      float64 `json:"high_rate"`
	GoodRate      float64 `json:"good_rate"`
	ExcellentRate float64 `json:"excellent_rate"`
}

type ResultWithClassAverage struct {
	SerialNumber    int64              `json:"serial_number"`
	TopicID         int64              `json:"question_id"`
	AverageAccuracy float64            `json:"average_accuracy"`
	ClassAverages   []ClassAverageData `json:"class_averages"`
}

type ClassAverageData struct {
	ClassID         int64   `json:"class_id"` // 新增字段
	ClassName       string  `json:"class_name"`
	AverageAccuracy float64 `json:"average_accuracy"`
	Rank            int     `json:"rank"`
	IsBelowOverall  bool    `json:"is_below_overall"` // 添加字段用于标识是否低于总平均分
}

type StudentAnswerData struct {
	StudentName string `json:"student_name"`
	CompletedAt string `json:"completed_at"` // 作答时长，格式为：3'25"
}

type StudentAnswersForTopicResponse struct {
	CorrectStudentCount     int                 `json:"correct_student_count"`
	HalfCorrectStudentCount int                 `json:"half_correct_student_count"`
	WrongStudentCount       int                 `json:"wrong_student_count"`
	CorrectStudents         []StudentAnswerData `json:"correct_students"`
	HalfCorrectStudents     []StudentAnswerData `json:"half_correct_students"`
	WrongStudents           []StudentAnswerData `json:"wrong_students"`
}

type TaskClassCheckRes struct {
	IsSingleClass bool `json:"is_single_class"`
}

// KnowledgeResult 定义知识点结果结构体
type KnowledgeResult struct {
	KnowledgeID     int64              `json:"knowledge_id"`
	KnowledgeName   string             `json:"knowledge_name"`
	TopicIDs        []int64            `json:"topic_ids"`
	AverageAccuracy float64            `json:"average_accuracy"`
	ClassAverages   []ClassAverageData `json:"class_averages"`
	SerialNumbers   []int64            `json:"serial_numbers"`
}

// ResultWithSerialNumber 表示题目的平均正确率及序号
type ResultWithSerialNumber struct {
	SerialNumber    int64   `json:"serial_number"`
	TopicID         int64   `json:"question_id"`
	AverageAccuracy float64 `json:"average_accuracy"`
}

// 返回的结构体
// 手机app靶向精准练数据
type StatisticsTargetedTaskInformationRes struct {
	Count         int `json:"count"`
	CompleteCount int `json:"complete_count"`
	Accuracy      int `json:"accuracy"`
}
