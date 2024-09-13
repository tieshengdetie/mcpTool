package sendHttp

import (
	"context"
	"dreamEbagCommand/global"
	"dreamEbagCommand/utils"
	"encoding/json"
	"errors"
)

const VerifyTokenUrlType = "verifyToken"

var VerifyTokenUrlMap = urlMap{
	"verifyToken": "/v2/auth/access",
}

func init() {
	registerUrl(VerifyTokenUrlType, VerifyTokenUrlMap)
}

type VerifyTokenCurl struct {
}

// Config  配置请求
func (v *VerifyTokenCurl) Config(ctx context.Context, urlKey string) (headers map[string]string, fullUrl string) {
	//设置请求头
	config := global.ServerConfig.VerifyToken
	headers = map[string]string{}
	fullUrl = config.BaseUrl + urlMapping[VerifyTokenUrlType][urlKey]
	return
}

// Request
//
//	@Description:  向作业系统发送请求
//	@param data
//	@param urlKey
func (v *VerifyTokenCurl) Request(ctx context.Context, requestType int, data map[string]interface{}, urlKey string, result interface{}) (err error) {
	headers, fullUrl := v.Config(ctx, urlKey)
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

type commonResp struct {
	FresponNo int `json:"F_responseNo"`
	Fdata     struct {
		UserId string `json:"user_id"`
	} `json:"F_data"`
}

func VerifyToken(ctx context.Context, token string, userId string, userType string, platform string) (userID string, err error) {
	//验证token 构造请求参数
	data := map[string]interface{}{
		"ACCESSTOKEN": token,
		"userId":      userId,
		"userType":    userType,
		"platform":    platform,
	}
	verifyTokenCurl := VerifyTokenCurl{}
	tokenResp := commonResp{}
	err = verifyTokenCurl.Request(ctx, utils.PostReq, data, "verifyToken", &tokenResp)
	if err != nil {
		return
	}
	if tokenResp.FresponNo != 10000 {
		err = errors.New("ai学网token验证失败")
		return
	}
	userID = tokenResp.Fdata.UserId
	return
}
