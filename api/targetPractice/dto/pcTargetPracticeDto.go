package dto

// TargetPracticeReq 定义了获取个性化靶向数据统计的请求参数
type TargetPracticeReq struct {
	ClassID    string `form:"class_id" json:"class_id"`
	StartTime  int64  `form:"start_time" binding:"required" json:"start_time"`
	EndTime    int64  `form:"end_time" binding:"required" json:"end_time"`
	SubjectID  string `form:"subject_id" binding:"required" json:"subject_id"` // 修改为 string 类型以支持 "all"
	TaskFrom   string `form:"task_from" binding:"required" json:"task_from"`
	StudentIDs string `form:"student_ids" json:"student_ids"`
	SchoolID   string `form:"school_id" json:"school_id" binding:"required"`
}

// GetLayeredStudentListReq  定义了获取个性化靶向分层的请求参数
type GetLayeredStudentListReq struct {
	LayerType  int    `form:"layer_type" json:"layer_type" binding:"required"`
	ClassID    int64  `form:"class_id" json:"class_id" binding:"required"`
	StartTime  int64  `form:"start_time" binding:"required" json:"start_time"`
	EndTime    int64  `form:"end_time" binding:"required" json:"end_time"`
	StudentIDs string `form:"student_ids" json:"student_ids"`
	TeacherID  int64  `form:"teacher_id" json:"teacher_id" binding:"required"`
	SchoolID   int64  `form:"school_id" json:"school_id" binding:"required"`
	TaskFrom   string `form:"task_from" binding:"required" json:"task_from"`
}

// UpdateLayeredStudentListReq 定义了更新个性化靶向分层的请求参数
type UpdateLayeredStudentListReq struct {
	//LayerType        int     `form:"layer_type" json:"layer_type" binding:"required"`
	ClassID string `form:"class_id" json:"class_id" binding:"required"`
	//StartTime        int64   `form:"start_time" binding:"required" json:"start_time"`
	//EndTime          int64   `form:"end_time" binding:"required" json:"end_time"`
	//SubjectID        string  `form:"subject_id" binding:"required" json:"subject_id"`
	//StudentIDs       string  `form:"student_ids" json:"student_ids"`
	TeacherID string `form:"teacher_id" json:"teacher_id" binding:"required"`
	SchoolID  string `form:"school_id" json:"school_id" binding:"required"`
	//CLayerAccuracy   float64 `form:"clayer_accuracy" json:"clayer_accuracy"`
	//BLayerAccuracy   float64 `form:"blayer_accuracy" json:"blayer_accuracy"`
	//TaskFrom         string  `form:"task_from" json:"task_from"`
	ALayerStudentIDs string `form:"alayer_student_ids" json:"alayer_student_ids"` // 新增A分层学生ID列表
	BLayerStudentIDs string `form:"blayer_student_ids" json:"blayer_student_ids"` // 新增B分层学生ID列表
	CLayerStudentIDs string `form:"clayer_student_ids" json:"clayer_student_ids"` // 新增C分层学生ID列表
}

// CreateLayerReq 创建分层
type CreateLayerReq struct {
	TeacherId int64 `json:"teacher_id" binding:"required"` //老师id
	SchoolId  int64 `json:"school_id" binding:"required"`  //学校id
	ClassId   int64 `json:"class_id" binding:"required"`   //班级id
}

// GetLayerReq 获取分层列表
type GetLayerReq struct {
	TeacherId int64 `form:"teacher_id" json:"teacher_id"` //老师id
	ClassId   int64 `form:"class_id" json:"class_id"`     //班级id
}

type LayerStudent struct {
	LayerId    int64   `json:"layer_id"`
	StudentIds []int64 `json:"student_ids"`
}

type AddStudentRelationReq struct {
	ClassId       int64          `json:"class_id"`
	LayerStudents []LayerStudent `json:"layer_students"`
}

// GetStudentListLayerReq 根据分层id获取学生列表
type GetStudentListLayerReq struct {
	LayerId  []int64 `form:"layer_id" json:"layer_id"` //分层id
	Page     int64   `json:"page"`
	PageSize int64   `json:"page_size"`
}

// PersonalizedStudentDetailsReq 定义了获取个性化靶向学生详情的请求参数
type PersonalizedStudentDetailsReq struct {
	StartTime int64  `form:"start_time" json:"start_time" binding:"required"`
	EndTime   int64  `form:"end_time" json:"end_time" binding:"required"`
	StudentID string `form:"student_id" json:"student_id" binding:"required"`
}

// StudentAccuracyByDateReq  定义了获取个性化靶向学生详情的请求参数
type StudentAccuracyByDateReq struct {
	StartTime int64  `form:"start_time" json:"start_time" binding:"required"`
	EndTime   int64  `form:"end_time" json:"end_time" binding:"required"`
	StudentID string `form:"student_id" json:"student_id" binding:"required"`
	TaskFrom  string `form:"task_from" binding:"required" json:"task_from"`
}

