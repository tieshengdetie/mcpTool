package syncPractice

import (
	"dreamEbagCommand/api/syncPractice/dto"
	"dreamEbagCommand/service"
	"dreamEbagCommand/utils" // 确保引入 utils 包
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

type ILearningReport interface {
	UpdateQuestionApi(ctx *gin.Context)         // 更新题目内容接口
	GetLearningReportApi(ctx *gin.Context)      // 获取学习报告接口
	GenerateLearningReportApi(ctx *gin.Context) // 生成学习报告接口
}

type LearningReport struct {
	service service.ILearningReportService
}

func NewLearningReport(service service.ILearningReportService) ILearningReport {
	return &LearningReport{service: service}
}

func (l *LearningReport) UpdateQuestionApi(ctx *gin.Context) {
	var req dto.UpdateQuestionRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	err := l.service.UpdateQuestion(ctx.Request.Context(), req)

	if err != nil {
		utils.SyncErr(ctx, http.StatusInternalServerError, "Failed to update question")
		return
	}

	utils.SyncSuccess(ctx, gin.H{"message": "Question updated successfully"})
}

func (l *LearningReport) GetLearningReportApi(ctx *gin.Context) {
	recordIDStr := ctx.Query("record_id") // 从查询参数中获取 record_id

	if recordIDStr == "" {
		utils.SyncErr(ctx, http.StatusBadRequest, "record_id query parameter is required")
		return
	}

	// 尝试将 record_id 转换为 int64 类型
	recordID, err := strconv.ParseInt(recordIDStr, 10, 64)
	if err != nil {
		utils.SyncErr(ctx, http.StatusBadRequest, "Invalid record ID")
		return
	}

	report, err := l.service.GetLearningReport(ctx.Request.Context(), recordID)
	if err != nil {
		utils.SyncErr(ctx, http.StatusInternalServerError, "Failed to get learning report")
		return
	}

	utils.SyncSuccess(ctx, report)
}

func (l *LearningReport) GenerateLearningReportApi(ctx *gin.Context) {
	var req dto.GenerateLearningReportRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	report, err := l.service.GenerateLearningReport(ctx.Request.Context(), req)
	if err != nil {
		utils.SyncErr(ctx, http.StatusInternalServerError, "Failed to generate learning report")
		return
	}

	utils.SyncSuccess(ctx, report)
}
