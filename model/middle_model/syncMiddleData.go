package middle_model

import "time"

type SyncExternalData struct {
	Id          int64     `json:"id" gorm:"column:id;primaryKey"`
	ZhongtaiId  string    `json:"zhongtai_id" gorm:"column:zhongtai_id;not null"`
	ExternalId  string    `json:"external_id" gorm:"column:external_id;not null"`
	DataType    int64     `json:"data_type" gorm:"column:data_type;not null"`
	DataSources int64     `json:"data_sources" gorm:"column:data_sources;not null"`
	CreatedAt   time.Time `json:"created_at" gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"column:updated_at;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"`
}

func (*SyncExternalData) TableName() string {
	return "sync_external_data"
}

type OrganizationSchool struct {
	CreatedAt     time.Time `json:"created_at" gorm:"column:created_at;type:datetime;comment:'创建时间'"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"column:updated_at;type:datetime;comment:'更新时间'"`
	SchoolId      int64     `json:"school_id" gorm:"column:school_id;type:bigint;primaryKey;autoIncrement;comment:'学校ID'"`
	SchoolName    string    `json:"school_name" gorm:"column:school_name;not null;comment:'学校名称'"`
	Location      string    `json:"location" gorm:"column:location;comment:'学校位置'"`
	EstablishedAt time.Time `json:"established_at" gorm:"column:established_at;type:datetime;comment:'建校时间'"`
	ContactEmail  string    `json:"contact_email" gorm:"column:contact_email;comment:'联系邮箱'"`
	ContactPhone  string    `json:"contact_phone" gorm:"column:contact_phone;comment:'联系电话'"`
	Status        int64     `json:"status" gorm:"column:status;type:tinyint;not null;default:1;comment:'学校状态：1正常，2禁用'"`
}

func (*OrganizationSchool) TableName() string {
	return "t_organization_school"
}

type Person struct {
	CreatedAt    time.Time `json:"created_at" gorm:"column:created_at;type:datetime;comment:'创建时间'"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"column:updated_at;type:datetime;comment:'更新时间'"`
	PersonId     int64     `json:"person_id" gorm:"column:person_id;type:bigint;primaryKey;autoIncrement;comment:'人员ID'"`
	Username     string    `json:"username" gorm:"column:username;not null;comment:'姓名'"`
	SexCode      string    `json:"sex_code" gorm:"column:sex_code;not null;comment:'性别，字典表引用'"`
	Phone        string    `json:"phone" gorm:"column:phone;type:varchar(20);comment:'手机号'"`
	CardTypeCode string    `json:"card_type_code" gorm:"column:card_type_code;type:varchar(32);comment:'证件类型，字典表引用'"`
	CardNumber   string    `json:"card_number" gorm:"column:card_number;type:varchar(191);comment:'证件号码'"`
	ExternalId   string    `json:"external_id" gorm:"column:external_id;type:varchar(191);comment:'第三方ID'"`
	Status       int64     `json:"status" gorm:"column:status;type:tinyint;not null;default:1;comment:'人员状态：1正常，2禁用'"`
}

func (*Person) TableName() string {
	return "t_person"
}

type SchoolClass struct {
	CreatedAt        time.Time `json:"created_at" gorm:"column:created_at;type:datetime"`
	UpdatedAt        time.Time `json:"updated_at" gorm:"column:updated_at;type:datetime"`
	DeletedAt        time.Time `json:"deleted_at" gorm:"column:deleted_at;type:datetime"`
	ClassId          int64     `json:"class_id" gorm:"column:class_id;type:bigint;primaryKey;autoIncrement;comment:'主键ID'"`
	Name             string    `json:"name" gorm:"column:name;not null;comment:'班级名称'"`
	YearOfEnrollment int64     `json:"year_of_enrollment" gorm:"column:year_of_enrollment;type:int;not null;default:0;comment:'入学年份'"`
	AcademyId        int64     `json:"academy_id" gorm:"column:academy_id;type:bigint;default:0;comment:'学院ID'"`
	SpecialtyId      int64     `json:"specialty_id" gorm:"column:specialty_id;type:bigint;default:0;comment:'专业ID'"`
	GradeId          int64     `json:"grade_id" gorm:"column:grade_id;type:bigint;default:0;comment:'年级ID'"`
	SemesterId       int64     `json:"semester_id" gorm:"column:semester_id;type:bigint;default:0;comment:'学期ID'"`
	Graduated        string    `json:"graduated" gorm:"column:graduated;type:varchar(191);default:'0';comment:'是否毕业编码'"`
	SchoolId         int64     `json:"school_id" gorm:"column:school_id;type:bigint;not null;default:0;comment:'学校ID'"`
	ClassType        string    `json:"class_type" gorm:"column:class_type;type:varchar(191);default:'';comment:'班级类型编码'"`
	Members          int64     `json:"members" gorm:"column:members;type:bigint;not null;default:0;comment:'班级人数'"`
	TeacherId        int64     `json:"teacher_id" gorm:"column:teacher_id;type:bigint;not null;comment:'班主任ID'"`
	ExternalId       string    `json:"external_id" gorm:"column:external_id;type:varchar(191);default:null;comment:'第三方ID'"`
}

