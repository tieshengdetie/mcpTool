package share

import (
	"dreamEbagCommand/model"
	"time"
)

type BaseVo struct {
	ID        int64           `json:"id,string"`
	CreatedAt model.LocalTime `json:"createdAt"`
	UpdatedAt model.LocalTime `json:"updatedAt"`
}

type PageDataVo struct {
	Data  interface{} `json:"data"`
	Total int64       `json:"total"`
}

// 创建任务需要的结构体数据
type CreateTask struct {
	TaskName      string   //任务名称
	CreateDate    string   `json:"createDate"`    //发布时间
	HomeworkTitle string   `json:"homeworkTitle"` //作业标题
	HomeworkInfo  string   `json:"homeworkInfo"`  //作业描述
	Deadline      string   `json:"deadline"`      //截至时间
	Discipline    string   `json:"discipline"`    //学科
	Annex         []string `json:"annex"`         //附件
	Release       int      `json:"release"`       //是否发布
}

// 使用gorm插入数据需要使用的结构体
// 学生和任务的关系
type StudentTopic struct {
	Id                     int64     `gorm:"column:id" json:"id"`
	StudentId              int64     `gorm:"column:student_id" json:"studentId"`
	TopicId                int64     `gorm:"column:topic_id" json:"topicId"`
	TaskId                 int64     `gorm:"column:task_id" json:"taskId"`
	CourseId               int64     `gorm:"column:course_id" json:"courseId"`
	ResourceId             int64     `gorm:"column:resource_id" json:"resourceId"`
	Response               string    `gorm:"column:response" json:"response"`
	Score                  int       `gorm:"column:score" json:"score"`
	CompletedAt            int       `gorm:"column:completed_at" json:"completedAt"`
	TopicType              int       `gorm:"column:topic_type" json:"topicType"`
	Submit                 int       `gorm:"column:submit" json:"submit"`
	ClassName              string    `gorm:"column:class_name" json:"className"`
	StudentName            string    `gorm:"column:student_name" json:"studentName"`
	TotalScore             int       `gorm:"column:total_score" json:"totalScore"`
	ChapterId              int       `gorm:"column:chapter_id" json:"chapterId"`
	TeacherCorrect         int       `gorm:"column:teacher_correct" json:"teacherCorrect"`
	TeacherEvaluate        string    `gorm:"column:teacher_evaluate" json:"teacherEvaluate"`
	CreateTime             time.Time `gorm:"column:create_time" json:"createTime"`
	SubmitTime             time.Time `gorm:"column:submit_time" json:"submitTime"` //错题提交时间
	TeacherName            string    `gorm:"column:teacher_name" json:"teacherName"`
	TeacherId              int       `gorm:"column:teacher_id" json:"teacherId"`
	Source                 string    `gorm:"column:source" json:"source"`
	ClassId                int       `gorm:"column:class_id" json:"classId"`
	ReleaseTime            time.Time `gorm:"column:release_time" json:"releaseTime"`
	QuestionClassification int       `gorm:"column:question_classification" json:"questionClassification"`
	Retrain                int       `gorm:"column:retrain" json:"retrain"`
	CompoundQuestion       int       `gorm:"column:compound_question" json:"compoundQuestion"`
}

// 任务详情
type Task struct {
	TaskId             int64     `gorm:"column:task_id" json:"taskId"`
	TaskName           string    `gorm:"column:task_name" json:"taskName"`
	TaskType           int       `gorm:"column:task_type" json:"taskType"`
	CreateTime         time.Time `gorm:"column:create_time" json:"createTime"`
	Deadline           time.Time `gorm:"column:deadline" json:"deadline"`
	TaskDescription    string    `gorm:"column:task_description" json:"taskDescription"`
	Discipline         int       `gorm:"column:discipline" json:"discipline"`
	Annex              string    `gorm:"column:annex" json:"annex"`
	Release            int       `gorm:"column:release" json:"release"`
	TaskClassification int       `gorm:"column:task_classification" json:"task_classification"` //任务分类，1任务学，2靶提升
	ReleaseTime        time.Time `gorm:"column:release_time" json:"releaseTime"`                //发布时间
	WrongQuestionTag   int       `gorm:"column:wrong_question_tag" json:"wrongQuestionTag"`     //重练标记
	IsDelete           int       `gorm:"column:is_delete" json:"isDelete"`                      //是否删除
	TeacherId          int64     `gorm:"column:teacher_id" json:"teacherId"`
	TeacherName        string    `gorm:"column:teacher_name" json:"teacherName"`
}

