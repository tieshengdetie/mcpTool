package dto

// StudyStatusReq 学科学情
type StudyStatusReq struct {
	UserId     string `form:"user_id"  binding:"required"`    //当前用户登录id
	SubjectId  int    `form:"subject_id" binding:"required"`  //科目id
	StatusType int    `form:"status_type" binding:"required"` //学情类型 1 作业 2 考试
}

// SubjectWeakKnowledgeReq 学科薄弱知识点
type SubjectWeakKnowledgeReq struct {
	StudentId     string `json:"student_id"  binding:"required"` //当前用户登录id
	GradeId       int64  `json:"grade_id" binding:"required"`    //年级ID
	SchoolId      string `json:"school_id" binding:"required"`   //学校id
	SubjectId     int    `json:"subject_id" binding:"required"`  //科目id
	Stage         int    `json:"stage" json:"stage"`             //学段
	StartTime     int64  `json:"start_time" binding:"required"`  //开始时间
	EndTime       int64  `json:"end_time" binding:"required"`    //结束时间
	PracticeScope string `json:"practice_scope" `                // 练习范围
	PracticeType  []int  `json:"practice_type" `                 // 练习类型
	//CompareScope  string `json:"compare_scope" `                    // 比较范围

}

// KnowledgePointDescReq 知识点详情
type KnowledgePointDescReq struct {
	StudentId        string  `json:"student_id"  binding:"required"`        //当前用户登录id
	SubjectId        int64   `json:"subject_id"  binding:"required"`        //科目id
	KnowledgePointId []int64 `json:"knowledge_point_id" binding:"required"` //知识点id
	ClassId          string  `json:"class_id" binding:"required"`           //班级id
	GradeId          int64   `json:"grade_id" binding:"required"`           //年级ID
	SchoolId         string  `json:"school_id" binding:"required"`          //学校id
	StartTime        int64   `json:"start_time" binding:"required"`         //开始时间
	EndTime          int64   `json:"end_time" binding:"required"`           //结束时间
	CompareScope     string  `json:"compare_scope" `                        // 比较范围
}

type GetKnowledgeWrongQuestionReq struct {
	StudentId        string  `json:"student_id"  binding:"required"`        //当前用户登录id
	KnowledgePointId []int64 `json:"knowledge_point_id" binding:"required"` //知识点id
	SubjectId        int64   `json:"subject_id" binding:"required"`         //科目id
	StartTime        int64   `json:"start_time" binding:"required"`         //开始时间
	//OrderBy          int64  `json:"order_by"`                              //排序 1：时间（id）；-1：时间逆序；2：正确率；-2：正确率逆序
	EndTime int64 `json:"end_time" binding:"required"` //结束时间
	Page    int64 `json:"page" binding:"required"`     //页码
	Size    int64 `json:"size" binding:"required"`     //每页显示条数
}

// QuestionAnswer 題目作答情況
type QuestionAnswer struct {
	QuestionID              int64                     `json:"question_id"`                // 题目ID
	UserAnswer              []string                  `json:"user_answer"`                // 用户答案
	Status                  int64                     `json:"status"`                     // 答案状态 2对 0错 1半对
	OptionStatus            []int64                   `json:"option_status"`              // 每个空的答案状态 2对 0错 1半对
	QuestionCategory        int64                     `json:"question_category"`          // 题目类型
	Section                 []SectionStruct           `json:"section"`                    // 章节id
	KeyPoint                []KeyPointStruct          `json:"key_point"`                  //题目关联的知识点
	Source                  int64                     `json:"source"`                     // 题目来源
	Difficulty              int64                     `json:"difficulty"`                 // 题目难度
	UseTime                 int64                     `json:"use_time"`                   //总耗时
	SmallQuestionUserAnswer []SmallQuestionUserAnswer `json:"small_question_user_answer"` // 综合题的小题作答
}

type SectionStruct struct {
	Id     int64  `json:"id"`
	Name   string `json:"name"`
	Source int64  `json:"source"`
	Status int64  `json:"status"`
}
type KeyPointStruct struct {
	Id   int64  `json:"id"`
	Name string `json:"name"`
}

// SmallQuestionUserAnswer 小题
type SmallQuestionUserAnswer struct {
	QuestionID       int64    `json:"question_id"`       // 题目ID
	UserAnswer       []string `json:"user_answer"`       // 用户答案
	Status           int64    `json:"status"`            // 答案状态 1对 2错 3半对
	OptionStatus     []int64  `json:"option_status"`     // 每个空的答案状态 1对 2错 3半对
	QuestionCategory int64    `json:"question_category"` // 题目类型
	SectionId        int64    `json:"section_id"`        // 章节id
	Source           int64    `json:"source"`            // 题目来源
	Difficulty       int64    `json:"difficulty"`        // 题目难度
	UseTime          int64    `json:"use_time"`          //总耗时
}

// 靶向练习开始

// TargetPracticeTaskListReq 靶向精准学
type TargetPracticeTaskListReq struct {
	StudentId string `form:"student_id"  binding:"required"` //当前用户登录id
	SubjectId int64  `form:"subject_id"  binding:"required"` //科目id
	StartTime int64  `form:"start_time" binding:"required"`  //开始时间
	EndTime   int64  `form:"end_time" binding:"required"`    //结束时间
	Page      int64  `form:"page" binding:"required"`        //页码
	Size      int64  `json:"size" binding:"required"`        //每页显示条数
}

// GetQuestionByTaskIdReq 根据任务id获取题目
type GetQuestionByTaskIdReq struct {
	TaskId int `form:"task_id" binding:"required"` //任务id
}

// TargetPracticeRecordReq 薄弱天天练练习记录回写
type TargetPracticeRecordReq struct { // 题目id
	StudentID    string           `json:"student_id" binding:"required"`   // 学生id
	SchoolID     int64            `json:"school_id" binding:"required"`    // 学校id
	SubjectID    int64            `json:"subject_id" binding:"required"`   // 科目id
	ClassID      string           `json:"class_id" binding:"required"`     // 班级id
	GradeID      int64            `json:"grade_id" binding:"required"`     // 年级id
	KnowledgeID  int64            `json:"knowledge_id" binding:"required"` // 知识点id
	StartTime    int64            `json:"start_time" binding:"required"`   //开始时间
	EndTime      int64            `json:"end_time" binding:"required"`     //结束时间
	TaskId       int64            `json:"task_id"`                         //任务id
	UseTime      int64            `json:"use_time"`                        //任务的总耗时
	IsLast       int64            `json:"is_last"`                         //是否是最后一道题
	QuestionInfo []QuestionAnswer `json:"question_info"`                   //题目

}

type TaskStudyReportReq struct {
	TaskId     int    `form:"task_id" binding:"required"`     //任务id
	StudentId  string `form:"student_id" binding:"required"`  //学生id
	ResourceId int    `form:"resource_id" binding:"required"` //资源id
	//ClassID    string `form:"class_id" binding:"required"`    // 班级id
	Retrain int `form:"retrain"` // 重练 0 否 1是
}
