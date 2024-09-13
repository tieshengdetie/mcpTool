package router

import (
	"dreamEbagCommand/api/targetPractice"
	"dreamEbagCommand/middleware"

	"github.com/gin-gonic/gin"
)

func InitTargetPracticeRouter(Router *gin.RouterGroup) {
	registerRouter := Router.Group("targetPractice")
	registerRouter.Use(middleware.VerifyToken())
	// pad端靶向练习接口
	newPadTargetPractice := targetPractice.NewPadTargetPractice()

	registerRouter.POST("getSubjectWeakKnowledge", middleware.VerifyToken(), newPadTargetPractice.GetSubjectWeakKnowledge)     // 获取薄弱知识点
	registerRouter.POST("getKnowledgePointDesc", middleware.VerifyToken(), newPadTargetPractice.GetKnowledgePointDesc)         // 知识点详情
	registerRouter.POST("getKnowledgeWrongQuestion", middleware.VerifyToken(), newPadTargetPractice.GetKnowledgeWrongQuestion) // 获取知识点下错题
	registerRouter.POST("submitWeakPractice", middleware.VerifyToken(), newPadTargetPractice.SubmitWeakPractice)               // 薄弱天天练练习记录回写
	registerRouter.GET("getTargetPracticeTaskList", middleware.VerifyToken(), newPadTargetPractice.GetTargetPracticeTaskList)  // 获取靶向精准学任务列表
	registerRouter.GET("getResourceByTaskId", middleware.VerifyToken(), newPadTargetPractice.GetResourceByTaskId)              // 根据任务id获取资源
	registerRouter.GET("getQuestionByResourceId", middleware.VerifyToken(), newPadTargetPractice.GetQuestionByResourceId)      // 根据资源获取题目
	registerRouter.POST("submitTargetPractice", middleware.VerifyToken(), newPadTargetPractice.SubmitTargetPractice)           // 提交学生答案
	registerRouter.GET("taskStudyReport", middleware.VerifyToken(), newPadTargetPractice.TaskStudyReport)                      // 任务学习报告

	//pc端靶向练习接口
	newPcTargetPractice := targetPractice.NewPcTargetPractice()

	registerRouter.POST("getCommonData", newPcTargetPractice.GetCommonData)                                         //错题靶向获取公共数据
	registerRouter.GET("getPersonalizedData", newPcTargetPractice.GetPersonalizedData)                              //个性化靶向数据统计
	registerRouter.GET("getLayeredStudentList", newPcTargetPractice.GetLayeredStudentList)                          //获取分层学生列表
	registerRouter.POST("updateLayeredStudentList", newPcTargetPractice.UpdateLayeredStudentList)                   //获取分层学生列表
	registerRouter.GET("getStudentTaskStatistics", newPcTargetPractice.GetStudentTaskStatistics)                    //获取单个学生行为靶向数据统计
	registerRouter.GET("getPersonalizedStudentDetails", newPcTargetPractice.GetPersonalizedStudentDetails)          //获取个性化靶向学生详情
	registerRouter.GET("getPersonalizedKnowledgeGraph", newPcTargetPractice.GetPersonalizedKnowledgeGraph)          //获取个性靶向学知识图谱数据
	registerRouter.GET("getStudentAccuracyByDate", newPcTargetPractice.GetStudentAccuracyByDate)                    //获取个性靶向学知识图谱数据
	registerRouter.GET("getStudentExamDetails", newPcTargetPractice.GetStudentExamDetails)                          //获取单个学生考试详情
	registerRouter.POST("getKnowledgeTree", middleware.VerifyToken(), newPcTargetPractice.GetKnowledgeTree)         //获取知识点靶向练习树
	registerRouter.POST("getKnowledgeRecord", middleware.VerifyToken(), newPcTargetPractice.GetKnowledgeRecord)     //获取知识点靶向知识点作答情况
	registerRouter.POST("getKnowledgeStudent", middleware.VerifyToken(), newPcTargetPractice.GetKnowledgeStudent)   //获取知识点靶向学生详情
	registerRouter.POST("getPracticeInfo", middleware.VerifyToken(), newPcTargetPractice.GetPracticeInfo)           //家长端知识点薄弱练和靶向练统计
	registerRouter.POST("getLearningSituation", middleware.VerifyToken(), newPcTargetPractice.GetLearningSituation) //家长端知识点薄弱练和靶向练统计
}
