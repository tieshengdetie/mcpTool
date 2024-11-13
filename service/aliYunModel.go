package service

import (
	"DreamSyncTool/api/aliYunModel/dto"
	"DreamSyncTool/common/sendHttp"
	"DreamSyncTool/common/sendHttp/types"
	"context"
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