type StudentTaskStatisticsReq struct {
	StudentID string `form:"student_id" binding:"required" json:"student_id"`
	StartTime int64  `form:"start_time" binding:"required" json:"start_time"`
	EndTime   int64  `form:"end_time" binding:"required" json:"end_time"`
	SubjectID string `form:"subject_id"  binding:"required" json:"subject_id"`
}

// KnowledgeTreeReq 知识点靶向练习请求参数
type KnowledgeTreeReq struct {
	SchoolID      string `form:"school_id" json:"school_id"`
	ClassID       string `form:"class_id" json:"class_id"`
	ClassType     int    `form:"class_type" json:"class_type"` // 班级类型（1行政班，2教学班，3靶向班）
	GradeID       int    `form:"grade_id" json:"grade_id"`
	SubjectID     int    `form:"subject_id"  json:"subject_id"`
	StudentID     string `form:"student_id" json:"student_id"`
	StageID       int    `form:"stage" json:"stage_id"`
	Compare       int    `form:"compare"  json:"compare"`                                      // 年级对比筛选（默认不传年级平均，1-10对应前10-100）
	LastFrequency int    `form:"last_frequency" json:"last_frequency" validate:"gte=0,lte=20"` // 最近次数，0-20
	StartTime     int64  `form:"start_time" binding:"required" json:"start_time"`
	EndTime       int64  `form:"end_time" binding:"required" json:"end_time"`
}

// KnowledgeRecordReq 知识点靶向练习请求参数
type KnowledgeRecordReq struct {
	SchoolID      string `form:"school_id" json:"school_id"`
	ClassID       string `form:"class_id" json:"class_id"`
	ClassType     int    `form:"class_type" json:"class_type"` // 班级类型（1行政班，2教学班，3靶向班）
	GradeID       int    `form:"grade_id" json:"grade_id"`
	SubjectID     int    `form:"subject_id"  json:"subject_id"`
	StageID       int    `form:"stage" json:"stage_id"`
	KnowledgeID   int    `form:"knowledge_id" json:"knowledge_id"` // 知识点ID
	Compare       string `form:"compare"  json:"compare"`
	StudentID     string `form:"student_id" json:"student_id"`
	LastFrequency int    `form:"last_frequency" json:"last_frequency" validate:"gte=0,lte=20"` // 最近次数，0-20
	StartTime     int64  `form:"start_time" binding:"required" json:"start_time"`
	EndTime       int64  `form:"end_time" binding:"required" json:"end_time"`
}

// KnowledgeStudentReq 知识点靶向练习请求参数
type KnowledgeStudentReq struct {
	SchoolID      string `form:"school_id" json:"school_id"`
	ClassID       string `form:"class_id" json:"class_id"`
	ClassType     int    `form:"class_type" json:"class_type"` // 班级类型（1行政班，2教学班，3靶向班）
	GradeID       int    `form:"grade_id" json:"grade_id"`
	SubjectID     int    `form:"subject_id"  json:"subject_id"`
	StageID       int    `form:"stage" json:"stage_id"`
	KnowledgeID   int    `form:"knowledge_id" json:"knowledge_id"` // 知识点ID
	StudentName   string `form:"student_name" json:"student_name"`
	ThanRate      int    `form:"than_rate" json:"than_rate"`                                   // 得分率高于
	ThanCount     int    `form:"than_count" json:"than_count"`                                 // 题量高于
	LastFrequency int    `form:"last_frequency" json:"last_frequency" validate:"gte=0,lte=20"` // 最近次数，0-20
	StartTime     int64  `form:"start_time" binding:"required" json:"start_time"`
	EndTime       int64  `form:"end_time" binding:"required" json:"end_time"`
}

// PracticeInfoReq 家长端获取知识点薄弱练详情
type PracticeInfoReq struct {
	SchoolID     string `form:"school_id" json:"school_id"`
	ClassID      string `form:"class_id" json:"class_id"`
	GradeID      int    `form:"grade_id" json:"grade_id"`
	StudentID    string `form:"student_id" json:"student_id"`
	SubjectID    int    `form:"subject_id"  json:"subject_id"`
	StageID      int    `form:"stage" json:"stage_id"`
	PracticeTime string `form:"practice_time" json:"practice_time"`
}

// PracticeInfoReq 家长端获取知识点薄弱练详情
type LearningSituationReq struct {
	SchoolID     string `form:"school_id" json:"school_id"`
	ClassID      string `form:"class_id" json:"class_id"`
	GradeID      int    `form:"grade_id" json:"grade_id"`
	StudentID    string `form:"student_id" json:"student_id"`
	SubjectID    int    `form:"subject_id"  json:"subject_id"`
	StageID      int    `form:"stage" json:"stage_id"`
	PracticeTime string `form:"practice_time" json:"practice_time"`
}
