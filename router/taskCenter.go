package router

import (
	"dreamEbagCommand/api/taskCenter"
	"dreamEbagCommand/middleware"

	"github.com/gin-gonic/gin"
)

func InitTaskCenterRouter(Router *gin.RouterGroup) {
	registerRouter := Router.Group("taskCenter")
	//registerRouter.Use(middleware.VerifyToken())
	newTaskCenter := taskCenter.NewTaskCenter()
	registerRouter.POST("/createLayer", middleware.VerifyToken(), newTaskCenter.CreateLayerCtl)                // 创建分层
	registerRouter.GET("/getLayerInfo", middleware.VerifyToken(), newTaskCenter.GetLayerCtl)                   // 得到分层
	registerRouter.POST("/addStudent", middleware.VerifyToken(), newTaskCenter.CreateStudentLayerRelationCtl)  // 向分层中加入学生
	registerRouter.GET("/getStudentByLayerId", middleware.VerifyToken(), newTaskCenter.GetStudentListLayerCtl) // 根据分层id获得学生信息
	registerRouter.POST("/courseTaskSubmit", middleware.VerifyToken(), newTaskCenter.CreateCourseTaskCtl)      // 创建课程任务
	registerRouter.POST("/submitTopicTask", middleware.VerifyToken(), newTaskCenter.CreateTopicTaskCtl)        // 创建习题任务
	registerRouter.GET("/notPracticed", middleware.VerifyToken(), newTaskCenter.NotPracticeCtl)                // 统计待练习的数量
	registerRouter.GET("/getSubmitTask", middleware.VerifyToken(), newTaskCenter.GetTaskInfoCtl)               // 查看已发布的任务 的完成情况
	registerRouter.GET("/chapterInfo", middleware.VerifyToken(), newTaskCenter.GetChapterInfoCtl)              // 章节学情
	registerRouter.GET("/getOneWeekTaskInfo", middleware.VerifyToken(), newTaskCenter.GetOneWeekCtl)           // 得到当前一周的情况
	registerRouter.POST("/updateResourceStatus", middleware.VerifyToken(), newTaskCenter.UpdateResourceStatus) // 更新资源状态

	registerRouter.GET("viewTaskDesc", middleware.VerifyToken(), newTaskCenter.ViewTaskDesc) // 查看任务详情
	registerRouter.GET("viewTaskQuestion", middleware.VerifyToken(), newTaskCenter.ViewTaskQuestion)
	registerRouter.GET("getQuestionResStudentList", middleware.VerifyToken(), newTaskCenter.GetQuestionResStudentList) // 查看题目作答情况学生列表
	registerRouter.GET("getQuestionByTaskId", middleware.VerifyToken(), newTaskCenter.GetQuestionByTaskId)             // 根据任务获取题目
	registerRouter.POST("teacherFeedBack", middleware.VerifyToken(), newTaskCenter.TeacherFeedBack)                    // 老师批改
	registerRouter.GET("taskUrge", middleware.VerifyToken(), newTaskCenter.TaskUrge)                                   // 老师催作业
	registerRouter.GET("taskOfDetail", middleware.VerifyToken(), newTaskCenter.TaskOfDetail)                           // 新任务详情
	registerRouter.GET("gradeOfDetail", middleware.VerifyToken(), newTaskCenter.GradeOfDetail)                         // 新成绩详情
	registerRouter.GET("wrongQuestionOfDetail", middleware.VerifyToken(), newTaskCenter.WrongQuestionOfDetail)         // 错题重练详情
	registerRouter.GET("responseOfDetail", middleware.VerifyToken(), newTaskCenter.ResponseOfDetail)                   // 题目的作答详情
	registerRouter.GET("getTaskBaseInfo", middleware.VerifyToken(), newTaskCenter.GetTaskBaseInfo)                     // 获取题目的基础信息
	registerRouter.GET("pendingTaskOfDetail", middleware.VerifyToken(), newTaskCenter.PendingTaskOfDetail)             // 获取待发布任务的题目详情

	registerRouter.GET("/getGrade", middleware.VerifyToken(), newTaskCenter.GetGradeCtl)                         // 教师端得到成绩列表
	registerRouter.GET("/getTaskByStatus", middleware.VerifyToken(), newTaskCenter.GetTaskByStatusCtl)           //靶向提升根据状态获取任务详情
	registerRouter.POST("/submitWrongTopic", middleware.VerifyToken(), newTaskCenter.CreateWrongTaskCtl)         //错题任务
	registerRouter.POST("/getNotCorrectTask", newTaskCenter.StatisticsPendingCorrectionCtl)                      //得到当前一周待批改的数据
	registerRouter.GET("/getClassComparison", middleware.VerifyToken(), newTaskCenter.GetClassComparisonCtl)     //统计单个任务下各班的平均成绩对比
	registerRouter.GET("/getScoreDistribution", newTaskCenter.GetScoreDistributionCtl)                           //统计单个任务下所有班级的学生人数处于的正确率区间块
	registerRouter.GET("/getQuestionAverageAccuracy", newTaskCenter.GetQuestionAverageAccuracyCtl)               //计算各个题目在当前任务下的所有班级学生的总平均正确率
	registerRouter.GET("/getQuestionAverageAccuracyAndRank", newTaskCenter.GetQuestionAverageAccuracyAndRankCtl) //列表展示各个题目的总平均正确率、各班的平均正确率及排名
	registerRouter.GET("/getStudentAnswersForTopic", newTaskCenter.GetStudentAnswersForTopicCtl)                 //获取单个题号下的所有学生的作答情况
	registerRouter.GET("/getCheckIfTaskIsForSingleClass", newTaskCenter.CheckIfTaskIsForSingleClassCtl)          //检查任务是否仅发布给一个班级

	registerRouter.GET("/isRetain", middleware.VerifyToken(), newTaskCenter.IsRetainCtl)                                        //是否重练
	registerRouter.GET("/studyReport", middleware.VerifyToken(), newTaskCenter.StudyReportCtl)                                  //学情报告
	registerRouter.GET("/getKnowledgeReport", newTaskCenter.GetKnowledgeReportCtl)                                              //列表展示各个知识点的总平均正确率、各班的平均正确率及排名
	registerRouter.GET("/retrainConfig", middleware.VerifyToken(), newTaskCenter.RetrainConfigCtl)                              //错题重练配置
	registerRouter.GET("/dealTaskListSer", middleware.VerifyToken(), newTaskCenter.DealTaskListCtl)                             //学生端催交排序的接口
	registerRouter.DELETE("/deleteTask", middleware.VerifyToken(), newTaskCenter.DeleteTaskCtl)                                 //删除
	registerRouter.GET("/changeTaskStatus", middleware.VerifyToken(), newTaskCenter.ChangeTaskStatusCtl)                        //修改发布任务的状态
	registerRouter.GET("/getTargetTaskCondition", middleware.VerifyToken(), newTaskCenter.StatisticsTargetedTaskInformationCtl) //手机app得到靶向任务
	registerRouter.GET("/getPendingTask", middleware.VerifyToken(), newTaskCenter.GetPendingTaskCtl)                            //手机app得到靶向任务

}
