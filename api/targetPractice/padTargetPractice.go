package targetPractice

import (
	"dreamEbagCommand/api/targetPractice/dto"
	taskCenterDto "dreamEbagCommand/api/taskCenter/dto"
	"dreamEbagCommand/service"
	"dreamEbagCommand/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type PadTargetPractice struct {
}

func NewPadTargetPractice() *PadTargetPractice { return &PadTargetPractice{} }

// GetSubjectStatus
//
//	@Description: 获取学科学情
//	@receiver e
//	@param ctx
func (s *PadTargetPractice) GetSubjectStatus(ctx *gin.Context) {
	var request dto.StudyStatusReq

	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Err(ctx, http.StatusBadRequest, message)
		return
	}
	subjectService := service.PadTargetPracticeService{}
	response, err := subjectService.GetSubjectSituation(ctx.Request.Context(), request)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	utils.Success(ctx, response)
}

// GetSubjectWeakKnowledge
//
//	@Description: 获取当前登录用户薄弱知识点
//	@receiver e
//	@param ctx
func (s *PadTargetPractice) GetSubjectWeakKnowledge(ctx *gin.Context) {
	var request dto.SubjectWeakKnowledgeReq

	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Err(ctx, http.StatusBadRequest, message)
		return
	}
	subjectService := service.PadTargetPracticeService{}
	response, err := subjectService.GetSubjectWeakKnowledge(ctx.Request.Context(), request)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	res := utils.If(response == nil, make([]interface{}, 0), response)
	utils.Success(ctx, res)
}

// GetKnowledgePointDesc
//
//	@Description: 知识点详情
//	@param ctx
func (s *PadTargetPractice) GetKnowledgePointDesc(ctx *gin.Context) {
	var request dto.KnowledgePointDescReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Err(ctx, http.StatusBadRequest, message)
		return
	}

	subjectService := service.PadTargetPracticeService{}
	response, err := subjectService.GetKnowledgePointDesc(ctx.Request.Context(), request)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, response)
}

// GetKnowledgeWrongQuestion
//
//	@Description: 获取知识点下的错题数据（分页）
//	@receiver s
//	@param ctx
//	@return {}
func (s *PadTargetPractice) GetKnowledgeWrongQuestion(ctx *gin.Context) {
	var request dto.GetKnowledgeWrongQuestionReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Err(ctx, http.StatusBadRequest, message)
		return
	}

	subjectService := service.PadTargetPracticeService{}
	response, err := subjectService.GetKnowledgeWrongQuestion(ctx.Request.Context(), request)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, response)
}

// SubmitWeakPractice
//
//	@Description:薄弱天天练记录回写
//	@receiver s
//	@param ctx
func (s *PadTargetPractice) SubmitWeakPractice(ctx *gin.Context) {
	var request dto.TargetPracticeRecordReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Err(ctx, http.StatusBadRequest, message)
		return
	}

	subjectService := service.PadTargetPracticeService{}
	//response, err := subjectService.TestRate(ctx.Request.Context(), request)
	response, err := subjectService.SubmitWeakPractice(ctx.Request.Context(), request)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, response)
}

// GetTargetPracticeTaskList
//
//	@Description: 获取靶向练习任务列表
//	@receiver s
//	@param ctx
func (s *PadTargetPractice) GetTargetPracticeTaskList(ctx *gin.Context) {
	var request taskCenterDto.StudentGetTaskReq

	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Err(ctx, http.StatusBadRequest, message)
		return
	}

	taskCenterService := service.TaskCenter{}
	response, err := taskCenterService.StudentGetCourseTask(ctx.Request.Context(), request)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, response)
}

// GetResourceByTaskId
//
//	@Description: 根据任务id获取资源
//	@receiver s
//	@param ctx
func (s *PadTargetPractice) GetResourceByTaskId(ctx *gin.Context) {

	var request taskCenterDto.GetAllResourceReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Err(ctx, http.StatusBadRequest, message)
		return
	}

	taskCenterService := service.TaskCenter{}
	response, err := taskCenterService.GetAllResource(ctx.Request.Context(), request)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PrintStructToJson(response)
	utils.Success(ctx, response)
}

// GetQuestionByResourceId
//
//	@Description: 根据资源获取题目
//	@receiver tc
//	@param ctx
func (s *PadTargetPractice) GetQuestionByResourceId(ctx *gin.Context) {
	var request taskCenterDto.TopicReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Err(ctx, http.StatusBadRequest, message)
		return
	}

	taskCenterService := service.TaskCenter{}
	response, err := taskCenterService.GetTopicInfo(ctx.Request.Context(), request)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, response)
}

// SubmitTargetPractice
//
//	@Description: 靶向记录回写
//	@receiver s
//	@param ctx
func (s *PadTargetPractice) SubmitTargetPractice(ctx *gin.Context) {
	var request taskCenterDto.SubmitTopicReq
	if err := ctx.ShouldBindJSON(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Err(ctx, http.StatusBadRequest, message)
		return
	}

	taskCenterService := service.TaskCenter{}
	err := taskCenterService.SubmitTopicSer(ctx.Request.Context(), request)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, nil)
}

func (s *PadTargetPractice) TaskStudyReport(ctx *gin.Context) {
	var request dto.TaskStudyReportReq
	if err := ctx.ShouldBind(&request); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Err(ctx, http.StatusBadRequest, message)
		return
	}

	subjectService := service.PadTargetPracticeService{}
	response, err := subjectService.TaskStudyReport(ctx.Request.Context(), request)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, response)
}