// 任务和班级的关系详情
type TaskInfo struct {
	TaskId          int64     `gorm:"column:task_id" json:"taskId"`
	TaskName        string    `gorm:"column:task_name" json:"taskName"`
	TaskType        int       `gorm:"column:task_type" json:"taskType"`
	CreateTime      time.Time `gorm:"column:create_time" json:"createTime"`
	Deadline        time.Time `gorm:"column:deadline" json:"deadline"`
	TaskDescription string    `gorm:"column:task_description" json:"taskDescription"`
	Discipline      int       `gorm:"column:discipline" json:"discipline"`
	Later           int       `gorm:"column:later" json:"later"`
	Annex           string    `gorm:"column:annex" json:"annex"`
	Release         int       `gorm:"column:release" json:"release"`
	TeacherName     string    `gorm:"column:teacher_name" json:"teacherName"`
	Urge            int       `gorm:"column:urge" json:"urge"`
	//PracticeTime    time.Time `gorm:"column:practice_time" json:"practiceTime"`
	TeacherId          int64     `gorm:"column:teacher_id" json:"teacherId"`
	ClassId            int64     `gorm:"column:class_id" json:"classId"`
	ClassName          string    `gorm:"column:class_name" json:"className"`
	TaskClassification int       `gorm:"column:task_classification" json:"task_classification"` //任务分类，1任务学，2靶提升
	ReleaseTime        time.Time `gorm:"column:release_time" json:"releaseTime"`                //发布时间
	WrongQuestionTag   int       `gorm:"column:wrong_question_tag" json:"wrongQuestionTag"`     //重练标记
	GradeId            int       `gorm:"column:grade_id" json:"gradeId"`                        //年纪id
	GradeName          string    `gorm:"column:grade_name" json:"gradeName"`                    //年纪名称
}

// 任务和资源的关系
type TaskResource struct {
	StudentId    int       `gorm:"column:student_id" json:"student_id"`
	ResourceId   int       `gorm:"column:resource_id" json:"resource_id"`
	TaskId       int       `gorm:"column:task_id" json:"task_id"`
	CourseId     int       `gorm:"column:course_id" json:"course_id"`
	ResourceUrl  string    `gorm:"column:resource_url" json:"resource_url"`
	ResourceName string    `gorm:"column:resource_name" json:"resource_name"`
	ResourceType int       `gorm:"column:resource_type" json:"resource_type"`
	TimeConsume  int       `gorm:"column:time_consume" json:"time_consume"`
	CreateTime   time.Time `gorm:"column:create_time" json:"create_time"`
	ChapterId    int       `gorm:"column:chapter_id" json:"chapter_id"`
}

// 使用gorm插入数据需要使用的结构体
// 学生和任务的关系
type ChildrenTopic struct {
	Id              int64     `gorm:"column:id" json:"id"`
	StudentId       int64     `gorm:"column:student_id" json:"studentId"`
	TopicId         int64     `gorm:"column:topic_id" json:"topicId"`
	ChildrenTopicId int64     `gorm:"column:children_topic_id" json:"children_topic_id"`
	TaskId          int64     `gorm:"column:task_id" json:"taskId"`
	CourseId        int64     `gorm:"column:course_id" json:"courseId"`
	ResourceId      int64     `gorm:"column:resource_id" json:"resourceId"`
	Response        string    `gorm:"column:response" json:"response"`
	Score           int       `gorm:"column:score" json:"score"`
	CompletedAt     int       `gorm:"column:complete_at" json:"completedAt"`
	TopicType       int       `gorm:"column:topic_type" json:"topicType"`
	Submit          int       `gorm:"column:submit" json:"submit"`
	ClassName       string    `gorm:"column:class_name" json:"className"`
	StudentName     string    `gorm:"column:student_name" json:"studentName"`
	TotalScore      int       `gorm:"column:total_score" json:"totalScore"`
	ChapterId       int       `gorm:"column:chapter_id" json:"chapterId"`
	TeacherCorrect  int       `gorm:"column:teacher_correct" json:"teacherCorrect"`
	TeacherEvaluate string    `gorm:"column:teacher_evaluate" json:"teacherEvaluate"`
	CreateTime      time.Time `gorm:"column:create_time" json:"createTime"`
	TeacherId       int64     `gorm:"column:teacher_id" json:"teacherId"`
	Source          int       `gorm:"column:source" json:"source"`
	ClassId         int64     `gorm:"column:class_id" json:"classId"`
	Retrain         int       `gorm:"column:retrain" json:"retrain"`
}

// 创建资源与学生关系表
type StudentResource struct {
	StudentId    int    `gorm:"column:student_id" json:"studentId"`
	ResourceId   int    `gorm:"column:resource_id" json:"resourceId"`
	ResourceName string `gorm:"column:resource_name" json:"resourceName"`
	Status       int    `gorm:"column:status" json:"status"`
	Submit       int    `gorm:"column:submit" json:"submit"`
	TaskId       int    `gorm:"column:task_id" json:"taskId"`
	Url          string `gorm:"column:url" json:"url"`
}

