package router

import (
	"dreamEbagCommand/api/syncPractice"
	"dreamEbagCommand/middleware"
	"dreamEbagCommand/service"
	"github.com/gin-gonic/gin"
)

// InitSyncPracticeRouter initializes the routes for SyncPractice CRUD operations
func InitSyncPracticeRouter(Router *gin.RouterGroup) {
	registerRouter := Router.Group("syncPractice")
	practiceRecordService := service.NewPracticeRecordService()
	challengeModeService := service.NewChallengeModeService()
	learningReportService := service.NewLearningReportService()

	newPracticeRecord := syncPractice.NewPracticeRecord(practiceRecordService)
	newChallengeMode := syncPractice.NewChallengeMode(challengeModeService)
	newLearningReport := syncPractice.NewLearningReport(learningReportService)

	// 注册各个路由
	registerRouter.GET("practiceRecords", newPracticeRecord.GetSyncPracticeRecordsApi)                                             // 获取所有记录
	registerRouter.POST("practiceRecord", newPracticeRecord.CreateSyncPracticeRecordApi)                                           // 创建新记录
	registerRouter.PUT("practiceRecord", newPracticeRecord.UpdateSyncPracticeRecordApi)                                            // 更新记录
	registerRouter.DELETE("practiceRecord", newPracticeRecord.DeleteSyncPracticeRecordApi)                                         // 删除记录
	registerRouter.GET("practiceRecord", newPracticeRecord.GetSingleSyncPracticeRecordApi)                                         // 获取单条记录
	registerRouter.GET("getNewPracticeRecord", middleware.VerifyToken(), newPracticeRecord.GetNewSingleSyncPracticeRecordApi)      // 获取单条记录
	registerRouter.POST("practiceRecordsFromJson", newPracticeRecord.CreatePracticeRecordsFromJsonApi)                             // 批量创建记录
	registerRouter.POST("fetchOrCreateRecords", newPracticeRecord.FetchOrCreatePracticeRecordsApi)                                 // 学习情况入口
	registerRouter.POST("newFetchOrCreateRecords", middleware.VerifyToken(), newPracticeRecord.NewFetchOrCreatePracticeRecordsApi) // 学习情况入口
	registerRouter.GET("textbookContent", newPracticeRecord.GetTextbookContentApi)
	registerRouter.GET("getNewTextbookContent", middleware.VerifyToken(), newPracticeRecord.GetNewTextbookContentApi)
	// 挑战模式路由
	registerRouter.POST("enterChallengeMode", newChallengeMode.EnterChallengeModeApi)                                 // 进入挑战模式
	registerRouter.POST("enterNewChallengeMode", middleware.VerifyToken(), newChallengeMode.EnterNewChallengeModeApi) // 进入挑战模式
	registerRouter.PUT("updateQuestion", newLearningReport.UpdateQuestionApi)
	registerRouter.GET("learning_report", newLearningReport.GetLearningReportApi)
	registerRouter.POST("generate_learning_report", newLearningReport.GenerateLearningReportApi)

}
