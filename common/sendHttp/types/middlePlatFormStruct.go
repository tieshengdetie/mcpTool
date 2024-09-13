package types

import "time"

// BaseResp 中天1.0和中台2.0返回响应的基本结构体
type BaseResp struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

// MiddlePlatformSchoolInfo 中台1.0返回学校列表的data数据的切片元素结构
type MiddlePlatformSchoolInfo struct {
	SchoolId          string `json:"id"`                  // 中台1.0的学校id
	SchoolName        string `json:"name"`                // 学校名字
	OrgCode           string `json:"org_code"`            // 组织码
	Address           string `json:"address"`             // 学校地址
	AreaCode          int    `json:"area_id,string"`      // 区地区码
	AreaName          string `json:"area_name"`           // 区名称
	StreetName        string `json:"street_name"`         // 街道名称
	ProvinceName      string `json:"province_name"`       // 省名称
	ProvinceId        int    `json:"province_id,string"`  // 省地区码
	CityName          string `json:"city_name"`           // 市名称
	CityId            int    `json:"city_id,string"`      // 市地区码
	TeachingTypeCode  string `json:"teaching_type_code"`  // 学段码
	TeachingTypeName  string `json:"teaching_type_name"`  // 学段名称
	OrganizedTypeCode string `json:"organized_type_code"` // 组织类型码
	OrganizedTypeName string `json:"organized_type_name"` // 组织类型名称
	ExternalId        string `json:"external_id"`         // 对应的地区数据的外部学校id
}

// MiddlePlatformSchoolListData 中台1.0获取学校列表的data结构体
type MiddlePlatformSchoolListData struct {
	Page     int                        `json:"page"`
	PageSize int                        `json:"page_size"`
	Total    int                        `json:"total"`
	List     []MiddlePlatformSchoolInfo `json:"list"`
}

// MiddlePlatformSchoolListResp 中台1.0返回响应学校的全部结构体
type MiddlePlatformSchoolListResp struct {
	BaseResp
	Data MiddlePlatformSchoolListData `json:"data"`
}

// 中台1.0返回教师列表的data数据的切片元素结构
type MiddlePlatformTeacherInfo struct {
	PersonId   string                               `json:"person_id"`   // 中台1.0的教师id
	Name       string                               `json:"name"`        // 教师名称
	Phone      string                               `json:"phone"`       // 教师号码
	SexCode    string                               `json:"sex_code"`    // 性别code
	SexName    string                               `json:"sex_name"`    // 性别名称
	ClassList  []MiddlePlatformTeacherClassListInfo `json:"class_list"`  // 授课班级
	ExternalId string                               `json:"external_id"` // 对应的地区数据的外部教师id
}

// 中台1.0返回响应学期的教师数据全部结构体
type MiddlePlatformTeacherListResp struct {
	BaseResp
	Total int                         `json:"total"`
	Data  []MiddlePlatformTeacherInfo `json:"data"`
}

// 中台1.0返回教师的教师班级data数据的切片元素结构
type MiddlePlatformTeacherClassListInfo struct {
	Id            string            `json:"id"`              // 中台1.0的班级id
	ClassName     string            `json:"class_name"`      // 班级名称
	ClassType     string            `json:"class_type"`      // 班级类型
	ClassTypeName string            `json:"class_type_name"` // 班级类型名称
	GradeId       string            `json:"grade_id"`        // 年级id
	GradeCode     string            `json:"grade_code"`      // 年级code
	GradeName     string            `json:"grade_name"`      // 年级名称
	GradeNum      int               `json:"grade_num"`       // 年级数字
	SemesterId    string            `json:"semester_id"`     // 学期id
	SemesterCode  string            `json:"semester_code"`   // 学期code
	SemesterName  string            `json:"semester_name"`   // 学期名称
	SemesterYear  string            `json:"semester_year"`   // 学期学年
	SchoolId      string            `json:"school_id"`       // 中台1.0的学校id
	SchoolName    string            `json:"school_name"`     // 学校名称
	SubjectList   []SubjectListInfo `json:"subject_list"`    // 班级任课信息
}

// 中台1.0返回班级任课信息数据的切片元素结构
type SubjectListInfo struct {
	Code string `json:"code"` // 科目code
	Name string `json:"name"` // 科目名称
	Num  int    `json:"num"`  // 科目数字
}

// 中台1.0获取班级列表的data结构体
type MiddlePlatformClassListData struct {
	Page     int                       `json:"page"`
	PageSize int                       `json:"page_size"`
	Total    int                       `json:"total"`
	List     []MiddlePlatformClassInfo `json:"list"`
}

// 中台1.0返回班级列表的data数据的切片元素结构
type MiddlePlatformClassInfo struct {
	SchoolId      string `json:"school_id"`       // 中台1.0的学校id
	SchoolName    string `json:"school_name"`     // 学校名字
	ClassId       string `json:"class_id"`        // 班级id
	ClassName     string `json:"class_name"`      // 班级名称
	ClassType     string `json:"class_type"`      // 班级类型
	ClassTypeName string `json:"class_type_name"` // 班级类型名称
	GradeId       string `json:"grade_id"`        // 年级id
	GradeCode     string `json:"grade_code"`      // 年级code
	GradeName     string `json:"grade_name"`      // 年级code名称
	SemesterId    string `json:"semester_id"`     // 学期id
	SemesterCode  string `json:"semester_code"`   // 学期code
	SemesterName  string `json:"semester_name"`   // 学期code名称
	SemesterYear  string `json:"semester_year"`   // 学期学年
	StudentCount  int    `json:"student_count"`   // 学生数量
	TeacherCount  int    `json:"teacher_count"`   // 教师数量
	TeacherId     string `json:"teacher_id"`      // 教师id
	ExternalId    string `json:"external_id"`     // 对应的地区数据的外部班级id
}

