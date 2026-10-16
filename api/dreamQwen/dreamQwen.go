package dreamQwen

import (
	"DreamSyncTool/api/dreamQwen/dto"
	"DreamSyncTool/common/aliyunOss"
	"DreamSyncTool/service"
	"DreamSyncTool/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DreamQwen struct {
}

func NewDreamQwen() *DreamQwen { return &DreamQwen{} }

func (d *DreamQwen) GetQuestionPreprocessData(ctx *gin.Context) {

	var request dto.GetQuestionPreprocessDataReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Err(ctx, http.StatusBadRequest, message)
		return
	}

	service := service.DreamQwenService{}
	data, err := service.GetQuestionPreprocessData(ctx, request)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, data)
}

func (d *DreamQwen) UploadFileToOssByStream(ctx *gin.Context) {
	form, err := ctx.MultipartForm()

	if err != nil {
		utils.Fail(ctx, "解析表单失败")
		return
	}
	files := form.File["files"]
	if len(files) == 0 {
		utils.Fail(ctx, "表单文件为空")
		return
	}
	// 确保上传目录存在
	//uploadDir := "Uploads"

	// 配置 OSS 上传
	// 从环境变量读取敏感信息，更安全
	ossConfig := aliyunOss.GetOSSConfig("uploads")
	result := aliyunOss.UploadMultipleFilesToOSSDirectStream(files, ossConfig)

	utils.Success(ctx, result)
}
