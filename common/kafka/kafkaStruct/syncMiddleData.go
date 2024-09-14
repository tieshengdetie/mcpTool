package kafkaStruct

import "time"

type CommonResp struct {
	Database  string            `json:"database"`
	Es        int64             `json:"es"`
	ID        int               `json:"id"`
	IsDdl     bool              `json:"isDdl"`
	MysqlType map[string]string `json:"mysqlType"`
	PkNames   []string          `json:"pkNames"`
	Sql       string            `json:"sql"`
	SqlType   map[string]int    `json:"sqlType"`
	Table     string            `json:"table"`
	Ts        int64             `json:"ts"`
	Type      string            `json:"type"`
}
type OrganizationSchool struct {
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	DeletedAt         *time.Time `json:"deleted_at,omitempty"`
	SchoolID          int64      `json:"school_id"`
	Name              string     `json:"name"`
	ExternalID        string     `json:"external_id"`
	OrgCode           string     `json:"org_code"`
	Address           string     `json:"address"`
	AreaName          string     `json:"area_name"`
	AreaID            string     `json:"area_id"`
	StreetName        string     `json:"street_name"`
	ProvinceName      string     `json:"province_name"`
	ProvinceID        string     `json:"province_id"`
	CityName          string     `json:"city_name"`
	CityID            string     `json:"city_id"`
	OrganizedTypeCode string     `json:"organized_type_code"`
	TeachingTypeCode  string     `json:"teaching_type_code"`
}

type SchoolEvent struct {
	Data []OrganizationSchool `json:"data"`
	Old  []OrganizationSchool `json:"old"`
	CommonResp
}

type SchoolClass struct {
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	DeletedAt        *time.Time `json:"deleted_at,omitempty"`
	ClassID          int64      `json:"class_id"`
	Name             string     `json:"name"`
	YearOfEnrollment int        `json:"year_of_enrollment"`
	AcademyID        int64      `json:"academy_id"`
	SpecialtyID      int64      `json:"specialty_id"`
	GradeID          int64      `json:"grade_id"`
	SemesterID       int64      `json:"semester_id"`
	Graduated        string     `json:"graduated"`
	SchoolID         int64      `json:"school_id"`
	ClassType        string     `json:"class_type"`
	Members          int64      `json:"members"`
	TeacherID        int64      `json:"teacher_id"`
	ExternalID       string     `json:"external_id"`
}
type ClassEvent struct {
	Data []SchoolClass `json:"data"`
	Old  []SchoolClass `json:"old"`
	CommonResp
}
type Person struct {
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
	PersonId     int64  `json:"person_id"`
	Username     string `json:"username"`
	SexCode      string `json:"sex_code"`
	Phone        string `json:"phone"`
	CardTypeCode string `json:"card_type_code"`
	CardNumber   string `json:"card_number"`
	ExternalId   string `json:"external_id"`
	Status       int8   `json:"status"`
}
type PersonEvent struct {
	Data []Person `json:"data"`
	Old  []Person `json:"old"`
	CommonResp
}