// 中台1.0返回响应班级的全部结构体
type MiddlePlatformClassListResp struct {
	BaseResp
	Data MiddlePlatformClassListData `json:"data"`
}

// 中台1.0获取学生列表的data结构体
type MiddlePlatformStudentListData struct {
	Page     int                         `json:"page"`
	PageSize int                         `json:"page_size"`
	Total    int                         `json:"total"`
	List     []MiddlePlatformStudentInfo `json:"list"`
}

// 中台1.0返回学生列表的data数据的切片元素结构
type MiddlePlatformStudentInfo struct {
	StudentInfo     StudentDetail    `json:"student_info"`      // 中台1.0的学生基本信息
	SchoolClassInfo StudentClassInfo `json:"school_class_info"` // 中台1.0的学生的绑定班级信息
}

// 中台1.0返回学生列表的data数据的切片的学生基本元素结构
type StudentDetail struct {
	StudentId    string `json:"student_id"`     // 中台1.0的学生id
	Username     string `json:"username"`       // 学生名称
	GenderCode   string `json:"gender_code"`    // 性别code
	GenderName   string `json:"gender_name"`    // 性别名称
	Phone        string `json:"phone"`          // 学生电话号码
	CardTypeCode string `json:"card_type_code"` // 身份证code
	CardTypeName string `json:"card_type_name"` // 身份证名称
	CardNumber   string `json:"card_number"`    // 身份证号码
	ExternalId   string `json:"external_id"`    // 对应的地区数据的外部学生id
}

// 中台1.0返回学生列表的data数据的切片的学生绑定班级元素结构
type StudentClassInfo struct {
	SchoolId   string `json:"school_id"`   // 中台1.0的学校id
	SchoolName string `json:"school_name"` // 学校名字
	GradeId    string `json:"grade_id"`    // 年级id
	GradeCode  string `json:"grade_code"`  // 年级code
	GradeNum   int    `json:"grade_num"`   // 年级数字
	GradeName  string `json:"grade_name"`  // 年级名称
	ClassId    string `json:"class_id"`    // 班级id
	ClassName  string `json:"class_name"`  // 班级名称
}

// 中台1.0返回响应学生的全部结构体
type MiddlePlatformStudentListResp struct {
	BaseResp
	Data MiddlePlatformStudentListData `json:"data"`
}

// MiddlePlatformSemesterInfo 中台1.0返回学期列表的data数据的切片元素结构
type MiddlePlatformSemesterInfo struct {
	SemesterId       string `json:"semester_id"`        // 中台1.0的学期id
	AcademicYear     int    `json:"academic_year"`      // 学年
	AcademicYearName string `json:"academic_year_name"` // 学年名称
	SemesterCode     string `json:"semester_code"`      // 学期code
	SemesterName     string `json:"semester_name"`      // 学期名称
	StartAt          int    `json:"start_at"`           // 开始时间
	EndAt            int    `json:"end_at"`             // 结束时间
}

// MiddlePlatformSemesterListResp 中台1.0返回响应学期的全部结构体
type MiddlePlatformSemesterListResp struct {
	BaseResp
	Data []MiddlePlatformSemesterInfo `json:"data"`
}

type GetDreamEbaIdResp struct {
	Code int                 `json:"code"`
	Data []GetDreamEbaIdData `json:"data"`
	Msg  string              `json:"msg"`
}

type GetDreamEbaIdData struct {
	ID          int       `json:"ID"`
	ZhongTaiID  string    `json:"ZhongTaiID"`
	ExternalID  string    `json:"ExternalID"`
	DataType    int       `json:"DataType"`
	DataSources int       `json:"DataSources"`
	CreatedAt   time.Time `json:"CreatedAt"`
	UpdatedAt   time.Time `json:"UpdatedAt"`
}

// Grade 结构体
type Grade struct {
	GradeID      string `json:"grade_id"`
	GradeCode    string `json:"grade_code"`
	GradeName    string `json:"grade_name"`
	AcademicCode string `json:"academic_code"`
	AcademicName string `json:"academic_name"`
	SectionCode  string `json:"section_code"`
	SectionName  string `json:"section_name"`
	ClassSum     int    `json:"class_sum"`
	StudentSum   int    `json:"student_sum"`
}

// Data 结构体
type GetSchoolGradeData struct {
	Page     int     `json:"page"`
	PageSize int     `json:"page_size"`
	Total    int     `json:"total"`
	Data     []Grade `json:"data"`
}

// GetSchoolGradeResp Response 结构体
type GetSchoolGradeResp struct {
	BaseResp
	Data GetSchoolGradeData `json:"data"`
}
