package sendHttp

import (
	"dreamEbagCommand/global"
	"dreamEbagCommand/utils"
	"strconv"
	"time"
)

const DataWareUrlType = "dataWare"

var DataWareUrlMap = urlMap{
	"statKnowledgeScoreRate": "/ai_learn/stat_knowledge_score_rate",
}

func init() {
	registerUrl(DataWareUrlType, DataWareUrlMap)
}

// ConfigDataWare 配置数仓请求
func ConfigDataWare(urlKey string) (headers map[string]string, fullUrl string) {
	//设置请求头
	timeStamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	config := global.ServerConfig.DataWarehouse
	headers = map[string]string{
		"version":   "v1",
		"appKey":    config.AppKey,
		"timestamp": timeStamp,
		"signature": utils.Md5(config.AppSecret + timeStamp),
	}
	fullUrl = config.BaseUrl + urlMapping[DataWareUrlType][urlKey]

	return
}