func (*SchoolClass) TableName() string {
	return "t_school_class"
}

type SchoolClassStudentContact struct {
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt time.Time `json:"updated_at" gorm:"column:updated_at"`
	SchoolId  int64     `json:"school_id" gorm:"column:school_id;not null;comment:'学校ID'"`
	ClassId   int64     `json:"class_id" gorm:"column:class_id;not null;comment:'班级id'"`
	StudentId int64     `json:"student_id" gorm:"column:student_id;not null;comment:'学生id'"`
	Status    int64     `json:"status" gorm:"column:status;default:1;comment:'1是当前班级，2为历史班级'"`
	RecordId  int64     `json:"record_id" gorm:"column:record_id"`
}

func (*SchoolClassStudentContact) TableName() string {
	return "t_school_class_student_contact"
}

type SchoolClassTeacherContact struct {
	CreatedAt   time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"column:updated_at"`
	SchoolId    int64     `json:"school_id" gorm:"column:school_id;not null;comment:'学校ID'"`
	TeacherId   int64     `json:"teacher_id" gorm:"column:teacher_id;not null;comment:'老师ID'"`
	SubjectCode string    `json:"subject_code" gorm:"column:subject_code;not null;comment:'表编码'"`
	ClassId     int64     `json:"class_id" gorm:"column:class_id;not null;comment:'班级ID'"`
	Status      int64     `json:"status" gorm:"column:status;default:1;comment:'1是当前任教，2是历史任教'"`
	RecordId    int64     `json:"record_id" gorm:"column:record_id;primary_key;auto_increment"`
}

func (*SchoolClassTeacherContact) TableName() string {
	return "t_school_class_teacher_contact"
}

type SchoolGrade struct {
	CreatedAt    time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"column:updated_at"`
	GradeId      int64     `json:"grade_id" gorm:"column:grade_id;not null;comment:'年级ID';primary_key"`
	SchoolId     int64     `json:"school_id" gorm:"column:school_id;default:null;comment:'学校ID'"`
	GradeCode    string    `json:"grade_code" gorm:"column:grade_code;default:null;comment:'年级编码'"`
	SectionCode  string    `json:"section_code" gorm:"column:section_code;default:null;comment:'学段编码'"`
	SectionName  string    `json:"section_name" gorm:"column:section_name;default:null"`
	AcademicCode string    `json:"academic_code" gorm:"column:academic_code;not null;default:'';comment:'学制'"`
	ExternalId   string    `json:"external_id" gorm:"column:external_id;default:null;unique;comment:'第三方ID'"`
}

func (*SchoolGrade) TableName() string {
	return "t_school_grade"
}

type OrganizationPersonContact struct {
	CreatedAt *time.Time `json:"created_at" gorm:"column:created_at;comment:'创建时间';default:NULL"`
	UpdatedAt *time.Time `json:"updated_at" gorm:"column:updated_at;comment:'更新时间';default:NULL"`
	PersonId  int64      `json:"person_id" gorm:"primaryKey;column:person_id;comment:'人员Id';not null"`
	OrganType string     `json:"organ_type" gorm:"primaryKey;column:organ_type;comment:'组织类型';type:varchar(20);not null"`
	OrganId   int64      `json:"organ_id" gorm:"primaryKey;column:organ_id;comment:'组织Id';not null"`
}

// TableName sets the insert table name for this struct type
func (*OrganizationPersonContact) TableName() string {
	return "t_organization_person_contact"
}
