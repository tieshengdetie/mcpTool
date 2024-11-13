package aliYunModel

import (
	"DreamSyncTool/api/aliYunModel/dto"
	"DreamSyncTool/service"
	"DreamSyncTool/utils"
	"fmt"
	"github.com/gin-gonic/gin"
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
			fmt.Fprintf(ctx.Writer, "%s\n", line) // 将每一行写入响应
			flusher.Flush()                       // 确保缓冲区数据发送到客户端
		case err := <-errors:
			if err != nil {
				ctx.String(http.StatusInternalServerError, "Error: %v", err)
				return
			}
		}
	}
	return
}
