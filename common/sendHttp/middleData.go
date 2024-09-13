package sendHttp

import (
	"context"
	"dreamEbagCommand/api/targetPractice/vo"
	"dreamEbagCommand/common/sendHttp/types"
	"dreamEbagCommand/global"
	"dreamEbagCommand/utils"
	"encoding/json"
	"errors"
	"fmt"
)

var MiddleClient middleCurl

const (
	MiddleUrlType      = "middle"
	AdminisClassParam  = "class_category|1001" // 行政班
	TeachingClassParam = "class_category|1002" // 教学班
)

const (
	AdminisClass  = iota + 1 // 行政班
	TeachingClass            // 教学班
	TargetedClass            // 靶向班
)

var MiddleUrlMap = urlMap{
	"getSchoolClass":          "/service/v1/school/info/school/class",
	"getStudentsInfo":         "/service/v1/person/info/students",
	"getTeachingStudentsList": "/api/ai/v1/school/class/teaching/student", // 获取教学、行政班学生列表
	"getTargetedStudentsList": "/api/ai/v1/school/class/targeted/student", // 获取靶向班学生列表
}

func init() {
	registerUrl(MiddleUrlType, MiddleUrlMap)
}

type middleCurl struct {
}

// Config    配置请求
func (m *middleCurl) Config(ctx context.Context, urlKey string) (headers map[string]string, fullUrl string) {
	//设置请求头
	headers = make(map[string]string)
	tokenInfo := ctx.Value("tokenInfo")
	switch tokenInfo.(type) {
	case map[string]string:
		headers = tokenInfo.(map[string]string)
	}
	//config := global.ServerConfig.MiddleWare
	config := global.ServerConfig.MiddleWare
	fullUrl = config.BaseUrl + urlMapping[MiddleUrlType][urlKey]
	return
}

// ConfigTest     配置请求
func (m *middleCurl) ConfigTest(ctx context.Context, urlKey string) (headers map[string]string, fullUrl string) {
	//设置请求头
	headers = make(map[string]string)
	tokenInfo := ctx.Value("tokenInfo")
	switch tokenInfo.(type) {
	case map[string]string:
		headers = tokenInfo.(map[string]string)
	}
	//config := global.ServerConfig.MiddleWare
	config := global.ServerConfig.MiddleWareTest
	fullUrl = config.BaseUrl + urlMapping[MiddleUrlType][urlKey]
	return
}

// Request
//
//	@Description:  向作业系统发送请求
//	@param data
//	@param urlKey
func (m *middleCurl) Request(ctx context.Context, requestType int, data map[string]interface{}, urlKey string, result interface{}) (err error) {
	headers, fullUrl := m.Config(ctx, urlKey)
	var resp []byte
	resp, err = utils.HTTPRequest(ctx, requestType, fullUrl, data, headers, nil)
	if err != nil {
		return
	}
	respData := CommonRespStruct{}
	err = json.Unmarshal(resp, &respData)
	if err != nil {
		return errors.New(fmt.Sprintf("解析内容出错 %s", err))
	}
	var byteArray []byte
	if utils.IsEmptyMap(respData.Data) {
		respData.Data = nil
		byteArray, _ = json.Marshal(respData)

	} else {
		byteArray, _ = json.Marshal(respData.Data)
	}
	err = json.Unmarshal(byteArray, result)

	if err != nil {
		return
	}
	return nil
}

func (m *middleCurl) RequestByReceiver(ctx context.Context, method int, data map[string]interface{}, urlKey string, receiver interface{}) (err error) {
	headers, fullUrl := m.ConfigTest(ctx, urlKey)
	return utils.HTTPRequestByReceiver(method, fullUrl, data, headers, nil, receiver)
}

// FetchStudentInfo
//
//	@Description: 根据学生id获取学生信息
//	@param ctx
//	@param studentIDs
//	@return map[string]vo.GetStudentInfo
//	@return error
func FetchStudentInfo(ctx context.Context, studentIDs string) (map[string]vo.GetStudentInfo, error) {
	var studentInfoRes []vo.GetStudentInfo

	data := map[string]interface{}{
		"student_ids": studentIDs,
	}

	// 网络请求获取学生信息
	middleCurlObj := middleCurl{}
	err := middleCurlObj.Request(ctx, utils.PostReq, data, "getStudentsInfo", &studentInfoRes)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch student info: %w", err)
	}

	// 创建学生信息映射
	studentInfoMap := make(map[string]vo.GetStudentInfo)
	for _, info := range studentInfoRes {
		studentInfoMap[info.StudentID] = info
	}

	return studentInfoMap, nil
}

