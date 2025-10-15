package service

import (
	"DreamSyncTool/api/aliYunModel/dto"
	"DreamSyncTool/common/sendHttp"
	"DreamSyncTool/common/sendHttp/types"
	"DreamSyncTool/utils"
	"context"
	"fmt"
	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/alipay"
	"github.com/go-pay/xlog"
)

type AliYunModel struct{}

func (a *AliYunModel) AskQuestion(ctx context.Context, req dto.AskQuestionReq) (resp interface{}, err error) {

	if req.Type == 1 {
		var message = types.Message{
			Role:    "user",
			Content: req.Question,
		}
		resp, err = sendHttp.AliYunModel.AskQuestion(ctx, message)
		if err != nil {
			return nil, err
		}
	} else {
		var message = types.Message{
			Role: "user",
			Content: []map[string]interface{}{
				{"type": "image_url", "image_url": "https://gips2.baidu.com/it/u=3093819921,829322739&fm=3028&app=3028&f=JPEG&fmt=auto?w=1024&h=1024"},
				{"type": "text", "text": "这是什么？"},
			},
		}
		resp, err = sendHttp.AliYunModel.ImageRecognition(ctx, message)
		if err != nil {
			return nil, err
		}
	}

	return
}

// AskQuestionByStream
//
//	@Description: 流式问答
//	@receiver a
//	@param ctx
//	@param req
//	@return resp
//	@return err
func (a *AliYunModel) AskQuestionByStream(ctx context.Context, req dto.AskQuestionReq) (<-chan string, <-chan error) {

	var message = types.Message{
		Role:    "user",
		Content: req.Question,
	}

	return sendHttp.AliYunModel.AskQuestionByStream(ctx, message)
}