// 学生和任务关系
type StudentTask struct {
	TaskId             int64     `gorm:"column:task_id" json:"taskId"`
	StudentId          int64     `gorm:"column:student_id" json:"studentId"`
	TaskStatus         int       `gorm:"column:task_status" json:"taskStatus"`
	TaskName           string    `gorm:"column:task_name" json:"taskName"`
	CreateTime         time.Time `gorm:"column:create_time" json:"createTime"`
	ReleaseTime        time.Time `gorm:"column:release_time" json:"releaseTime"`
	Deadline           time.Time `gorm:"column:deadline" json:"deadline"`
	Subject            int       `gorm:"column:subject" json:"subject"`
	TaskType           int       `gorm:"column:task_type" json:"taskType"`
	TaskClassification int       `gorm:"column:task_classification" json:"taskClassification"`
}

// 客观题
var SubjectiveQuestions = []int{
	1,
	2,
	3,
	27,
	28,
	30,
	36,
	49,
	55,
	56,
	57,
	60,
	62,
	69,
	76,
	80,
	87,
}

// 错题任务信息
type WrongQuestionTask struct {
	TaskId       int64     `gorm:"column:task_id" json:"taskId"`
	PushMethod   int       `gorm:"column:push_method" json:"pushMethod"`
	RetrainTime  time.Time `gorm:"column:retrain_time" json:"retrainTime"`
	CreateTime   time.Time `gorm:"column:create_time" json:"createTime"`
	QuestionType int       `gorm:"column:question_type" json:"questionType"`
	Cancel       int       `gorm:"column:cancel" json:"cancel"`
}

// 错题信息表
type WrongQuestion struct {
	StudentTopic
	WrongQuestionTaskId int64 `gorm:"column:wrong_question_task_id" json:"wrongQuestionTaskId"`
}

// 知识点和题目的信息
type KnowledgeQuestion struct {
	QuestionId    int       `gorm:"column:question_id" json:"questionId"`
	KnowledgeId   int       `gorm:"column:knowledge_id" json:"knowledgeId"`
	KnowledgeName string    `gorm:"column:knowledge_name" json:"knowledgeName"`
	TaskId        int       `gorm:"column:task_id" json:"taskId"`
	CreateTime    time.Time `gorm:"column:create_time" json:"createTime"`
}
type QuestionResponse struct {
	Code int `json:"code"`
	Data struct {
		List []Question `json:"list"`
	} `json:"data"`
}
type Question struct {
	ID uint64 `json:"id"` //题目ID
	//ReviewState        constant.ReviewStateType `json:"review_state"`                 //审核状态，审核状态
	Content      string `json:"content"`                  //题干
	CategoryName string `json:"category_name"`            //题类名称
	Category     int    `json:"category"`                 //题类ID
	QuestionType string `json:"question_type"`            //题型名称
	Type         int    `json:"type"`                     //题型ID
	Grade        int    `json:"grade" binding:"required"` //年级
	Stage        int    `json:"stage"`                    //学段
	Year         string `json:"year"`                     //年份
	Subject      int64  `json:"subject"`                  //科目
	CourseId     int    `json:"course_id"`                //等于学段加科目
	//Difficulty         DifficultyType           `json:"difficulty" binding:"required"`  //问题难度
	//	Region             *QstRegion               `json:"region"`                             //地区
	ExamType           []int64       `json:"exam_type"`            //考试类型
	Analysis           string        `json:"analysis"`             //解析
	Keypoint           []*Property   `json:"keypoint"`             //知识点
	Section            []*Property   `json:"section"`              //章节
	Testpoint          []*Property   `json:"testpoint"`            //考点
	Ability            []*Property   `json:"ability"`              //能力
	CoreCompetencies   []*Property   `json:"core_competencies"`    //核心素养
	Mentality          []*Property   `json:"mentality"`            //思想方法
	SolutionMethods    []*Property   `json:"solution_methods"`     //解题方法
	QualityAnalysis    []*Property   `json:"quality_analysis"`     //命题质量分析
	Subproblem         []*SubProblem `json:"subproblem"`           //子问题
	CorrectAnswer      []string      `json:"correct_answer"`       //正确答案
	AnswerOrder        int           `json:"answer_order"`         //0按数组顺序，1不按顺序
	QuestionAppendInfo string        `json:"question_append_info"` //question_category.go具体题型附加信息的json
	DigitalAttribute   `json:"digital_attribute"`
	Accessory          []*Accessory `json:"accessory,omitempty"` //选项
	CreatedAt          int64        `json:"created_at"`          //创建时间
	UpdatedAt          int64        `json:"updated_at"`          //更新时间
	Source             int32        `json:"source"`              //来源
	SourceQuestionId   string       `json:"-"`                   //来源题目id 需要兼容字符串id
	SourceRegionId     int64        `json:"-"`                   //来源区校id
	//QuestionStructure  StructureType `json:"question_structure"`  //题型结构
}
type SubProblem struct {
	ID                 uint64        `json:"id"`
	CorrectAnswer      []string      `json:"correct_answer,omitempty"` // 正确答案
	Content            string        `json:"content"`                  // 题干
	QuestionType       string        `json:"question_type"`            // 题型名称
	Type               int           `json:"type"`                     // 题型ID
	Analysis           string        `json:"analysis,omitempty"`       // 解析
	QuestionAppendInfo string        `json:"question_append_info"`     // question_category.go具体题型附加信息的json
	Accessory          []*Accessory  `json:"accessory,omitempty"`      // 选项
	Subproblem         []*SubProblem `json:"subproblem"`               // 子问题
	AnswerOrder        int           `json:"answer_order"`             // 0按数组顺序，1不按顺序
	//QuestionStructure  StructureType `json:"question_structure" `      //题型结构
}
type Accessory struct {
	Type    int      `bson:"type" json:"type"` //101纯文本 102复合文本
	Options []string `bson:"options" json:"options"`
}
type Property struct {
	Name string `bson:"name"  json:"name"`
	ID   int64  `bson:"id"  json:"id"`
}
type QstRegion struct {
	Province int64 `bson:"province" json:"province,omitempty"`
	City     int64 `bson:"city" json:"city,omitempty"`
	District int64 `bson:"district" json:"district,omitempty"`
	School   int64 `bson:"school" json:"school,omitempty"`
}

