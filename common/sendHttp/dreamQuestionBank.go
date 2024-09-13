package sendHttp

import (
	"context"
	"dreamEbagCommand/common/sendHttp/types"
	"dreamEbagCommand/constants"
	"dreamEbagCommand/global"
	"dreamEbagCommand/utils"
	"fmt"
	"strconv"
	"time"
)

var DreamQuestionBankClient DreamQuestionBankCurl

const (
	DreamQuestionBankUrlType = "dreamQuestionBank"

	POINTTREE_PATH   = "/v1/get/key/point"       // 获取知识点树
	SECTIONBOOK      = "/v1/section/book"        //获取章节和书本的关系
	GETQUESTIONINFO  = "/v2/question/designated" //获取指定题目的信息
	TEXTBOOK_CATALOG = "/v1/xkwtextbook/catalog" // 根据课本获取章节
	SEARCH_QUESTION  = "/v1/question"            // 使用章节id搜题
	KEYPOINT_SECTION = "/v1/keypoint/section"    //根据章节获取知识点
)

var DreamQuestionBankMap = urlMap{
	"getPointTree":          POINTTREE_PATH,
	"getSectionBook":        SECTIONBOOK,
	"getQuestionInfo":       GETQUESTIONINFO,
	"getTextbookCatalog":    TEXTBOOK_CATALOG,
	"searchQuestion":        SEARCH_QUESTION,
	"getKeyPointsBySection": KEYPOINT_SECTION, // Add new entry here
}

func init() {
	registerUrl(DreamQuestionBankUrlType, DreamQuestionBankMap)
}

type DreamQuestionBankCurl struct {
}

func (q *DreamQuestionBankCurl) Config(ctx context.Context, urlKey string) (headers map[string]string, fullUrl string) {
	//设置请求头
	headers = make(map[string]string)
	tokenInfo := ctx.Value("tokenInfo")
	switch tokenInfo.(type) {
	case map[string]string:
		//headers = tokenInfo.(map[string]string)
		headers["user_id"] = tokenInfo.(map[string]string)["user_id"]
	}
	config := global.ServerConfig.DreamQuestionBank
	// 服务端签名验证
	nonce := utils.RandomString(utils.GetRandomNum(5, 10))
	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	sign := utils.Md5(fmt.Sprintf("%s-%s-%s", timestamp, nonce, config.AppSecret))
	headers["app_id"] = config.AppId
	headers["nonce"] = nonce
	headers["ts"] = timestamp
	headers["sign"] = sign
	fmt.Println(utils.MapToJson(headers))
	fullUrl = config.BaseUrl + urlMapping[DreamQuestionBankUrlType][urlKey]
	return
}

func (q *DreamQuestionBankCurl) Request(ctx context.Context, method int, data map[string]interface{}, urlKey string, receiver interface{}) (err error) {
	headers, fullUrl := q.Config(ctx, urlKey)
	return utils.HTTPRequestByReceiver(method, fullUrl, data, headers, nil, receiver)
}

// GetPointTree
//
//	@Description: 获取新题库知识点树
//	@param ctx context.Context 上下文
//	@param subjectID int 科目ID
//	@param stage int 学段ID
//	@return points types.Point 知识点树
//	@return err error 错误信息
func (q *DreamQuestionBankCurl) GetPointTree(ctx context.Context, subjectID, stage int) (points types.Point, err error) {
	pointReq := map[string]interface{}{
		"subject_id": strconv.Itoa(subjectID),
		"stage_id":   strconv.Itoa(stage),
	}
	var pointResp types.GetPointResp
	err = q.Request(ctx, utils.GET, pointReq, "getPointTree", &pointResp)
	if err != nil || len(pointResp.Data) == 0 {
		return
	}

	points = types.Point{
		Data: types.PointInfo{
			Id:        0,
			Name:      constants.StageNameMap[stage] + constants.SubjectNameMap[subjectID],
			SubjectId: subjectID,
			StageId:   stage,
		},
		Children: pointResp.Data,
	}

	return

}

// GetSectionBook
//
//	@Description:  获取章节的书本信息
//	@receiver q
//	@param ctx
//	@param sectionIds
//	@return sectionBook
//	@return err
func (q *DreamQuestionBankCurl) GetSectionBook(ctx context.Context, sectionIds []int64) (sectionBook []types.ListItem, err error) {
	dataReq := map[string]interface{}{
		"section_ids": sectionIds,
	}
	var bookSectionResp types.GetBookSectionResp
	err = q.Request(ctx, utils.PostJson, dataReq, "getSectionBook", &bookSectionResp)
	if err != nil {
		return
	}
	sectionBook = bookSectionResp.Data.List
	return
}

// GetQuestionInfo
//
//	@Description:  获取题目信息
//	@receiver q
//	@param ctx
//	@param questionIds
//	@return questionInfo
//	@return err
func (q *DreamQuestionBankCurl) GetQuestionInfo(ctx context.Context, questionIds []int64) (questionInfo types.QuestionData, err error) {
	data := map[string]interface{}{
		"list": questionIds,
	}
	var questionInfoResp types.NewQuestionStruct
	err = q.Request(ctx, utils.PostJson, data, "getQuestionInfo", &questionInfoResp)
	if err != nil {
		return
	}
	questionInfo = questionInfoResp.Data
	return
}

// GetTextbookCatalog
//
//	@Description:  获取指定课本的章节信息
//	@receiver q
//	@param ctx
//	@param textbookId int64 课本ID
//	@return catalog types.CatalogData 章节信息
//	@return err error 错误信息
func (q *DreamQuestionBankCurl) GetTextbookCatalog(ctx context.Context, textbookId int64) (catalog []types.CatalogData, err error) {
	data := map[string]interface{}{
		"textbook_id": fmt.Sprintf("%d", textbookId), // 将 int64 转换为字符串
	}
	var catalogResp types.GetCatalogResp
	err = q.Request(ctx, utils.GET, data, "getTextbookCatalog", &catalogResp)
	if err != nil {
		return
	}
	catalog = catalogResp.Data
	return
}

// GetQuestionsBySection
//
//	@Description:  使用章节id和知识点id搜题
//	@receiver q
//	@param ctx
//	@param sectionId
//	@param knowledgePointId
//	@return questionInfo
//	@return err
func (q *DreamQuestionBankCurl) GetQuestionsBySection(ctx context.Context, sectionId int64, knowledgePointId int64) (questionInfo types.QuestionData, err error) {
	data := map[string]interface{}{
		"section":         fmt.Sprintf("%d", sectionId),
		"knowledge_point": fmt.Sprintf("%d", knowledgePointId),
		"page":            "1",
		"page_size":       "111",
	}
	var questionInfoResp types.NewQuestionStruct
	err = q.Request(ctx, utils.GET, data, "searchQuestion", &questionInfoResp)
	if err != nil {
		return
	}
	questionInfo = questionInfoResp.Data
	return
}

// GetKeyPointsBySection
//
//	@Description: 根据章节获取知识点
//	@receiver q
//	@param ctx
//	@param bookId
//	@param catalogIds
//	@return keyPoints
//	@return err
func (q *DreamQuestionBankCurl) GetKeyPointsBySection(ctx context.Context, bookId int64, catalogIds []int64) (keyPoints []types.KeyPoint, err error) {
	data := map[string]interface{}{
		"book_id":    bookId,
		"catalog_id": catalogIds,
	}
	var keyPointResp types.KeyPointResponse
	err = q.Request(ctx, utils.PostJson, data, "getKeyPointsBySection", &keyPointResp)
	if err != nil {
		return
	}
	keyPoints = keyPointResp.Data
	return
}
