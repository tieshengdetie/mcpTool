package dto

import "dreamEbagCommand/share"

// 发布课程任务
type SubmitStudyReq struct {
	//Topic               Topic       `json:"topic"`                //题目信息
	CourseId  int   `json:"course_id"`  //课程id
	ChapterId []int `json:"chapter_id"` //章节id数组
	TaskCommon
}
type TaskCommon struct {
	TaskType            int           `json:"task_type"` //任务类型
	TaskId              string        `json:"task_id"`
	ClassInfo           []ClassInfo   `json:"class_info"`           //班级信息
	HomeworkTitle       string        `json:"homework_title"`       //作业标题
	HomeworkDescription string        `json:"homework_description"` //作业描述
	CreateTime          int64         `json:"create_time"`          //发布时间
	Deadline            int64         `json:"deadline"`             //截止时间
	Discipline          int           `json:"discipline"`           //学科
	Annex               []Annex       `json:"annex"`                //附件
	Release             int           `json:"release"`              //是否发布
	TeacherId           int64         `json:"teacher_id"`           //老师id
	TeacherName         string        `json:"teacher_name"`         //老师名字
	SchoolId            int64         `json:"school_id"`            //学校id
	TaskClassification  int           `json:"task_classification"`  //任务分类，1任务学，2靶提升
	WrongQuestion       WrongQuestion `json:"wrong_question"`
}
type WrongQuestion struct {
	Tag               int `json:"tag"`
	RetrainTime       int `json:"retrain_time"`
	TrainMethod       int `json:"train_method"`
	WrongQuestionType int `json:"wrong_question_type"`
}

type ClassInfo struct {
	ClassName  string   `json:"class_name"` //班级名称
	ClassId    int64    `json:"class_id"`   //班级id
	LayerId    []int64  `json:"layer_id"`   //分层id
	IsTarget   bool     `json:"is_target"`  //是否为靶向班
	StudentIds []string `json:"student_ids"`
}

// 课程章节学情
type ChapterInfoReq struct {
	TaskId         int `form:"task_id"`          //任务id
	ClassId        int `form:"class_id"`         //自己的班级名称
	CompareClassId int `form:"compare_class_id"` //需要对比的班级名称
}

// 得到课程任务的成绩表
// 学生端得到课程任务的接口
type CourseGradeReq struct {
	TaskId  int `form:"task_id"`  //任务id
	ClassId int `form:"class_id"` //班级名称
}
type Annex struct {
	Url  string `json:"url"`
	Name string `json:"name"`
}

// 得到发布题目任务信息
type SubmitTopicTaskReq struct {
	QuestionInfo []Topic `json:"topic"` //题目id数组
	TaskCommon
}
type QuestionInfo struct {
	Source         int `json:"source"`
	share.Question `json:"question"`
}

type Topic struct {
	TopicId   int64 `json:"topic_id"`   //题目id
	TopicType int   `json:"topic_type"` //题目类型
	Source    int   `json:"source"`     //题目来源
}

// 发布错题任务
type WrongTopic struct {
	ClassInfo                 []ClassInfo               `json:"class_info"`                  //班级信息
	StartTime                 int64                     `json:"start_time"`                  //开始时间
	EndTime                   int64                     `json:"end_time"`                    //结束时间
	TaskType                  int                       `json:"task_type"`                   //任务类型，1课程任务，2习题任务，3靶向任务，4错题任务
	TaskClassification        int                       `json:"task_classification"`         //题目分类
	OriginalIncorrectQuestion OriginalIncorrectQuestion `json:"original_incorrect_question"` //原错题 选择了就是1
	SimilarQuestion           SimilarQuestion           `json:"similar_question"`            //相似题
	HomeworkTitle             string                    `json:"homework_title"`              //作业标题
	CreateTime                int64                     `json:"create_time"`                 //发布时间
	Deadline                  int64                     `json:"deadline"`                    //截至时间
	Discipline                int                       `json:"discipline"`                  //学科
	HomeworkDescription       string                    `json:"homework_description"`        //作业描述
	TeacherId                 int64                     `json:"teacher_id"`                  //老师id
	TeacherName               string                    `json:"teacher_name"`                //老师名字
	SchoolId                  int64                     `json:"school_id"`                   //学校id
	Release                   int                       `json:"release"`                     //是否发布
	Annex                     []Annex                   `json:"annex"`                       //附件
}
type OriginalIncorrectQuestion struct {
	Tag   int `json:"tag"`
	Count int `json:"count"`
}
type SimilarQuestion struct {
	Tag   int `json:"tag"`
	Count int `json:"count"`
}

