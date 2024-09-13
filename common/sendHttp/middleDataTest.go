package sendHttp

import (
	"context"
	"dreamEbagCommand/global"
	"dreamEbagCommand/utils"
	"encoding/json"
)

const MiddleTestUrlType = "middleTest"

var MiddleTestUrlMap = urlMap{
	"getTargetedStudentList": "/api/ai/v1/school/class/targeted/student",
}

func init() {
	registerUrl(MiddleTestUrlType, MiddleTestUrlMap)
}

// ConfigMiddleTest ConfigMiddle   配置请求
func ConfigMiddleTest(ctx context.Context, urlKey string) (headers map[string]string, fullUrl string) {
	//设置请求头
	config := global.ServerConfig.MiddleWareTest
	headers = map[string]string{}
	fullUrl = config.BaseUrl + urlMapping[MiddleTestUrlType][urlKey]
	return
}

// MiddleWareTestRequest
//
//	@Description:  向作业系统发送请求
//	@param data
//	@param urlKey
func MiddleWareTestRequest(ctx context.Context, requestType int, data map[string]interface{}, urlKey string, result interface{}) (err error) {
	headers, fullUrl := ConfigMiddleTest(ctx, urlKey)
	var resp []byte
	resp, err = utils.HTTPRequest(ctx, requestType, fullUrl, data, headers, nil)
	if err != nil {
		return
	}
	err = json.Unmarshal(resp, result)

	if err != nil {
		return
	}
	return nil
}
