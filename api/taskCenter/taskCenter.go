package taskCenter

import (
	targetDto "dreamEbagCommand/api/targetPractice/dto"
	"dreamEbagCommand/api/taskCenter/dto"
	"dreamEbagCommand/service"
	"dreamEbagCommand/utils"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TaskCenter struct {
}

func NewTaskCenter() *TaskCenter { return &TaskCenter{} }

// 创建层
func (tc *TaskCenter) CreateLayerCtl(ctx *gin.Context) {

	var req targetDto.CreateLayerReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		fmt.Println(err)
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	data, err := service.CreateLayerSer(ctx, req)
	if err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	utils.Success(ctx, data)
	return
}

// 得到分层
func (tc *TaskCenter) GetLayerCtl(ctx *gin.Context) {
	var req targetDto.GetLayerReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	data, err := service.GetLayerSer(ctx, req)
	if err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	utils.Success(ctx, data)
	return
}

// 建立分层与学生的关系
func (tc *TaskCenter) CreateStudentLayerRelationCtl(ctx *gin.Context) {
	var req targetDto.AddStudentRelationReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	err := service.CreateStudentLayerRelationSer(ctx, req)
	if err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	utils.Success(ctx, nil)
	return
}

// 根据分层id获得学生信息
func (tc *TaskCenter) GetStudentListLayerCtl(ctx *gin.Context) {
	var req targetDto.GetStudentListLayerReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	data, err := service.GetStudentListLayerSer(ctx, req)
	if err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	utils.Success(ctx, data)
	return
}

// 创建课程任务
func (tc *TaskCenter) CreateCourseTaskCtl(ctx *gin.Context) {
	var req dto.SubmitStudyReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	taskService := service.TaskCenter{}

	data, err := taskService.CreateCourseTaskSer(ctx, req)
	if err != nil {

		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// 创建习题任务(靶向任务)
func (tc *TaskCenter) CreateTopicTaskCtl(ctx *gin.Context) {
	var req dto.SubmitTopicTaskReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.SubmitTopicTask(ctx, req)
	if err != nil {
		//message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// 获得待练习数量
func (tc *TaskCenter) NotPracticeCtl(ctx *gin.Context) {
	var req dto.NotPracticeReq
	if err := ctx.ShouldBind(&req); err != nil {
		utils.PrintStructToJson(req)
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.GetNotPracticeSer(ctx, req)
	if err != nil {
		//message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// 查看已发布的任务 的完成情况
func (tc *TaskCenter) GetTaskInfoCtl(ctx *gin.Context) {
	var req dto.GetTaskInfoReq
	if err := ctx.ShouldBind(&req); err != nil {
		utils.PrintStructToJson(req)
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	taskService := service.TaskCenter{}
	count, data, err := taskService.GetTaskInfoSer(ctx, req)
	fmt.Println(data)
	if err != nil {
		//message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":  1,
		"msg":   "请求成功",
		"data":  data,
		"total": count,
	})
	return
}

// 查看章节学情
func (tc *TaskCenter) GetChapterInfoCtl(ctx *gin.Context) {
	var req dto.ChapterInfoReq
	if err := ctx.ShouldBind(&req); err != nil {
		utils.PrintStructToJson(req)
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.GetChapterInfoSer(ctx, req)
	fmt.Println(data)
	if err != nil {
		//message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

/***************************************************************************************************************************************************/

// ViewTaskDesc
//
//	@Description: 查看任务详情
//	@receiver tc
//	@param ctx
func (tc *TaskCenter) ViewTaskDesc(ctx *gin.Context) {
	var request dto.TaskInfo
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.ViewTaskDesc(ctx, request)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
}

// ViewTaskQuestion
//
//	@Description: 根据任务获取题目
//	@receiver tc
//	@param ctx
func (tc *TaskCenter) ViewTaskQuestion(ctx *gin.Context) {
	var request dto.ViewTaskQuestionReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.ViewTaskQuestion(ctx, request)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
}

// GetQuestionResStudentList
//
//	@Description: 获取题目的学生作答列表
//	@receiver tc
//	@param ctx
//	@return {}
func (tc *TaskCenter) GetQuestionResStudentList(ctx *gin.Context) {
	var request dto.GetQuestionResStudentListReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.GetQuestionResStudentList(ctx, request)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
}

// ResponseOfDetail
//
//	@Description: 题目的作答详情
//	@receiver tc
//	@param ctx
//	@return {}
func (tc *TaskCenter) ResponseOfDetail(ctx *gin.Context) {
	var request dto.ResponseOfDetailReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.ResponseOfDetail(ctx, request)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
}

// GetQuestionByTaskId
//
//	@Description: 根据任务获取题目
//	@receiver tc
//	@param ctx
func (tc *TaskCenter) GetQuestionByTaskId(ctx *gin.Context) {
	var request dto.GetQuestionByTaskIdReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Err(ctx, http.StatusBadRequest, message)
		return
	}

	taskCenterService := service.TaskCenter{}
	response, err := taskCenterService.GetQuestionByTaskId(ctx.Request.Context(), request)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, response)
}

// TeacherFeedBack
//
//	@Description:  老师批改
//	@receiver tc
//	@param ctx
func (tc *TaskCenter) TeacherFeedBack(ctx *gin.Context) {
	var request dto.TeacherCorrectTopicReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	taskService := service.TaskCenter{}
	err := taskService.TeacherCorrectTopicSer(ctx, request)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, nil)
}

//
// TaskUrge
//  @Description: 任务催交
//  @param ctx
//

func (tc *TaskCenter) TaskUrge(ctx *gin.Context) {
	var request dto.TaskUrgeReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	taskService := service.TaskCenter{}
	err := taskService.TaskUrge(ctx, request)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, nil)
}

// GradeOfDetail
//
//	@Description: 成绩详情
//	@receiver tc
//	@param ctx
//	@return {}
func (tc *TaskCenter) GradeOfDetail(ctx *gin.Context) {
	var request dto.GradeOfDetailReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.GradeOfDetail(ctx, request)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
}

// WrongQuestionOfDetail
//
//	@Description: 错题重练详情
//	@receiver tc
//	@param ctx
func (tc *TaskCenter) WrongQuestionOfDetail(ctx *gin.Context) {
	var request dto.GradeOfDetailReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.WrongQuestionOfDetail(ctx, request)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
}

// TaskOfDetail
//
//	@Description: 任务详情
//	@receiver tc
//	@param ctx
//	@return {}
func (tc *TaskCenter) TaskOfDetail(ctx *gin.Context) {
	var request dto.TaskOfDetailReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.TaskOfDetail(ctx, request)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
}

// PendingTaskOfDetail
//
//	@Description: 获取待发布任务详情
//	@receiver tc
//	@param ctx
//	@return {}
func (tc *TaskCenter) PendingTaskOfDetail(ctx *gin.Context) {
	var request dto.PendingTaskOfDetailReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.PendingTaskOfDetail(ctx, request)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
}

// GetTaskBaseInfo
//
//	@Description: 获取任务的基础信息(不带题目)
//	@receiver tc
//	@param ctx
//	@return {}
func (tc *TaskCenter) GetTaskBaseInfo(ctx *gin.Context) {
	var request dto.GetTaskBaseInfoReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	//放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.GetTaskBaseInfo(ctx, request)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
}

/**********************************************************************************************************************************************/

// 更新资源状态
func (tc *TaskCenter) UpdateResourceStatus(ctx *gin.Context) {
	var req dto.UpdateResourceStatusReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	// 放入service层做处理
	taskService := service.TaskCenter{}
	err := taskService.UpdateResourceStatus(ctx, req)
	if err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	utils.Success(ctx, nil)
	return
}

// 得到当前一周的任务信息
func (tc *TaskCenter) GetOneWeekCtl(ctx *gin.Context) {
	var req dto.OneWeekTaskReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	// 放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.GetOneWeekTaskSer(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// 得到任务的成绩列表
func (tc *TaskCenter) GetGradeCtl(ctx *gin.Context) {
	var req dto.CourseGradeReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	// 放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.GetGradeSer(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// 靶向提升通过状态获取任务列表
func (tc *TaskCenter) GetTaskByStatusCtl(ctx *gin.Context) {
	var req dto.GetTaskStatusReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	// 放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.GetTaskByStatusSer(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// 错题任务
func (tc *TaskCenter) CreateWrongTaskCtl(ctx *gin.Context) {
	var req dto.WrongTopic
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	// 放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.SubmitWrongQuestionSer(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// 统计当周带批改的任务数量
func (tc *TaskCenter) StatisticsPendingCorrectionCtl(ctx *gin.Context) {
	var req dto.StatisticsPendingCorrectionReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	// 放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.StatisticsPendingCorrectionSer(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// 统计单个任务下各班的平均成绩对比
func (tc *TaskCenter) GetClassComparisonCtl(ctx *gin.Context) {
	var req dto.ClassComparisonReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	// 放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.GetClassComparisonSer(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// 统计每个区间的成绩分布
func (tc *TaskCenter) GetScoreDistributionCtl(ctx *gin.Context) {
	var req dto.ClassComparisonReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	// 放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.GetScoreDistributionSer(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// 计算各个题目在当前任务下的所有班级学生的总平均正确率
func (tc *TaskCenter) GetQuestionAverageAccuracyCtl(ctx *gin.Context) {
	var req dto.ClassComparisonReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	// 放入service层做处理
	taskService := service.TaskCenter{}
	data, err := taskService.GetQuestionAverageAccuracySer(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// GetQuestionAverageAccuracyAndRankCtl 列表展示各个题目的总平均正确率、各班的平均正确率及排名
func (tc *TaskCenter) GetQuestionAverageAccuracyAndRankCtl(ctx *gin.Context) {
	var req dto.ClassComparisonReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	taskService := service.TaskCenter{}
	data, err := taskService.GetQuestionAverageAccuracyAndRankSer(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// GetStudentAnswersForTopicCtl 获取单个题号下的所有学生的作答情况
func (tc *TaskCenter) GetStudentAnswersForTopicCtl(ctx *gin.Context) {
	var req dto.StudentTopicReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	taskService := service.TaskCenter{}
	data, err := taskService.GetStudentAnswersForTopic(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// CheckIfTaskIsForSingleClassCtl 检查任务是否仅发布给一个班级
func (tc *TaskCenter) CheckIfTaskIsForSingleClassCtl(ctx *gin.Context) {
	var req dto.ClassComparisonReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	taskService := service.TaskCenter{}
	data, err := taskService.CheckIfTaskIsForSingleClass(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// 判断是否到达重练时间，
func (tc *TaskCenter) IsRetainCtl(ctx *gin.Context) {
	var req dto.IsRetainReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	taskService := service.TaskCenter{}
	data, err := taskService.IsRetainSer(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// 任务学情报告
func (tc *TaskCenter) StudyReportCtl(ctx *gin.Context) {
	var req dto.StudyReportReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	taskService := service.TaskCenter{}
	data, err := taskService.StudyReportSer(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// 任务知识点报告
func (tc *TaskCenter) GetKnowledgeReportCtl(ctx *gin.Context) {
	var req dto.ClassComparisonReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	taskService := service.TaskCenter{}
	data, err := taskService.GetKnowledgeAverageAccuracyAndRankSer(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// 重练配置
func (tc *TaskCenter) RetrainConfigCtl(ctx *gin.Context) {
	var req dto.RetrainConfigReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	taskService := service.TaskCenter{}
	err := taskService.RetrainConfigSer(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, nil)
	return
}

// 排序接口
func (tc *TaskCenter) DealTaskListCtl(ctx *gin.Context) {
	var req dto.DealTaskListReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	taskService := service.TaskCenter{}
	data, err := taskService.DealTaskListSer(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// 删除接口
func (tc *TaskCenter) DeleteTaskCtl(ctx *gin.Context) {
	var req dto.DeleteTaskReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	taskService := service.TaskCenter{}
	err := taskService.DeleteTaskSer(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, nil)
	return
}

// 改变待发布任务的状态
func (tc *TaskCenter) ChangeTaskStatusCtl(ctx *gin.Context) {
	var req dto.ChangeTaskStatusReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	taskService := service.TaskCenter{}
	err := taskService.ChangeTaskStatusSer(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, nil)
	return
}

// 的带靶向任务的数量
func (tc *TaskCenter) StatisticsTargetedTaskInformationCtl(ctx *gin.Context) {
	var req dto.StatisticsTargetedTaskInformationReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	taskService := service.TaskCenter{}
	data, err := taskService.StatisticsTargetedTaskInformationSer(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}

// 获取待批改的任务
func (tc *TaskCenter) GetPendingTaskCtl(ctx *gin.Context) {
	var req dto.GetPendingTaskReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	taskService := service.TaskCenter{}
	data, err := taskService.GetPendingTaskSer(ctx, req)
	if err != nil {
		utils.Fail(ctx, err.Error())
		return
	}
	utils.Success(ctx, data)
	return
}
