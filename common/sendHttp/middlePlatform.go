package sendHttp

import (
	"context"
	httpStruct "dreamEbagCommand/common/sendHttp/types"
	"dreamEbagCommand/global"
	"dreamEbagCommand/utils"
	"strconv"
	"strings"
)

const MiddlePlatUrlType = "middlePlatForm"

var MiddlePlatUrlMap = urlMap{
	"getSchoolList": "/api/v1/organ-contact/info/school/list", // 全量同步 -- 中台1.0通过组织机构ID分页查询所有学校信息
	//"getClassList":    "/api/v2/school/class/list",                            // 全量同步 -- 中台1.0通过学校ID和学期ID获取班级列表
	"getClassList":    "/api/v2/sync/school/class/list",                       // 全量同步 -- 中台1.0通过学校ID和学期ID获取班级列表
	"getSemesterList": "/api/v1/school/{school_id}/semester/enum",             // 全量同步 -- 中台1.0通过学校ID获取全部学期信息
	"getTeacherList":  "/api/v2/person/teacher/list/details",                  //全量同步 -- 中台1.0通过学校ID分页查询教师详情列表（包含班级任课信息）
	"getStudentList":  "/api/v2/school/class/student",                         // 全量同步 -- 中台1.0通过学校ID+学段+年级+班级ID获取所有学生信息
	"getDreamEbaId":   "/api/sync/data_relation_mapping/list/by_zhongtai_ids", // 用中台id换智慧课堂的id
	"getSchoolGrade":  "/api/v1/school/{school_id}/grade",                     // 获取学校年级
}

func init() {
	registerUrl(MiddlePlatUrlType, MiddlePlatUrlMap)
}

type MiddlePlatForm struct {
}

func (q *MiddlePlatForm) Config(ctx context.Context, urlKey string) (headers map[string]string, fullUrl string) {
	//设置请求头
	headers = make(map[string]string)
	config := global.ServerConfig.MiddleWare
	fullUrl = config.BaseUrl + urlMapping[MiddlePlatUrlType][urlKey]
	return
}

func (q *MiddlePlatForm) Request(ctx context.Context, method int, data map[string]interface{}, urlKey string, receiver interface{}) (err error) {
	headers, fullUrl := q.Config(ctx, urlKey)
	return utils.HTTPRequestByReceiver(method, fullUrl, data, headers, nil, receiver)
}

// GetSchoolList
//
//	@Description: 根据组织id获取学校列表(带分页)
//	@receiver q
//	@param ctx
//	@param page
//	@param pageSize
//	@param treeId
//	@param schoolName
//	@return resp
//	@return err
func (q *MiddlePlatForm) GetSchoolList(ctx context.Context, page, pageSize, treeId int, schoolName string) (resp httpStruct.MiddlePlatformSchoolListData, err error) {
	var data = map[string]interface{}{}
	if page > 0 {
		data["page"] = strconv.Itoa(page)
	}
	if pageSize > 0 {
		data["page_size"] = strconv.Itoa(pageSize)
	}
	if treeId > 0 {
		data["tree_id"] = strconv.Itoa(treeId)
	}
	if schoolName != "" {
		data["name"] = schoolName

	}
	var receiver httpStruct.MiddlePlatformSchoolListResp
	err = q.Request(ctx, utils.GET, data, "getSchoolList", &receiver)
	if err != nil {
		return
	}
	return receiver.Data, err
}

// GetSchoolTeacherList
//
//	@Description: 获取学校下的老师列表
//	@receiver q
//	@param ctx
//	@param page
//	@param pageSize
//	@param schoolId
//	@return resp
//	@return err
func (q *MiddlePlatForm) GetSchoolTeacherList(ctx context.Context, page, pageSize int, schoolId string) (resp httpStruct.MiddlePlatformTeacherListResp, err error) {
	var data = map[string]interface{}{}
	if page > 0 {
		data["page"] = strconv.Itoa(page)
	}
	if pageSize > 0 {
		data["page_size"] = strconv.Itoa(pageSize)
	}
	if schoolId != "" {
		data["school_id"] = schoolId

	}
	var receiver httpStruct.MiddlePlatformTeacherListResp
	err = q.Request(ctx, utils.GET, data, "getTeacherList", &receiver)
	if err != nil {
		return
	}
	return receiver, err
}

