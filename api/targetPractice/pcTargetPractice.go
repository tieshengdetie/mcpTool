package targetPractice

import (
	"dreamEbagCommand/api/targetPractice/dto"
	"dreamEbagCommand/service"
	"dreamEbagCommand/utils"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"net/http"
	"strings"
)

type PcTargetPractice struct {
}

func NewPcTargetPractice() *PcTargetPractice { return &PcTargetPractice{} }

func (p *PcTargetPractice) GetCommonData(ctx *gin.Context) {

	pcService := service.PcTargetPracticeService{}

	resp, err := pcService.GetCommonData(ctx.Request.Context())
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	utils.Success(ctx, resp)
}

// GetPersonalizedData 获取个性化靶向数据统计
func (p *PcTargetPractice) GetPersonalizedData(ctx *gin.Context) {
	var req dto.TargetPracticeReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	pcService := service.PcTargetPracticeService{}
	resp, err := pcService.GetPersonalizedData(ctx.Request.Context(), req)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	utils.Success(ctx, resp)
}

// GetLayeredStudentList  按照 layerType 分层获取个性化靶向数据统计或学生排名
func (p *PcTargetPractice) GetLayeredStudentList(ctx *gin.Context) {
	var req dto.GetLayeredStudentListReq

	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	pcService := service.PcTargetPracticeService{}

	switch req.LayerType {
	case 1:
		resp, err := pcService.GetPersonalizedDataByScoreRate(ctx.Request.Context(), req)
		if err != nil {
			utils.Err(ctx, http.StatusInternalServerError, err.Error())
			return
		}
		utils.Success(ctx, resp)
	case 2:
		// 假设这里需要调用 GetLatestTaskRanking 方法
		resp, err := pcService.GetLatestTaskRanking(ctx.Request.Context(), req)
		if err != nil {
			utils.Err(ctx, http.StatusInternalServerError, err.Error())
			return
		}
		utils.Success(ctx, resp)
	case 3:
		resp, err := pcService.GetStudentsByClassID(ctx.Request.Context(), req)
		if err != nil {
			utils.Err(ctx, http.StatusInternalServerError, err.Error())
			return
		}
		utils.Success(ctx, resp)
	default:
		utils.SyncErr(ctx, http.StatusBadRequest, "Invalid layer type")
	}
}

// UpdateLayeredStudentList  更新个性化靶向数据统计或学生排名
func (p *PcTargetPractice) UpdateLayeredStudentList(ctx *gin.Context) {
	var req dto.UpdateLayeredStudentListReq

	// 解析请求体
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	pcService := service.PcTargetPracticeService{}

	//switch req.LayerType {
	//case 1, 2:
	//	err := pcService.UpdatePersonalizedDataByScoreRate(ctx.Request.Context(), req)
	//	if err != nil {
	//		utils.Err(ctx, http.StatusInternalServerError, err.Error())
	//		return
	//	}
	//	utils.Success(ctx, "保存分层成功")
	//case 3:
	err := pcService.UpdateStudentsByClassID(ctx.Request.Context(), req)

	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	utils.Success(ctx, "保存分层成功")
	//default:
	//	utils.SyncErr(ctx, http.StatusBadRequest, "Invalid layer type")
	//}
}

// GetStudentTaskStatistics 获取单个学生行为靶向数据统计
func (p *PcTargetPractice) GetStudentTaskStatistics(ctx *gin.Context) {
	var req dto.StudentTaskStatisticsReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	pcService := service.PcTargetPracticeService{}
	resp, err := pcService.GetStudentTaskStatistics(ctx.Request.Context(), req)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	utils.Success(ctx, resp)
}

// GetPersonalizedKnowledgeGraph 获取个性靶向学知识图谱数据
func (p *PcTargetPractice) GetPersonalizedKnowledgeGraph(ctx *gin.Context) {
	var req dto.PersonalizedStudentDetailsReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	pcService := service.PcTargetPracticeService{}
	resp, err := pcService.CalculateGradeAndStudentAvgScores(ctx.Request.Context(), req)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, resp)
}

// GetStudentExamDetails 获取单个学生考试详情
func (p *PcTargetPractice) GetStudentExamDetails(ctx *gin.Context) {
	var req dto.PersonalizedStudentDetailsReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	pcService := service.PcTargetPracticeService{}
	resp, err := pcService.GetStudentExamDetails(ctx.Request.Context(), req)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, resp)
}

// GetStudentAccuracyByDate 获取学生在时间范围内各个科目习题的正确率，并显示时间段内的周次或每天的数据
func (p *PcTargetPractice) GetStudentAccuracyByDate(ctx *gin.Context) {
	var req dto.StudentAccuracyByDateReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}
	// 修改 TaskFrom 字段
	if strings.Contains(req.TaskFrom, "3") {
		req.TaskFrom = strings.ReplaceAll(req.TaskFrom, "3", "3,4,5,6,7,8,9,10")
	}
	pcService := service.PcTargetPracticeService{}
	resp, err := pcService.GetStudentAccuracyByDate(ctx.Request.Context(), req)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, resp)
}

// GetPersonalizedStudentDetails 获取个性化靶向学生详情
func (p *PcTargetPractice) GetPersonalizedStudentDetails(ctx *gin.Context) {
	var req dto.PersonalizedStudentDetailsReq
	if err := ctx.ShouldBind(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	pcService := service.PcTargetPracticeService{}
	resp, err := pcService.GetPersonalizedStudentDetails(ctx.Request.Context(), req)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, resp)
}

// GetKnowledgeTree
//
//	@Description: 获取知识点靶向练习树
//	@receiver p
//	@param ctx
func (p *PcTargetPractice) GetKnowledgeTree(ctx *gin.Context) {
	var req dto.KnowledgeTreeReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	pcService := service.PcTargetPracticeService{}
	resp, err := pcService.GetKnowledgeTree(ctx.Request.Context(), req)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, resp)

}

// GetKnowledgeRecord
//
//	@Description: 获取知识点靶向练习记录
//	@receiver p
//	@param ctx
func (p *PcTargetPractice) GetKnowledgeRecord(ctx *gin.Context) {
	var req dto.KnowledgeRecordReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	pcService := service.PcTargetPracticeService{}
	resp, err := pcService.GetKnowledgeRecord(ctx.Request.Context(), req)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, resp)

}

// GetKnowledgeStudent
//
//	@Description: 获取知识点靶向学生详情
//	@receiver p
//	@param ctx
func (p *PcTargetPractice) GetKnowledgeStudent(ctx *gin.Context) {
	var req dto.KnowledgeStudentReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	pcService := service.PcTargetPracticeService{}
	resp, err := pcService.GetKnowledgeStudent(ctx.Request.Context(), req)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, resp)

}

// GetPracticeInfo
//
//	@Description: 家长端知识点薄弱练和靶向练统计
//	@receiver p
//	@param ctx
func (p *PcTargetPractice) GetPracticeInfo(ctx *gin.Context) {
	var req dto.PracticeInfoReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	pcService := service.PcTargetPracticeService{}
	resp, err := pcService.GetPracticeInfo(ctx.Request.Context(), req)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, resp)

}

// GetLearningSituation
//
//	@Description: 家长端获取学习情况
//	@receiver p
//	@param ctx
func (p *PcTargetPractice) GetLearningSituation(ctx *gin.Context) {
	var req dto.LearningSituationReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.SyncErr(ctx, http.StatusBadRequest, message)
		return
	}

	pcService := service.PcTargetPracticeService{}
	resp, err := pcService.GetLearningSituation(ctx.Request.Context(), req)
	if err != nil {
		utils.Err(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(ctx, resp)

}