func (a *AliYunModel) PagePay(ctx context.Context, req dto.PayReq) (resp string, err error) {

	privateKey := "MIIEowIBAAKCAQEArrb9tNNHWOVCmeWP3E8ui5wHZ2a9doMeouGLKaeFfonJ9gxWDrkaOFno5gsbwMZedP4kcJvJ1EJiBWjq+EdXtbifnVFiYUg+Z+of4Kw8CB7uHQcd/JwtTpMCYBe68TQ8D9s3V+zVL++zRKjx3OuIsZae7khV5O4O6is+6+YDxiS5d8TrbHBva+6pczXu8xkgukuLfFNzH/rR3wYjhzRb3BFALjbol3bI7EMQyXnNzxe00O0VfUQg1/oZllZFUfLrdZ3q13OpOx5Bp9AJCdvdoz0gYUqdWqGFwa9OKUYH0ZsBdTUWTMhA6/fVTHIqu3DEcfyt4HfC1k4TfgWG1PHUcwIDAQABAoIBABF8/6g5/cpIKIJ/GAdVZbNTyunuvsg+F7L2IJfqzNH9uNmIIpUWsikx1r4wHncNZCcRyVP8RBebDXS9K8fuXDk0YcW9f7t9H8IHDWnP07J8ZhlBvR6sA1z6GiLEPVIniFuN9dw3OJ+zvp4AyzTx3pzoFsCDPRXNPnDyIzo5q+cJWzpQwznuWeWtzLKCpRkoNChTCBmedeHlDt/wm+cnEznO1ZPNu6ztxFyNX0SUGpfmSg6BRhbmeBjr6Rsf1AWlOB4ANInbplg3mW3KVm8l0XIXza/P1s4N7btp/mQJXm3KnfWuUvt4iXkZatjW8Jm9Pe+xfgBXExDbc2xfNqVNIwECgYEA9RzqK2W2rbVIAqzPKYW89jE1tGP5qnfVgmyrdqP0mgzDhH5DX5uRAZEmXS789RhxUfUvO5RvOjya5EBnQzZO3RJvucfTt3QyIYEOVsz1o+kn1yyQBN3qhyrVITm7TH23n43zbT9p8D/Esn+FtPISrp1KTy2nDcAsYvBwQuoVJycCgYEAtnmbKIGrPw8Dl8cNL7zDS5uJVfofvCe4AxN3jz0LhxUnq1moARNBg4Tg7FjLjVF22y24DWo2+B0WszAfHp3HG/+T3j+yCznj8bx2msPp8tywJLG0F/HqW+IaGue/FZW4dx745JyHVPrCl3kvhp5eaP6NnvBui5ExwbsPhyzmV9UCgYEAljZhH7VWzX+yIMmMr3KhSfMAaYt3Psvvkd1M+wkhZqL50yGZ4maw59fvPd4E8aNIFyT+DDI8M+FePxFk9yC6Festgxn+GohgDH5Nrk4vH4NMgiZyIDlrd+h88r6xlP/aXzKcAtCA+NXrkkRqSWisoEwOdRWSMfAag4u8EJXp3rMCgYAcGtLJBF/J0JgvElt3lM1HoecfNO0aX8u5vY/WogJahemcPKzhrYOTrC2weWSwmXGDBKGqf0eEI4bRhoHkh0yZhV3TB2B21i3Dl9F0uOQZoeAHZs9kOMBt8n8u0a7etja5Mi4HmAxIDG9YQTQOuem0pjBN4J5GJNDTE+qqWUIJGQKBgDqPdhoz3dF/qkmx0wR4xs+CLPCcuBBW0FfHt0HjH7ff1m2fvdXJdZnNpHqZa3+tI4EKqgFA7blWeVtQcu2T9cBCh302eJ/UWhDzDVeXrvP4HemCoL5SHmeuXrusduDTT6N9/cfHA1n1DW4nz1JBvgiE4OPrGcZaeA0YFAc+q227"
	//初始化支付宝客户端
	//    appId：应用ID
	//    privateKey：应用私钥，支持PKCS1和PKCS8
	//    isProd：是否是正式环境
	client, err := alipay.NewClient("9021000141699456", privateKey, false)
	if err != nil {
		return
	}
	//配置公共参数
	client.SetCharset("utf-8").
		SetSignType(alipay.RSA2).
		SetReturnUrl("http://127.0.0.1:9001/api/v1/aliYunModel/returnUrl").
		SetNotifyUrl("http://127.0.0.1:9001/api/v1/aliYunModel/callBack")
	orderId := utils.RandomString(26)
	//请求参数
	bm := make(gopay.BodyMap)
	bm.Set("subject", "网站测试支付")
	bm.Set("out_trade_no", orderId)
	bm.Set("total_amount", "10.00")
	bm.Set("product_code", "FAST_INSTANT_TRADE_PAY")
	//手机APP支付参数请求
	payUrl, err := client.TradePagePay(ctx, bm)
	if err != nil {
		return
	}
	fmt.Println(payUrl)
	return payUrl, nil
}