// GetSchoolClassList
//
//	@Description: 获取学校下的班级列表
//	@receiver q
//	@param ctx
//	@param page
//	@param pageSize
//	@param schoolId
//	@param semesterId
//	@return resp
//	@return err
func (q *MiddlePlatForm) GetSchoolClassList(ctx context.Context, page, pageSize int, schoolId, semesterId, classId string) (resp httpStruct.MiddlePlatformClassListData, err error) {
	var data = map[string]interface{}{}
	if page > 0 {
		data["page"] = strconv.Itoa(page)
	}
	if pageSize > 0 {
		data["page_size"] = strconv.Itoa(pageSize)
	}
	if schoolId != "" {
		data["school_id"] = schoolId

	}
	if semesterId != "" {
		data["semester_id"] = semesterId
	}
	if classId != "" {
		data["class_id"] = classId
	}
	var receiver httpStruct.MiddlePlatformClassListResp
	err = q.Request(ctx, utils.GET, data, "getClassList", &receiver)
	if err != nil {
		return
	}
	return receiver.Data, err
}

// GetSchoolStudentList
//
//	@Description: 获取学校下的学生列表
//	@receiver q
//	@param ctx
//	@param page
//	@param pageSize
//	@param schoolId
//	@param gradeId
//	@param classId
//	@param studentName
//	@return resp
//	@return err
func (q *MiddlePlatForm) GetSchoolStudentList(ctx context.Context, page, pageSize int, schoolId, gradeId, classId, studentName string) (resp httpStruct.MiddlePlatformStudentListData, err error) {
	var data = map[string]interface{}{}
	if page > 0 {
		data["page"] = strconv.Itoa(page)
	}
	if pageSize > 0 {
		data["page_size"] = strconv.Itoa(pageSize)
	}
	if schoolId != "" {
		data["school_id"] = schoolId

	}
	if gradeId != "" {
		data["grade_id"] = gradeId
	}
	if classId != "" {
		data["class_id"] = classId
	}
	if studentName != "" {
		data["student_name"] = studentName
	}
	var receiver httpStruct.MiddlePlatformStudentListResp
	err = q.Request(ctx, utils.GET, data, "getStudentList", &receiver)
	if err != nil {
		return
	}
	return receiver.Data, err
}

// GetSchoolSemesterList
//
//	@Description: 获取学校下的学期信息
//	@receiver q
//	@param ctx
//	@param schoolId
//	@return resp
//	@return err
func (q *MiddlePlatForm) GetSchoolSemesterList(ctx context.Context, schoolId string) (resp []httpStruct.MiddlePlatformSemesterInfo, err error) {
	var data = map[string]interface{}{}

	if schoolId != "" {
		data["school_id"] = schoolId

	}
	var receiver httpStruct.MiddlePlatformSemesterListResp
	headers, fullUrl := q.Config(ctx, "getSemesterList")
	requestUrl := strings.ReplaceAll(fullUrl, "{school_id}", schoolId)
	err = utils.HTTPRequestByReceiver(utils.GET, requestUrl, data, headers, nil, &receiver)

	if err != nil {
		return
	}
	return receiver.Data, err
}

// GetDreamEbaId
//
//	@Description: 用中台id换取智慧课堂的id
//	@receiver q
//	@param ctx
//	@param middleIds
//	@param dataType
//	@param DataSource
//	@return resp
//	@return err
func (q *MiddlePlatForm) GetDreamEbaId(ctx context.Context, middleIds string, dataType, DataSource string) (resp []httpStruct.GetDreamEbaIdData, err error) {
	var data = map[string]interface{}{
		"zhongtai_ids": middleIds,
		"data_type":    dataType,
		"data_sources": DataSource,
	}

	var receiver httpStruct.GetDreamEbaIdResp
	err = q.Request(ctx, utils.GET, data, "getDreamEbaId", &receiver)
	if err != nil {
		return
	}
	return receiver.Data, err
}

// GetSchoolGrade
//
//	@Description: 获取学校下的年级信息
//	@receiver m
//	@param ctx
//	@param schoolId
//	@return resp
//	@return err
func (q *MiddlePlatForm) GetSchoolGrade(ctx context.Context, schoolId string, gradeId int64) (resp httpStruct.GetSchoolGradeData, err error) {
	var data = map[string]interface{}{}

	if schoolId != "" {
		data["school_id"] = schoolId
	}
	if gradeId > 0 {
		data["grade_id"] = gradeId
	}

	var receiver httpStruct.GetSchoolGradeResp
	headers, fullUrl := q.Config(ctx, "getSchoolGrade")
	requestUrl := strings.ReplaceAll(fullUrl, "{school_id}", schoolId)
	err = utils.HTTPRequestByReceiver(utils.GET, requestUrl, data, headers, nil, &receiver)

	if err != nil {
		return
	}
	return receiver.Data, err
}
