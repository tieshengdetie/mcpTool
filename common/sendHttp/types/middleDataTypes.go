package types

type TargetedStudentListResp struct {
	Page     int                   `json:"page"`
	PageSize int                   `json:"page_size"`
	Total    int                   `json:"total"`
	List     []TargetedStudentList `json:"list"`
}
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
type TargetedStudentList struct {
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

type GetTeachingStudentListResp struct {
	Code int `json:"code"`
	Data struct {
		Page     int                   `json:"page"`
		PageSize int                   `json:"page_size"`
		Total    int                   `json:"total"`
		List     []TeachingStudentList `json:"list"`
	} `json:"data"`
	Msg string `json:"msg"`
}

type TeachingStudentList struct {
	StudentInfo     StudentInfo     `json:"student_info"`
	SchoolClassInfo SchoolClassInfo `json:"school_class_info"`
	//StudentParentList []string        `json:"student_parent_list"`
}

type StudentInfo struct {
	StudentId     string `json:"student_id"`
	Username      string `json:"username"`
	GenderCode    string `json:"gender_code"`
	GenderName    string `json:"gender_name"`
	Phone         string `json:"phone"`
	CardTypeCode  string `json:"card_type_code"`
	CardTypeName  string `json:"card_type_name"`
	CardNumber    string `json:"card_number"`
	StudentIdCode string `json:"student_id_code"`
	StudentCode   string `json:"student_code"`
	Account       string `json:"account"`
	EthnicCode    string `json:"ethnic_code"`
	EthnicName    string `json:"ethnic_name"`
	Birthday      string `json:"birthday"`
	ExternalId    string `json:"external_id"`
}
type SchoolClassInfo struct {
	SchoolId   string `json:"school_id"`
	SchoolName string `json:"school_name"`
	GradeId    string `json:"grade_id"`
	GradeCode  string `json:"grade_code"`
	GradeNum   int    `json:"grade_num"`
	GradeName  string `json:"grade_name"`
	ClassId    string `json:"class_id"`
	ClassName  string `json:"class_name"`
	ClassType  string `json:"class_type"`
}
