package sendHttp

import (
	"context"
	"dreamEbagCommand/common/sendHttp/types"
	"dreamEbagCommand/global"
	"dreamEbagCommand/utils"
	"strconv"
)

var QuestionBankClient QuestionBankCurl

const (
	QuestionBankUrlType = "questionBank"

	COURSEID_PATH = "/v1/config/course/list"          // 获取课程ID
	KEYPOINT_PATH = "/v1/config/course/keypoint-tree" // 获取知识点树
)

var QuestionBankMap = urlMap{
	"getCourseId":     COURSEID_PATH,
	"getKeypointTree": KEYPOINT_PATH,
}

func init() {
	registerUrl(QuestionBankUrlType, QuestionBankMap)
}

type QuestionBankCurl struct {
}

func (q *QuestionBankCurl) Config(ctx context.Context, urlKey string) (headers map[string]string, fullUrl string) {
	//设置请求头
	config := global.ServerConfig.QuestionBank
	headers = map[string]string{}
	fullUrl = config.BaseUrl + urlMapping[QuestionBankUrlType][urlKey]
	return
}

func (q *QuestionBankCurl) Request(ctx context.Context, method int, data map[string]interface{}, urlKey string, receiver interface{}) (err error) {
	headers, fullUrl := q.Config(ctx, urlKey)
	return utils.HTTPRequestByReceiver(method, fullUrl, data, headers, nil, receiver)
}

// GetKeypointTree
//
//	@Description: 获取旧题库知识点树
//	@param ctx context.Context 上下文
//	@param subjectID int 科目ID
//	@param stage int 学段ID
//	@return keypoint types.Keypoint 知识点树
//	@return err error 错误信息
func (q *QuestionBankCurl) GetKeypointTree(ctx context.Context, subjectID, stage int) (keypoint types.Keypoint, err error) {
	courseReq := map[string]interface{}{
		"subject": strconv.Itoa(subjectID),
		"stage":   strconv.Itoa(stage),
	}
	var courseResp types.GetCourseIDResp
	err = q.Request(ctx, utils.GET, courseReq, "getCourseId", &courseResp)
	if err != nil || len(courseResp.Data) == 0 {
		return
	}
	keypointReq := map[string]interface{}{
		"course_id": strconv.Itoa(courseResp.Data[0].Id),
	}
	var keypointResp types.GetKeypointTreeResp
	err = q.Request(ctx, utils.GET, keypointReq, "getKeypointTree", &keypointResp)
	keypoint = keypointResp.Data.Keypoint
	return

}
