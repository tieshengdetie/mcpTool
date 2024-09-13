package syncPractice

import (
	"dreamEbagCommand/api/syncPractice/dto"
	"dreamEbagCommand/service"
	"dreamEbagCommand/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"strconv"
)

type IPracticeRecord interface {
	GetSyncPracticeRecordsApi(ctx *gin.Context)          // 获取记录
	CreateSyncPracticeRecordApi(ctx *gin.Context)        // 创建记录
	UpdateSyncPracticeRecordApi(ctx *gin.Context)        // 更新记录
	DeleteSyncPracticeRecordApi(ctx *gin.Context)        // 删除记录
	GetSingleSyncPracticeRecordApi(ctx *gin.Context)     // 获取单条记录
	GetNewSingleSyncPracticeRecordApi(ctx *gin.Context)  // 获取单条记录
	CreatePracticeRecordsFromJsonApi(ctx *gin.Context)   // 批量创建记录
	FetchOrCreatePracticeRecordsApi(ctx *gin.Context)    // 获取或创建记录
	NewFetchOrCreatePracticeRecordsApi(ctx *gin.Context) // 获取或创建记录
	GetTextbookContentApi(ctx *gin.Context)              // 获取书本内容接口
	GetNewTextbookContentApi(ctx *gin.Context)           // 获取书本内容接口
}

type PracticeRecord struct {
	service service.IPracticeRecordService
}

func NewPracticeRecord(service service.IPracticeRecordService) IPracticeRecord {
	return &PracticeRecord{service: service}
}

func (s *PracticeRecord) GetSyncPracticeRecordsApi(ctx *gin.Context) {
	var req dto.GetPracticeRecordsRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	response, err := s.service.GetPracticeRecords(ctx.Request.Context(), req)
	if err != nil {
		utils.SyncErr(ctx, http.StatusInternalServerError, "查询记录失败")
		return
	}

	utils.SyncSuccess(ctx, response)
}

func (s *PracticeRecord) CreateSyncPracticeRecordApi(ctx *gin.Context) {
	var req dto.CreatePracticeRecordRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	_, err := s.service.CreateSyncPracticeRecord(ctx, req)
	if err != nil {
		utils.SyncErr(ctx, http.StatusInternalServerError, "Failed to create practice record")
		return
	}

	utils.SyncSuccess(ctx, gin.H{"message": "Create new record"})
}

func (s *PracticeRecord) UpdateSyncPracticeRecordApi(ctx *gin.Context) {
	//TODO implement me
	utils.SyncSuccess(ctx, gin.H{"message": "Update record"})
}

func (s *PracticeRecord) DeleteSyncPracticeRecordApi(ctx *gin.Context) {
	//TODO implement me
	utils.SyncSuccess(ctx, gin.H{"message": "Delete record"})
}

func (s *PracticeRecord) GetSingleSyncPracticeRecordApi(ctx *gin.Context) {
	recordIDStr := ctx.Query("record_id") // 从查询参数中获取 record_id

	if recordIDStr == "" {
		utils.SyncErr(ctx, http.StatusBadRequest, "缺少record_id")
		return
	}

	// 尝试将 record_id 转换为 int64 类型
	recordID, err := strconv.ParseInt(recordIDStr, 10, 64)
	if err != nil {
		utils.SyncErr(ctx, http.StatusBadRequest, "无效的记录ID")
		return
	}

	record, err := s.service.GetSingleSyncPracticeRecord(ctx, recordID)
	if err == gorm.ErrRecordNotFound {
		utils.SyncErr(ctx, http.StatusNotFound, "记录不存在")
		return
	} else if err != nil {
		utils.SyncErr(ctx, http.StatusInternalServerError, "查询失败")
		return
	}

	utils.SyncSuccess(ctx, record)
}