// StudentGetTaskReq 学生端得到所有任务的接口
type StudentGetTaskReq struct {
	StudentId string `form:"student_id"  binding:"required"` //当前用户登录id
	SubjectId int64  `form:"subject_id"  binding:"required"` //科目id
	StartTime int64  `form:"start_time" binding:"required"`  //开始时间
	TaskType  int64  `form:"task_type" binding:"required"`   //任务类型
	//Status    int64  `form:"status" binding:"required"`      // 状态
	EndTime            int64 `form:"end_time" binding:"required"` //结束时间
	TaskClassification int   `form:"task_classification" binding:"required"`

	//Page int64 `form:"page" binding:"required"`      //页码
	//Size int64 `form:"page_size" binding:"required"` //每页显示条数
	Page int64 `form:"page"`      //页码
	Size int64 `form:"page_size"` //每页显示条数
}

// 得到当前任务所有资源的接口
type GetAllResourceReq struct {
	TaskId    int `form:"task_id" binding:"required"`    //任务id
	StudentId int `form:"student_id" binding:"required"` // 学生id
	WrongTag  int `form:"wrong_tag"`
	//Page   int `form:"page"`
	//Size   int `form:"size"`
}

// 学生端得到题目信息接口
type TopicReq struct {
	ResourceId int `form:"resource_id" binding:"required"` //任务id
	StudentId  int `form:"student_id" binding:"required"`  //学生id
	WrongTag   int `form:"wrong_tag"`                      //错题标签
}

// 学生端得到题目信息接口
type GetQuestionByTaskIdReq struct {
	TaskId    int `form:"task_id" binding:"required"`    //任务id
	StudentId int `form:"student_id" binding:"required"` //学生id
	ClassId   int `form:"class_id" binding:"required"`   //班级id
}

// 得到待练习数量
type NotPracticeReq struct {
	StudentId int64 `form:"student_id"` //任务id
}

// 得到发布的任务信息
type GetTaskInfoReq struct {
	Page      int    `form:"page"`       //分页
	PageSize  int    `form:"page_size"`  //每一页的大小
	StartTime string `form:"start_time"` //开始时间
	EndTime   string `form:"end_time"`   //结束时间
	TaskName  string `form:"task_name"`  //任务名称
	TeacherId int    `form:"teacher_id"` //老师id
	ClassId   int    `form:"class_id"`   //班级id
	Release   int    `form:"release"`    //是否发布，0未发布，1发布
}

type StatisticsPendingCorrectionReq struct {
	TeacherId  int   `json:"teacher_id"`
	Discipline []int `json:"subject"`
}

// 创建分层
type CreateLayerReq struct {
	TeacherId int `json:"teacher_id" binding:"required"` //老师id
	SchoolId  int `json:"school_id" binding:"required"`  //学校id
	ClassId   int `json:"class_id" binding:"required"`   //班级id

}

// 获取分层列表
type GetLayerReq struct {
	TeacherId int `form:"teacher_id" json:"teacher_id"` //老师id
	ClassId   int `form:"class_id" json:"class_id"`     //班级id

}

// 获取分层列表
type AddStudentRelationReq struct {
	StudentIds []int `json:"student_ids"` //学生id数组
	LayerId    int   `json:"layer_id"`    //层id
	ClassId    int   `json:"class_id"`
}

