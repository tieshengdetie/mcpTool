package sendHttp

import (
	"context"
	"dreamEbagCommand/api/targetPractice/dto"
	"dreamEbagCommand/common/sendHttp/types"
	"dreamEbagCommand/global"
	"dreamEbagCommand/utils"
	"encoding/json"
	"errors"
	"fmt"
)

const HomeworkUrlType = "homework"

var HomeworkUrlMap = urlMap{
	"getOriginFromDetail":  "/v1/wrong/third/knowledge/detail",
	"getKnowledgeRecent20": "/v1/wrong/third/knowledge/task/recent20",
	"getWrongQuestion":     "/v1/wrong/third/wrong/target",
	"getClassScoreRate":    "/v1/wrong/third/knowledge/class/score-rate",
}

func init() {
	registerUrl(HomeworkUrlType, HomeworkUrlMap)
}

type HomeworkCurl struct {
}

// Config 配置请求
func (h *HomeworkCurl) Config(ctx context.Context, urlKey string) (headers map[string]string, fullUrl string) {
	//设置请求头
	config := global.ServerConfig.HomeworkService
	headers = map[string]string{}
	tokenInfo := ctx.Value("tokenInfo")
	switch tokenInfo.(type) {
	case map[string]string:
		headers = tokenInfo.(map[string]string)
	}
	fullUrl = config.BaseUrl + urlMapping[HomeworkUrlType][urlKey]
	return
}

// Request
//
//	@Description:  向作业系统发送请求
//	@param data
//	@param urlKey
func (h *HomeworkCurl) Request(ctx context.Context, requestType int, data map[string]interface{}, urlKey string, result interface{}) (err error) {
	headers, fullUrl := h.Config(ctx, urlKey)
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

// GetOriginFromDetail 获取知识点详情各个来源的答题详情
func GetOriginFromDetail(ctx context.Context, studentId string, knowledgeId int64, startTime int64, endTime int64) (result []types.OriginFromDetailItem, err error) {
	data := map[string]interface{}{
		"student_id":   studentId,
		"knowledge_id": knowledgeId,
		"start_time":   startTime,
		"end_time":     endTime,
	}
	var homeworkCurl = HomeworkCurl{}
	// 获取知识点详情各个来源的答题详情
	originFromDetailRes := types.OriginFromDetailList{}
	err = homeworkCurl.Request(ctx, utils.PostJson, data, "getOriginFromDetail", &originFromDetailRes)
	if err != nil {
		return nil, err
	}
	result = originFromDetailRes.List
	return
}

// GetRecent20Record 获取知识点详情各个来源的答题详情
func GetRecent20Record(ctx context.Context, studentId string, knowledgeId int64, startTime int64, endTime int64) (result []types.Recent20Record, err error) {
	data := map[string]interface{}{
		"student_id":   studentId,
		"knowledge_id": knowledgeId,
		"start_time":   startTime,
		"end_time":     endTime,
	}
	var homeworkCurl = HomeworkCurl{}
	// 获取知识点详情各个来源的答题详情
	recent20Record := types.Recent20RecordList{}
	err = homeworkCurl.Request(ctx, utils.PostJson, data, "getKnowledgeRecent20", &recent20Record)
	if err != nil {
		return nil, err
	}
	result = recent20Record.List
	return
}
func GetClassScoreRate(ctx context.Context, classId string, knowledgeId int64, startTime int64, endTime int64) (result types.ClassScoreItem, err error) {
	data := map[string]interface{}{
		"class_id":     classId,
		"knowledge_id": knowledgeId,
		"start_time":   startTime,
		"end_time":     endTime,
	}
	var homeworkCurl = HomeworkCurl{}
	// 获取知识点详情各个来源的答题详情
	err = homeworkCurl.Request(ctx, utils.PostJson, data, "getClassScoreRate", &result)
	if err != nil {
		return
	}
	return
}
func GetKnowledgeWrongQuestion(ctx context.Context, request dto.GetKnowledgeWrongQuestionReq) (result types.GetKnowledgeWrongQuestionStruct, err error) {
	// 构造请求数据
	data := map[string]interface{}{
		"student_id":    []string{request.StudentId},
		"knowledge_ids": request.KnowledgePointId,
		"subject_id":    request.SubjectId,
		"order_by":      1,
		"start_time":    request.StartTime,
		"end_time":      request.EndTime,
		"page":          request.Page,
		"size":          request.Size,
	}
	var homeworkCurl = HomeworkCurl{}
	// 获取知识点详情各个来源的答题详情
	err = homeworkCurl.Request(ctx, utils.PostJson, data, "getWrongQuestion", &result)
	if err != nil {
		return
	}
	return
}