type DigitalAttribute struct {
	UseCount int `json:"use_count" bson:"use_count"` //使用次数
}
type TaskResult struct {
	ReleaseTime      string  `json:"create_time"`
	Deadline         string  `json:"deadline"`
	PracticeDate     *string `json:"practice_date"`
	Status           int     `json:"status"`
	Discipline       string  `json:"subject_id"`
	TaskDescription  *string `json:"task_description"`
	TaskId           int64   `json:"task_id"`
	TaskName         string  `json:"task_name"`
	TaskType         int     `json:"task_type"`
	TeacherId        int64   `json:"teacher_id"`
	TeacherName      string  `json:"teacher_name"`
	Urge             *int    `json:"urge"`
	WrongQuestionTag *int    `json:"wrong_question_tag"`
}
type Result struct {
	CreateTime        string                `json:"create_time"`
	Deadline          string                `json:"deadline"`
	Status            int                   `json:"status"`
	SubjectID         int64                 `json:"subject_id"`
	TaskDescription   string                `json:"task_description"`
	TaskID            int64                 `json:"task_id"`
	TaskName          string                `json:"task_name"`
	TaskType          int64                 `json:"task_type"`
	TeacherID         int64                 `json:"teacher_id"`
	TeacherName       string                `json:"teacher_name"`
	Urge              int64                 `json:"urge"`
	WrongQuestionTask WrongQuestionTaskInfo `json:"wrong_question_task" gorm:"embedded"`
}

type WrongQuestionTaskInfo struct {
	ID           int64 `json:"id"`
	TaskID       int64 `json:"task_id"`
	PushMethod   int   `json:"push_method"`
	RetrainTime  int64 `json:"retrain_time"` // 这里使用 int64 代替 time.Time
	CreateTime   int64 `json:"create_time"`  // 这里也使用 int64 代替 time.Time
	QuestionType int   `json:"question_type"`
}

// 待批改的任务信息
type PendingTask struct {
	TaskId             int64     `gorm:"column:task_id" json:"taskId"`
	TaskName           string    `gorm:"column:task_name" json:"taskName"`
	TaskType           int       `gorm:"column:task_type" json:"taskType"`
	CreateTime         time.Time `gorm:"column:create_time" json:"createTime"`
	Deadline           time.Time `gorm:"column:deadline" json:"deadline"`
	Discipline         int       `gorm:"column:discipline" json:"discipline"`
	Release            int       `gorm:"column:release" json:"release"`
	TaskClassification int       `gorm:"column:task_classification" json:"task_classification"` //任务分类，1任务学，2靶提升
	ReleaseTime        time.Time `gorm:"column:release_time" json:"releaseTime"`                //发布时间
	IsDelete           int       `gorm:"column:is_delete" json:"isDelete"`                      //是否删除
	TeacherId          int64     `gorm:"column:teacher_id" json:"teacherId"`
	ClassId            string    `gorm:"column:class_id" json:"classId"`
	//TeacherName        string    `gorm:"column:teacher_name" json:"teacherName"`
	ClassName    string `gorm:"column:class_name" json:"className"`
	RequestParam string `gorm:"column:request_param" json:"requestParam"`
}