// 根据分层id获取学生列表
type GetStudentListLayerReq struct {
	LayerId  []int `form:"layer_id" json:"layer_id"` //分层id
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

type SubmitTopicReq struct {
	TopicInfo      []*TopicInfo `json:"topic_info"`      //题目信息
	IsRetrain      int          `json:"is_retrain"`      // 是否是重练题目
	QuestionStruct int          `json:"question_struct"` //题目结构
}

type TopicInfo struct {
	TopicId      int             `json:"topic_id"`     //题目id
	TopicType    int             `json:"topic_type"`   //题目类型
	Response     string          `json:"response"`     //答题内容
	Score        int             `json:"score"`        //学生得分
	CompletedAt  int             `json:"completed_at"` //花费时间
	ResourceId   int             `json:"resource_id"`  //资源id
	StudentId    int             `json:"student_id"`   //学生id
	SubTopicInfo []*SubTopicInfo `json:"sub_topic_info"`
}
type SubTopicInfo struct {
	TopicId     int    `json:"topic_id"`     //题目id
	TopicType   int    `json:"topic_type"`   //题目类型
	Response    string `json:"response"`     //答题内容
	Score       int    `json:"score"`        //学生得分
	CompletedAt int    `json:"completed_at"` //花费时间
}

// 老师批改题目
type TeacherCorrectTopicReq struct {
	ChildrenTopicInfo []*ChildrenTopicInfo `json:"children_topic_info"` //子题目id
	TopicId           int                  `json:"topic_id"`            //题目id
	TopicType         int                  `json:"topic_type"`          //题目类型
	TeacherId         int                  `json:"teacher_id"`          //老师id
	TaskId            int                  `json:"task_id"`             //任务id
	StudentId         int                  `json:"student_id"`          //学生id
	TeacherEvaluate   string               `json:"teacher_evaluate"`    //老师评价
	TeacherCorrect    int                  `json:"teacher_correct"`     //老师批改结果 0：错误。1：正确。2：半对
	Retrain           int                  `json:"retrain"`             //0没有开启错题重练，1开启错题重练
}

// 任务催交
type TaskUrgeReq struct {
	TaskId int `form:"task_id" binding:"required"` //任务id
}
type ChildrenTopicInfo struct {
	TopicId         int    `json:"topic_id"`         //题目id
	TopicType       int    `json:"topic_type"`       //题目类型
	TeacherEvaluate string `json:"teacher_evaluate"` //老师评价
	TeacherCorrect  int    `json:"teacher_correct"`  //老师批改结果 0：错误。1：正确。2：半对
}

// 得到当前一周的任务请求
type OneWeekTaskReq struct {
	StartTime string `form:"start_time"`
	EndTime   string `form:"end_time"`
	StudentId int    `form:"student_id"`
}

// 获得答完题的题目信息
type GetFinishTopicInfoReq struct {
}

// TaskInfo 任务详情入参
type TaskInfo struct {
	TaskId  int `form:"task_id" json:"task_id"`   //任务id
	ClassId int `form:"class_id" json:"class_id"` //班级id
}
type ViewTaskQuestionReq struct {
	TaskId    int64 `form:"task_id" json:"task_id"`       //任务id
	StudentId int64 `form:"student_id" json:"student_id"` //学生id
	ClassId   int64 `form:"class_id" json:"class_id"`     //班级id
}
type GetQuestionResStudentListReq struct {
	TaskId     int64 `form:"task_id" json:"task_id"`         //任务id
	ClassId    int64 `form:"class_id" json:"class_id"`       //班级id
	QuestionId int64 `form:"question_id" json:"question_id"` //题目id
}
type ResponseOfDetailReq struct {
	TaskId     int64 `form:"task_id" json:"task_id"`         //任务id
	ClassId    int64 `form:"class_id" json:"class_id"`       //班级id
	QuestionId int64 `form:"question_id" json:"question_id"` //题目id
}

// 待批改任务列表
type PendingCorrectionList struct {
	TaskId  int `json:"task_id"`
	ClassId int `json:"class_id"`
}

// 学生端获得当前任务下面资源的接口
type PadGetResource struct {
	TaskId    int `json:"taskId"`     //任务id
	StudentId int `json:"student_id"` //学生id

}

// UpdateResourceStatusReq 更新资源状态请求结构体
type UpdateResourceStatusReq struct {
	StudentID int64   `json:"student_id"` // 学生ID
	Resources []int64 `json:"resources"`  // 资源列表，包含资源ID和耗时
	TaskId    int64   `json:"task_id"`
}

//// Resource 资源结构体
//type Resource struct {
//	ResourceID  int64 `json:"resource_id"`  // 资源ID
//	TimeConsume int   `json:"time_consume"` // 耗时（单位：秒）
//}

// 获得任务状态接口
type GetTaskStatusReq struct {
	StudentId          int    `form:"student_id"`
	Status             int    `form:"status"`
	CreateTime         string `form:"create_time"`
	EndTime            string `form:"end_time"`
	TaskType           int    `form:"task_type"`
	TaskClassification int    `form:"task_classification"`
	SubjectId          int    `form:"subject_id"`
	Page               int    `form:"page"`
	PageSize           int    `form:"page_size"`
}
type GetTaskBaseInfoReq struct {
	TaskID int64 `form:"task_id" json:"task_id" binding:"required"`
}
type PendingTaskOfDetailReq struct {
	TaskID int64 `form:"task_id" json:"task_id" binding:"required"`
}
type TaskOfDetailReq struct {
	TaskId  int `json:"task_id" form:"task_id" binding:"required"`
	ClassId int `json:"class_id"  form:"class_id"`
}
type ClassComparisonReq struct {
	TaskID int64 `form:"task_id" json:"task_id" binding:"required"`
}

type GradeOfDetailReq struct {
	TaskId       int     `form:"task_id" json:"task_id"  binding:"required"`   //任务id
	ClassId      int     `form:"class_id" json:"class_id"  binding:"required"` //班级id
	StudentName  string  `form:"student_name" json:"student_name" `            //学生姓名
	LowRate      float64 `form:"low_rate" json:"low_rate" `                    //最低正确率
	HighRate     float64 `form:"high_rate" json:"high_rate" `                  //最高正确率
	QuestionType int     `form:"question_type" json:"question_type" `          //题目类型 1主观题 2 客观题

	//Size        int64  `form:"size" json:"size" binding:"required,min=1,max=50"` //每页数量
	//Page        int64  `form:"page" json:"page" binding:"required,min=1" `       //页码
}
type StudentTopicReq struct {
	TaskID  int64 `form:"task_id" json:"task_id" binding:"required"`
	TopicID int64 `form:"question_id" json:"question_id" binding:"required"`
}

// 判断是否是重练任务
type IsRetainReq struct {
	TaskID    int64 `form:"task_id" json:"task_id" binding:"required"`
	TeacherId int   `form:"teacher_id" json:"teacher_id" binding:"required"`
}

// 学情报告
type StudyReportReq struct {
	StudentId   int    `form:"student_id" json:"student_id" binding:"required"`
	StudentName string `form:"student_name" json:"student_name" binding:"required"`
	AreaId      int    `form:"area_id" json:"area_id" binding:"required"`
	SchoolId    int    `form:"school_id" json:"school_id" binding:"required"`
	TaskId      int    `form:"task_id" json:"task_id" binding:"required"`
}

// 重练配置
type RetrainConfigReq struct {
	TaskId       int  `form:"task_id" json:"task_id" binding:"required"`
	PushMethod   int  `form:"push_method" json:"push_method"`            //推送方式
	RetrainTime  int  `form:"retrain_time" json:"retrain_time"`          //重练时间
	QuestionType *int `form:"question_type" json:"question_type"`        //推题类型
	IsOpen       *int `form:"is_open" json:"is_open" binding:"required"` //是否开启错题重练
}

// 处理催交和未完成数量
type DealTaskListReq struct {
	StudentId          int `form:"student_id" json:"student_id" binding:"required"`
	TaskClassification int `form:"task_classification" json:"task_classification" binding:"required"`
	StartTime          int `form:"start_time" json:"start_time"`
	EndTime            int `form:"end_time" json:"end_time"`
	Subject            int `form:"subject" json:"subject"`
}

// 删除任务
type DeleteTaskReq struct {
	TaskId int `form:"task_id" json:"task_id" binding:"required"`
}

// 手机app靶向精准练数据
type StatisticsTargetedTaskInformationReq struct {
	StudentId string `form:"student_id" json:"student_id" binding:"required"`
	Subject   int    `form:"subject" json:"subject" binding:"required"`
	StartTime int    `form:"start_time" json:"start_time" binding:"required"`
	EndTime   int    `form:"end_time" json:"end_time" binding:"required"`
}

// 改变待发布的任务的状态
type ChangeTaskStatusReq struct {
	TaskId  int `form:"task_id" json:"task_id" binding:"required"`
	Release int `form:"release" json:"release" binding:"required"`
}

// 获得待批改任务
type GetPendingTaskReq struct {
	TaskId string `form:"task_id" json:"task_id" binding:"required"`
}