//
// FetchStudentListByTargetId
//  @Description: 根据靶向id获取学生列表（有分页）
//  @param ctx
//  @param targetClassId
//  @param page
//  @param pageSize
//  @param keyword
//  @return result
//  @return err
//

func FetchStudentListByTargetId(ctx context.Context, targetClassId int, keyword string) (result types.TargetedStudentListResp, err error) {
	data := map[string]interface{}{
		"target_class_id": targetClassId,
		"keyword":         keyword,
	}
	// 网络请求获取学生信息
	middleCurlObj := middleCurl{}
	err = middleCurlObj.Request(ctx, utils.PostJson, data, "getStudentsInfo", &result)
	if err != nil {
		return
	}
	return
}

// GetTeachingStudentsList
//
//	@Description: 获取行政，教学班学生列表
//	@param ctx context.Context 上下文
//	@param schoolId string 学校id
//	@param classId string 班级id
//	@return result []types.TeachingStudentList 学生列表
//	@return err error 错误信息
func (m *middleCurl) GetTeachingStudentsList(ctx context.Context, schoolId, classId string, classType int) (result []types.TeachingStudentList, err error) {
	data := map[string]interface{}{
		"page":      "1",
		"page_size": "10000",
		"school_id": schoolId,
		"class_id":  classId,
	}
	switch classType {
	case AdminisClass:
		data["class_category_code"] = AdminisClassParam
	case TeachingClass:
		data["class_category_code"] = TeachingClassParam
	}
	var resp types.GetTeachingStudentListResp
	err = m.RequestByReceiver(ctx, utils.GET, data, "getTeachingStudentsList", &resp)
	if err != nil {
		return
	}
	return resp.Data.List, err
}

// GetTargetedStudentsList
//
//	@Description: 获取靶向班学生列表
//	@param ctx context.Context 上下文
//	@param keyword string 关键字（学号，学生姓名，家长手机号筛选）
//	@param classId string 班级id
//	@return result []types.TargetedStudentList 学生列表
//	@return err error 错误信息
func (m *middleCurl) GetTargetedStudentsList(ctx context.Context, classId string, keyword string) (result []types.TargetedStudentList, err error) {
	data := map[string]interface{}{
		"targeted_class_id": classId,
	}
	if keyword != "" {
		data["keyword"] = keyword
	}

	var resp types.TargetedStudentListResp
	err = m.RequestByReceiver(ctx, utils.GET, data, "getTargetedStudentsList", &resp)
	if err != nil {
		return
	}
	return resp.List, err
}

// GetStudentsList
//
//	@Description: 获取班级学生列表，合并行政，教学，靶向班三种
//	@param ctx context.Context 上下文
//	@param schoolId string 学校id
//	@param classId string 班级id
//	@param classType int 班级类型，1行政班，2教学班，3靶向班
//	@return result []types.StudentInfo 学生列表
//	@return err error 错误信息
func (m *middleCurl) GetStudentsList(ctx context.Context, schoolId, classId string, classType int) (result []types.StudentInfo, err error) {

	switch classType {
	case TargetedClass:
		list, err := m.GetTargetedStudentsList(ctx, classId, "")
		if err != nil {
			return nil, err
		}
		for _, val := range list {
			result = append(result, types.StudentInfo{
				StudentId:     val.StudentID,
				Username:      val.StudentName,
				GenderCode:    val.SexCode,
				GenderName:    val.SexName,
				Phone:         val.Phone,
				CardNumber:    val.CardNumber,
				StudentIdCode: val.StudentIDCode,
			})
		}
	default:
		list, err := m.GetTeachingStudentsList(ctx, schoolId, classId, classType)
		if err != nil {
			return nil, err
		}
		for _, val := range list {
			result = append(result, val.StudentInfo)
		}
	}

	return
}