func (s *PracticeRecord) GetNewSingleSyncPracticeRecordApi(ctx *gin.Context) {
	recordIDStr := ctx.Query("record_id") // 从查询参数中获取 record_id

	if recordIDStr == "" {
		utils.SyncErr(ctx, http.StatusBadRequest, "缺少record_id")
		return
	}

	// 尝试将 record_id 转换为 int64 类型
	recordID, err := strconv.ParseInt(recordIDStr, 10, 64)
	if err != nil {
		utils.SyncErr(ctx, http.StatusBadRequest, "无效的记录ID")
		return
	}

	record, err := s.service.GetNewSingleSyncPracticeRecord(ctx, recordID)
	if err == gorm.ErrRecordNotFound {
		utils.SyncErr(ctx, http.StatusNotFound, "记录不存在")
		return
	} else if err != nil {
		utils.SyncErr(ctx, http.StatusInternalServerError, "查询失败")
		return
	}

	utils.SyncSuccess(ctx, record)
}

func (s *PracticeRecord) CreatePracticeRecordsFromJsonApi(ctx *gin.Context) {
	var req dto.CreatePracticeRecordsRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	response, err := s.service.CreatePracticeRecords(ctx.Request.Context(), req)
	if err != nil {
		utils.SyncErr(ctx, http.StatusInternalServerError, "创建记录失败")
		return
	}

	utils.SyncSuccess(ctx, response)
}

func (s *PracticeRecord) FetchOrCreatePracticeRecordsApi(ctx *gin.Context) {
	var req dto.CreatePracticeRecordsRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	response, err := s.service.FetchOrCreatePracticeRecordsWithExtras(ctx.Request.Context(), req)
	if err != nil {
		utils.SyncErr(ctx, http.StatusInternalServerError, "创建或查询记录失败")
		return
	}

	utils.SyncSuccess(ctx, response)
}

func (s *PracticeRecord) GetTextbookContentApi(ctx *gin.Context) {
	textbookIDStr := ctx.Query("textbook_id") // 从查询参数中获取 textbook_id

	if textbookIDStr == "" {
		utils.SyncErr(ctx, http.StatusBadRequest, "缺少书本ID")
		return
	}

	// 尝试将 textbook_id 转换为 int64 类型
	textbookID, err := strconv.ParseInt(textbookIDStr, 10, 64)
	if err != nil {
		utils.SyncErr(ctx, http.StatusBadRequest, "无效的书本ID")
		return
	}

	content, err := s.service.GetTextbookContent(ctx.Request.Context(), textbookID)
	if err != nil {
		utils.SyncErr(ctx, http.StatusInternalServerError, "查询书本内容失败")
		return
	}

	utils.SyncSuccess(ctx, content)
}

func (s *PracticeRecord) NewFetchOrCreatePracticeRecordsApi(ctx *gin.Context) {
	var req dto.CreateNewPracticeRecordsRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	response, err := s.service.NewFetchOrCreatePracticeRecordsWithExtras(ctx.Request.Context(), req)
	if err != nil {
		utils.SyncErr(ctx, http.StatusInternalServerError, "创建或查询记录失败")
		return
	}

	utils.SyncSuccess(ctx, response)
}

func (s *PracticeRecord) GetNewTextbookContentApi(ctx *gin.Context) {
	textbookIDStr := ctx.Query("textbook_id") // 从查询参数中获取 textbook_id

	if textbookIDStr == "" {
		utils.SyncErr(ctx, http.StatusBadRequest, "缺少书本ID")
		return
	}

	// 尝试将 textbook_id 转换为 int64 类型
	textbookID, err := strconv.ParseInt(textbookIDStr, 10, 64)
	if err != nil {
		utils.SyncErr(ctx, http.StatusBadRequest, "无效的书本ID")
		return
	}

	content, err := s.service.GetNewTextbookContent(ctx.Request.Context(), textbookID)
	if err != nil {
		utils.SyncErr(ctx, http.StatusInternalServerError, "查询书本内容失败")
		return
	}

	utils.SyncSuccess(ctx, content)
}
