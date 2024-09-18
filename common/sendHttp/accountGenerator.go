package sendHttp

import (
	"context"
	"dreamEbagCommand/global"
	"dreamEbagCommand/utils"
)

const AccountGeneratorUrlType = "accountGenerator"

var AccountGeneratorUrlMap = urlMap{
	"studentAccountGenerator": "/v1/teaching/student/accounts", //学生账号生成

}

func init() {
	registerUrl(AccountGeneratorUrlType, AccountGeneratorUrlMap)
}

type AccountGenerator struct {
}

func (a *AccountGenerator) Config(ctx context.Context, urlKey string) (headers map[string]string, fullUrl string) {
	//设置请求头
	headers = make(map[string]string)
	config := global.ServerConfig.AccountGenerator
	fullUrl = config.BaseUrl + urlMapping[AccountGeneratorUrlType][urlKey]
	return
}

func (a *AccountGenerator) Request(ctx context.Context, method int, data map[string]interface{}, urlKey string, receiver interface{}) (err error) {
	headers, fullUrl := a.Config(ctx, urlKey)
	return utils.HTTPRequestByReceiver(method, fullUrl, data, headers, nil, receiver)
}

// StudentAccountGenerator
//
//	@Description: 学生账号生成
//	@receiver q
//	@param ctx
//	@param page
//	@param pageSize
//	@param treeId
//	@param schoolName
//	@return resp
//	@return err
func (a *AccountGenerator) StudentAccountGenerator(ctx context.Context, schoolId string, num int) (int64, []int64, error) {
	var data = map[string]interface{}{
		"F_school_id": schoolId,
		"F_num":       num,
		"F_api_token": global.ServerConfig.AccountGenerator.ApiToken,
	}

	type respData struct {
		RespCode int     `json:"F_responseNo"`
		RespMsg  string  `json:"F_responseMsg"`
		Accounts []int64 `json:"F_accounts"`
		Raw      int64   `json:"F_new_raw"`
	}
	var receiver respData
	err := a.Request(ctx, utils.GET, data, "studentAccountGenerator", &receiver)
	if err != nil {
		return 0, nil, err
	}
	return receiver.Raw, receiver.Accounts, nil
}