// QrCodePay
//
//	@Description: 支付宝扫码支付
//	@receiver a
//	@param ctx
//	@param req
//	@return resp
//	@return err
func (a *AliYunModel) QrCodePay(ctx context.Context, req dto.OrCodePayReq) (resp map[string]string, err error) {
	privateKey := "MIIEowIBAAKCAQEArrb9tNNHWOVCmeWP3E8ui5wHZ2a9doMeouGLKaeFfonJ9gxWDrkaOFno5gsbwMZedP4kcJvJ1EJiBWjq+EdXtbifnVFiYUg+Z+of4Kw8CB7uHQcd/JwtTpMCYBe68TQ8D9s3V+zVL++zRKjx3OuIsZae7khV5O4O6is+6+YDxiS5d8TrbHBva+6pczXu8xkgukuLfFNzH/rR3wYjhzRb3BFALjbol3bI7EMQyXnNzxe00O0VfUQg1/oZllZFUfLrdZ3q13OpOx5Bp9AJCdvdoz0gYUqdWqGFwa9OKUYH0ZsBdTUWTMhA6/fVTHIqu3DEcfyt4HfC1k4TfgWG1PHUcwIDAQABAoIBABF8/6g5/cpIKIJ/GAdVZbNTyunuvsg+F7L2IJfqzNH9uNmIIpUWsikx1r4wHncNZCcRyVP8RBebDXS9K8fuXDk0YcW9f7t9H8IHDWnP07J8ZhlBvR6sA1z6GiLEPVIniFuN9dw3OJ+zvp4AyzTx3pzoFsCDPRXNPnDyIzo5q+cJWzpQwznuWeWtzLKCpRkoNChTCBmedeHlDt/wm+cnEznO1ZPNu6ztxFyNX0SUGpfmSg6BRhbmeBjr6Rsf1AWlOB4ANInbplg3mW3KVm8l0XIXza/P1s4N7btp/mQJXm3KnfWuUvt4iXkZatjW8Jm9Pe+xfgBXExDbc2xfNqVNIwECgYEA9RzqK2W2rbVIAqzPKYW89jE1tGP5qnfVgmyrdqP0mgzDhH5DX5uRAZEmXS789RhxUfUvO5RvOjya5EBnQzZO3RJvucfTt3QyIYEOVsz1o+kn1yyQBN3qhyrVITm7TH23n43zbT9p8D/Esn+FtPISrp1KTy2nDcAsYvBwQuoVJycCgYEAtnmbKIGrPw8Dl8cNL7zDS5uJVfofvCe4AxN3jz0LhxUnq1moARNBg4Tg7FjLjVF22y24DWo2+B0WszAfHp3HG/+T3j+yCznj8bx2msPp8tywJLG0F/HqW+IaGue/FZW4dx745JyHVPrCl3kvhp5eaP6NnvBui5ExwbsPhyzmV9UCgYEAljZhH7VWzX+yIMmMr3KhSfMAaYt3Psvvkd1M+wkhZqL50yGZ4maw59fvPd4E8aNIFyT+DDI8M+FePxFk9yC6Festgxn+GohgDH5Nrk4vH4NMgiZyIDlrd+h88r6xlP/aXzKcAtCA+NXrkkRqSWisoEwOdRWSMfAag4u8EJXp3rMCgYAcGtLJBF/J0JgvElt3lM1HoecfNO0aX8u5vY/WogJahemcPKzhrYOTrC2weWSwmXGDBKGqf0eEI4bRhoHkh0yZhV3TB2B21i3Dl9F0uOQZoeAHZs9kOMBt8n8u0a7etja5Mi4HmAxIDG9YQTQOuem0pjBN4J5GJNDTE+qqWUIJGQKBgDqPdhoz3dF/qkmx0wR4xs+CLPCcuBBW0FfHt0HjH7ff1m2fvdXJdZnNpHqZa3+tI4EKqgFA7blWeVtQcu2T9cBCh302eJ/UWhDzDVeXrvP4HemCoL5SHmeuXrusduDTT6N9/cfHA1n1DW4nz1JBvgiE4OPrGcZaeA0YFAc+q227"
	//初始化支付宝客户端
	//    appId：应用ID
	//    privateKey：应用私钥，支持PKCS1和PKCS8
	//    isProd：是否是正式环境
	client, err := alipay.NewClient("9021000141699456", privateKey, false)
	if err != nil {
		return
	}
	//配置公共参数
	client.SetCharset("utf-8").
		SetSignType(alipay.RSA2).
		SetReturnUrl("http://127.0.0.1:9001/api/v1/aliYunModel/returnUrl").
		SetNotifyUrl("http://127.0.0.1:9001/api/v1/aliYunModel/callBack")
	orderId := utils.RandomString(26)
	//请求参数
	bm := make(gopay.BodyMap)
	bm.Set("subject", "扫码支付")
	bm.Set("out_trade_no", orderId)
	bm.Set("total_amount", "10.00")
	//手机APP支付参数请求
	aliRsp, err := client.TradePrecreate(ctx, bm)
	if err != nil {
		if bizError, ok := alipay.IsBizError(err); ok {
			xlog.Errorf("s.alipay.TradePrecreate(%v), bizError:%v", bm, bizError)
			return nil, err
		}
		xlog.Errorf("s.alipay.TradePrecreate(%v), err:%v", bm, err)
		return nil, err
	}
	rsp := map[string]string{
		"out_trade_no": aliRsp.Response.OutTradeNo,
		"ar_code":      aliRsp.Response.QrCode,
	}
	return rsp, nil
}

func (a *AliYunModel) TestLlmWorkFlow(ctx context.Context, req dto.TestDifyWorkFlowReq) (resp interface{}, err error) {
	resp, err = sendHttp.AliYunModel.TestLlmWorkFlow(ctx, req.QuestionId)
	if err != nil {
		return
	}
	utils.PrintStructToJson(resp)
	return
}
