package aliYunModel

import (
	"DreamSyncTool/api/aliYunModel/dto"
	"DreamSyncTool/global"
	"DreamSyncTool/model/sync_model"
	"DreamSyncTool/service"
	"DreamSyncTool/utils"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-pay/gopay/alipay"
	"github.com/go-pay/xlog"
	"net/http"
)

type AliYunModel struct{}

func NewAliYunModel() *AliYunModel { return &AliYunModel{} }

func (a *AliYunModel) AskQuestion(ctx *gin.Context) {
	var req dto.AskQuestionReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	//放入service层做处理
	aliYunModelService := service.AliYunModel{}
	data, err := aliYunModelService.AskQuestion(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// AskQuestionByStream
//
//	@Description: 流式返回
//	@receiver a
//	@param ctx
func (a *AliYunModel) AskQuestionByStream(ctx *gin.Context) {
	var req dto.AskQuestionReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	ctx.Writer.Header().Set("Content-Type", "text/event-stream;charset=utf-8")
	ctx.Writer.Header().Set("Cache-Control", "no-cache")
	ctx.Writer.Header().Set("Connection", "keep-alive")
	flusher, ok := ctx.Writer.(http.Flusher)
	if !ok {
		return
	}
	//放入service层做处理
	aliYunModelService := service.AliYunModel{}
	lines, errors := aliYunModelService.AskQuestionByStream(ctx, req)
	for {
		select {
		case line, ok := <-lines:
			if !ok {
				return // 完成
			}
			_, err := fmt.Fprintf(ctx.Writer, "%s\n", line)
			if err != nil {
				return
			} // 将每一行写入响应
			flusher.Flush() // 确保缓冲区数据发送到客户端
		case err := <-errors:
			if err != nil {
				ctx.String(http.StatusInternalServerError, "Error: %v", err)
				return
			}
		}
	}
}

// PagePay
//
//	@Description: 网站支付
//	@receiver a
//	@param ctx
func (a *AliYunModel) PagePay(ctx *gin.Context) {
	var req dto.PayReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	//放入service层做处理
	aliYunModelService := service.AliYunModel{}
	data, err := aliYunModelService.PagePay(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	ctx.Redirect(http.StatusMovedPermanently, data)
	return
}

// QrCodePay
//
//	@Description: 扫码支付
//	@receiver a
//	@param ctx
func (a *AliYunModel) QrCodePay(ctx *gin.Context) {
	var req dto.OrCodePayReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	//放入service层做处理
	aliYunModelService := service.AliYunModel{}
	data, err := aliYunModelService.QrCodePay(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	//ctx.Redirect(http.StatusMovedPermanently, data["qr_code"])
}

// CallBack
//
//	@Description: 支付回调
//	@receiver a
//	@param ctx
func (a *AliYunModel) CallBack(ctx *gin.Context) {

	var aliPayPublicKey = "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAqYn76mn9UO1P49othAe9HoyreRSAbznmIA9Ph6I8g3HvHBtTsTUJYd4B9m+UsINr+HTtIxQLIcQnDmZInacEj44NlMCIbroNn1F6jbYC+Jox1WK6/15SiEJX2iGDtIlcme5YzbG1e0XX9ukk+BHtzxp/VGu75t53HJMpjXpWx/801WRJEc7zP2B9jsJzgArh3ieAKdFU3zKLyAmv7I+Yh9g0n+MWNcqRTf/EJaVXERitqEfy/Wm75Pjj1k/paSYuIgAm3DXxEtjjLJTw+zQyK4RWj9StNgBDm2FkJBhq/G27IkCRrvoHbqJ9kAngWvh/M/pQ0C6Ud3ByRLglIFtCuQIDAQAB"
	// 解析异步通知的参数
	//    req：*http.Request
	notifyReq, err := alipay.ParseNotifyToBodyMap(ctx.Request) // c.Request 是 gin 框架的写法
	if err != nil {
		xlog.Error(err)
		return
	}

	// 支付宝异步通知验签（公钥模式）
	ok, err := alipay.VerifySign(aliPayPublicKey, notifyReq)
	if err != nil {
		xlog.Error(err)
		return
	}
	fmt.Println(ok)
	// ====异步通知，返回支付宝平台的信息====
	//    文档：https://opendocs.alipay.com/open/203/105286
	//    程序执行完后必须打印输出“success”（不包含引号）。如果商户反馈给支付宝的字符不是success这7个字符，支付宝服务器会不断重发通知，直到超过24小时22分钟。一般情况下，25小时以内完成8次通知（通知的间隔频率一般是：4m,10m,10m,1h,2h,6h,15h）

	// 此写法是 gin 框架返回支付宝的写法
	ctx.String(http.StatusOK, "%s", "success")

}

type AliPayReturnParameters struct {
	Charset     string `json:"charset"`
	OutTradeNo  string `json:"out_trade_no"`
	Method      string `json:"method"`
	TotalAmount string `json:"total_amount"`
	Sign        string `json:"sign"`
	TradeNo     string `json:"trade_no"`
	AuthAppID   string `json:"auth_app_id"`
	Version     string `json:"version"`
	AppID       string `json:"app_id"`
	SignType    string `json:"sign_type"`
	SellerID    string `json:"seller_id"`
	Timestamp   string `json:"timestamp"`
}

// ReturnUrl
//
//	@Description: 支付成功跳转
//	@receiver a
//	@param ctx
func (a *AliYunModel) ReturnUrl(ctx *gin.Context) {
	var aliPayPublicKey = "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAqYn76mn9UO1P49othAe9HoyreRSAbznmIA9Ph6I8g3HvHBtTsTUJYd4B9m+UsINr+HTtIxQLIcQnDmZInacEj44NlMCIbroNn1F6jbYC+Jox1WK6/15SiEJX2iGDtIlcme5YzbG1e0XX9ukk+BHtzxp/VGu75t53HJMpjXpWx/801WRJEc7zP2B9jsJzgArh3ieAKdFU3zKLyAmv7I+Yh9g0n+MWNcqRTf/EJaVXERitqEfy/Wm75Pjj1k/paSYuIgAm3DXxEtjjLJTw+zQyK4RWj9StNgBDm2FkJBhq/G27IkCRrvoHbqJ9kAngWvh/M/pQ0C6Ud3ByRLglIFtCuQIDAQAB"
	notifyReq, err := alipay.ParseNotifyToBodyMap(ctx.Request) // c.Request 是 gin 框架的写法
	if err != nil {
		xlog.Error(err)
		return
	}
	// 支付宝异步通知验签（公钥模式）
	ok, err := alipay.VerifySign(aliPayPublicKey, notifyReq)
	if err != nil {
		xlog.Error(err)
		return
	}
	fmt.Println("支付成功跳转", ok)
	ctx.String(http.StatusOK, "%s", "success")

}

// Login
//
//	@Description: 登录
//	@receiver a
//	@return ctx
func (a *AliYunModel) Login(ctx *gin.Context) {
	appId := "C9IBB9tlKT69T4OGarFT"
	var security = sync_model.AiSecurityEntity{}
	global.DB.Model(&sync_model.AiSecurityEntity{}).Where("app_id = ?", appId).First(&security)
	fmt.Println(security.PublicKey)
	// 返回用公钥加了密的秘钥
	encryptedKey, err := utils.EncryptRSA(security.AesKey, security.PublicKey)
	if err != nil {
		fmt.Println("Error encrypting AES key:", err)
		utils.Fail(ctx, err.Error())
		return
	}
	//// 用golang的函数解密一下
	//decryptedKey, err := utils.DecryptRSA(encryptedKey, security.PrivateKey)
	//if err != nil {
	//	fmt.Println("Error encrypting AES key:", err)
	//	utils.Fail(ctx, err.Error())
	//	return
	//}
	utils.Success(ctx, encryptedKey)
	return
}

//
// GenerateDecryptKey
//  @Description: 生成解密密钥
//  @receiver a
//  @return ctx
//

func (a *AliYunModel) GenerateDecryptKey(ctx *gin.Context) {
	aesKey, err := utils.GenerateAESKey(32) // 256位AES密钥
	if err != nil {
		fmt.Println("Error generating AES key:", err)
		utils.Fail(ctx, err.Error())
		return
	}
	privateKey, publicKey, err := utils.GenerateRSAKeys(2048)
	if err != nil {
		fmt.Println("Error generating RSA keys:", err)
		utils.Fail(ctx, err.Error())
		return
	}
	appId := utils.RandomString(20)
	insertData := sync_model.AiSecurityEntity{
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		AesKey:     aesKey,
		AppID:      appId,
	}
	err = global.DB.Create(&insertData).Error
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	resp := map[string]interface{}{
		"private_key": privateKey,
		"public_key":  publicKey,
		"aes_key":     aesKey,
		"app_id":      appId,
	}
	utils.Success(ctx, resp)
}

func (a *AliYunModel) GetData(ctx *gin.Context) {
	//data := "{\"task_id\":\"123456\",\"class_id\":\"6543321\"}"
	//key := "Y86yIcbyISTQGzPr3+hml5QaNmKYNibaVLkuH3aTbTU="
	//param, err := utils.EncryptAES([]byte(data), []byte(key))
	//if err != nil {
	//	return
	//}
	//aes, err := utils.DecryptAES([]byte(param), []byte(key))
	//if err != nil {
	//	fmt.Println(err)
	//	return
	//}
	//fmt.Println(aes)

	var req dto.GetDataReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	fmt.Println(req)
	utils.Success(ctx, req)

}

func (a *AliYunModel) TestGet(ctx *gin.Context) {
	var req dto.TestGetReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	utils.PrintStructToJson(req)
	utils.Success(ctx, req)
}

// TestLlmWorkFlow
//
//	@Description: 调用dify流程
//	@receiver a
//	@param ctx
//	@return {}
func (a *AliYunModel) TestLlmWorkFlow(ctx *gin.Context) {
	var req dto.TestDifyWorkFlowReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	aliYunModelService := service.AliYunModel{}
	data, err := aliYunModelService.TestLlmWorkFlow(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
}
