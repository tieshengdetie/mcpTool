package service

import (
	"context"
	"dreamEbagCommand/api/taskCenter/dto"
	"dreamEbagCommand/api/taskCenter/vo"
	"dreamEbagCommand/common/consts"
	"dreamEbagCommand/common/sendHttp"
	"dreamEbagCommand/common/sendHttp/types"
	"dreamEbagCommand/global"
	"dreamEbagCommand/model/sync_model"
	"dreamEbagCommand/share"
	"dreamEbagCommand/utils"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"sync"
	"time"

	"gorm.io/gorm"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"
)

type TaskCenter struct {
}

// 门户提交课程任务
func (tc *TaskCenter) CreateCourseTaskSer(ctx context.Context, req dto.SubmitStudyReq) (map[string]interface{}, error) {

	data := make(map[string]interface{})
	//将关系整理好存到两个数据库中
	//按照时间戳和随机数生成一个task_id
	taskId := gconv.String(gtime.Now().Unix()) + grand.Digits(5)
	releaseTaskId := taskId
	//如果存在任务id,将任务id赋值给这个临时变量
	if gconv.Int64(req.TaskId) != 0 {
		releaseTaskId = req.TaskId
	}
	classUrl := global.ServerConfig.MiddleWareTest.BaseUrl + "/service/v1/teaching/info/class"
	targetClassUrl := global.ServerConfig.MiddleWareTest.BaseUrl + "/api/ai/v1/school/class/targeted/info"
	//判断任务是不是待发布的任务
	if req.Release == 0 { //不是待发布的任务
		jsonBytes, err := json.Marshal(req)
		if err != nil {
			return nil, err
		}
		classId := ""
		className := ""
		classInfoLen := len(req.ClassInfo)
		for i, info := range req.ClassInfo {
			classId += gconv.String(info.ClassId)
			className = gconv.String(info.ClassName)
			if i < classInfoLen-1 {
				classId += ","
				className += ","
			}
		}
		// 将字节切片转换为字符串
		jsonString := string(jsonBytes)
		if gconv.Int(req.TaskId) != 0 {
			updateData := map[string]interface{}{
				"TaskName":           req.HomeworkTitle,
				"TaskType":           1,
				"Deadline":           gtime.New(req.Deadline).Time,
				"TaskClassification": req.TaskClassification,
				"Discipline":         req.Discipline,
				"ReleaseTime":        gtime.New(req.CreateTime).Time,
				"ClassId":            classId,
				"ClassName":          className,
				"TeacherId":          req.TeacherId,
				"RequestParam":       jsonString,
			}

			// 使用 GORM 更新记录
			err = global.DB.Model(&share.PendingTask{}).
				Where("task_id = ?", releaseTaskId).
				Updates(updateData).Error

			if err != nil {
				return nil, err
			}
			data["task_id"] = releaseTaskId
			return data, nil
		} else {
			pendingTask := share.PendingTask{
				TaskId:             gconv.Int64(releaseTaskId),
				TaskName:           req.HomeworkTitle,
				TaskType:           1,
				CreateTime:         gtime.New(time.Now()).Time,
				Deadline:           gtime.New(req.Deadline).Time,
				TaskClassification: req.TaskClassification,
				Discipline:         req.Discipline,
				Release:            req.Release,
				ReleaseTime:        gtime.New(req.CreateTime).Time,
				ClassId:            classId,
				ClassName:          className,
				//TeacherName:        req.TeacherName,
				TeacherId:    req.TeacherId,
				RequestParam: jsonString,
			}
			err = global.DB.Model(&share.PendingTask{}).Create(pendingTask).Error
			if err != nil {
				return nil, err
			}
			data["task_id"] = releaseTaskId
			return data, nil
		}

	}
	//处理发布任务id
	if req.Release == 1 {
		if gconv.Int64(req.TaskId) != 0 {
			updateData := map[string]interface{}{
				"is_delete": 1,
			}
			err := global.DB.Table("pending_task").Where("task_id = ?", releaseTaskId).Updates(updateData).Error
			if err != nil {
				return nil, err
			}
		}
	}

	//增加任务信息
	task := share.Task{
		TaskId:             gconv.Int64(releaseTaskId),
		TaskName:           req.HomeworkTitle,
		TaskType:           1,
		CreateTime:         gtime.New(time.Now()).Time,
		Deadline:           gtime.New(req.Deadline).Time,
		TaskClassification: req.TaskClassification,
		TaskDescription:    req.HomeworkDescription,
		Discipline:         req.Discipline,
		Annex:              gconv.String(req.Annex),
		Release:            req.Release,
		ReleaseTime:        gtime.New(req.CreateTime).Time,
		WrongQuestionTag:   req.WrongQuestion.Tag,
		TeacherName:        req.TeacherName,
		TeacherId:          req.TeacherId,
	}

	err := global.DB.Model(&share.Task{}).Create(task).Error
	if err != nil {
		return nil, err
	}
	//根据班级创建所有的任务
	for _, info := range req.ClassInfo {
		className := ""
		gradeId := 0
		gradeName := ""
		params := map[string]interface{}{
			"class_ids": info.ClassId,
		}
		if info.IsTarget {
			post, err := g.Client().Post(ctx, targetClassUrl, params)
			if err != nil {
				return nil, err
			}
			content, err := gjson.LoadContent(post.ReadAllString())
			array := content.Get("data").Array()
			if len(array) != 0 {
				classInfo := gconv.Map(array[0])
				className = gconv.String(classInfo["class_name"])
				gradeId = gconv.Int(classInfo["grade_id"])
				gradeName = gconv.String(classInfo["grade_name"])
			} else {
				return nil, gerror.New("没有找到班级信息")
			}
		} else {
			post, err := g.Client().Post(ctx, classUrl, params)
			if err != nil {
				return nil, err
			}
			content, err := gjson.LoadContent(post.ReadAllString())
			array := content.Get("data").Array()
			if len(array) != 0 {
				classInfo := gconv.Map(array[0])
				className = gconv.String(classInfo["class_name"])
				gradeId = gconv.Int(classInfo["grade_id"])
				gradeName = gconv.String(classInfo["grade_name"])
			} else {
				return nil, gerror.New("没有找到班级信息")
			}
		}

		taskInfo := share.TaskInfo{
			TaskId:             gconv.Int64(releaseTaskId),
			TaskName:           req.HomeworkTitle,
			TaskType:           1,
			CreateTime:         gtime.New(time.Now()).Time,
			Deadline:           gtime.New(req.Deadline).Time,
			TaskClassification: req.TaskClassification,
			TaskDescription:    req.HomeworkDescription,
			Discipline:         req.Discipline,
			Later:              1,
			Annex:              gconv.String(req.Annex),
			Release:            req.Release,
			TeacherName:        req.TeacherName,
			TeacherId:          req.TeacherId,
			ClassId:            info.ClassId,
			ClassName:          className,
			ReleaseTime:        gtime.New(req.CreateTime).Time,
			WrongQuestionTag:   req.WrongQuestion.Tag,
			GradeId:            gradeId,
			GradeName:          gradeName,
		}
		err := global.DB.Model(&share.TaskInfo{}).Create(taskInfo).Error
		//根据章节去录入题目和资源
		//通过课程id和章节id获得课程下面的模块信息
		if err != nil {
			return nil, err
		}
	}
	//创建所有的错题任务
	if req.WrongQuestion.Tag != 0 {
		wrongTask := share.WrongQuestionTask{
			TaskId:       gconv.Int64(releaseTaskId),
			PushMethod:   req.WrongQuestion.TrainMethod, //练习方式
			RetrainTime:  gtime.New(req.WrongQuestion.RetrainTime).Time,
			CreateTime:   gtime.Now().Time,
			QuestionType: req.WrongQuestion.WrongQuestionType,
		}
		err := global.DB.Model(&share.WrongQuestionTask{}).Create(wrongTask).Error
		//根据章节去录入题目和资源
		//通过课程id和章节id获得课程下面的模块信息
		if err != nil {
			return nil, err
		}
	}

	//根据章节id数组得到章节下所有的题目和附件，
	var (
		topics         []map[string]interface{}
		resources      []map[string]interface{}
		childrenTopics []map[string]interface{}
		//resourceStudents []map[string]interface{}
	)
	//处理自己上传的附件
	for _, annex := range req.Annex {
		resourcesId := gconv.String(gtime.Now().Unix()) + grand.Digits(5)
		//也会存在好多个资源
		resource := make(map[string]interface{})
		resource["resource_id"] = resourcesId
		resource["task_id"] = releaseTaskId
		resource["course_id"] = req.CourseId
		resource["chapter_id"] = 0
		resource["resource_url"] = annex.Url
		//通过后缀判断资源名称
		judgeType, err := JudgeType(gconv.String(annex.Name))
		if err != nil {
			return nil, err
		}
		resource["resource_type"] = judgeType
		resource["resource_name"] = annex.Name
		resource["create_time"] = gtime.New(time.Now())
		resources = append(resources, resource)
		//处理资源与题目关系
		topic := make(map[string]interface{})
		topic["task_id"] = releaseTaskId
		topic["topic_id"] = resourcesId
		topic["chapter_id"] = 0
		topic["course_id"] = req.CourseId
		topic["resource_id"] = resourcesId
		topic["topic_type"] = resource["resource_type"]
		topic["total_score"] = 2
		topic["source"] = 0
		topic["create_time"] = gtime.New(time.Now())
		topics = append(topics, topic)
	}
	//根据type找到是知识模块还是练习模块 1- 知识模块 2- 练习模块

	courseId := gconv.String(req.CourseId)
	for _, chapterId := range req.ChapterId {
		url := global.ServerConfig.CourseUrl + "/v1/courses/" + courseId + "/chapters/" + gconv.String(chapterId) + "/modules"
		headers := make(map[string]string)
		tokenInfo := ctx.Value("tokenInfo")
		switch tokenInfo.(type) {
		case map[string]string:
			headers["user_id"] = tokenInfo.(map[string]string)["user_id"]
		}
		config := global.ServerConfig.DreamQuestionBank
		// 服务端签名验证
		nonce := utils.RandomString(utils.GetRandomNum(5, 10))
		timestamp := fmt.Sprintf("%d", time.Now().Unix())
		sign := utils.Md5(fmt.Sprintf("%s-%s-%s", timestamp, nonce, config.AppSecret))
		headers["app_id"] = config.AppId
		headers["nonce"] = nonce
		headers["ts"] = timestamp
		headers["sign"] = sign
		get, err := g.Client().Header(headers).Get(ctx, url)
		if err != nil {
			return nil, err
		}
		content, err := gjson.LoadContent(get.ReadAllString())
		if err != nil {
			return nil, err
		}
		data := content.Get("data").Array()
		//获取题目信息的url
		if data != nil {
			for _, info := range data {
				//resourcesId := gconv.String(gtime.Now().Unix()) + grand.Digits(5)
				//知识模块直接将资源的信息放入到resources数组
				if gconv.Int(gconv.Map(info)["type"]) == 1 {
					modulesContent := gconv.String(gconv.Map(info)["content"])
					if modulesContent != "" {
						modulesResourcesId := gconv.String(gtime.Now().Unix()) + grand.Digits(5)
						//处理内容的解析,只有名字，没有url
						modulesResource := make(map[string]interface{})
						modulesResource["resource_id"] = modulesResourcesId
						modulesResource["task_id"] = releaseTaskId
						modulesResource["course_id"] = req.CourseId
						modulesResource["resource_url"] = ""
						modulesResource["chapter_id"] = chapterId
						modulesResource["resource_type"] = -99
						modulesResource["resource_name"] = modulesContent
						modulesResource["create_time"] = gtime.New(time.Now())
						resources = append(resources, modulesResource)
						//把资源当成题目
						modulesTopic := make(map[string]interface{})
						modulesTopic["topic_id"] = modulesResourcesId
						modulesTopic["chapter_id"] = chapterId
						modulesTopic["course_id"] = req.CourseId
						modulesTopic["resource_id"] = modulesResourcesId
						modulesTopic["topic_type"] = modulesResource["resource_type"]
						modulesTopic["total_score"] = 2
						modulesTopic["source"] = 0
						modulesTopic["create_time"] = gtime.New(time.Now())
						topics = append(topics, modulesTopic)
					}

					//处理视频和附件
					videos := gconv.SliceMap(gconv.Map(gconv.Map(info)["knowledge"])["video"])
					annexs := gconv.SliceMap(gconv.Map(gconv.Map(info)["knowledge"])["annex"])
					if len(videos) != 0 {
						for _, video := range videos {
							//也会存在好多个资源
							resourcesId := gconv.String(gtime.Now().Unix()) + grand.Digits(5)
							resource := make(map[string]interface{})
							resource["resource_id"] = resourcesId
							resource["task_id"] = releaseTaskId
							resource["course_id"] = req.CourseId
							resource["resource_url"] = video["url"]
							resource["chapter_id"] = chapterId
							resource["resource_type"] = -7
							resource["resource_name"] = video["name"]
							resource["create_time"] = gtime.New(time.Now())
							resources = append(resources, resource)
							//把资源当成题目
							topic := make(map[string]interface{})
							topic["topic_id"] = resourcesId
							topic["chapter_id"] = chapterId
							topic["course_id"] = req.CourseId
							topic["resource_id"] = resourcesId
							topic["topic_type"] = resource["resource_type"]
							topic["total_score"] = 2
							topic["source"] = 0
							topic["create_time"] = gtime.New(time.Now())
							topics = append(topics, topic)
						}
					}
					if len(annexs) != 0 {
						for _, annex := range annexs {
							//也会存在好多个资源
							resourcesId := gconv.String(gtime.Now().Unix()) + grand.Digits(5)
							resource := make(map[string]interface{})
							resource["resource_id"] = resourcesId
							resource["task_id"] = releaseTaskId
							resource["course_id"] = req.CourseId
							resource["resource_url"] = annex["url"]
							resource["chapter_id"] = gconv.Int(gconv.Map(info)["id"])
							//通过后缀判断资源名称
							judgeType, err := JudgeType(gconv.String(annex["name"]))
							if err != nil {
								return nil, err
							}
							resource["resource_type"] = judgeType
							resource["resource_name"] = annex["name"]
							resource["create_time"] = gtime.New(time.Now())
							resources = append(resources, resource)
							topic := make(map[string]interface{})
							topic["topic_id"] = resourcesId
							topic["chapter_id"] = chapterId
							topic["course_id"] = req.CourseId
							topic["resource_id"] = resourcesId
							topic["topic_type"] = resource["resource_type"]
							topic["total_score"] = 2
							topic["source"] = 0
							topic["create_time"] = gtime.New(time.Now())
							topics = append(topics, topic)
						}
					}

				}
				if gconv.Int(gconv.Map(info)["type"]) == 2 {
					resourcesId := gconv.String(gtime.Now().Unix()) + grand.Digits(5)
					//也会存在好多个资源
					resource := make(map[string]interface{})
					resource["resource_id"] = resourcesId
					resource["resource_type"] = 1
					resource["task_id"] = releaseTaskId
					resource["course_id"] = req.CourseId
					resource["resource_url"] = ""
					resource["chapter_id"] = chapterId
					//通过后缀判断资源名称
					resource["resource_name"] = gconv.Map(info)["name"]
					resource["create_time"] = gtime.New(time.Now())
					resources = append(resources, resource)
					questions := gconv.SliceMap(gconv.Map(gconv.Map(info)["exercise"])["questions"])
					//会存在好多题
					for _, question := range questions {
						topic := make(map[string]interface{})
						//这里的题目id不对
						topic["topic_id"] = question["id"]
						topic["course_id"] = req.CourseId
						topic["chapter_id"] = chapterId
						topic["resource_id"] = resourcesId
						//题型
						topic["topic_type"] = question["type"]
						//处理题型结构
						topic["question_structure"] = question["question_structure"]
						topic["knowledge"] = question["keypoint"]
						topic["total_score"] = 2
						topic["compound_question"] = 0
						//如果是大小题，构建大小题关系的集合
						childrens := gconv.SliceMap(question["subproblem"])
						if len(childrens) > 0 {
							topic["total_score"] = 2 * len(childrens)
							topic["compound_question"] = 1
							for _, children := range childrens {
								childrenTopic := make(map[string]interface{})
								childrenTopic["topic_id"] = question["id"]
								childrenTopic["children_topic_id"] = children["id"]
								childrenTopic["course_id"] = req.CourseId
								childrenTopic["chapter_id"] = chapterId
								childrenTopic["resource_id"] = resourcesId
								childrenTopic["topic_type"] = question["type"]
								childrenTopic["source"] = 1
								childrenTopic["total_score"] = 2
								childrenTopic["create_time"] = gtime.New(time.Now())
								childrenTopics = append(childrenTopics, childrenTopic)
							}
						}
						topic["source"] = 1
						topic["create_time"] = gtime.New(time.Now())
						topics = append(topics, topic)
					}
				}
			}
		}
	}

	//学生信息看是在中台中取到还是前端直接可以带过来
	var students []map[string]interface{}
	//中台还没好，先拿之前的，好了取消注释
	//for _, info := range req.ClassInfo {
	//	//如果没有分层id拿班级id去取学生信息
	//	if len(info.LayerId) == 0 {
	//		middleUrl := global.ServerConfig.MiddleWare.BaseUrl + "/api/ai/v1/school/class/teaching/student"
	//		param := map[string]interface{}{
	//			"school_id":           req.SchoolId,
	//			"page":                1,
	//			"page_size":           100,
	//			"class_category_code": 1002,
	//			"class_id":            info.ClassId,
	//		}
	//		get, err := g.Client().Get(ctx, middleUrl, param)
	//		if err != nil {
	//			return err
	//		}
	//		content, err := gjson.LoadContent(get.ReadAllString())
	//		responseData := content.Get("data.list").Array()
	//		for _, datum := range responseData {
	//			studentInfo := gconv.Map(gconv.Map(datum)["student_info"])
	//			student := make(map[string]interface{})
	//			student["student_id"] = studentInfo["student_id"]
	//			student["class_id"] = info.ClassId
	//			student["username"] = studentInfo["username"]
	//			student["class_name"] = info.ClassName
	//			students = append(students, student)
	//		}
	//	}
	//}
	//之前的学生信息
	middleUrl := global.ServerConfig.MiddleWareTest.BaseUrl + "/service/v1/teaching/info/class/students"
	targetStudentUrl := global.ServerConfig.MiddleWareTest.BaseUrl + "/api/ai/v1/school/class/targeted/student"
	//根据班级信息处理学生信息
	for _, info := range req.ClassInfo {
		var responseData []interface{}
		if info.IsTarget {
			param := map[string]interface{}{
				"targeted_class_id": info.ClassId,
				"page":              1,
				"page_size":         100,
			}
			get, err := g.Client().Get(ctx, targetStudentUrl, param)
			if err != nil {
				return nil, err
			}
			content, err := gjson.LoadContent(get.ReadAllString())
			responseData = content.Get("data.list").Array()
		} else {
			param := map[string]interface{}{
				"school_id":           req.SchoolId,
				"page":                1,
				"page_size":           100,
				"class_category_code": 1001,
				"class_id":            info.ClassId,
			}
			get, err := g.Client().Post(ctx, middleUrl, param)
			if err != nil {
				fmt.Println(err)
				return nil, err
			}

			content, err := gjson.LoadContent(get.ReadAllString())
			responseData = content.Get("data").Array()
		}
		//for _, datum := range responseData {
		//	studentInfo := gconv.Map(datum)
		//	student := make(map[string]interface{})
		//	student["student_id"] = studentInfo["student_id"]
		//	student["class_id"] = info.ClassId
		//	student["student_name"] = studentInfo["student_name"]
		//	student["class_name"] = gconv.String(gconv.Map(studentInfo["teach_info"])["grade_name"]) + gconv.String(gconv.Map(studentInfo["teach_info"])["class_name"])
		//	students = append(students, student)
		//}
		if len(info.StudentIds) == 0 {
			for _, datum := range responseData {
				studentInfo := gconv.Map(datum)
				student := make(map[string]interface{})
				student["student_id"] = studentInfo["student_id"]
				student["class_id"] = info.ClassId
				student["student_name"] = studentInfo["student_name"]
				student["class_name"] = gconv.String(gconv.Map(studentInfo["teach_info"])["grade_name"]) + gconv.String(gconv.Map(studentInfo["teach_info"])["class_name"])
				students = append(students, student)
			}
		} else {
			for _, id := range info.StudentIds {
				student := make(map[string]interface{})
				for _, datum := range responseData {
					studentInfo := gconv.Map(datum)
					if gconv.Int64(id) == gconv.Int64(studentInfo["student_id"]) {
						student["student_id"] = studentInfo["student_id"]
						student["class_id"] = info.ClassId
						student["student_name"] = studentInfo["student_name"]
						student["class_name"] = gconv.String(gconv.Map(studentInfo["teach_info"])["grade_name"]) + gconv.String(gconv.Map(studentInfo["teach_info"])["class_name"])
						break
					}
				}
				if student != nil {
					students = append(students, student)
				}
			}
		}

	}
	if len(students) == 0 {
		return nil, gerror.New("学生数量为0")
	}

	var taskInfos []share.StudentTask
	for _, student := range students {
		taskInfo := share.StudentTask{
			TaskId:             gconv.Int64(releaseTaskId),
			StudentId:          gconv.Int64(student["student_id"]),
			TaskName:           req.HomeworkTitle,
			TaskType:           1,
			CreateTime:         gtime.New(time.Now()).Time,
			Deadline:           gtime.New(req.Deadline).Time,
			TaskClassification: req.TaskClassification,
			ReleaseTime:        gtime.New(req.CreateTime).Time,
			Subject:            req.Discipline,
		}
		taskInfos = append(taskInfos, taskInfo)
	}
	//对学生和任务的关系去重
	seenNames := make(map[int64]bool)
	var studentTask []share.StudentTask
	for _, taskInfo := range taskInfos {
		if _, exists := seenNames[taskInfo.TaskId]; !exists {
			seenNames[taskInfo.TaskId] = true
			studentTask = append(studentTask, taskInfo)
		}
	}

	if len(taskInfos) != 0 {
		err := global.DB.Model(&share.StudentTask{}).Create(studentTask).Error
		//根据章节去录入题目和资源
		//通过课程id和章节id获得课程下面的模块信息
		if err != nil {
			return nil, err
		}
	}

	var studentResources []map[string]interface{}
	for _, student := range students {
		for _, m := range resources {
			studentResource := make(map[string]interface{})
			studentResource["student_id"] = student["student_id"]
			studentResource["resource_id"] = m["resource_id"]
			studentResource["task_id"] = releaseTaskId
			studentResource["course_id"] = m["course_id"]
			studentResource["chapter_id"] = m["chapter_id"]
			studentResource["resource_type"] = m["resource_type"]
			studentResource["resource_url"] = m["resource_url"]
			studentResource["resource_name"] = m["resource_name"]
			studentResource["create_time"] = m["create_time"]
			studentResources = append(studentResources, studentResource)
		}
	}
	if len(studentResources) != 0 {
		err := global.DB.Model(&share.TaskResource{}).Create(studentResources).Error
		if err != nil {
			return nil, err
		}
	}

	if len(topics) != 0 {
		//对题目和知识点做处理
		var knowledgeQuestions []map[string]interface{}
		for _, topic := range topics {
			knowledges := gconv.SliceMap(topic["knowledge"])
			if knowledges != nil {
				for _, i2 := range knowledges {
					knowledgeQuestion := make(map[string]interface{})
					knowledgeQuestion["task_id"] = releaseTaskId
					knowledgeQuestion["knowledge_name"] = i2["name"]
					knowledgeQuestion["knowledge_id"] = i2["id"]
					knowledgeQuestion["question_id"] = topic["topic_id"]
					knowledgeQuestion["create_time"] = gtime.Now().Format("Y-m-d H:i:s")
					knowledgeQuestions = append(knowledgeQuestions, knowledgeQuestion)
				}
			}
		}

		//对题目和学生做处理做处理
		var studentTopics []map[string]interface{}
		for _, student := range students {
			for _, topic := range topics {
				studentTopic := make(map[string]interface{})
				studentTopic["student_id"] = student["student_id"]
				studentTopic["student_name"] = student["student_name"]
				studentTopic["class_id"] = student["class_id"]
				studentTopic["topic_id"] = topic["topic_id"]
				studentTopic["task_id"] = releaseTaskId
				studentTopic["course_id"] = topic["course_id"]
				studentTopic["resource_id"] = topic["resource_id"]
				studentTopic["chapter_id"] = topic["chapter_id"]
				studentTopic["total_score"] = topic["total_score"]
				studentTopic["teacher_id"] = req.TeacherId
				studentTopic["topic_type"] = topic["topic_type"]
				studentTopic["release_time"] = gtime.New(req.CreateTime).Time
				topicType := gconv.Int(studentTopic["topic_type"])
				questionStructure := topic["question_structure"]

				//区分附件，主观题和客观题
				//现根据题目类型
				if binarySearch(share.SubjectiveQuestions, topicType) {
					//找到对应的题目在找结构
					switch topicType {
					//填空题
					case 3, 56, 27, 76, 28, 30:
						if questionStructure == 1 {
							studentTopic["question_classification"] = 2
						} else {
							studentTopic["question_classification"] = 1
						}
					case 49:
						if questionStructure == 7 {
							studentTopic["question_classification"] = 2
						} else {
							studentTopic["question_classification"] = 1
						}
					case 69:
						if questionStructure == 8 {
							studentTopic["question_classification"] = 2
						} else {
							studentTopic["question_classification"] = 1
						}

					}
				} else if topicType >= 0 {
					studentTopic["question_classification"] = 1
				} else {
					studentTopic["question_classification"] = 0
				}
				studentTopic["total_score"] = topic["total_score"]
				studentTopic["class_name"] = student["class_name"]
				studentTopic["source"] = topic["source"]

				studentTopic["create_time"] = gtime.New(time.Now())
				studentTopics = append(studentTopics, studentTopic)
			}

		}
		//题目入库
		err := global.DB.Model(&share.StudentTopic{}).Create(studentTopics).Error
		if err != nil {
			return nil, err
		}
		if len(knowledgeQuestions) != 0 {
			//知识点入库
			err = global.DB.Model(&share.KnowledgeQuestion{}).Create(knowledgeQuestions).Error
			if err != nil {
				return nil, err
			}
		}

	}
	if len(childrenTopics) != 0 {
		//对子题目做处理
		var childrenTopic []map[string]interface{}
		for _, student := range students {
			for _, topic := range childrenTopics {
				children := make(map[string]interface{})
				children["student_id"] = student["student_id"]
				children["student_name"] = student["student_name"]
				children["class_id"] = student["class_id"]
				children["topic_id"] = topic["topic_id"]
				children["task_id"] = releaseTaskId
				children["course_id"] = topic["course_id"]
				children["resource_id"] = topic["resource_id"]
				children["chapter_id"] = topic["chapter_id"]
				children["children_topic_id"] = topic["children_topic_id"]
				children["teacher_id"] = req.TeacherId
				children["topic_type"] = topic["topic_type"]
				children["total_score"] = topic["total_score"]
				children["class_name"] = student["class_name"]
				children["source"] = topic["source"]
				children["create_time"] = gtime.New(time.Now())
				childrenTopic = append(childrenTopic, children)
			}

		}
		err := global.DB.Model(&share.ChildrenTopic{}).Create(childrenTopic).Error
		if err != nil {
			return nil, err
		}
	}

	data["task_id"] = releaseTaskId
	return data, nil
}

// 课程章节学情
func (tc *TaskCenter) GetChapterInfoSer(ctx context.Context, req dto.ChapterInfoReq) (data []map[string]interface{}, err error) {
	//判断对比的是其他年纪还是年纪平均
	//找到年纪平均的得分率

	var classAvg map[string]interface{}
	//计算班级平均
	if req.CompareClassId == 1 {
		err = global.DB.Raw(`select 
    								chapter_id,
									sum(CASE WHEN score >=0 and topic_type >= 0 THEN score ELSE 0 END ) as score,
									sum(CASE WHEN total_score > 0 and topic_type >= 0 THEN total_score  ELSE 0 END ) as total_score,
								from
									student_topic 
								where task_id = ? and retrain = 0
								group by chapter_id;`, req.TaskId).Scan(&classAvg).Error
	} else if req.CompareClassId != 0 { //计算对应班级的数据
		err = global.DB.Raw(`select 
    								chapter_id,
									sum(CASE WHEN score >=0 and topic_type >= 0 THEN score ELSE 0 END ) as score,
									sum(CASE WHEN total_score > 0 and topic_type >= 0 THEN total_score  ELSE 0 END ) as total_score,
								from
									student_topic 
								where task_id = ? and class = ? and retrain = 0
								group by chapter_id;`, req.TaskId, req.ClassId).Scan(&classAvg).Error
	}

	//根据课程id在课程接口得到所有的课程，然后在学生和
	var info []map[string]interface{}
	err = global.DB.Raw(`select 
									course_id,chapter_id,
									COUNT(DISTINCT student_id) AS total_students, 
									SUM(CASE WHEN score < 0 or topic_type <0 or teacher_correct < 0 THEN 0 ELSE score END) AS score,
									SUM(CASE WHEN topic_type < 0 or teacher_correct < 0 THEN 0 ELSE total_score END) AS total_score,
									COUNT(DISTINCT CASE WHEN submit = 0 THEN student_id END) AS uncompleted_count
								from
									student_topic 
								where task_id = ? and class_id = ? and retrain = 0
								group by chapter_id;`, req.TaskId, req.ClassId).Scan(&info).Error

	//info, err := dao.ChapterInfo(ctx, req)
	courseId := 0
	if len(info) != 0 {
		courseId = gconv.Int(info[0]["course_id"])
	} else {
		return
	}
	//通过courseId得到所有的章节
	url := global.ServerConfig.CourseUrl + "/v1/courses/" + gconv.String(courseId) + "/chapters"
	headers := make(map[string]string)
	tokenInfo := ctx.Value("tokenInfo")
	switch tokenInfo.(type) {
	case map[string]string:
		headers["user_id"] = tokenInfo.(map[string]string)["user_id"]
	}
	config := global.ServerConfig.DreamQuestionBank
	// 服务端签名验证
	nonce := utils.RandomString(utils.GetRandomNum(5, 10))
	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	sign := utils.Md5(fmt.Sprintf("%s-%s-%s", timestamp, nonce, config.AppSecret))
	headers["app_id"] = config.AppId
	headers["nonce"] = nonce
	headers["ts"] = timestamp
	headers["sign"] = sign

	get, err := g.Client().Header(headers).Get(ctx, url)
	if err != nil {

		return nil, err
	}
	content, err := gjson.LoadContent(get.ReadAllString())
	if err != nil {
		return nil, err
	}
	responceData := content.Get("data").Array()
	//s := content.Get("data").String()
	//fmt.Println(s)

	var courseInfos []map[string]interface{}
	//第一层
	for _, datum := range responceData {
		courseInfo := make(map[string]interface{})
		datumMap := gconv.Map(datum)
		courseInfo["title"] = datumMap["title"]
		//第二层，判断是否包含子节点
		if gconv.Map(datum)["children"] != nil {
			var secondDatas []map[string]interface{}
			children := gconv.SliceMap(gconv.Map(datum)["children"])
			for _, v := range children {
				secondData := make(map[string]interface{})
				secondData["title"] = gconv.String(v["title"])
				//第三层
				if gconv.Map(v)["children"] != nil {
					innerChildren := gconv.SliceMap(v["children"])
					var responseInnerChildrens []map[string]interface{}
					for _, i2 := range innerChildren {

						id := gconv.Int(i2["id"])

						for _, record := range info {
							if gconv.Int(record["chapter_id"]) == id {
								responseInnerChildren := make(map[string]interface{})
								responseInnerChildren["title"] = gconv.String(gconv.Map(innerChildren)["title"])
								responseInnerChildren["totalCount"] = record["total_students"]
								responseInnerChildren["completeCount"] = gconv.Int(record["total_students"]) - gconv.Int(record["uncompleted_count"])
								if gconv.Int(record["total_score"]) == 0 {
									responseInnerChildren["accuracy"] = 0
								} else {
									accuracy := gconv.Float64(record["score"]) / gconv.Float64(record["total_score"])
									value, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", accuracy), 64)
									if value < 0 {
										responseInnerChildren["accuracy"] = 0
									} else {
										responseInnerChildren["accuracy"] = value
									}
								}

								responseInnerChildrens = append(responseInnerChildrens, responseInnerChildren)
								break
							}
						}
					}

					secondData["children"] = responseInnerChildrens
					secondDatas = append(secondDatas, secondData)
				} else {
					id := gconv.Int(v["id"])
					for _, record := range info {
						if gconv.Int(record["chapter_id"]) == id {
							secondData["totalCount"] = record["total_students"]
							secondData["completeCount"] = gconv.Int(record["total_students"]) - gconv.Int(record["uncompleted_count"])
							if gconv.Int(record["total_score"]) == 0 {
								secondData["accuracy"] = 0
							} else {
								accuracy := gconv.Float64(record["score"]) / gconv.Float64(record["total_score"])
								value, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", accuracy), 64)
								if value < 0 {
									secondData["accuracy"] = 0
								} else {
									secondData["accuracy"] = value
								}
							}

							secondDatas = append(secondDatas, secondData)
							break
						}
					}
				}
			}

			courseInfo["children"] = secondDatas
		} else {
			id := gconv.Int(datumMap["id"])
			for _, record := range info {
				if gconv.Int(record["chapter_id"]) == id {
					courseInfo["title"] = gconv.String(datumMap["title"])
					courseInfo["totalCount"] = record["total_students"]
					courseInfo["completeCount"] = gconv.Int(record["total_students"]) - gconv.Int(record["uncompleted_count"])
					if gconv.Int(record["total_score"]) == 0 {
						courseInfo["accuracy"] = 0
					} else {
						accuracy := gconv.Float64(record["score"]) / gconv.Float64(record["total_score"])
						value, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", accuracy), 64)
						if value < 0 {
							courseInfo["accuracy"] = 0
						} else {
							courseInfo["accuracy"] = value
						}
					}
					break
				}
			}
		}
		courseInfos = append(courseInfos, courseInfo)
	}

	return courseInfos, nil
}

// 得到课程任务的成绩表
// 全是附件，无需批改
func (tc *TaskCenter) GetGradeSer(ctx context.Context, req dto.CourseGradeReq) ([]map[string]interface{}, error) {
	//grade, err := dao.CourseGrade(ctx, req.TaskId, req.ClassName)

	var grade []map[string]interface{}
	err := global.DB.Raw(`SELECT
								student_name,
								COUNT(*) AS total_topics,
								sum(CASE WHEN score < 0 or topic_type < 0 THEN 0 ELSE score END ) as score,
								sum(CASE WHEN total_score < 0 or topic_type < 0 THEN 0 ELSE total_score END ) as total_score,
								count(CASE WHEN submit = 0 THEN 1 ELSE 0 END) as submit_count,
								count(CASE WHEN topic_type > 0 THEN 1 ELSE 0 END) as topic_type_count,
								count(CASE WHEN teacher_correct = -1 and submit = 1 THEN 1 ELSE 0 END) as correct_count
							FROM
								student_topic
							where 
								task_id = ? and class_id = ? and retrain = 0
							GROUP BY
							    
								student_name
							ORDER BY
								sum(score) DESC;`, req.TaskId, req.ClassId).Scan(&grade).Error
	if err != nil {
		return nil, err
	}
	var datas []map[string]interface{}
	//排序
	for _, record := range grade {
		data := make(map[string]interface{})
		data["student_name"] = record["student_name"]
		if gconv.Int(record["score"]) < 0 {
			data["score"] = 0
		} else {
			accuracy := gconv.Float64(record["score"]) / gconv.Float64(record["total_score"])
			val, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", accuracy), 64)
			data["score"] = val
		}

		//通过判断是否存在没有提交的题目，来判断完成情况
		if gconv.Int(record["submit_count"]) > 0 {
			data["status"] = 0
		} else {
			data["status"] = 1
		}
		//通过判断是否存在附件之外的其他题目类型来判断批改状态
		if gconv.Int(record["topic_type_count"]) == 0 {
			data["correct_status"] = 2
		} else if gconv.Int(record["correct_count"]) > 0 { //通过判断老师没有批改的数量判断批改状态
			data["correct_status"] = 0
		} else {
			data["correct_status"] = 1
		}
		datas = append(datas, data)
	}
	return datas, err
}

// 创建普通任务
func (tc *TaskCenter) SubmitTopicTask(ctx context.Context, req dto.SubmitTopicTaskReq) (map[string]interface{}, error) {
	data := make(map[string]interface{})
	//将关系整理好存到两个数据库中
	//按照时间戳和随机数生成一个task_id
	taskId := gconv.String(gtime.Now().Unix()) + grand.Digits(5)
	releaseTaskId := taskId
	//如果存在任务id,将任务id赋值给这个临时变量
	if gconv.Int64(req.TaskId) != 0 {
		releaseTaskId = req.TaskId
	}
	//判断任务是不是待发布的任务
	if req.Release == 0 { //不是待发布的任务
		jsonBytes, err := json.Marshal(req)
		if err != nil {
			return nil, err
		}
		classId := ""
		className := ""
		classInfoLen := len(req.ClassInfo)
		for i, info := range req.ClassInfo {
			classId += gconv.String(info.ClassId)
			className += gconv.String(info.ClassName)
			if i < classInfoLen-1 {
				classId += ","
				className += ","
			}
		}
		// 将字节切片转换为字符串
		jsonString := string(jsonBytes)
		if gconv.Int(req.TaskId) != 0 {
			updateData := map[string]interface{}{
				"TaskName":           req.HomeworkTitle,
				"TaskType":           req.TaskType,
				"Deadline":           gtime.New(req.Deadline).Time,
				"TaskClassification": req.TaskClassification,
				"Discipline":         req.Discipline,
				"ReleaseTime":        gtime.New(req.CreateTime).Time,
				"ClassId":            classId,
				"ClassName":          className,
				"TeacherId":          req.TeacherId,
				"RequestParam":       jsonString,
			}

			// 使用 GORM 更新记录
			err = global.DB.Model(&share.PendingTask{}).
				Where("task_id = ?", releaseTaskId).
				Updates(updateData).Error

			if err != nil {
				return nil, err
			}
			data["task_id"] = releaseTaskId
			return data, nil
		} else {
			pendingTask := share.PendingTask{
				TaskId:             gconv.Int64(releaseTaskId),
				TaskName:           req.HomeworkTitle,
				TaskType:           req.TaskType,
				CreateTime:         gtime.New(time.Now()).Time,
				Deadline:           gtime.New(req.Deadline).Time,
				TaskClassification: req.TaskClassification,
				Discipline:         req.Discipline,
				Release:            req.Release,
				ReleaseTime:        gtime.New(req.CreateTime).Time,
				ClassId:            classId,
				ClassName:          className,
				//TeacherName:        req.TeacherName,
				TeacherId:    req.TeacherId,
				RequestParam: jsonString,
			}
			err = global.DB.Model(&share.PendingTask{}).Create(pendingTask).Error
			if err != nil {
				return nil, err
			}
			data["task_id"] = releaseTaskId
			return data, nil
		}

	}
	if req.Release == 1 {
		if gconv.Int64(req.TaskId) != 0 {
			updateData := map[string]interface{}{
				"is_delete": 1,
			}
			err := global.DB.Table("pending_task").Where("task_id = ?", releaseTaskId).Updates(updateData).Error
			if err != nil {
				return nil, err
			}
		}
	}

	//增加任务信息
	task := share.Task{
		TaskId:             gconv.Int64(releaseTaskId),
		TaskName:           req.HomeworkTitle,
		TaskType:           req.TaskType,
		CreateTime:         gtime.New(time.Now()).Time,
		Deadline:           gtime.New(req.Deadline).Time,
		TaskClassification: req.TaskClassification,
		TaskDescription:    req.HomeworkDescription,
		Discipline:         req.Discipline,
		Annex:              gconv.String(req.Annex),
		Release:            req.Release,
		ReleaseTime:        gtime.New(req.CreateTime).Time,
		WrongQuestionTag:   req.WrongQuestion.Tag,
		TeacherName:        req.TeacherName,
		TeacherId:          req.TeacherId,
	}

	err := global.DB.Model(&share.Task{}).Create(task).Error
	if err != nil {
		return nil, err
	}
	classUrl := global.ServerConfig.MiddleWareTest.BaseUrl + "/service/v1/teaching/info/class"
	targetClassUrl := global.ServerConfig.MiddleWareTest.BaseUrl + "/api/ai/v1/school/class/targeted/info"
	//根据班级创建所有的任务
	for _, info := range req.ClassInfo {
		className := ""
		gradeId := 0
		gradeName := ""
		params := map[string]interface{}{
			"class_ids": info.ClassId,
		}
		if info.IsTarget {
			post, err := g.Client().Post(ctx, targetClassUrl, params)
			if err != nil {
				return nil, err
			}
			content, err := gjson.LoadContent(post.ReadAllString())
			array := content.Get("data").Array()
			if len(array) != 0 {
				classInfo := gconv.Map(array[0])
				className = gconv.String(classInfo["class_name"])
				gradeId = gconv.Int(classInfo["grade_id"])
				gradeName = gconv.String(classInfo["grade_name"])
			} else {
				return nil, gerror.New("没有找到班级信息")
			}
		} else {
			post, err := g.Client().Post(ctx, classUrl, params)
			if err != nil {
				return nil, err
			}
			content, err := gjson.LoadContent(post.ReadAllString())
			array := content.Get("data").Array()
			if len(array) != 0 {
				classInfo := gconv.Map(array[0])
				className = gconv.String(classInfo["class_name"])
				gradeId = gconv.Int(classInfo["grade_id"])
				gradeName = gconv.String(classInfo["grade_name"])
			} else {
				return nil, gerror.New("没有找到班级信息")
			}
		}
		taskInfo := share.TaskInfo{
			TaskId:             gconv.Int64(releaseTaskId),
			TaskName:           req.HomeworkTitle,
			TaskType:           req.TaskType,
			CreateTime:         time.Now(),
			Deadline:           gtime.New(req.Deadline).Time,
			TaskDescription:    req.HomeworkDescription,
			Discipline:         req.Discipline,
			Later:              1,
			Annex:              gconv.String(req.Annex),
			Release:            req.Release,
			TeacherName:        req.TeacherName,
			TeacherId:          req.TeacherId,
			ClassId:            info.ClassId,
			ClassName:          className,
			ReleaseTime:        gtime.New(req.CreateTime).Time,
			TaskClassification: req.TaskClassification,
			WrongQuestionTag:   req.WrongQuestion.Tag,
			GradeId:            gradeId,
			GradeName:          gradeName,
		}

		err := global.DB.Create(&taskInfo).Error
		//根据章节去录入题目和资源
		//通过课程id和章节id获得课程下面的模块信息
		if err != nil {
			fmt.Println(err)
			return nil, err
		}
		//创建所有的错题任务

	}
	if req.WrongQuestion.Tag != 0 {
		wrongTask := share.WrongQuestionTask{
			TaskId:       gconv.Int64(releaseTaskId),
			PushMethod:   req.WrongQuestion.TrainMethod, //练习方式
			RetrainTime:  gtime.New(req.WrongQuestion.RetrainTime).Time,
			CreateTime:   gtime.Now().Time,
			QuestionType: req.WrongQuestion.WrongQuestionType,
		}
		err := global.DB.Model(&share.WrongQuestionTask{}).Create(wrongTask).Error
		//根据章节去录入题目和资源
		//通过课程id和章节id获得课程下面的模块信息
		if err != nil {
			return nil, err
		}
	}
	//处理资源
	var resources []map[string]interface{}
	var topics []map[string]interface{}
	var childrenTopics []map[string]interface{}
	//var resourceStudents []map[string]interface{}
	//处理附件
	for _, annex := range req.Annex {
		resource := make(map[string]interface{})
		resourcesId := gconv.String(gtime.Now().Unix()) + grand.Digits(5)
		resource["resource_id"] = resourcesId
		resource["task_id"] = releaseTaskId
		resource["course_id"] = 0
		resource["chapter_id"] = 0
		//还不知道附件是什么类型，用1先代替
		judgeType, err := JudgeType(annex.Name)
		if err != nil {
			return nil, err
		}
		resource["resource_type"] = judgeType
		resource["resource_url"] = annex.Url
		resource["resource_name"] = annex.Name
		resource["create_time"] = gtime.New(time.Now())
		resources = append(resources, resource)
		//将资源看成题目
		topic := make(map[string]interface{})
		topic["task_id"] = releaseTaskId
		topic["topic_id"] = resourcesId
		topic["course_id"] = 0
		topic["chapter_id"] = 0
		topic["resource_id"] = resourcesId
		topic["topic_type"] = resource["resource_type"]
		topic["source"] = 0
		topic["total_score"] = 2
		topics = append(topics, topic)
	}
	resourcesId := gconv.String(gtime.Now().Unix()) + grand.Digits(5)
	//资源与任务关系,给题目创造资源信息
	resource := make(map[string]interface{})
	resource["resource_id"] = resourcesId
	resource["task_id"] = releaseTaskId
	resource["course_id"] = 0
	resource["chapter_id"] = 0
	//还不知道附件是什么类型，用1先代替
	resource["resource_type"] = 1
	resource["resource_name"] = req.HomeworkTitle
	resource["create_time"] = gtime.New(time.Now())
	resources = append(resources, resource)
	//学生信息看是在中台中取到还是前端直接可以带过来
	var students []map[string]interface{}
	//中台还没好，先拿之前的，好了取消注释
	//for _, info := range req.ClassInfo {
	//	//如果没有分层id拿班级id去取学生信息
	//	if len(info.LayerId) == 0 {
	//		middleUrl := global.ServerConfig.MiddleWare.BaseUrl + "/api/ai/v1/school/class/teaching/student"
	//		param := map[string]interface{}{
	//			"school_id":           req.SchoolId,
	//			"page":                1,
	//			"page_size":           100,
	//			"class_category_code": 1002,
	//			"class_id":            info.ClassId,
	//		}
	//		get, err := g.Client().Get(ctx, middleUrl, param)
	//		if err != nil {
	//			return err
	//		}
	//		content, err := gjson.LoadContent(get.ReadAllString())
	//		responseData := content.Get("data.list").Array()
	//		for _, datum := range responseData {
	//			studentInfo := gconv.Map(gconv.Map(datum)["student_info"])
	//			student := make(map[string]interface{})
	//			student["student_id"] = studentInfo["student_id"]
	//			student["class_id"] = info.ClassId
	//			student["username"] = studentInfo["username"]
	//			student["class_name"] = info.ClassName
	//			students = append(students, student)
	//		}
	//	}
	//}
	//之前的学生信息
	middleUrl := global.ServerConfig.MiddleWareTest.BaseUrl + "/service/v1/teaching/info/class/students"
	targetStudentUrl := global.ServerConfig.MiddleWareTest.BaseUrl + "/api/ai/v1/school/class/targeted/student"

	for _, info := range req.ClassInfo {
		var responseData []interface{}

		if info.IsTarget {
			param := map[string]interface{}{
				"targeted_class_id": info.ClassId,
				"page":              1,
				"page_size":         100,
			}
			get, err := g.Client().Get(ctx, targetStudentUrl, param)
			if err != nil {
				return nil, err
			}
			content, err := gjson.LoadContent(get.ReadAllString())
			responseData = content.Get("data.list").Array()
		} else {
			param := map[string]interface{}{
				"school_id":           req.SchoolId,
				"page":                1,
				"page_size":           100,
				"class_category_code": 1001,
				"class_id":            info.ClassId,
			}
			get, err := g.Client().Post(ctx, middleUrl, param)
			if err != nil {
				fmt.Println(err)
				return nil, err
			}

			content, err := gjson.LoadContent(get.ReadAllString())
			responseData = content.Get("data").Array()
		}
		//for _, datum := range responseData {
		//	studentInfo := gconv.Map(datum)
		//	student := make(map[string]interface{})
		//	student["student_id"] = studentInfo["student_id"]
		//	student["class_id"] = info.ClassId
		//	student["student_name"] = studentInfo["student_name"]
		//	student["class_name"] = gconv.String(gconv.Map(studentInfo["teach_info"])["grade_name"]) + gconv.String(gconv.Map(studentInfo["teach_info"])["class_name"])
		//	students = append(students, student)
		//}
		if len(info.StudentIds) == 0 {
			for _, datum := range responseData {
				studentInfo := gconv.Map(datum)
				student := make(map[string]interface{})
				student["student_id"] = studentInfo["student_id"]
				student["class_id"] = info.ClassId
				student["student_name"] = studentInfo["student_name"]
				student["class_name"] = gconv.String(gconv.Map(studentInfo["teach_info"])["grade_name"]) + gconv.String(gconv.Map(studentInfo["teach_info"])["class_name"])
				students = append(students, student)
			}
		} else {
			for _, id := range info.StudentIds {
				student := make(map[string]interface{})
				for _, datum := range responseData {
					studentInfo := gconv.Map(datum)
					if gconv.Int64(id) == gconv.Int64(studentInfo["student_id"]) {
						student["student_id"] = studentInfo["student_id"]
						student["class_id"] = info.ClassId
						student["student_name"] = studentInfo["student_name"]
						student["class_name"] = gconv.String(gconv.Map(studentInfo["teach_info"])["grade_name"]) + gconv.String(gconv.Map(studentInfo["teach_info"])["class_name"])
						break
					}
				}
				if student != nil {
					students = append(students, student)
				}
			}
		}
	}

	var taskInfos []share.StudentTask
	for _, student := range students {
		taskInfo := share.StudentTask{
			TaskId:             gconv.Int64(releaseTaskId),
			StudentId:          gconv.Int64(student["student_id"]),
			TaskName:           req.HomeworkTitle,
			TaskType:           req.TaskType,
			CreateTime:         gtime.New(time.Now()).Time,
			Deadline:           gtime.New(req.Deadline).Time,
			TaskClassification: req.TaskClassification,
			ReleaseTime:        gtime.New(req.CreateTime).Time,
			Subject:            req.Discipline,
		}
		taskInfos = append(taskInfos, taskInfo)
	}
	//对学生和任务的关系去重
	seenNames := make(map[int64]bool)
	var studentTask []share.StudentTask
	for _, taskInfo := range taskInfos {
		if _, exists := seenNames[taskInfo.TaskId]; !exists {
			seenNames[taskInfo.TaskId] = true
			studentTask = append(studentTask, taskInfo)
		}
	}
	if len(taskInfos) != 0 {
		err := global.DB.Model(&share.StudentTask{}).Create(studentTask).Error
		if err != nil {
			return nil, err
		}
	}

	if len(resources) != 0 {
		var studentResources []map[string]interface{}
		for _, student := range students {
			for _, m := range resources {
				studentResource := make(map[string]interface{})
				studentResource["student_id"] = student["student_id"]
				studentResource["resource_id"] = m["resource_id"]
				studentResource["task_id"] = releaseTaskId
				studentResource["course_id"] = 0
				studentResource["chapter_id"] = 0
				//还不知道附件是什么类型，用1先代替
				studentResource["resource_type"] = m["resource_type"]
				studentResource["resource_url"] = gconv.String(m["resource_url"])
				studentResource["resource_name"] = m["resource_name"]
				studentResource["create_time"] = m["create_time"]
				studentResources = append(studentResources, studentResource)
			}
		}
		err := global.DB.Model(&share.TaskResource{}).Create(&studentResources).Error
		if err != nil {
			return nil, err
		}
	}
	topicIds := make([]int64, 0)
	for _, topic := range req.QuestionInfo {
		topicIds = append(topicIds, topic.TopicId)
	}

	questionListInfo, err := sendHttp.DreamQuestionBankClient.GetQuestionInfo(ctx, topicIds)
	if err != nil {

		return nil, err
	}

	//根据所选题目的id，找到这些题目的信息，将这些信息插入到学生和题目关系中
	for _, info := range questionListInfo.List {
		topic := make(map[string]interface{})
		topic["topic_id"] = info.ID
		topic["course_id"] = 0

		topic["chapter_id"] = 0
		topic["resource_id"] = resourcesId
		topic["topic_type"] = info.Type
		topic["knowledge"] = info.Keypoint
		topic["question_structure"] = info.QuestionStructure
		subproblem := gconv.SliceMap(info.Subproblem)
		topic["compound_question"] = 0
		topic["total_score"] = 2

		//如果是综合题，对分数和子题目做处理
		if len(subproblem) > 0 {
			//找题库的接口取搜索子题目
			topic["compound_question"] = 1
			topic["total_score"] = 2 * len(subproblem)
			for _, datum := range subproblem {
				childrenTopic := make(map[string]interface{})
				childrenTopic["topic_id"] = info.ID
				childrenTopic["children_topic_id"] = datum["id"]
				childrenTopic["course_id"] = 0
				childrenTopic["chapter_id"] = 0
				childrenTopic["resource_id"] = resourcesId
				childrenTopic["topic_type"] = datum["type"]
				childrenTopic["total_score"] = 2
				childrenTopic["create_time"] = gtime.New(time.Now())
				childrenTopics = append(childrenTopics, childrenTopic)
			}
		}
		topic["source"] = 1
		topics = append(topics, topic)
	}
	//对题目进行插入
	if len(topics) != 0 {
		var knowledgeQuestions []map[string]interface{}
		for _, topic := range topics {
			knowledges := gconv.SliceMap(topic["knowledge"])
			if knowledges != nil {
				for _, i2 := range knowledges {
					knowledgeQuestion := make(map[string]interface{})
					knowledgeQuestion["task_id"] = releaseTaskId
					knowledgeQuestion["knowledge_name"] = i2["name"]
					knowledgeQuestion["knowledge_id"] = i2["id"]
					knowledgeQuestion["question_id"] = topic["topic_id"]
					knowledgeQuestion["create_time"] = gtime.Now().Format("Y-m-d H:i:s")
					knowledgeQuestions = append(knowledgeQuestions, knowledgeQuestion)
				}
			}
		}
		var studentTopics []map[string]interface{}
		for _, student := range students {
			for _, topic := range topics {
				studentTopic := make(map[string]interface{})
				studentTopic["task_id"] = releaseTaskId
				studentTopic["student_id"] = student["student_id"]
				studentTopic["student_name"] = student["student_name"]
				studentTopic["class_id"] = student["class_id"]
				studentTopic["topic_id"] = topic["topic_id"]
				studentTopic["chapter_id"] = topic["chapter_id"]
				studentTopic["course_id"] = topic["course_id"]
				studentTopic["resource_id"] = topic["resource_id"]
				studentTopic["source"] = topic["source"]
				studentTopic["total_score"] = topic["total_score"]
				studentTopic["topic_type"] = topic["topic_type"]
				studentTopic["compound_question"] = topic["compound_question"]
				studentTopic["release_time"] = gtime.New(req.CreateTime).Time
				questionStructure := topic["question_structure"]
				topicType := gconv.Int(studentTopic["topic_type"])
				//区分附件，主观题和客观题
				//现根据题目类型
				if binarySearch(share.SubjectiveQuestions, topicType) {
					//找到对应的题目在找结构
					switch topicType {
					//填空题
					case 3, 56, 27, 76, 28, 30:
						if questionStructure == 1 {
							studentTopic["question_classification"] = 2
						} else {
							studentTopic["question_classification"] = 1
						}
					case 49:
						if questionStructure == 7 {
							studentTopic["question_classification"] = 2
						} else {
							studentTopic["question_classification"] = 1
						}
					case 69:
						if questionStructure == 8 {
							studentTopic["question_classification"] = 2
						} else {
							studentTopic["question_classification"] = 1
						}
					default:
						studentTopic["question_classification"] = 1
					}
				} else if topicType >= 0 {
					studentTopic["question_classification"] = 1
				} else {
					studentTopic["question_classification"] = 0
				}
				studentTopic["class_name"] = student["class_name"]
				studentTopic["student_name"] = student["student_name"]
				studentTopic["create_time"] = gtime.New(time.Now())
				studentTopics = append(studentTopics, studentTopic)
			}

		}
		err := global.DB.Model(&share.StudentTopic{}).Create(studentTopics).Error
		if err != nil {
			return nil, err
		}
		if len(knowledgeQuestions) != 0 {
			//知识点入库
			err = global.DB.Model(&share.KnowledgeQuestion{}).Create(knowledgeQuestions).Error
			if err != nil {
				return nil, err
			}
		}

	}

	if len(childrenTopics) != 0 {
		//对子题目进行插入
		var childrenTopic []map[string]interface{}
		for _, student := range students {
			for _, topic := range childrenTopics {
				children := make(map[string]interface{})
				children["student_id"] = student["student_id"]
				children["student_name"] = student["student_name"]
				children["class_id"] = student["class_id"]
				children["topic_id"] = topic["topic_id"]
				children["task_id"] = releaseTaskId
				children["course_id"] = topic["course_id"]
				children["resource_id"] = topic["resource_id"]
				children["chapter_id"] = topic["chapter_id"]
				children["children_topic_id"] = topic["children_topic_id"]
				children["teacher_id"] = req.TeacherId
				children["topic_type"] = topic["topic_type"]
				children["total_score"] = topic["total_score"]
				children["class_name"] = student["class_name"]
				children["student_name"] = student["username"]
				children["source"] = topic["source"]
				children["create_time"] = gtime.New(time.Now())
				childrenTopic = append(childrenTopic, children)
			}

		}
		err := global.DB.Model(&share.ChildrenTopic{}).Create(childrenTopic).Error
		if err != nil {
			return nil, err
		}
	}

	data["task"] = releaseTaskId
	return data, nil
}

// StudentGetCourseTask 学生端获取任务列表
func (tc *TaskCenter) StudentGetCourseTask(ctx context.Context, req dto.StudentGetTaskReq) (res *vo.StudentGetTaskRes, err error) {
	//TODO Tips： pad端任务列表需要通过科目 时间和状态筛选，现在缺少科目和状态,需要加的字段我已经加到sql里了，但是表里没有科目字段 状态字段包括 待练习 已完成 已过期
	// TOTO pad端资源列表页面需要展示任务的截止时间和描述也要取出，已加到sql
	query1 := global.DB.Table("student_topic st").
		Select("COUNT(DISTINCT st.task_id) AS count").
		Joins("LEFT JOIN task_info ti ON st.task_id = ti.task_id").
		Where("st.student_id = ? AND ti.release_time >= ? AND ti.release_time <= ? and st.retrain = 0",
			req.StudentId, gtime.New(req.StartTime).Format("Y-m-d H:i:s"), gtime.New(req.EndTime).Format("Y-m-d H:i:s"))
	//根据任务id得到任务详情和资源情况
	//page := (req.Page - 1) * req.Page
	var task []map[string]interface{}
	query := global.DB.Table("student_topic st").
		Select(`ti.task_id,
            ti.teacher_name,
			ti.teacher_id,
            ti.urge,
            ti.release_time,
            ti.deadline,
			ti.teacher_name,
            ti.discipline,
            ti.task_description,
            ti.task_name AS task_name,
            ti.task_type AS task_type,
            ti.practice_date AS practice_date,
            sum(CASE WHEN st.submit = 0 THEN 1 ELSE 0 END) AS submit`).
		Joins("LEFT JOIN task_info ti ON st.task_id = ti.task_id").
		Where("st.student_id = ? AND ti.release_time >= ? AND ti.release_time <= ? and st.retrain = 0",
			req.StudentId, gtime.New(req.StartTime).Format("Y-m-d H:i:s"), gtime.New(req.EndTime).Format("Y-m-d H:i:s")).
		Group("ti.task_id, ti.teacher_name, ti.urge, ti.teacher_name,ti.create_time, ti.deadline, ti.discipline, ti.task_description, ti.task_name, ti.task_type").
		Order("ti.release_time DESC").Order("ti.create_time DESC").Order("ti.create_time DESC")

	if req.SubjectId != -1 {
		query1.Where("ti.discipline = ? ", req.SubjectId)
		query.Where("ti.discipline = ? ", req.SubjectId)
	}
	if req.TaskType != -1 {
		query1.Where("ti.task_type = ?", req.TaskType)
		query.Where("ti.task_type = ?", req.TaskType)
	}
	var totalCount int64
	err = query1.Where("ti.task_classification = ?", req.TaskClassification).Count(&totalCount).Error
	if err != nil {
		return nil, err
	}
	if req.Size != 0 && req.Page != 0 {
		query.Limit(gconv.Int(req.Size)).Offset(gconv.Int((req.Page - 1) * req.Size))
	}
	err = query.Where("ti.task_classification = ?", req.TaskClassification).Scan(&task).Error
	if err != nil {
		return
	}
	var datas []map[string]interface{}
	var taskIds = make([]int64, len(task))
	for _, record := range task {
		data := make(map[string]interface{})
		data["task_name"] = record["task_name"]
		data["task_type"] = record["task_type"]
		data["practice_date"] = record["practice_date"]
		gt1 := gtime.New(gconv.String(record["deadline"]))
		gt2 := gtime.New(gtime.Now().Format("Y-m-d"))

		if gconv.Int(record["submit"]) > 0 {
			if gt1.After(gt2) {
				data["status"] = 0
			} else {
				data["status"] = 2
			}
		} else {
			data["status"] = 1
		}

		data["urge"] = record["urge"]
		data["teacher_name"] = record["teacher_name"]
		data["teacher_id"] = record["teacher_id"]
		data["create_time"] = gtime.New(record["release_time"]).Format("Y-m-d H:i:s")
		data["deadline"] = gtime.New(record["deadline"]).Format("Y-m-d H:i:s")
		data["subject_id"] = record["discipline"]
		data["task_id"] = record["task_id"]
		data["task_description"] = record["task_description"]
		datas = append(datas, data)
		taskIds = append(taskIds, gconv.Int64(record["task_id"]))
	}
	// 获取错题重练信息
	var wrongQuestionTasks = make([]sync_model.WrongQuestionTaskEntity, 0)
	err = global.DB.Model(sync_model.WrongQuestionTaskEntity{}).
		Where("task_id in (?)", taskIds).Scan(&wrongQuestionTasks).Error
	if err != nil {
		return
	}
	var wrongTaskMap = make(map[int64]sync_model.WrongQuestionTaskEntity)
	// 处理数据
	for _, wrong := range wrongQuestionTasks {
		wrongTaskMap[wrong.TaskID] = wrong
	}
	// 第二次循环，组和数据
	for key, data := range datas {
		if wrongTask, ok := wrongTaskMap[gconv.Int64(data["task_id"])]; ok {
			datas[key]["wrong_question_task"] = wrongTask
		} else {
			datas[key]["wrong_question_task"] = nil
		}
	}
	totalCount = totalCount

	res = &vo.StudentGetTaskRes{
		List:       datas,
		TotalCount: gconv.Int(totalCount),
	}
	return
}

// GetAllResource 学生端获得所有资源的接口
func (tc *TaskCenter) GetAllResource(ctx context.Context, req dto.GetAllResourceReq) (res *vo.GetAllResourceRes, err error) {
	//通过student_resource表判断完成状态，通过完成状态判断是否可以二次提交
	var resource []map[string]interface{}
	queryResource := global.DB.Table("task_resource tr").
		Select("tr.resource_id, tr.resource_name, tr.resource_type, tr.resource_url, tr.submit, "+ //tr.resource_id, tr.resource_name, tr.resource_type, tr.resource_url, tr.submit, tr.status,
			"sum(st.submit) as no_submit,"+
			"COUNT(DISTINCT st.topic_id) as count_topic, "+
			"SUM(CASE WHEN st.score < 0 THEN 0 ELSE st.score END) as score, "+
			"SUM(st.total_score) as total_score, "+
			"SUM(st.completed_at) as total_completed_at, "+
			"SUM(CASE WHEN st.teacher_correct = -1 AND st.submit = 1 THEN 1 ELSE 0 END) as pending_review").
		Joins("LEFT JOIN student_topic st ON st.resource_id = tr.resource_id").
		Where("tr.task_id = ? AND tr.student_id = ? AND st.student_id = ? AND st.task_id = ?", req.TaskId, req.StudentId, req.StudentId, req.TaskId)
	if req.WrongTag == 0 {
		err = queryResource.Where("st.retrain = 0").Group("tr.resource_id").Scan(&resource).Error
	} else {
		err = queryResource.Where("tr.resource_type >= 0 and st.retrain = 1").Group("tr.resource_id").Scan(&resource).Error
	}

	var datas []map[string]interface{}
	for _, record := range resource {
		data := make(map[string]interface{})
		data["resource_id"] = record["resource_id"]
		data["resource_name"] = record["resource_name"]
		data["resource_type"] = record["resource_type"]
		data["resource_url"] = record["resource_url"]
		data["submit"] = record["submit"]
		if gconv.Int(record["no_submit"]) > 0 {
			data["status"] = 1
		} else {

			data["status"] = 0
		}
		if gconv.Int(record["pending_review"]) > 0 {
			data["pending_review"] = 0
		} else {
			data["pending_review"] = 1
		}
		if gconv.Float64(record["total_score"]) == 0 {
			data["accuracy"] = 0
		} else {
			accuracy := gconv.Float64(record["score"]) / gconv.Float64(record["total_score"])
			value, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", accuracy), 64)
			if value > 0 {
				data["accuracy"] = value * 100
			} else {
				data["accuracy"] = 0
			}
		}

		//如果不是题目的类型，显示花费的时间
		data["completed_at"] = record["total_completed_at"]

		datas = append(datas, data)
	}
	res = &vo.GetAllResourceRes{
		List:       datas,
		TotalCount: len(datas),
	}
	return
}

// 获取题目信息用于答题，传一个大的json
func (tc *TaskCenter) GetTopicInfo(ctx context.Context, req dto.TopicReq) (map[string]interface{}, error) {
	//根据学生id和任务id找到对应的任务
	var topicInfos []map[string]interface{}
	//topic_type > 0，topic_type<0为附件
	query := global.DB.Table("student_topic").
		Select("topic_id, resource_id, student_id, source, score, compound_question,topic_type, response, completed_at, teacher_correct, teacher_evaluate, response").
		Where("student_id = ? AND resource_id = ? AND topic_type > 0 ", req.StudentId, req.ResourceId)
	if req.WrongTag == 0 {
		err := query.Where("retrain = 0").Order("id DESC").Scan(&topicInfos).Error
		if err != nil {
			return nil, err
		}
	} else {
		err := query.Where("retrain = 1").Order("id DESC").Scan(&topicInfos).Error
		if err != nil {
			return nil, err
		}
	}

	result := make(map[string]interface{})
	//题库接口
	var datas []map[string]interface{}

	//studentAnswer := make(map[string]interface{})
	var questionIds = make([]int64, 0)
	// 获取题目信息
	// 获取题目信息
	for _, topicInfo := range topicInfos {
		data := make(map[string]interface{})
		toInt64, err := utils.InterfaceToInt64(topicInfo["topic_id"])
		if err != nil {
			return nil, err
		}
		questionIds = append(questionIds, toInt64)
		//判断是否包含子题目
		if gconv.Int(topicInfo["compound_question"]) == 1 {
			var childrenTopic []map[string]interface{}
			childrenQuery := global.DB.Table("children_topic").
				Select("children_topic_id, source, score, resource_id, student_id, topic_type, completed_at, response, teacher_correct, teacher_evaluate").
				Where("student_id = ? AND resource_id = ? AND topic_type > 0 AND topic_id = ?", req.StudentId, req.ResourceId, gconv.Int(topicInfo["topic_id"]))
			if req.WrongTag == 0 {
				err = childrenQuery.Where("retrain = 0").Order("id DESC").Scan(&childrenQuery).Error
				if err != nil {
					return nil, err
				}
			} else {
				err = childrenQuery.Where("retrain = 1").Order("id DESC").Scan(&childrenQuery).Error
				if err != nil {
					return nil, err
				}
			}
			var childrenTopics []map[string]interface{}
			for _, value := range childrenTopic {
				children := make(map[string]interface{})
				children["topic_id"] = value["children_topic_id"]
				children["topic_type"] = value["topic_type"]
				children["response"] = value["response"]
				if gconv.Int(value["score"]) < 0 {
					children["score"] = 0
				} else {
					children["score"] = value["score"]
				}
				children["completed_at"] = value["completed_at"]
				children["teacher_evaluate"] = value["teacher_evaluate"]
				children["resource_id"] = value["resource_id"]
				children["student_id"] = value["student_id"]
				children["teacher_correct"] = value["teacher_correct"]
				childrenTopics = append(childrenTopics, children)
			}
			//处理答案
			data["topic_id"] = topicInfo["topic_id"]
			data["topic_type"] = topicInfo["topic_type"]
			data["response"] = topicInfo["response"]
			if gconv.Int(topicInfo["score"]) < 0 {
				data["score"] = 0
			} else if gconv.Int(topicInfo["score"]) == len(childrenTopics)*2 {
				data["score"] = 2
			} else {
				data["score"] = 1
			}
			data["completed_at"] = topicInfo["completed_at"]
			data["teacher_evaluate"] = topicInfo["teacher_evaluate"]
			data["resource_id"] = topicInfo["resource_id"]
			data["student_id"] = topicInfo["student_id"]
			data["teacher_correct"] = topicInfo["teacher_correct"]
			data["sub_topic_info"] = childrenTopics
			datas = append(datas, data)
		} else {
			//处理答案
			data["topic_id"] = topicInfo["topic_id"]
			data["topic_type"] = topicInfo["topic_type"]
			data["response"] = topicInfo["response"]
			if gconv.Int(topicInfo["score"]) < 0 {
				data["score"] = 0
			} else {
				data["score"] = topicInfo["score"]
			}
			data["completed_at"] = topicInfo["completed_at"]
			data["teacher_evaluate"] = topicInfo["teacher_evaluate"]
			data["resource_id"] = topicInfo["resource_id"]
			data["student_id"] = topicInfo["student_id"]
			data["teacher_correct"] = topicInfo["teacher_correct"]
			data["sub_topic_info"] = nil
			datas = append(datas, data)
		}
	}
	questionListInfo, err := sendHttp.DreamQuestionBankClient.GetQuestionInfo(ctx, questionIds)
	result["topic"] = questionListInfo.List
	//fmt.Println(questionListInfo.List)
	result["student_answer"] = datas
	return result, err
	//然后将所有的题目id丢到题库的接口进行查询
}

// 获得待练习的学生数量
func (tc *TaskCenter) GetNotPracticeSer(ctx context.Context, req dto.NotPracticeReq) (res *vo.NotPracticeRes, err error) {
	now := gtime.New(time.Now()).Format("Y-m-d H:i:s")
	var count int64
	err = global.DB.WithContext(ctx).
		Model(&share.StudentTopic{}).
		Where("student_id = ? and deadline > ? and submit = 1 and retrain = 0", req.StudentId, now).
		Count(&count).Error

	return
}

// 查看已发布的任务 的完成情况
func (tc *TaskCenter) GetTaskInfoSer(ctx context.Context, req dto.GetTaskInfoReq) (count int64, res []map[string]interface{}, err error) {
	//查询总数
	var (
		startTime string
		endTime   string
	)

	if req.StartTime != "" && req.EndTime != "" {
		startTime = gtime.New(req.StartTime).Format("Y-m-d H:i:s")
		endTime = gtime.New(req.EndTime).Format("Y-m-d H:i:s")
	}

	if req.Release == 1 {
		//连上主任务表
		queryCunt := global.DB.WithContext(ctx).
			Model(&share.Task{}).
			Select("COUNT(DISTINCT task.task_id)").
			Joins("left join task_info on task_info.task_id = task.task_id").
			Where(" task.is_delete = 0 and task.release = ? and task_info.teacher_id = ?", req.Release, req.TeacherId)
		if startTime != "" && endTime != "" {
			queryCunt = queryCunt.Where("task_info.create_time > ? AND task_info.create_time < ?", startTime, endTime)
		} else if startTime != "" {
			queryCunt = queryCunt.Where("task_info.create_time > ?", startTime)
		} else if endTime != "" {
			queryCunt = queryCunt.Where("task_info.create_time < ?", endTime)
		}
		if req.TaskName != "" {
			queryCunt = queryCunt.Where("task_info.task_name like ?", "%"+req.TaskName+"%")
		}
		if req.ClassId != 0 {
			queryCunt = queryCunt.Where("task_info.class_id = ?", req.ClassId)
		}
		err = queryCunt.Count(&count).Error
		if err != nil {
			return 0, nil, err
		}
		type ClassInfo struct {
			//TaskID    int    `json:"task_id"`
			ClassName string `json:"class_name"`
			ClassID   int    `json:"class_id"`
			GradeId   int    `json:"grade_id"`
			GradeName string `json:"grade_name"`
		}
		var results []struct {
			TaskID    int
			ClassName string
			ClassID   int
			GradeID   int
			GradeName string
		}
		query1 := global.DB.Table("task_info").
			Select("task_info.task_id,task_info.class_name,task_info.class_id,task_info.grade_id,task_info.grade_name").
			Joins("join task on task_info.task_id = task.task_id and task.is_delete = 0 ").
			Where("task_info.teacher_id = ? and task_info.release = ?", req.TeacherId, req.Release).
			Group("task_info.task_id,task_info.class_id").
			Order("task_info.create_time DESC")
		if startTime != "" && endTime != "" {
			query1 = query1.Where("task_info.create_time > ? AND task_info.create_time < ?", startTime, endTime)
		} else if startTime != "" {
			query1 = query1.Where("task_info.create_time > ?", startTime)
		} else if endTime != "" {
			query1 = query1.Where("task_info.create_time < ?", endTime)
		}
		if req.TaskName != "" {
			query1 = query1.Where("task_info.task_name like ?", "%"+req.TaskName+"%")
		}
		//if req.ClassId != 0 {
		//	query1 = query1.Where("class_id = ?", req.ClassId)
		//}
		err = query1.Scan(&results).Error

		type Task struct {
			TaskID  int         `json:"task_id"`
			Classes []ClassInfo `json:"classes"`
		}
		tasksMap := make(map[int][]ClassInfo)
		for _, class := range results {
			tasksMap[class.TaskID] = append(tasksMap[class.TaskID], ClassInfo{
				ClassName: class.ClassName,
				ClassID:   class.ClassID,
				GradeId:   class.GradeID,
				GradeName: class.GradeName,
			})
		}

		// 转换为所需的 JSON 结构
		var tasks []Task
		for taskID, classes := range tasksMap {
			tasks = append(tasks, Task{
				TaskID:  taskID,
				Classes: classes,
			})
		}
		var info []map[string]interface{}
		query := global.DB.Table("task_info ti").
			Select("st.course_id,ti.task_id,ti.task_name,ti.annex ,ti.task_type,ti.deadline, "+
				"COUNT(DISTINCT st.student_id) AS total_students, "+
				"COUNT(DISTINCT CASE WHEN st.submit = 1 THEN st.student_id END) AS completed_students,"+
				"SUM(CASE WHEN st.score < 0 or st.topic_type <0 or teacher_correct < 0 THEN 0 ELSE st.score END) AS score, "+
				"SUM(CASE WHEN st.topic_type < 0 or teacher_correct < 0 THEN 0 ELSE st.total_score END) AS total_score,"+
				"sum(CASE WHEN st.teacher_correct >=0 THEN 1 ELSE 0 END) AS correct_count,"+
				"COUNT(DISTINCT CASE WHEN st.teacher_correct = -1 and st.submit = 1 THEN st.student_id END) AS teacher_correct").
			Joins("join task on ti.task_id = task.task_id ").
			Joins("LEFT JOIN student_topic st ON ti.task_id = st.task_id and st.retrain = 0 ").
			Where("task.is_delete = 0 and ti.teacher_id = ? and ti.release = ?", req.TeacherId, req.Release).
			Group("ti.task_id").
			Order("ti.create_time DESC").
			Limit(req.PageSize).
			Offset((req.Page - 1) * req.PageSize)
		if startTime != "" && endTime != "" {
			query = query.Where("ti.create_time > ? AND ti.create_time < ?", startTime, endTime)
		} else if startTime != "" {
			query = query.Where("ti.create_time > ?", startTime)
		} else if endTime != "" {
			query = query.Where("ti.create_time < ?", endTime)
		}
		if req.TaskName != "" {
			query = query.Where("ti.task_name like ?", "%"+req.TaskName+"%")
		}
		if req.ClassId != 0 {
			query = query.Where("ti.class_id = ?", req.ClassId)
		}
		err = query.Scan(&info).Error
		if err != nil {
			return 0, nil, err
		}
		var taskIds = make([]int64, 0)
		var datas []map[string]interface{}
		fmt.Println(info)
		for _, record := range info {
			data := make(map[string]interface{})
			data["task_type"] = record["task_type"]
			data["task_id"] = record["task_id"]
			data["course_id"] = record["course_id"]

			data["task_name"] = record["task_name"]
			for _, task := range tasks {
				if task.TaskID == gconv.Int(record["task_id"]) {
					data["class_info"] = task.Classes
				}
			}
			//还没有写完
			data["deadline"] = gtime.New(gconv.String(record["deadline"])).Format("Y-m-d H:i:s")

			var value float64
			if gconv.Float64(record["total_score"]) > 0 {
				accuracy := gconv.Float64(record["score"]) / gconv.Float64(record["total_score"])
				value, _ = strconv.ParseFloat(fmt.Sprintf("%.2f", accuracy), 64)
			}

			if value > 0 {
				data["accurate"] = value
			} else {
				data["accurate"] = 0
			}
			data["correct_count"] = gconv.Int(record["correct_count"])
			data["complete"] = record["completed_students"]
			if gconv.Int(record["teacher_correct"]) > 0 {
				data["is_correct"] = 1
			} else {
				data["is_correct"] = 0
			}
			if gconv.Int(data["is_correct"]) > 0 {
				data["correct_status"] = 1
			} else if gconv.Int(data["is_correct"]) == 0 {
				if gconv.Int(record["completed_students"]) != gconv.Int(record["total_students"]) {
					data["correct_status"] = 2
				} else {
					data["correct_status"] = 3
				}
			}
			annex := gconv.String(record["annex"])
			data["annex"] = gconv.SliceMap(gstr.TrimAll(annex, `\`))
			data["total"] = record["total_students"]
			taskIds = append(taskIds, gconv.Int64(record["task_id"]))
			datas = append(datas, data)
		}

		// 获取错题重练信息
		var wrongQuestionTasks = make([]sync_model.WrongQuestionTaskEntity, 0)
		err = global.DB.Model(sync_model.WrongQuestionTaskEntity{}).
			Where("task_id in (?) and cancel = 0", taskIds).Scan(&wrongQuestionTasks).Error
		if err != nil {
			return
		}
		var wrongTaskMap = make(map[int64]sync_model.WrongQuestionTaskEntity)
		// 处理数据
		for _, wrong := range wrongQuestionTasks {
			wrongTaskMap[wrong.TaskID] = wrong
		}
		// 第二次循环，组和数据
		for key, data := range datas {
			if wrongTask, ok := wrongTaskMap[gconv.Int64(data["task_id"])]; ok {
				datas[key]["wrong_question_task"] = wrongTask
			}
		}
		return count, datas, err
	} else {
		queryCount := global.DB.Table("pending_task").Select("count(task_id)")
		queryInfo := global.DB.Table("pending_task").Select("task_id,request_param")
		if startTime != "" && endTime != "" {
			queryCount = queryCount.Where("task_info.create_time > ? AND task_info.create_time < ?", startTime, endTime)
			queryInfo = queryInfo.Where("task_info.create_time > ? AND task_info.create_time < ?", startTime, endTime)
		} else if startTime != "" {
			queryCount = queryCount.Where("task_info.create_time > ?", startTime)
			queryInfo = queryInfo.Where("task_info.create_time > ?", startTime)
		} else if endTime != "" {
			queryCount = queryCount.Where("task_info.create_time < ?", endTime)
			queryInfo = queryInfo.Where("task_info.create_time < ?", endTime)
		}
		if req.TaskName != "" {
			queryCount = queryCount.Where("task_info.task_name like ?", "%"+req.TaskName+"%")
			queryInfo = queryInfo.Where("task_info.task_name like ?", "%"+req.TaskName+"%")
		}
		if req.ClassId != 0 {
			queryCount.Where("class_id like ?", "%"+gconv.String(req.ClassId)+"%")
			queryInfo.Where("class_id like ?", "%"+gconv.String(req.ClassId)+"%")
		}
		type dbResult struct {
			requestParam string
		}
		var results []map[string]interface{}
		err = queryCount.Where("is_delete = 0").Count(&count).Error
		//查询具体信息
		err = queryInfo.Where("is_delete = 0").Limit(req.PageSize).Offset((req.Page - 1) * req.PageSize).Scan(&results).Error
		var datas []map[string]interface{}
		for _, result := range results {
			var requestParam dto.TaskCommon
			data := make(map[string]interface{})
			err = json.Unmarshal([]byte(gconv.String(result["request_param"])), &requestParam)
			if err != nil {
				return 0, nil, err
			}
			data["task_id"] = gconv.Int(result["task_id"])
			data["task_name"] = requestParam.HomeworkTitle
			data["task_type"] = requestParam.TaskType
			data["deadline"] = gtime.New(requestParam.Deadline).Format("Y-m-d H:i:s")
			data["class_info"] = requestParam.ClassInfo
			datas = append(datas, data)
		}
		return count, datas, err
	}

}

// 统计当前周待批改的数量
func (tc *TaskCenter) StatisticsPendingCorrectionSer(ctx context.Context, req dto.StatisticsPendingCorrectionReq) (map[string]interface{}, error) {
	//判断今天是周几
	number := consts.WeekdayToNumber[gtime.Now().Weekday().String()]
	startTime := gtime.Now().AddDate(0, 0, -number+1).Format("Y-m-d H:i:s")
	endTime := gtime.Now().AddDate(0, 0, 7-number).Format("Y-m-d H:i:s")

	var count map[string]interface{}
	err := global.DB.WithContext(ctx).Raw(`	SELECT
	    									COUNT(t.task_id) AS task_count
											FROM task t
											LEFT JOIN student_topic st ON t.task_id = st.task_id
											WHERE  t.is_delete = 0
												  AND st.retrain = 0
												  AND t.teacher_id = ?
												  AND t.discipline IN (?)
												  AND t.create_time > ?
												  AND t.create_time < ?
											  		AND t.is_delete = 0
												  AND st.teacher_correct = -1
												  AND st.submit = 1
												  AND (t.task_type = 1 OR t.task_type = 2))`, req.TeacherId, req.Discipline, startTime, endTime).Scan(&count).Error
	if err != nil {
		return nil, err
	}
	data := make(map[string]interface{})
	data["count"] = count["task_count"]
	return data, err
}

// SubmitTopicSer 学生端提交题目信息
// ppt之类的附件默认给2
func (tc *TaskCenter) SubmitTopicSer(ctx context.Context, req dto.SubmitTopicReq) error {
	// 开始事务
	tx := global.DB.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	submitTime := gtime.Now().Format("Y-m-d H:i:s")
	for _, info := range req.TopicInfo { // 遍历提交的每个题目信息
		topicUpdate := map[string]interface{}{
			"score":        info.Score,       // 更新分数
			"completed_at": info.CompletedAt, // 更新完成时间
			"response":     info.Response,    // 更新学生的答题内容
			"submit":       1,                // 标记为已提交
			"submit_time":  submitTime,
		}
		//if req.IsRetrain == 1 {
		//	topicUpdate["retrain"] = 1 // 如果是重练题目，则设置为1
		//}

		// 传附件默认老师进行批改,主观题老师也默认进行批改
		if info.TopicType < 0 { // 如果题目类型小于0（如ppt等附件），需要老师批改
			topicUpdate["teacher_correct"] = 2
			topicUpdate["score"] = 2
		} else if binarySearch(share.SubjectiveQuestions, info.TopicType) {
			switch info.TopicType {
			//填空题
			case 3, 56, 27, 76, 28, 30:
				if req.QuestionStruct == 1 {
					topicUpdate["teacher_correct"] = -1
				} else {
					topicUpdate["teacher_correct"] = info.Score
				}
			case 49:
				if req.QuestionStruct == 7 {
					topicUpdate["teacher_correct"] = -1
				} else {
					topicUpdate["teacher_correct"] = info.Score
				}
			case 69:
				if req.QuestionStruct == 8 {
					topicUpdate["teacher_correct"] = -1
				} else {
					topicUpdate["teacher_correct"] = info.Score
				}
			default:
				topicUpdate["teacher_correct"] = info.Score
			}
		} else {
			topicUpdate["teacher_correct"] = -1
		}

		// 更新数据库中的题目信息
		query := tx.Table("student_topic").
			Where("topic_id = ? and resource_id = ? and student_id = ?", info.TopicId, info.ResourceId, info.StudentId)
		if req.IsRetrain == 1 {
			err := query.Where("retrain = 1").Updates(topicUpdate).Error
			if err != nil {
				tx.Rollback() // 如果更新出错，则回滚事务
				return err
			}
		} else {
			err := query.Where("retrain = 0").Updates(topicUpdate).Error
			if err != nil {
				tx.Rollback() // 如果更新出错，则回滚事务
				return err
			}
		}

		taskResource := map[string]interface{}{
			"status": 1,
		}
		// 更新资源状态
		err := tx.Table("task_resource").Where("resource_id = ? and student_id = ?", info.ResourceId, info.StudentId).
			Updates(taskResource).Error
		if err != nil {
			tx.Rollback() // 如果更新出错，则回滚事务
			return err
		}
		// 如果存在子题目
		if info.SubTopicInfo != nil { // 如果有子题目信息
			for _, childrenInfo := range info.SubTopicInfo { // 遍历每个子题目信息
				// 处理子题目
				childrenUpdate := map[string]interface{}{
					"score":        childrenInfo.Score,       // 更新子题目的分数
					"completed_at": childrenInfo.CompletedAt, // 更新子题目的完成时间
					"response":     childrenInfo.Response,    // 更新子题目的学生答题内容
					"submit":       1,                        // 标记子题目为已提交
				}
				if binarySearch(share.SubjectiveQuestions, info.TopicType) {
					topicUpdate["teacher_correct"] = childrenInfo.Score
				}
				err = tx.Table("children_topic").
					Where("topic_id = ? and resource_id = ? and student_id = ? and children_topic_id = ?",
									info.TopicId, info.ResourceId, info.StudentId, childrenInfo.TopicId).
					Updates(childrenUpdate).Error // 更新数据库中的子题目信息
				if err != nil {
					tx.Rollback() // 如果更新出错，则回滚事务
					return err
				}
			}
		}
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		tx.Rollback() // 如果提交出错，则回滚事务
		return err
	}

	return nil // 返回nil表示成功
}

// 更新任务资源状态
func (tc *TaskCenter) UpdateResourceStatus(ctx context.Context, req dto.UpdateResourceStatusReq) error {
	// 开始事务
	tx := global.DB.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	for _, resourceID := range req.Resources {
		// 更新每个资源的状态以及耗时
		if err := tx.Table("task_resource").
			Where("student_id = ? AND resource_id = ?", req.StudentID, resourceID).
			Updates(map[string]interface{}{
				"submit": 1, // 将任务状态设置为已完成
				//"time_consume": resource.TimeConsume, // 更新耗时字段
			}).Error; err != nil {
			tx.Rollback() // 如果更新出错，则回滚事务
			return err
		}

	}
	if err := tx.Table("student_task").
		Where("student_id = ? and task_id = ? ", req.StudentID, req.TaskId).
		Updates(map[string]interface{}{
			"task_status": 1, // 将任务状态设置为已完成
			//"time_consume": resource.TimeConsume, // 更新耗时字段
		}).Error; err != nil {
		tx.Rollback() // 如果更新出错，则回滚事务
		return err
	}
	// 提交事务
	if err := tx.Commit().Error; err != nil {
		tx.Rollback() // 如果提交出错，则回滚事务
		return err
	}

	return nil // 返回nil表示成功
}

/*******************************************************START**********************************************************************/

// GetQuestionByTaskId
//
//	@Description: 根据任务获取题目
//	@receiver tc
//	@param ctx
//	@param req
//	@return map[string]interface{}
//	@return error
func (tc *TaskCenter) GetQuestionByTaskId(ctx context.Context, req dto.GetQuestionByTaskIdReq) (map[string]interface{}, error) {

	var questionInfo = make([]vo.SelectQuestionInfoResp, 0)
	err := global.DB.Model(sync_model.StudentTopicEntity{}).
		Select(`
				completed_at,
				resource_id,
				response,
				CASE WHEN score < 0 THEN 0 ELSE score END as score,
				total_score,
				student_id,
				submit,
				teacher_correct,
				teacher_evaluate,
				topic_id,
				compound_question,
				topic_type
				`).
		Where("task_id = ? AND class_id = ? AND student_id = ? AND topic_type > 0 AND retrain = 0", req.TaskId, req.ClassId, req.StudentId).Order("id DESC").
		Scan(&questionInfo).Error
	if err != nil {
		return nil, err
	}
	//题库接口
	if len(questionInfo) == 0 {
		return nil, nil
	}
	var questionIds = make([]int64, 0)
	//获取题目id
	for _, q := range questionInfo {
		questionIds = append(questionIds, q.TopicID)
	}
	// 获取题目信息
	questionListInfo, err := sendHttp.DreamQuestionBankClient.GetQuestionInfo(ctx, questionIds)
	// 组和结果
	var questionListMap = map[int64]types.QuestionList{}
	for _, questionList := range questionListInfo.List {
		questionListMap[questionList.ID] = questionList
	}
	if err != nil {
		return nil, err
	}
	var gradeRate float64
	var allScore, allTotalScore int
	var allTime int64
	//处理数据
	for key, question := range questionInfo {

		var childQuestionInfo = make([]vo.ChildrenTopic, 0)
		err = global.DB.Table("children_topic").
			Select(`
				completed_at,
				resource_id,
				response,
				CASE WHEN score < 0 THEN 0 ELSE score END as score,
				total_score,
				student_id,
				submit,
				teacher_correct,
				teacher_evaluate,
				topic_id,
				topic_type
				`).
			Where("student_id = ? AND task_id = ? AND topic_type > 0 AND topic_id = ? AND retrain = 0", req.StudentId, req.TaskId, question.TopicID).
			Scan(&childQuestionInfo).Error
		if err != nil {
			return nil, err
		}
		//处理答案
		if len(childQuestionInfo) > 0 {
			questionInfo[key].SubTopicInfo = childQuestionInfo
		}

		if question.TeacherCorrect > 0 {
			allScore += question.Score
		}
		allTotalScore += question.TotalScore
		var floatGradeRate float64
		if allTotalScore > 0 {
			floatGradeRate = float64(allScore) / float64(allTotalScore)
		}
		gradeRate = utils.Round(floatGradeRate, 3)
		allTime += question.CompletedAt
		questionInfo[key].QuestionDetail = questionListMap[question.TopicID]
	}
	taskInfo := map[string]interface{}{
		"grade_rate": gradeRate,
		"all_time":   allTime,
	}
	resp := map[string]interface{}{
		"task_info":     taskInfo,
		"question_info": questionInfo,
	}
	return resp, err
}

// TaskUrge
//
//	@Description: 老师催交
//	@receiver tc
//	@param ctx
//	@param request
//	@return err
func (tc *TaskCenter) TaskUrge(ctx context.Context, request dto.TaskUrgeReq) (err error) {
	err = global.DB.Model(sync_model.TaskInfoEntity{}).Where("task_id = ?", request.TaskId).Update("urge", 1).Error
	if err != nil {
		return
	}
	return
}

// ViewTaskDesc 任务详情
//
//	@Description:
//	@receiver tc
//	@param ctx
//	@param req
//	@return resp
//	@return err
func (tc *TaskCenter) ViewTaskDesc(ctx context.Context, req dto.TaskInfo) (resp interface{}, err error) {
	//查正确率，提交率，批改率，优秀率，良好率
	var (
		submitList     = make([]vo.StudentRate, 0)
		unSubmitList   = make([]vo.StudentRate, 0)
		gradeList      = make([]vo.StudentRate, 0)
		unGradeList    = make([]vo.StudentRate, 0)
		goodList       = make([]vo.StudentRate, 0)
		excellentList  = make([]vo.StudentRate, 0)
		AllStudentRate = make([]vo.StudentRate, 0)
		taskStatistics = vo.TaskStatistics{}
		once           sync.Once
		globalErr      error
		lowRate        float64
		highRate       float64
	)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	handleError := func(err error) {
		once.Do(func() {
			globalErr = err
			cancel() // Cancel all other goroutines
		})
	}
	var wg sync.WaitGroup
	wg.Add(2)

	// 协程：统计数据
	go func() {
		defer wg.Done()
		select {
		case <-ctx.Done():
			return
		default:
			err := global.DB.WithContext(ctx).Table("student_topic").
				Select(`
				COUNT(DISTINCT topic_id) as question_count,
				SUM(CASE WHEN teacher_correct > -1 THEN score ELSE 0 END)/SUM(CASE WHEN teacher_correct > -1 THEN total_score ELSE 0 END) as score_rate
				`).
				Where("task_id = ? AND class_id = ? AND topic_type > 0 AND retrain = 0", req.TaskId, req.ClassId).
				Group("task_id").Scan(&taskStatistics).Error
			if err != nil {
				handleError(err)
				return
			}
		}
	}()
	// 协程：取出当前任务下的所有学生
	go func() {
		defer wg.Done()
		select {
		case <-ctx.Done():
			return
		default:
			err := global.DB.WithContext(ctx).Table("student_topic").
				Select(`
				student_id ,
				student_name,
				submit,
				SUM(CASE WHEN submit=1 AND teacher_correct > -1 THEN 1 ELSE 0 END) as grade_count,
				SUM(CASE WHEN submit=1 AND teacher_correct = -1 THEN 1 ELSE 0 END) as un_grade_count,
				SUM(CASE WHEN teacher_correct > -1 THEN score ELSE 0 END)/SUM(CASE WHEN teacher_correct > -1 THEN total_score ELSE 0 END) as score_rate
				`).
				Where("task_id = ? AND class_id = ? AND topic_type > 0 AND retrain = 0", req.TaskId, req.ClassId).
				Group("student_id").Scan(&AllStudentRate).Error
			if err != nil {
				handleError(err)
				return
			}
		}
	}()

	wg.Wait()
	// 如果有错误，直接返回
	if globalErr != nil {
		return nil, globalErr
	}
	//处理数据
	if len(AllStudentRate) > 0 {
		//初始化最大和最小
		highRate, lowRate = AllStudentRate[0].ScoreRate, AllStudentRate[0].ScoreRate
		for _, studentRate := range AllStudentRate {

			if studentRate.ScoreRate > highRate {
				highRate = studentRate.ScoreRate
			}
			if studentRate.ScoreRate < lowRate {
				lowRate = studentRate.ScoreRate
			}

			if studentRate.Submit == 1 {
				submitList = append(submitList, studentRate)
			}
			if studentRate.Submit == 0 {
				unSubmitList = append(unSubmitList, studentRate)
			}
			// 已批改列表(如果当前学生已批改的数量等于任务下的题目总数，说明都批改完了)
			if studentRate.GradeCount == taskStatistics.QuestionCount {
				gradeList = append(gradeList, studentRate)
			}
			// 未批改列表(如果当前学生未批改的数量大于0 说明还没批改完)
			if studentRate.UnGradeCount > 0 {
				unGradeList = append(unGradeList, studentRate)
			}
			if studentRate.ScoreRate > 0.85 && studentRate.ScoreRate <= 1 {
				excellentList = append(excellentList, studentRate)
			}
			if studentRate.ScoreRate > 0.7 && studentRate.ScoreRate <= 0.85 {
				goodList = append(goodList, studentRate)
			}
		}
		taskStatistics.GoodRate = utils.Round(float64(len(goodList))/float64(len(AllStudentRate)), 4)
		taskStatistics.ExcellentRate = utils.Round(float64(len(excellentList))/float64(len(AllStudentRate)), 4)
		taskStatistics.CompleteRate = utils.Round(float64(len(gradeList))/float64(len(AllStudentRate)), 4)
		taskStatistics.SubmitRate = utils.Round(float64(len(submitList))/float64(len(AllStudentRate)), 4)
		taskStatistics.LowRate = lowRate
		taskStatistics.HighRate = highRate
	}

	// 结果汇总
	resp = map[string]interface{}{
		"task_statistics": taskStatistics,
		"submit_list": map[string]interface{}{
			"total": len(submitList),
			"list":  submitList,
		},
		"un_submit_list": map[string]interface{}{
			"total": len(unSubmitList),
			"list":  unSubmitList,
		},
		"grade_list": map[string]interface{}{
			"total": len(gradeList),
			"list":  gradeList,
		},
		"un_grade_list": map[string]interface{}{
			"total": len(unGradeList),
			"list":  unGradeList,
		},
	}

	return resp, nil

}

// ViewTaskQuestion
//
//	@Description:  查看任务下班级的题目
//	@receiver tc
//	@param ctx
//	@param req
//	@return resp
//	@return err
func (tc *TaskCenter) ViewTaskQuestion(ctx context.Context, req dto.ViewTaskQuestionReq) (resp interface{}, err error) {
	// 获取任务信息
	var taskInfo = sync_model.TaskInfoEntity{}
	err = global.DB.WithContext(ctx).Model(sync_model.TaskInfoEntity{}).Where("task_id = ?", req.TaskId).First(&taskInfo).Error
	if err != nil {
		return
	}

	var questionInfo = make([]vo.QuestionStruct, 0)
	db := global.DB.WithContext(ctx).Model(sync_model.StudentTopicEntity{}).
		Select(`
				SUM(CASE WHEN score > -1 AND teacher_correct > -1 THEN score ELSE 0 END)/SUM(CASE WHEN teacher_correct > -1 THEN total_score ELSE 0 END) as score_rate,
				SUM(CASE WHEN score = 0 AND teacher_correct > -1  THEN 1 ELSE 0 END) AS incorrect,
				SUM(CASE WHEN score > 0 AND teacher_correct > -1  AND score < total_score THEN 1 ELSE 0 END) AS part_correct,
				SUM(CASE WHEN score = total_score AND teacher_correct > -1 THEN 1 ELSE 0 END) AS all_correct,
                SUM(CASE WHEN submit = 1 AND teacher_correct = -1 THEN 1 ELSE 0 END) AS await_grade,
				total_score,
				topic_id as question_id	
			`)
	//如果是错题任务 统计单个学生的正确率
	if taskInfo.TaskType == 4 {
		db.Where("task_id = ? AND class_id = ? AND student_id = ? AND topic_type > 0 AND retrain = 0", req.TaskId, req.ClassId, req.StudentId)
	} else {
		// 其他任务统计所有人的正确率
		db.Where("task_id = ? AND class_id = ? AND topic_type > 0 AND retrain = 0", req.TaskId, req.ClassId)
	}
	err = db.Group("topic_id").Order("id DESC").Scan(&questionInfo).Error
	if err != nil {
		return
	}
	var questionIds = make([]int64, 0)
	for _, question := range questionInfo {
		questionIds = append(questionIds, question.QuestionId)
	}
	// 获取题目信息
	questionListInfo, err := sendHttp.DreamQuestionBankClient.GetQuestionInfo(ctx, questionIds)
	// 组和结果
	var questionListMap = map[int64]types.QuestionList{}
	for _, questionList := range questionListInfo.List {
		questionListMap[questionList.ID] = questionList
	}
	for key, q := range questionInfo {
		questionInfo[key].QuestionDetail = questionListMap[q.QuestionId]
	}
	resp = questionInfo
	return
}

// GetQuestionResStudentList
//
//	@Description: 获取题目作答情况的学生列表
//	@receiver tc
//	@param ctx
//	@param request
//	@return resp
//	@return err
func (tc *TaskCenter) GetQuestionResStudentList(ctx context.Context, request dto.GetQuestionResStudentListReq) (resp interface{}, err error) {
	var studentResponseInfo = make([]vo.GetQuestionResStudentListResp, 0)
	err = global.DB.WithContext(ctx).Model(sync_model.StudentTopicEntity{}).
		Select(`
			student_id,
			student_name,
			score, 
			total_score,
			teacher_correct,
			submit,
			topic_id as question_id
		`).Where("task_id = ? AND class_id = ? AND topic_id = ? AND topic_type > 0 AND retrain = 0", request.TaskId, request.ClassId, request.QuestionId).Scan(&studentResponseInfo).Error
	if err != nil {
		return
	}
	// 获取班级所在的年级
	var classInfo sync_model.TaskInfoEntity
	err = global.DB.WithContext(ctx).Model(sync_model.TaskInfoEntity{}).Select("grade_id,grade_name").
		Where("task_id = ? AND class_id = ? ", request.TaskId, request.ClassId).First(&classInfo).Error
	if err != nil {
		return
	}
	var incorrectList = make([]vo.GetQuestionResStudentListResp, 0)
	var partCorrectList = make([]vo.GetQuestionResStudentListResp, 0)
	var allCorrectList = make([]vo.GetQuestionResStudentListResp, 0)
	var awaitGradeList = make([]vo.GetQuestionResStudentListResp, 0)
	//处理数据
	for _, student := range studentResponseInfo {
		student.GradeId = classInfo.GradeID
		student.GradeName = classInfo.GradeName
		if student.Score == 0 && student.TeacherCorrect > -1 {
			incorrectList = append(incorrectList, student)
		}
		if student.Score > 0 && student.Score < student.TotalScore && student.TeacherCorrect > -1 {
			partCorrectList = append(partCorrectList, student)
		}
		if student.Score == student.TotalScore && student.TeacherCorrect > -1 {
			allCorrectList = append(allCorrectList, student)
		}
		if student.Submit == 1 && student.TeacherCorrect == -1 {
			awaitGradeList = append(awaitGradeList, student)
		}
	}
	// 结果汇总
	resp = map[string]interface{}{
		"incorrect_list": map[string]interface{}{
			"total": len(incorrectList),
			"list":  incorrectList,
		},
		"part_correct_list": map[string]interface{}{
			"total": len(partCorrectList),
			"list":  partCorrectList,
		},
		"all_correct_list": map[string]interface{}{
			"total": len(allCorrectList),
			"list":  allCorrectList,
		},
		"await_grade_list": map[string]interface{}{
			"total": len(awaitGradeList),
			"list":  awaitGradeList,
		},
	}
	return
}

// ResponseOfDetail
//
//	@Description: 题目的作答详情
//	@receiver tc
//	@param ctx
//	@param req
func (tc *TaskCenter) ResponseOfDetail(ctx context.Context, req dto.ResponseOfDetailReq) (resp interface{}, err error) {

	var studentResponseInfo = make([]vo.ResponseOfQuestion, 0)
	err = global.DB.WithContext(ctx).Model(sync_model.StudentTopicEntity{}).
		Select(`
			student_id,
			student_name,
			topic_id as question_id,
			(CASE WHEN score > -1 THEN score ELSE 0 END) / total_score as score_rate,
			response
		`).Where("task_id = ? AND class_id = ? AND topic_id = ? AND topic_type > 0 AND retrain = 0", req.TaskId, req.ClassId, req.QuestionId).
		Group("student_id").Order("teacher_correct DESC,score_rate DESC").Scan(&studentResponseInfo).Error
	if err != nil {
		return
	}
	// 获取班级所在的年级
	var classInfo sync_model.TaskInfoEntity
	err = global.DB.WithContext(ctx).Model(sync_model.TaskInfoEntity{}).Select("grade_id,grade_name").
		Where("task_id = ? AND class_id = ? ", req.TaskId, req.ClassId).First(&classInfo).Error
	if err != nil {
		return
	}

	// 获取子题目的作答情况
	var childrenQuestions = make([]vo.ChildrenQuestionStruct, 0)
	var childrenQuesMap = map[int64][]vo.ChildrenQuestionStruct{}
	err = global.DB.WithContext(ctx).Model(sync_model.ChildrenTopicEntity{}).
		Where("task_id = ? AND class_id = ? AND topic_id = ? AND retrain = 0", req.TaskId, req.ClassId, req.QuestionId).
		Group("student_id").Scan(&childrenQuestions).Error
	if err != nil {
		return
	}
	if len(childrenQuestions) > 0 {
		for _, child := range childrenQuestions {
			childrenQuesMap[child.StudentId] = append(childrenQuesMap[child.StudentId], child)
		}
	}
	for key, q := range studentResponseInfo {
		if child, ok := childrenQuesMap[q.StudentId]; ok {
			studentResponseInfo[key].ChildrenResponse = &child
		} else {
			studentResponseInfo[key].ChildrenResponse = nil
		}
		studentResponseInfo[key].GradeId = classInfo.GradeID
		studentResponseInfo[key].GradeName = classInfo.GradeName
	}
	resp = studentResponseInfo
	return
}

// GradeOfDetail
//
//	@Description: 成绩详情
//	@receiver tc
//	@param ctx
//	@param req
//	@return resp
//	@return err
func (tc *TaskCenter) GradeOfDetail(ctx context.Context, req dto.GradeOfDetailReq) (resp interface{}, err error) {

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(4)

	var globalErr error
	var once sync.Once

	var submitList = make([]vo.StudentList, 0)
	var unSubmitList = make([]vo.StudentList, 0)
	var studentInfo = make([]vo.StudentInfoStruct, 0)
	var questionInfo = make([]vo.QuestionInfoStruct, 0)
	resultChan := make(chan map[int64]vo.OrderQuesMap, 1)
	var QuestionIndexMap = map[int64]vo.OrderQuesMap{}

	handleError := func(e error) {
		if e != nil {
			once.Do(func() {
				globalErr = e
				cancel() // 取消所有其他协程的执行
			})
		}
	}

	// 协程0：获取任务下的所有题
	go func() {
		defer wg.Done()
		select {
		case <-ctx.Done():
			return
		default:
			db := global.DB.WithContext(ctx).Model(sync_model.StudentTopicEntity{}).
				Select(`
					total_score,
					score,
					student_id,
					topic_id as question_id	
				`)
			db.Where("task_id = ? AND class_id = ? AND topic_type > 0 AND retrain = 0", req.TaskId, req.ClassId)

			err = db.Group("topic_id").Order("id DESC").Scan(&questionInfo).Error
			if err != nil {
				handleError(err)
				return
			}
			// 处理题目顺序
			for index, q := range questionInfo {
				QuestionIndexMap[q.QuestionId] = vo.OrderQuesMap{
					Index:        int64(index),
					QuestionInfo: q,
				}
			}
			resultChan <- QuestionIndexMap
		}
	}()

	// 协程1：获取当前任务下的学生信息
	go func() {
		defer wg.Done()
		select {
		case <-ctx.Done():
			return
		default:
			db := global.DB.WithContext(ctx).Table("student_topic").
				Select(`
					submit,
					student_id,
					student_name,
					teacher_correct,
					teacher_id,
					teacher_name,
					submit_time,
					SUM(CASE WHEN score > 0 THEN score ELSE 0 END) / SUM(total_score)  AS score_rate
				`).
				Where("task_id = ? AND class_id = ? AND topic_type > 0 AND retrain = 0", req.TaskId, req.ClassId)

			if req.StudentName != "" {
				db.Where("student_name LIKE ?", "%"+req.StudentName+"%")
			}

			if req.QuestionType != 0 {
				db.Where("question_classification = ?", req.QuestionType)
			}
			db.Group("student_id")
			if req.LowRate > 0 {
				db.Having("score_rate >= ?", req.LowRate/100)
			}
			if req.HighRate > 0 {
				db.Having("score_rate <= ?", req.HighRate/100)
			}
			err = db.Order("teacher_correct DESC,score_rate DESC").Scan(&studentInfo).Error
			if err != nil {
				handleError(err)
				return
			}
			QuestionIndexMapChan := <-resultChan
			// 使用协程处理每个学生的错误题目查询
			var innerWg sync.WaitGroup
			innerWg.Add(len(studentInfo))

			for key, s := range studentInfo {
				go func(key int, s vo.StudentInfoStruct) {
					defer innerWg.Done()
					select {
					case <-ctx.Done():
						return
					default:
						var wrongQuestion = make([]vo.QuestionInfoStruct, 0)
						err := global.DB.WithContext(ctx).Model(sync_model.StudentTopicEntity{}).
							Select(`
								student_id,
								topic_id as question_id
							`).
							Where("task_id = ? AND class_id = ? AND topic_type > 0 AND retrain = 0", req.TaskId, req.ClassId).
							Where("student_id = ? AND teacher_correct >= 0 AND score < total_score", s.StudentId).
							Group("topic_id").
							Scan(&wrongQuestion).Error
						if err != nil {
							handleError(err)
							return
						}

						var stuWrongQuestion = make([]vo.OrderQuesMap, 0)
						if len(wrongQuestion) > 0 {
							for _, w := range wrongQuestion {
								stuWrongQuestion = append(stuWrongQuestion, QuestionIndexMapChan[w.QuestionId])
							}
							studentInfo[key].WrongQuestion = stuWrongQuestion
						}
					}
				}(key, s)
			}
			innerWg.Wait()
		}
	}()

	// 协程2：查已提交学生列表
	go func() {
		defer wg.Done()
		select {
		case <-ctx.Done():
			return
		default:
			err := global.DB.WithContext(ctx).Table("student_topic").
				Select(`
					student_id,
					SUM(CASE WHEN teacher_correct = -1 THEN 1 ELSE 0 END) as un_grade_count,
					student_name
				`).
				Where("task_id = ? AND class_id = ? AND topic_type > 0 AND submit = 1 AND retrain = 0", req.TaskId, req.ClassId).
				Group("student_id").Order("id DESC").Scan(&submitList).Error
			if err != nil {
				handleError(err)
				return
			}
		}
	}()

	// 协程3：查未提交学生列表
	go func() {
		defer wg.Done()
		select {
		case <-ctx.Done():
			return
		default:
			err := global.DB.WithContext(ctx).Table("student_topic").
				Select(`
					student_id,
					student_name
				`).
				Where("task_id = ? AND class_id = ? AND topic_type > 0 AND submit = 0 AND retrain = 0", req.TaskId, req.ClassId).
				Group("student_id").Order("id DESC").Scan(&unSubmitList).Error
			if err != nil {
				handleError(err)
				return
			}
		}
	}()

	wg.Wait()

	// 如果有错误，直接返回
	if globalErr != nil {
		return nil, globalErr
	}

	// 结果汇总
	resp = map[string]interface{}{
		"student_info": map[string]interface{}{
			"total": len(studentInfo),
			"list":  studentInfo,
		},
		"submit_list": map[string]interface{}{
			"total": len(submitList),
			"list":  submitList,
		},
		"un_submit_list": map[string]interface{}{
			"total": len(unSubmitList),
			"list":  unSubmitList,
		},
	}
	return
}

// WrongQuestionOfDetail
//
//	@Description: 错题详情
//	@receiver tc
//	@param ctx
//	@param req
//	@return resp
//	@return err
func (tc *TaskCenter) WrongQuestionOfDetail(ctx context.Context, req dto.GradeOfDetailReq) (resp interface{}, err error) {

	//判断错题任务是否开始
	var wrongQuestionTask = sync_model.WrongQuestionTaskEntity{}
	err = global.DB.WithContext(ctx).Where("task_id = ? ", req.TaskId).First(&wrongQuestionTask).Error
	if errors.Is(gorm.ErrRecordNotFound, err) {
		return nil, errors.New("无错题重练信息")

	}
	now := time.Now()
	if wrongQuestionTask.RetrainTime.Unix() > now.Unix() {
		return nil, errors.New("错题重练还未开始")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(4)

	var globalErr error
	var once sync.Once

	var submitList = make([]vo.StudentList, 0)
	var unSubmitList = make([]vo.StudentList, 0)
	var studentInfo = make([]vo.StudentInfoStruct, 0)
	var questionInfo = make([]vo.QuestionInfoStruct, 0)
	resultChan := make(chan map[int64]vo.OrderQuesMap, 1)
	defer close(resultChan)
	var QuestionIndexMap = map[int64]vo.OrderQuesMap{}

	handleError := func(e error) {
		if e != nil {
			once.Do(func() {
				globalErr = e
				cancel() // 取消所有其他协程的执行
			})
		}
	}

	// 协程0：获取任务下的所有题
	go func() {
		defer wg.Done()
		select {
		case <-ctx.Done():
			return
		default:
			db := global.DB.WithContext(ctx).Model(sync_model.StudentTopicEntity{}).
				Select(`
					total_score,
					score,
					student_id,
					topic_id as question_id	
				`)
			db.Where("task_id = ? AND class_id = ? AND topic_type > 0 AND retrain = 0", req.TaskId, req.ClassId)

			err = db.Group("topic_id").Order("id DESC").Scan(&questionInfo).Error
			if err != nil {
				handleError(err)
				return
			}
			// 处理题目顺序
			for index, q := range questionInfo {
				QuestionIndexMap[q.QuestionId] = vo.OrderQuesMap{
					Index:        int64(index),
					QuestionInfo: q,
				}
			}
			resultChan <- QuestionIndexMap
		}
	}()

	// 协程1：获取当前任务下的学生信息
	go func() {
		defer wg.Done()
		select {
		case <-ctx.Done():
			return
		default:
			db := global.DB.WithContext(ctx).Table("student_topic").
				Select(`
					submit,
					student_id,
					student_name,
					teacher_correct,
					submit_time,
					ROUND(SUM(CASE WHEN score > 0 THEN score ELSE 0 END) / SUM(total_score), 3) AS score_rate
				`).
				Where("task_id = ? AND class_id = ? AND topic_type > 0 AND retrain = 1", req.TaskId, req.ClassId)

			if req.StudentName != "" {
				db.Where("student_name LIKE ?", "%"+req.StudentName+"%")
			}

			if req.QuestionType != 0 {
				db.Where("question_classification = ?", req.QuestionType)
			}

			db.Group("student_id")
			if req.LowRate > 0 {
				db.Having("score_rate >= ?", req.LowRate/100)
			}
			if req.HighRate > 0 {
				db.Having("score_rate <= ?", req.HighRate/100)
			}
			err = db.Order("id DESC").Scan(&studentInfo).Error
			if err != nil {
				handleError(err)
				return
			}
			QuestionIndexMapChan := <-resultChan
			if len(QuestionIndexMapChan) == 0 {
				err = fmt.Errorf("无错题信息")
				handleError(err)
				return
			}
			// 使用协程处理每个学生的错误题目查询
			var innerWg sync.WaitGroup
			innerWg.Add(len(studentInfo))

			for key, s := range studentInfo {
				go func(key int, s vo.StudentInfoStruct) {
					defer innerWg.Done()
					select {
					case <-ctx.Done():
						return
					default:
						var wrongQuestion = make([]vo.QuestionInfoStruct, 0)
						err := global.DB.WithContext(ctx).Model(sync_model.StudentTopicEntity{}).
							Select(`
								student_id,
								topic_id as question_id
							`).
							Where("task_id = ? AND class_id = ? AND topic_type > 0 AND retrain = 1", req.TaskId, req.ClassId).
							Where("student_id = ?", s.StudentId).
							Scan(&wrongQuestion).Error
						if err != nil {
							handleError(err)
							return
						}

						var stuWrongQuestion = make([]vo.OrderQuesMap, 0)
						if len(wrongQuestion) > 0 {
							for _, w := range wrongQuestion {
								stuWrongQuestion = append(stuWrongQuestion, QuestionIndexMapChan[w.QuestionId])
							}
							studentInfo[key].WrongQuestion = stuWrongQuestion
						}
					}
				}(key, s)
			}
			innerWg.Wait()
		}
	}()

	// 协程2：查已提交学生列表
	go func() {
		defer wg.Done()
		select {
		case <-ctx.Done():
			return
		default:
			err := global.DB.WithContext(ctx).Table("student_topic").
				Select(`
					student_id,
					SUM(CASE WHEN teacher_correct = -1 THEN 1 ELSE 0 END) as un_grade_count,
					student_name
				`).
				Where("task_id = ? AND class_id = ? AND topic_type > 0 AND submit = 1 AND retrain = 1", req.TaskId, req.ClassId).
				Group("student_id").Order("id DESC").Scan(&submitList).Error
			if err != nil {
				handleError(err)
				return
			}
		}
	}()

	// 协程3：查未提交学生列表
	go func() {
		defer wg.Done()
		select {
		case <-ctx.Done():
			return
		default:
			err := global.DB.WithContext(ctx).Table("student_topic").
				Select(`
					student_id,
					student_name
				`).
				Where("task_id = ? AND class_id = ? AND topic_type > 0 AND submit = 0 AND retrain = 1", req.TaskId, req.ClassId).
				Group("student_id").Order("id DESC").Scan(&unSubmitList).Error
			if err != nil {
				handleError(err)
				return
			}
		}
	}()

	wg.Wait()

	// 如果有错误，直接返回
	if globalErr != nil {
		return nil, globalErr
	}

	// 结果汇总
	resp = map[string]interface{}{
		"student_info": map[string]interface{}{
			"total": len(studentInfo),
			"list":  studentInfo,
		},
		"submit_list": map[string]interface{}{
			"total": len(submitList),
			"list":  submitList,
		},
		"un_submit_list": map[string]interface{}{
			"total": len(unSubmitList),
			"list":  unSubmitList,
		},
		"task_info": wrongQuestionTask,
	}
	return
}

// TaskOfDetail
//
//	@Description: 任务详情
//	@receiver tc
//	@param ctx
//	@param req
//	@return resp
//	@return err
func (tc *TaskCenter) TaskOfDetail(ctx context.Context, req dto.TaskOfDetailReq) (resp interface{}, err error) {
	//查询任务的接收班级
	var taskInfo = make([]sync_model.TaskInfoEntity, 0)
	var taskWithClassInfo vo.TaskInfoStruct
	var classInfo = make([]vo.ClassStruct, 0)
	err = global.DB.WithContext(ctx).Model(sync_model.TaskInfoEntity{}).
		Where("task_id = ?", req.TaskId).Find(&taskInfo).Error
	if err != nil {
		return
	}
	for key, task := range taskInfo {
		//任务的信息获取一次就行
		if key == 0 {
			taskWithClassInfo = vo.TaskInfoStruct{
				TaskId:          task.TaskID,
				TaskName:        task.TaskName,
				TaskType:        task.TaskType,
				ReleaseTime:     task.ReleaseTime,
				Deadline:        task.Deadline,
				TaskDescription: task.TaskDescription,
			}
		}
		classInfo = append(classInfo, vo.ClassStruct{
			Id:        task.ClassID,
			Name:      task.ClassName,
			GradeId:   task.GradeID,
			GradeName: task.GradeName,
		})
	}
	taskWithClassInfo.ClassInfo = classInfo
	//
	// 查看错题重练信息
	var wrongQuestionTask = vo.RetrainStruct{}
	global.DB.WithContext(ctx).Model(sync_model.WrongQuestionTaskEntity{}).Where("task_id = ? and cancel = 0", req.TaskId).First(&wrongQuestionTask)
	if wrongQuestionTask.ID > 0 {
		taskWithClassInfo.RetrainInfo = &wrongQuestionTask
	}

	// 查询此任务下的题目总数
	var totalQuestion int
	// 查询题目信息
	var questionInfo = make([]vo.QuestionStruct, 0)
	db := global.DB.Model(sync_model.StudentTopicEntity{}).
		Select(`
				SUM(CASE WHEN score!=-1 AND teacher_correct > -1 THEN score ELSE 0 END)/SUM(CASE WHEN teacher_correct > -1 THEN total_score ELSE 0 END) as score_rate,
				SUM(CASE WHEN score = 0 AND teacher_correct > -1  THEN 1 ELSE 0 END) AS incorrect,
				SUM(CASE WHEN score > 0 AND teacher_correct > -1 AND score < total_score THEN 1 ELSE 0 END) AS part_correct,
				SUM(CASE WHEN score = total_score AND teacher_correct > -1 THEN 1 ELSE 0 END) AS all_correct,
				topic_id as question_id	
			`)

	db.Where("task_id = ?", req.TaskId)

	if req.ClassId > 0 {
		db.Where("class_id = ?", req.ClassId)
	}
	db.Where(" topic_type > 0 AND retrain = 0")

	err = db.Group("topic_id").Order("id DESC").Scan(&questionInfo).Error
	if err != nil {
		return
	}
	totalQuestion = len(questionInfo)
	taskWithClassInfo.TotalQuestion = int64(totalQuestion)
	if totalQuestion == 0 {
		return
	}
	var questionIds = make([]int64, 0)
	for _, question := range questionInfo {
		questionIds = append(questionIds, question.QuestionId)
	}
	// 获取题目信息
	questionListInfo, err := sendHttp.DreamQuestionBankClient.GetQuestionInfo(ctx, questionIds)
	if err != nil {
		return
	}
	// 组和结果
	var questionListMap = map[int64]types.QuestionList{}
	for _, questionList := range questionListInfo.List {
		questionListMap[questionList.ID] = questionList
	}

	for key, q := range questionInfo {
		questionInfo[key].QuestionDetail = questionListMap[q.QuestionId]
	}
	resp = map[string]interface{}{
		"task_info":     taskWithClassInfo,
		"question_info": questionInfo,
	}
	return
}

// PendingTaskOfDetail
//
//	@Description: 查看待提交任务详情
//	@receiver tc
//	@param ctx
//	@param req
//	@return resp
//	@return err
func (tc *TaskCenter) PendingTaskOfDetail(ctx context.Context, req dto.PendingTaskOfDetailReq) (resp interface{}, err error) {

	var pendingTaskInfo = sync_model.PendingTaskEntity{}
	//var taskWithClassInfo vo.PendingTaskInfoStruct
	//var classInfo = make([]vo.ClassStruct, 0)
	err = global.DB.WithContext(ctx).Model(sync_model.PendingTaskEntity{}).Where("task_id = ? and is_delete = 0", req.TaskID).First(&pendingTaskInfo).Error
	if err != nil {
		return
	}

	var questionListInfo types.QuestionData
	var paramReq interface{}
	if pendingTaskInfo.TaskType == 2 {

		paramQuesReq := dto.SubmitTopicTaskReq{}
		err = json.Unmarshal([]byte(pendingTaskInfo.RequestParam), &paramQuesReq)
		if err != nil {
			return
		}
		paramQuesReq.TaskId = strconv.FormatInt(req.TaskID, 10)
		paramReq = paramQuesReq
		// 处理题目
		var questionIds = make([]int64, 0)
		for _, topic := range paramQuesReq.QuestionInfo {
			questionIds = append(questionIds, topic.TopicId)
		}
		// 获取题目信息
		questionListInfo, err = sendHttp.DreamQuestionBankClient.GetQuestionInfo(ctx, questionIds)
		if err != nil {
			return
		}
	}
	if pendingTaskInfo.TaskType == 1 {
		paramCourseReq := dto.SubmitStudyReq{}
		err = json.Unmarshal([]byte(pendingTaskInfo.RequestParam), &paramCourseReq)
		if err != nil {
			return
		}
		paramCourseReq.TaskId = strconv.FormatInt(req.TaskID, 10)
		paramReq = paramCourseReq
	}

	resp = map[string]interface{}{
		"task_info":     paramReq,
		"question_info": questionListInfo,
	}
	return
}

// GetTaskBaseInfo
//
//	@Description: 获取任务的基础信息(不带题目)
//	@receiver tc
//	@param ctx
//	@param req
//	@return resp
//	@return err
func (tc *TaskCenter) GetTaskBaseInfo(ctx context.Context, req dto.GetTaskBaseInfoReq) (resp interface{}, err error) {

	//查询任务的接收班级
	var taskInfo = make([]sync_model.TaskInfoEntity, 0)
	var taskWithClassInfo vo.TaskInfoStruct
	var classInfo = make([]vo.ClassStruct, 0)
	err = global.DB.WithContext(ctx).Model(sync_model.TaskInfoEntity{}).
		Where("task_id = ?", req.TaskID).Find(&taskInfo).Error
	if err != nil {
		return
	}

	var courseId int64
	err = global.DB.WithContext(ctx).Model(sync_model.TaskResourceEntity{}).Select("course_id").
		Where("task_id = ?", req.TaskID).First(&courseId).Error
	if err != nil {
		return
	}

	for key, task := range taskInfo {
		//任务的信息获取一次就行
		if key == 0 {
			var annex = make([]vo.Annex, 0)
			_ = json.Unmarshal([]byte(task.Annex), &annex)
			taskWithClassInfo = vo.TaskInfoStruct{
				TaskId:          task.TaskID,
				TaskName:        task.TaskName,
				TaskType:        task.TaskType,
				ReleaseTime:     task.ReleaseTime,
				Deadline:        task.Deadline,
				TaskDescription: task.TaskDescription,
				Annex:           annex,
				CourseId:        courseId,
			}
		}
		classInfo = append(classInfo, vo.ClassStruct{
			Id:        task.ClassID,
			Name:      task.ClassName,
			GradeId:   task.GradeID,
			GradeName: task.GradeName,
		})
	}
	taskWithClassInfo.ClassInfo = classInfo
	// 查看错题重练信息
	var wrongQuestionTask = vo.RetrainStruct{}
	global.DB.WithContext(ctx).Model(sync_model.WrongQuestionTaskEntity{}).Where("task_id = ? and cancel =0", req.TaskID).First(&wrongQuestionTask)
	if wrongQuestionTask.ID > 0 {
		taskWithClassInfo.RetrainInfo = &wrongQuestionTask
	}
	resp = taskWithClassInfo
	return
}

/***********************************************END******************************************************************************/

// 老师端批改题目
func (tc *TaskCenter) TeacherCorrectTopicSer(ctx context.Context, req dto.TeacherCorrectTopicReq) error {
	url := global.ServerConfig.MiddleWareTest.BaseUrl + "/service/v1/person/info/teachers"
	params := map[string]string{
		"teacher_ids": gconv.String(req.TeacherId),
	}
	post, err := g.Client().Post(ctx, url, params)
	if err != nil {
		return err
	}
	teacherName := ""

	content, err := gjson.LoadContent(post.ReadAllString())

	array := content.Get("data").Array()

	if len(array) > 0 {
		teacherName = gconv.String(gconv.Map(array[0])["teacher_name"])
	}
	if len(req.ChildrenTopicInfo) == 0 {
		correctUpdate := map[string]interface{}{
			"teacher_correct": req.TeacherCorrect,
			"score":           req.TeacherCorrect,
			"teacher_name":    teacherName,
		}
		query := global.DB.Model(&share.StudentTopic{}).
			Where("topic_id = ? and task_id = ? and student_id = ? ", req.TopicId, req.TaskId, req.StudentId)
		if req.Retrain == 1 {
			err = query.Where("retrain = 1").Updates(correctUpdate).Error
		} else {
			err = query.Where("retrain = 0").Updates(correctUpdate).Error
		}
		if err != nil {
			return err
		}
	} else {
		totalScore := 0
		for _, info := range req.ChildrenTopicInfo {

			totalScore += info.TeacherCorrect
			correctUpdate := map[string]interface{}{
				"teacher_correct": info.TeacherCorrect,
				"score":           info.TeacherCorrect,
				"teacher_name":    teacherName,
			}
			err := global.DB.Model(&share.ChildrenTopic{}).
				Where("topic_id = ? and task_id = ? and student_id = ? and children_topic_id = ?", req.TopicId, req.TaskId, req.StudentId, info.TopicId).
				Updates(correctUpdate).Error
			if err != nil {
				return err
			}
		}
		correctUpdate := map[string]interface{}{
			"score": totalScore,
		}
		//如果是嵌套的题目，主题目只更新分数
		query := global.DB.Model(&share.StudentTopic{}).
			Where("topic_id = ? and task_id = ? and student_id = ? ", req.TopicId, req.TaskId, req.StudentId)
		if req.Retrain == 1 {
			err = query.Where("retrain = 1").Updates(correctUpdate).Error
		} else {
			err = query.Where("retrain = 0").Updates(correctUpdate).Error
		}
		if err != nil {
			return err
		}

	}
	return nil
}

// 判断后缀的方法
func JudgeType(name string) (int, error) {
	var annexType = map[string]int{
		".jpg":  -2,
		".jpeg": -2,
		".png":  -2,
		".bmp":  -2,
		".gif":  -2,
		".doc":  -3,
		".docx": -3,
		".xlsx": -4,
		".xls":  -4,
		".ppt":  -5,
		".pptx": -5,
		".mp3":  -6,
		".mp4":  -7,
		".avi":  -7,
		".mov":  -7,
		".mkv":  -7,
		".txt":  -8,
		".pdf":  -9,
	}
	fileType := gstr.SubStrFromR(name, ".")
	if _, ok := annexType[fileType]; ok {
		return annexType[fileType], nil
	} else {
		return -1, gerror.New("没有匹配到类型")
	}

}

// 得到当前一周的任务信息
func (tc *TaskCenter) GetOneWeekTaskSer(ctx context.Context, req dto.OneWeekTaskReq) ([]map[string]interface{}, error) {
	endTime := gtime.Now()
	if gtime.New(req.EndTime).Before(endTime) {
		endTime = gtime.New(req.EndTime)
	}

	var tasks []map[string]interface{}
	err := global.DB.Raw(`SELECT 
									DATE(release_time) AS date,
									COUNT(DISTINCT task_id) AS count
								FROM 
									student_task
								where 
									student_id = ? and  release_time >= ? and release_time <= ? 
								GROUP BY 
									DATE(release_time)
								ORDER BY 
									date;`, req.StudentId, gtime.New(req.StartTime).Format("Y-m-d H:i:s"), endTime.Format("Y-m-d H:i:s")).Scan(&tasks).Error
	if err != nil {
		return nil, err
	}
	var datas []map[string]interface{}
	if len(tasks) > 0 {
		for _, task := range tasks {
			data := make(map[string]interface{})
			data["date"] = gtime.New(task["date"]).Format("Y-m-d")
			if gconv.Int(task["count"]) > 0 {
				data["tag"] = 1
			} else {
				data["tag"] = 0
			}
			datas = append(datas, data)
		}
	}

	return datas, nil
}

// 发布错题任务
func (tc *TaskCenter) SubmitWrongQuestionSer(ctx context.Context, req dto.WrongTopic) (map[string]interface{}, error) {
	//学生信息看是在中台中取到还是前端直接可以带过来
	var students []map[string]interface{}
	//中台还没好，先拿之前的，好了取消注释
	//for _, info := range req.ClassInfo {
	//	//如果没有分层id拿班级id去取学生信息
	//	if len(info.LayerId) == 0 {
	//		middleUrl := global.ServerConfig.MiddleWare.BaseUrl + "/api/ai/v1/school/class/teaching/student"
	//		param := map[string]interface{}{
	//			"school_id":           req.SchoolId,
	//			"page":                1,
	//			"page_size":           100,
	//			"class_category_code": 1002,
	//			"class_id":            info.ClassId,
	//		}
	//		get, err := g.Client().Get(ctx, middleUrl, param)
	//		if err != nil {
	//			return err
	//		}
	//		content, err := gjson.LoadContent(get.ReadAllString())
	//		responseData := content.Get("data.list").Array()
	//		for _, datum := range responseData {
	//			studentInfo := gconv.Map(gconv.Map(datum)["student_info"])
	//			student := make(map[string]interface{})
	//			student["student_id"] = studentInfo["student_id"]
	//			student["class_id"] = info.ClassId
	//			student["username"] = studentInfo["username"]
	//			student["class_name"] = info.ClassName
	//			students = append(students, student)
	//		}
	//	}
	//}
	//之前的学生信息
	middleUrl := global.ServerConfig.MiddleWare.BaseUrl + "/service/v1/teaching/info/class/students"
	targetUrl := global.ServerConfig.MiddleWareTest.BaseUrl + "/api/ai/v1/school/class/targeted/student"
	for _, info := range req.ClassInfo {
		var responseData []interface{}
		if info.IsTarget {
			param := map[string]interface{}{
				"targeted_class_id": info.ClassId,
				"page":              1,
				"page_size":         100,
			}
			get, err := g.Client().Post(ctx, targetUrl, param)
			if err != nil {
				return nil, err
			}
			content, err := gjson.LoadContent(get.ReadAllString())
			responseData = content.Get("data.list").Array()
		} else {
			param := map[string]interface{}{
				"school_id":           req.SchoolId,
				"page":                1,
				"page_size":           100,
				"class_category_code": 1001,
				"class_id":            info.ClassId,
			}
			get, err := g.Client().Post(ctx, middleUrl, param)
			if err != nil {
				fmt.Println(err)
				return nil, err
			}
			content, err := gjson.LoadContent(get.ReadAllString())
			responseData = content.Get("data").Array()
		}
		for _, datum := range responseData {
			studentInfo := gconv.Map(datum)
			student := make(map[string]interface{})
			student["student_id"] = studentInfo["student_id"]
			student["class_id"] = info.ClassId
			student["student_name"] = studentInfo["student_name"]
			student["class_name"] = gconv.String(gconv.Map(studentInfo["teach_info"])["grade_name"]) + gconv.String(gconv.Map(studentInfo["teach_info"])["class_name"])
			students = append(students, student)
		}
	}
	//处理题目
	url := global.ServerConfig.WrongQuestionUrl + "/v1/wrong/third/personal/wrong/recommend"
	studentIdArr := make([]string, 0)
	for _, i2 := range students {
		studentIdArr = append(studentIdArr, gconv.String(i2["student_id"]))
	}

	param := map[string]interface{}{
		"students":        studentIdArr,
		"subject_id":      req.Discipline,
		"question_count":  req.OriginalIncorrectQuestion.Count,
		"recommend_count": req.SimilarQuestion.Count,
		"start_time":      req.StartTime,
		"end_time":        req.EndTime,
	}

	//loadContent, _ := gjson.LoadContent(param)
	//fmt.Println(loadContent.String())
	//任务处理，这块明天问一下
	post, err := g.Client().Header(g.MapStrStr{
		"Content-Type": "application/json",
	}).Post(ctx, url, param)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	content, err := gjson.LoadContent(post.ReadAllString())
	code := content.Get("code").Int()
	if code == 110325 {
		return nil, gerror.New("该学生暂无错题")
	}
	taskId := gconv.String(gtime.Now().Unix()) + grand.Digits(6)
	//taskId := grand.Digits(11)
	//根据班级创建所有的任务
	for _, info := range req.ClassInfo {
		taskInfo := share.TaskInfo{
			TaskId:             gconv.Int64(taskId),
			TaskName:           req.HomeworkTitle,
			TaskType:           req.TaskType,
			CreateTime:         gtime.New(time.Now()).Time,
			ReleaseTime:        gtime.New(req.CreateTime).Time,
			Deadline:           gtime.New(req.Deadline).Time,
			TaskClassification: req.TaskClassification,
			TaskDescription:    req.HomeworkDescription,
			Discipline:         req.Discipline,
			Later:              1,
			Release:            req.Release,
			TeacherName:        req.TeacherName,
			TeacherId:          req.TeacherId,
			ClassId:            info.ClassId,
			ClassName:          info.ClassName,
			Annex:              gconv.String(req.Annex),
		}
		err := global.DB.Model(&share.TaskInfo{}).Create(taskInfo).Error
		//根据章节去录入题目和资源
		//通过课程id和章节id获得课程下面的模块信息
		if err != nil {
			return nil, err
		}
	}

	resourceId := gconv.String(gtime.Now().Unix()) + grand.Digits(5)

	//根据学生信息，将学生推送
	if len(students) != 0 {
		//处理资源
		var (
			topics         []map[string]interface{}
			childrenTopics []map[string]interface{}
			resources      []map[string]interface{}
		)

		for _, annex := range req.Annex {
			resourcesId := gconv.String(gtime.Now().Unix()) + grand.Digits(5)
			//也会存在好多个资源
			resource := make(map[string]interface{})
			resource["resource_id"] = resourcesId
			resource["task_id"] = taskId
			resource["course_id"] = 0
			resource["chapter_id"] = 0
			resource["resource_url"] = annex.Url
			//通过后缀判断资源名称
			judgeType, err := JudgeType(gconv.String(annex.Name))
			if err != nil {
				return nil, err
			}
			resource["resource_type"] = judgeType
			resource["resource_name"] = annex.Name
			resource["create_time"] = gtime.New(time.Now())
			resources = append(resources, resource)
			//处理资源与题目关系
			topic := make(map[string]interface{})
			topic["task_id"] = taskId
			topic["topic_id"] = resourcesId
			topic["chapter_id"] = 0
			topic["course_id"] = 0
			topic["resource_id"] = resourcesId
			topic["topic_type"] = resource["resource_type"]
			topic["total_score"] = 2
			topic["source"] = 0
			topic["create_time"] = gtime.New(time.Now())
		}
		//生成资源信息
		resource := make(map[string]interface{})
		resource["resource_id"] = resourceId
		resource["task_id"] = taskId
		resource["course_id"] = 0
		resource["chapter_id"] = 0
		resource["resource_url"] = ""
		resource["resource_type"] = 1
		resource["resource_name"] = req.HomeworkTitle
		resource["create_time"] = gtime.New(time.Now())
		resources = append(resources, resource)
		var studentResources []map[string]interface{}
		for _, student := range students {
			for _, m := range resources {
				studentResource := make(map[string]interface{})
				studentResource["student_id"] = student["student_id"]
				studentResource["resource_id"] = m["resource_id"]
				studentResource["task_id"] = taskId
				studentResource["course_id"] = 0
				studentResource["chapter_id"] = 0
				//还不知道附件是什么类型，用1先代替
				studentResource["resource_type"] = m["resource_type"]
				studentResource["resource_url"] = m["resource_url"]
				studentResource["resource_name"] = m["resource_name"]
				studentResource["create_time"] = m["create_time"]
				studentResources = append(studentResources, studentResource)
			}
		}
		if len(studentResources) != 0 {
			err := global.DB.Model(&share.TaskResource{}).Create(studentResources).Error
			if err != nil {
				return nil, err
			}
		}
		wrongRecommend := content.Get("data.wrong_recommend").Array()

		//所有题目的id数组
		originalTopicIds := make([]int, 0)
		similarTopicIds := make([]int, 0)

		for _, datum := range wrongRecommend {
			questionAndRecommend := gconv.SliceMap(gconv.Map(datum)["question_and_recommend"])
			for _, value := range questionAndRecommend {
				//判断原错题的id要不要加入
				if req.OriginalIncorrectQuestion.Tag != 0 {
					originalTopicIds = append(originalTopicIds, gconv.Int(value["question"]))
				}
				for _, id := range gconv.SliceInt(value["recommend"]) {
					similarTopicIds = append(similarTopicIds, id)
				}
			}
		}
		//错题信息
		questions := content.Get("data.questions").Array()
		//只推送错题
		if req.OriginalIncorrectQuestion.Tag == 1 && req.SimilarQuestion.Tag == 0 {
			for _, topicId := range originalTopicIds {
				for _, question := range questions {
					if topicId == gconv.Int(gconv.Map(question)["id"]) {
						topic := make(map[string]interface{})
						topic["task_id"] = taskId
						topic["resource_id"] = resourceId
						topic["chapter_id"] = 0
						topic["course_id"] = 0
						topic["topic_type"] = gconv.Map(question)["type"]
						topic["total_score"] = 2
						topic["compound_question"] = 0
						//先对子题目不做处理
						childrens := gconv.SliceMap(gconv.Map(question)["subproblem"])
						if len(childrens) != 0 {
							topic["compound_question"] = 1
							topic["total_score"] = 2 * len(childrens)
							for _, children := range childrens {
								childrenTopic := make(map[string]interface{})
								childrenTopic["topic_id"] = gconv.Map(question)["id"]
								childrenTopic["children_topic_id"] = children["id"]
								childrenTopic["course_id"] = 0
								childrenTopic["chapter_id"] = 0
								childrenTopic["resource_id"] = resourceId
								childrenTopic["topic_type"] = gconv.Map(question)["type"]
								childrenTopic["source"] = 1
								childrenTopic["total_score"] = 2
								childrenTopic["create_time"] = gtime.New(time.Now())
								childrenTopics = append(childrenTopics, childrenTopic)
							}
						}
						//题目来源这里要处理一下
						topic["source"] = 1
						topic["create_time"] = gtime.New(time.Now())
						topics = append(topics, topic)
						break
					}
				}

			}
		} else if req.OriginalIncorrectQuestion.Tag == 0 && req.SimilarQuestion.Tag == 1 {
			//只推送相似题
			for _, topicId := range similarTopicIds {
				for _, question := range questions {
					if topicId == gconv.Int(gconv.Map(question)["id"]) {
						topic := make(map[string]interface{})
						topic["task_id"] = taskId
						topic["resource_id"] = resourceId
						topic["chapter_id"] = 0
						topic["course_id"] = 0
						topic["topic_type"] = gconv.Map(question)["type"]
						topic["total_score"] = 2
						topic["compound_question"] = 0
						childrens := gconv.SliceMap(gconv.Map(question)["subproblem"])
						if len(childrens) != 0 {
							topic["compound_question"] = 1
							topic["total_score"] = 2 * len(childrens)
							for _, children := range childrens {
								childrenTopic := make(map[string]interface{})
								childrenTopic["topic_id"] = gconv.Map(question)["id"]
								childrenTopic["children_topic_id"] = children["id"]
								childrenTopic["course_id"] = 0
								childrenTopic["chapter_id"] = 0
								childrenTopic["resource_id"] = resourceId
								childrenTopic["topic_type"] = gconv.Map(question)["type"]
								childrenTopic["source"] = 2
								childrenTopic["total_score"] = 2
								childrenTopic["create_time"] = gtime.New(time.Now())
								childrenTopics = append(childrenTopics, childrenTopic)
							}
						}
						//题目来源这里要处理一下
						topic["source"] = 2
						topic["create_time"] = gtime.New(time.Now())
						topics = append(topics, topic)
					}
					break
				}

			}
		} else if req.OriginalIncorrectQuestion.Tag == 1 && req.SimilarQuestion.Tag == 1 {
			//即推送错题，也推送相似提
			for _, topicId := range originalTopicIds {
				for _, question := range questions {
					if topicId == gconv.Int(gconv.Map(question)["id"]) {
						topic := make(map[string]interface{})
						topic["task_id"] = taskId
						topic["resource_id"] = resourceId
						topic["chapter_id"] = 0
						topic["course_id"] = 0
						topic["topic_type"] = gconv.Map(question)["type"]
						topic["total_score"] = 2
						topic["compound_question"] = 0
						childrens := gconv.SliceMap(gconv.Map(question)["subproblem"])
						if len(childrens) != 0 {
							topic["compound_question"] = 1
							topic["total_score"] = 2 * len(childrens)
							for _, children := range childrens {
								childrenTopic := make(map[string]interface{})
								childrenTopic["topic_id"] = gconv.Map(question)["id"]
								childrenTopic["children_topic_id"] = children["id"]
								childrenTopic["course_id"] = 0
								childrenTopic["chapter_id"] = 0
								childrenTopic["resource_id"] = resourceId
								childrenTopic["topic_type"] = gconv.Map(question)["type"]
								childrenTopic["source"] = 1
								childrenTopic["total_score"] = 2
								childrenTopic["create_time"] = gtime.New(time.Now())
								childrenTopics = append(childrenTopics, childrenTopic)
							}
						}
						//题目来源这里要处理一下
						topic["source"] = 1
						topic["create_time"] = gtime.New(time.Now())
						topics = append(topics, topic)
					}
					break
				}

			}
			for _, topicId := range similarTopicIds {
				for _, question := range questions {
					if topicId == gconv.Int(gconv.Map(question)["id"]) {
						topic := make(map[string]interface{})
						topic["task_id"] = taskId
						topic["resource_id"] = resourceId
						topic["chapter_id"] = 0
						topic["topic_type"] = gconv.Map(question)["type"]
						topic["total_score"] = 2
						topic["compound_question"] = 0
						childrens := gconv.SliceMap(gconv.Map(question)["subproblem"])
						if len(childrens) != 0 {
							topic["compound_question"] = 1
							topic["total_score"] = 2 * len(childrens)
							for _, children := range childrens {
								childrenTopic := make(map[string]interface{})
								childrenTopic["topic_id"] = gconv.Map(question)["id"]
								childrenTopic["children_topic_id"] = children["id"]
								childrenTopic["course_id"] = 0
								childrenTopic["chapter_id"] = 0
								childrenTopic["resource_id"] = resourceId
								childrenTopic["topic_type"] = gconv.Map(question)["type"]
								childrenTopic["source"] = 2
								childrenTopic["total_score"] = 2
								childrenTopic["create_time"] = gtime.New(time.Now())
								childrenTopics = append(childrenTopics, childrenTopic)
							}
						}

						//题目来源这里要处理一下
						topic["source"] = 2
						topic["create_time"] = gtime.New(time.Now())
						topics = append(topics, topic)
					}
					break
				}
			}
		}

		if len(topics) != 0 {
			//对题目做处理
			var studentTopics []map[string]interface{}
			for _, student := range students {
				for _, topic := range topics {
					studentTopic := make(map[string]interface{})
					studentTopic["student_id"] = student["student_id"]
					studentTopic["student_name"] = student["student_name"]
					studentTopic["class_id"] = student["class_id"]
					studentTopic["topic_id"] = topic["topic_id"]
					studentTopic["task_id"] = taskId
					studentTopic["course_id"] = topic["course_id"]
					studentTopic["resource_id"] = topic["resource_id"]
					studentTopic["chapter_id"] = topic["chapter_id"]
					studentTopic["teacher_id"] = req.TeacherId
					studentTopic["topic_type"] = topic["topic_type"]
					studentTopic["compound_question"] = topic["compound_question"]
					studentTopic["total_score"] = topic["total_score"]
					studentTopic["class_name"] = student["class_name"]
					studentTopic["source"] = topic["source"]
					studentTopic["create_time"] = gtime.New(time.Now())
					studentTopics = append(studentTopics, studentTopic)
				}

			}
			err = global.DB.Model(&share.StudentTopic{}).Create(studentTopics).Error
			if err != nil {
				return nil, err
			}
		}
		if len(childrenTopics) != 0 {
			//对子题目做处理
			var childrenTopic []map[string]interface{}
			for _, student := range students {
				for _, topic := range childrenTopics {
					children := make(map[string]interface{})
					children["student_id"] = student["student_id"]
					children["student_name"] = student["student_name"]
					children["class_id"] = student["class_id"]
					children["topic_id"] = topic["topic_id"]
					children["task_id"] = taskId
					children["course_id"] = topic["course_id"]
					children["resource_id"] = topic["resource_id"]
					children["chapter_id"] = topic["chapter_id"]
					children["children_topic_id"] = topic["children_topic_id"]
					children["teacher_id"] = req.TeacherId
					children["topic_type"] = topic["topic_type"]
					children["total_score"] = topic["total_score"]
					children["class_name"] = student["class_name"]
					children["source"] = topic["source"]
					children["create_time"] = gtime.New(time.Now())
					childrenTopic = append(childrenTopic, children)
				}

			}
			err = global.DB.Model(&share.ChildrenTopic{}).Create(childrenTopic).Error
			if err != nil {
				return nil, err
			}
		}
	} else {
		return nil, gerror.New("当前班级不存在学生")
	}
	data := make(map[string]interface{})
	data["task_id"] = taskId
	return data, nil
}

// 平板端得到资源
func (tc *TaskCenter) PadGetResourceSer(ctx context.Context, req dto.PadGetResource) ([]map[string]interface{}, error) {
	var resource []map[string]interface{}
	err := global.DB.Raw(`SELECT 
    								sr.resource_id as resource_id,
									sr.resource_name as resource_name,
									sr.status as status,
									sr.submit as submit,
									sr.resource_type as resource_type,
									SUM(st.score) AS score,
									SUM(st.total_score) AS total_score,
									SUM(st.completed_at) AS total_completed_at
								FROM
								    student_resource sr
								LEFT JOIN 
									student_topic st ON sr.resource_id = st.resource_id
								WHERE 
									sr.task_id = ? and sr.student_id = ? 
								GROUP BY 
									sr.resource_id,sr.resource_name,sr.status,sr.submit,sr.resource_type;`, req.TaskId, req.StudentId).Scan(&resource).Error
	var datas []map[string]interface{}
	for _, value := range resource {
		data := make(map[string]interface{})
		data["resource_id"] = value["resource_id"]
		data["resource_name"] = value["resource_name"]
		data["status"] = value["status"]
		data["submit"] = value["submit"]
		data["resource_type"] = value["resource_type"]
		accuracy := gconv.Float64(value["score"]) / gconv.Float64(value["total_score"])
		val, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", accuracy), 64)
		data["accuracy"] = val
		data["completed_at"] = value["total_completed_at"]
		datas = append(datas, data)
	}
	if err != nil {
		return nil, err
	}
	return datas, nil
}

// 靶向提升通过状态获取任务列表
func (tc *TaskCenter) GetTaskByStatusSer(ctx context.Context, req dto.GetTaskStatusReq) ([]share.Result, error) {

	var results []share.Result
	// 构建查询
	query := global.DB.Table("student_task st").
		Select(`DISTINCT st.task_id,st.create_time, st.deadline, st.task_status as status, 
    ti.discipline AS subject_id, ti.task_description, ti.task_name, 
    ti.task_type, ti.teacher_id, ti.teacher_name, ti.urge, 
    wqt.id ,
    wqt.push_method, UNIX_TIMESTAMP(wqt.retrain_time) * 1000  AS retrain_time, UNIX_TIMESTAMP(wqt.create_time) * 1000  AS create_time,
    wqt.question_type`).
		Joins("JOIN task_info ti ON st.task_id = ti.task_id and ti.release = 1").
		Joins("JOIN task t ON ti.task_id = t.task_id AND t.is_delete = 0").
		Joins("LEFT JOIN wrong_question_task wqt ON wqt.task_id = st.task_id").
		Where("st.student_id = ? AND st.task_classification = ?", req.StudentId, req.TaskClassification).
		Limit(req.PageSize).
		Offset((req.Page - 1) * req.PageSize).
		Order("ti.urge DESC").
		Order("st.create_time DESC")

	// 处理条件过滤
	if req.SubjectId != -1 {
		query = query.Where("ti.discipline = ?", req.SubjectId)
	}
	if req.TaskType > 0 {
		query = query.Where("ti.task_type = ?", req.TaskType)
	}
	if req.CreateTime != "" && req.EndTime != "" {
		startTime := gtime.New(req.CreateTime).Format("Y-m-d H:i:s")
		endTime := gtime.New(req.EndTime).Format("Y-m-d H:i:s")
		query = query.Where("ti.release_time BETWEEN ? AND ?", startTime, endTime)
	}
	if req.Status != -1 {
		if req.Status == 2 {
			query = query.Where("st.deadline <= ? and st.task_status = 0", gtime.New(time.Now()).Format("Y-m-d H:i:s"))
		} else {
			query = query.Where("st.task_status = ? and st.deadline >= ?", req.Status, gtime.New(time.Now()).Format("Y-m-d H:i:s"))
		}
	}

	// 执行查询
	if err := query.Scan(&results).Error; err != nil {
		return nil, err
	}

	for i := range results {
		results[i].CreateTime = gtime.New(results[i].CreateTime).Format("Y-m-d H:i:s")
		results[i].Deadline = gtime.New(results[i].Deadline).Format("Y-m-d H:i:s")
		if results[i].Status != 1 {
			if gtime.New(results[i].Deadline).Before(gtime.Now()) {
				results[i].Status = 2
			}
		}
		// 检查是否有错题任务
		//if results[i].WrongQuestionTask.ID == 0 {
		//	// 如果没有错题任务，返回空结构体
		//	results[i].WrongQuestionTask = share.WrongQuestionTaskInfo{}
		//}
	}

	return results, nil

}

// 二分查找
func binarySearch(arr []int, target int) bool {
	left, right := 0, len(arr)-1

	for left <= right {
		mid := left + (right-left)/2

		if arr[mid] == target {
			return true
		} else if arr[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return false
}

func (tc *TaskCenter) GetClassComparisonSer(ctx context.Context, req dto.ClassComparisonReq) (interface{}, error) {
	type TaskInfo struct {
		ID        int64  `gorm:"primaryKey"`
		TaskID    int64  `gorm:"column:task_id"`
		ClassID   int64  `gorm:"column:class_id"`
		ClassName string `gorm:"column:class_name"`
	}

	var taskInfos []TaskInfo

	// 查询任务信息
	result := global.DB.Where("task_id = ?", req.TaskID).Find(&taskInfos)
	if result.Error != nil {
		return nil, result.Error
	}

	classAvgScores := make(map[string]float64)
	var mu sync.Mutex
	var wg sync.WaitGroup

	var totalClassAvgScore float64
	var classCount int

	// 遍历每个班级，计算平均得分率
	for _, taskInfo := range taskInfos {
		wg.Add(1)
		go func(taskInfo TaskInfo) {
			defer wg.Done()
			var totalScoreSum int64
			var scoreSum int64

			// 查询学生得分信息
			rows, err := global.DB.Table("student_topic").
				Select("score", "total_score").
				Where("task_id = ? AND class_id = ?", req.TaskID, taskInfo.ClassID).
				Rows()
			if err != nil {
				fmt.Println("Error querying student_topic:", err)
				return
			}
			defer rows.Close()

			for rows.Next() {
				var score, totalScore int64
				if err := rows.Scan(&score, &totalScore); err != nil {
					fmt.Println("Error scanning row:", err)
					return
				}

				if totalScore > 0 {
					totalScoreSum += totalScore
					if score != -1 {
						scoreSum += score
					}
				}
			}

			// 计算平均得分率
			var avgScore float64
			if totalScoreSum > 0 {
				avgScore = float64(scoreSum) / float64(totalScoreSum)
			} else {
				avgScore = 0
			}

			mu.Lock()
			classAvgScores[taskInfo.ClassName] = avgScore
			totalClassAvgScore += avgScore
			classCount++
			mu.Unlock()
		}(taskInfo)
	}

	wg.Wait()

	overallAvgScore := 0.0
	if classCount > 0 {
		overallAvgScore = totalClassAvgScore / float64(classCount)
	}

	resultData := map[string]interface{}{
		"class_avg_scores":  classAvgScores,
		"overall_avg_score": overallAvgScore,
	}

	return resultData, nil
}

func (tc *TaskCenter) GetScoreDistributionSer(ctx context.Context, req dto.ClassComparisonReq) (interface{}, error) {
	// 定义一个结构体用于存放聚合后的学生成绩数据
	type StudentAggregatedScore struct {
		StudentID  int64 `gorm:"column:student_id"`  // 学生ID
		TotalScore int64 `gorm:"column:total_score"` // 每个学生的总得分
		MaxScore   int64 `gorm:"column:max_score"`   // 每个学生所参与题目的总分
	}

	// 定义一个结构体用于返回数据，包含区间和人数
	type ScoreBucket struct {
		Range string `json:"range"`
		Count int    `json:"count"`
	}

	// 创建一个长度为10的切片，用于存放每个区间的人数统计，每个区块初始化为0
	scoreBuckets := make([]int, 10)

	// 从数据库中查询student_topic表，选择student_id、score和total_score列，条件是task_id等于请求中的TaskID，并且按照学生ID进行分组
	rows, err := global.DB.Table("student_topic").
		Select("student_id, SUM(score) as total_score, SUM(total_score) as max_score").
		Where("task_id = ?", req.TaskID).
		Group("student_id").
		Rows()
	if err != nil {
		// 如果查询出错，打印错误并返回nil和错误信息
		fmt.Println("Error querying student_topic:", err)
		return nil, err
	}
	defer rows.Close() // 方法结束时关闭rows以释放资源

	// 遍历查询结果集
	for rows.Next() {
		var studentScore StudentAggregatedScore
		// 将当前行的student_id、total_score和max_score值扫描到变量中
		if err := rows.Scan(&studentScore.StudentID, &studentScore.TotalScore, &studentScore.MaxScore); err != nil {
			// 如果扫描出错，打印错误并返回nil和错误信息
			fmt.Println("Error scanning row:", err)
			return nil, err
		}

		// 只处理最大总分大于0且总得分不等于-1的情况
		if studentScore.MaxScore > 0 && studentScore.TotalScore != -1 {
			// 计算正确率百分比
			correctRate := float64(studentScore.TotalScore) / float64(studentScore.MaxScore) * 100
			// 根据正确率确定其所在的区间
			bucketIndex := int(correctRate) / 10
			// 如果正确率为100%，则应归入最后一个区间（索引9）
			if bucketIndex >= 10 {
				bucketIndex = 9
			}
			//确保bucketIndex在合法范围内
			if bucketIndex < 0 {
				bucketIndex = 0
			} else if bucketIndex >= len(scoreBuckets) {
				bucketIndex = len(scoreBuckets) - 1
			}
			// 将该学生归入相应的区间，区间人数加1
			scoreBuckets[bucketIndex]++
		}
	}

	// 将 scoreBuckets 转换为包含区间信息的结构体切片
	scoreDistribution := make([]ScoreBucket, 10)
	for i := 0; i < 10; i++ {
		lowerBound := i * 10
		upperBound := (i + 1) * 10
		rangeStr := fmt.Sprintf("%d-%d", lowerBound, upperBound)
		if i == 9 {
			rangeStr = "90-100"
		}
		scoreDistribution[i] = ScoreBucket{
			Range: rangeStr,
			Count: scoreBuckets[i],
		}
	}

	// 返回包含各区间人数统计的切片
	return scoreDistribution, nil
}

func (tc *TaskCenter) GetQuestionAverageAccuracySer(ctx context.Context, req dto.ClassComparisonReq) (interface{}, error) {
	var results []struct {
		TopicID         int64   `json:"question_id"`
		AverageAccuracy float64 `json:"average_accuracy"`
		MinId           int64   `json:"min_id"`
	}

	// SQL 查询，确保将 score 为 -1 的情况视为 0，并且 total_score 不为 0 时进行计算
	query := `
		SELECT 
			topic_id,
			AVG(CASE WHEN total_score > 0 THEN CAST(GREATEST(score, 0) AS DECIMAL(5, 2)) / total_score ELSE NULL END) AS average_accuracy,
			MIN(id) as min_id
		FROM student_topic
		WHERE task_id = ?
		GROUP BY topic_id
		HAVING AVG(CASE WHEN total_score > 0 THEN 1 ELSE 0 END) > 0
		ORDER BY min_id DESC;
	`

	err := global.DB.Raw(query, req.TaskID).Scan(&results).Error
	if err != nil {
		return nil, err
	}

	// 检查查询结果是否为空
	if len(results) == 0 {
		return nil, errors.New("no valid data found")
	}

	// 构造结果集，并生成从1开始的 serial_number
	type ResultWithSerialNumber struct {
		SerialNumber    int64   `json:"serial_number"`
		TopicID         int64   `json:"question_id"`
		AverageAccuracy float64 `json:"average_accuracy"`
	}

	var finalResults []ResultWithSerialNumber
	for idx, result := range results {
		finalResults = append(finalResults, ResultWithSerialNumber{
			SerialNumber:    int64(idx + 1), // 从1开始的序列号
			TopicID:         result.TopicID,
			AverageAccuracy: result.AverageAccuracy,
		})
	}

	return finalResults, nil
}

// GetQuestionAverageAccuracyAndRankSer 获取各个题目的总平均正确率，各班的平均正确率及排名
func (tc *TaskCenter) GetQuestionAverageAccuracyAndRankSer(ctx context.Context, req dto.ClassComparisonReq) (interface{}, error) {
	var results []struct {
		TopicID         int64   `json:"question_id"`
		AverageAccuracy float64 `json:"average_accuracy"`
		MinId           int64   `json:"min_id"`
	}

	query := `
		SELECT 
			topic_id,
			AVG(CASE WHEN total_score > 0 THEN CAST(GREATEST(score, 0) AS DECIMAL(5, 2)) / total_score ELSE NULL END) AS average_accuracy,
			MIN(id) as min_id
		FROM student_topic
		WHERE task_id = ?
		GROUP BY topic_id
		HAVING AVG(CASE WHEN total_score > 0 THEN 1 ELSE 0 END) > 0
		ORDER BY min_id DESC;
	`

	err := global.DB.Raw(query, req.TaskID).Scan(&results).Error
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, errors.New("no valid data found")
	}

	var finalResults []vo.ResultWithClassAverage
	var wg sync.WaitGroup
	var mu sync.Mutex
	errorsChan := make(chan error, len(results))

	for idx, result := range results {
		wg.Add(1)
		go func(idx int, result struct {
			TopicID         int64   `json:"question_id"`
			AverageAccuracy float64 `json:"average_accuracy"`
			MinId           int64   `json:"min_id"`
		}) {
			defer wg.Done()

			classAverages, err := tc.getClassAveragesForTopic(ctx, req.TaskID, result.TopicID, result.AverageAccuracy)
			if err != nil {
				errorsChan <- err
				return
			}

			mu.Lock()
			finalResults = append(finalResults, vo.ResultWithClassAverage{
				SerialNumber:    int64(idx + 1),
				TopicID:         result.TopicID,
				AverageAccuracy: result.AverageAccuracy,
				ClassAverages:   classAverages,
			})
			mu.Unlock()
		}(idx, result)
	}

	wg.Wait()
	close(errorsChan)

	if len(errorsChan) > 0 {
		return nil, <-errorsChan
	}

	// 对结果按照 SerialNumber 进行升序排序
	sort.Slice(finalResults, func(i, j int) bool {
		return finalResults[i].SerialNumber < finalResults[j].SerialNumber
	})

	return finalResults, nil
}

// getClassAveragesForTopic 获取每个题目的各班平均正确率及排名
func (tc *TaskCenter) getClassAveragesForTopic(ctx context.Context, taskID int64, topicID int64, overallAverage float64) ([]vo.ClassAverageData, error) {
	var classResults []struct {
		ClassID         int64   `json:"class_id"`
		ClassName       string  `json:"class_name"`
		AverageAccuracy float64 `json:"average_accuracy"`
	}

	classQuery := `
		SELECT 
			class_id,
			class_name,
			AVG(CASE WHEN total_score > 0 THEN CAST(GREATEST(score, 0) AS DECIMAL(5, 2)) / total_score ELSE NULL END) AS average_accuracy
		FROM student_topic
		WHERE task_id = ? AND topic_id = ?
		GROUP BY class_id, class_name;
	`

	err := global.DB.Raw(classQuery, taskID, topicID).Scan(&classResults).Error
	if err != nil {
		return nil, err
	}

	if len(classResults) == 0 {
		return nil, errors.New("no valid class data found")
	}

	// 排名计算
	sort.Slice(classResults, func(i, j int) bool {
		return classResults[i].AverageAccuracy > classResults[j].AverageAccuracy
	})

	var classAverages []vo.ClassAverageData
	for rank, classResult := range classResults {
		classAverages = append(classAverages, vo.ClassAverageData{
			ClassID:         classResult.ClassID,
			ClassName:       classResult.ClassName,
			AverageAccuracy: classResult.AverageAccuracy,
			Rank:            rank + 1,
			IsBelowOverall:  classResult.AverageAccuracy < overallAverage, // 判断是否低于总平均分
		})
	}

	// 按照 class_id 进行升序排序
	sort.Slice(classAverages, func(i, j int) bool {
		return classAverages[i].ClassID < classAverages[j].ClassID
	})

	return classAverages, nil
}

func formatTime(seconds int) string {
	minutes := seconds / 60
	seconds = seconds % 60
	return fmt.Sprintf("%d'%02d\"", minutes, seconds)
}

func (tc *TaskCenter) GetStudentAnswersForTopic(ctx context.Context, req dto.StudentTopicReq) (*vo.StudentAnswersForTopicResponse, error) {
	var studentResults []struct {
		StudentName string `json:"student_name"`
		CompletedAt int    `json:"completed_at"`
		Score       int    `json:"score"`
	}

	query := `
		SELECT 
			student_name,
			completed_at,
			score
		FROM student_topic
		WHERE task_id = ? AND topic_id = ?
	`

	err := global.DB.Raw(query, req.TaskID, req.TopicID).Scan(&studentResults).Error
	if err != nil {
		return nil, err
	}

	response := &vo.StudentAnswersForTopicResponse{
		CorrectStudents:     []vo.StudentAnswerData{},
		HalfCorrectStudents: []vo.StudentAnswerData{},
		WrongStudents:       []vo.StudentAnswerData{},
	}

	for _, studentResult := range studentResults {
		answerData := vo.StudentAnswerData{
			StudentName: studentResult.StudentName,
			CompletedAt: formatTime(studentResult.CompletedAt),
		}
		switch studentResult.Score {
		case 2:
			response.CorrectStudents = append(response.CorrectStudents, answerData)
		case 1:
			response.HalfCorrectStudents = append(response.HalfCorrectStudents, answerData)
		default:
			response.WrongStudents = append(response.WrongStudents, answerData)
		}
	}

	// 设置每个类别的学生数
	response.CorrectStudentCount = len(response.CorrectStudents)
	response.HalfCorrectStudentCount = len(response.HalfCorrectStudents)
	response.WrongStudentCount = len(response.WrongStudents)

	return response, nil
}

func (tc *TaskCenter) CheckIfTaskIsForSingleClass(ctx context.Context, req dto.ClassComparisonReq) (*vo.TaskClassCheckRes, error) {
	var classCount int64

	query := `
        SELECT COUNT(DISTINCT class_id)
        FROM task_info
        WHERE task_id = ?
    `

	err := global.DB.Raw(query, req.TaskID).Count(&classCount).Error
	if err != nil {
		return nil, err
	}

	response := &vo.TaskClassCheckRes{
		IsSingleClass: classCount == 1,
	}

	return response, nil
}

// 判断是否是重练任务
// 根据任务中的重练时间，判断是否到重练时间，到了以后将重练的数据插入到题目表中
func (tc *TaskCenter) IsRetainSer(ctx context.Context, req dto.IsRetainReq) (map[string]interface{}, error) {
	data := make(map[string]interface{})
	data["retrain"] = 0
	data["retrain_time"] = ""
	data["retrain_task"] = 0
	var retrainTime map[string]interface{}
	err := global.DB.Raw(`SELECT 
    			wqt.push_method,
    			wqt.question_type,
				wqt.retrain_time,
				ti.wrong_question_tag
			FROM 
				wrong_question_task wqt
			LEFT JOIN 
				task_info ti ON wqt.task_id = ti.task_id
			WHERE 
				ti.task_id = ? 
				AND ti.teacher_id = ?;`, req.TaskID, req.TeacherId).Scan(&retrainTime).Error
	if err != nil {
		return nil, err
	}
	if gconv.Int(retrainTime["wrong_question_tag"]) == 0 {
		return data, err
	} else {
		data["retrain_time"] = gtime.New(retrainTime["retrain_time"]).Format("Y-m-d H:i:s")
		data["retrain_task"] = 1
	}
	if gtime.New(retrainTime["retrain_time"]).After(gtime.Now()) {
		data["retrain"] = 0
		return data, err
	}
	//如果到时间了，还要判断重练的任务是否已经存在
	var count int64
	err = global.DB.Raw(`SELECT 
            COUNT(*) 
        FROM 
            student_topic
        WHERE 
            task_id = ? AND retrain = 1;`, req.TaskID).Scan(&count).Error
	if err != nil {
		return nil, err
	}
	//插入学生的信息
	if count == 0 {
		//找出是共性错题还是个性错题
		//个性错题
		var results []share.StudentTopic
		if gconv.Int(retrainTime["push_method"]) == 1 {
			query := global.DB.Table("student_topic").
				Select(`*`).
				Where(`total_score > score and task_id = ? and topic_type >0 and submit = 1`, req.TaskID)
			//还要判断是主观题还是客观题
			if gconv.Int(retrainTime["question_type"]) != 0 {
				query.Where("question_classification = ?", gconv.Int(retrainTime["question_type"]))
			}
			//找出每个学生做错的题目，然后插入
			err = query.Scan(&results).Error
			if err != nil {
				return nil, err
			}

		} else { //共性错题
			//找出提交了以后得分率低于百分之六十的
			err = global.DB.Table("student_topic").Select(`*`).
				Where(`topic_type > 0 and task_id = ? and submit = 1 and topic_id in (SELECT topic_id FROM student_topic WHERE task_id = ? GROUP BY topic_id HAVING (SUM(score) / SUM(total_score)) < 0.6)`, req.TaskID, req.TaskID).
				Scan(&results).Error
		}

		var studentTopics []share.StudentTopic
		for _, result := range results {
			studentTopic := share.StudentTopic{
				StudentId:              result.StudentId,
				TopicId:                result.TopicId,
				TaskId:                 result.TaskId,
				CourseId:               result.CourseId,
				ResourceId:             result.ResourceId,
				TopicType:              result.TopicType,
				ClassName:              result.ClassName,
				StudentName:            result.StudentName,
				Score:                  -1,
				TeacherCorrect:         -1,
				TotalScore:             result.TotalScore,
				ChapterId:              result.ChapterId,
				CreateTime:             gtime.Now().Time,
				QuestionClassification: result.QuestionClassification,
				ClassId:                result.ClassId,
				TeacherId:              result.TeacherId,
				Source:                 result.Source,
				TeacherName:            result.TeacherName,
				Retrain:                1,
			}

			studentTopics = append(studentTopics, studentTopic)
		}
		if len(studentTopics) != 0 {
			err = global.DB.Model(&share.StudentTopic{}).Create(&studentTopics).Error
		}
		//找出所有的子题目，然后将子题目的错题也要重新插入
		// 获取主题的所有子题
		var childResults []share.ChildrenTopic
		if len(results) > 0 {
			var topicIDs []int64
			for _, result := range results {
				topicIDs = append(topicIDs, result.TopicId)
			}

			err = global.DB.Table("children_topic").
				Select("*").
				Where("topic_id IN (?)", topicIDs).
				Scan(&childResults).Error
			if err != nil {
				return nil, err
			}
		}
		var childrenTopics []share.ChildrenTopic
		for _, result := range childResults {
			childrenTopic := share.ChildrenTopic{
				StudentId:      result.StudentId,
				TopicId:        result.TopicId,
				TaskId:         result.TaskId,
				CourseId:       result.CourseId,
				ResourceId:     result.ResourceId,
				TopicType:      result.TopicType,
				ClassName:      result.ClassName,
				StudentName:    result.StudentName,
				Score:          -1,
				TeacherCorrect: -1,
				TotalScore:     result.TotalScore,
				ChapterId:      result.ChapterId,
				CreateTime:     gtime.Now().Time,
				ClassId:        result.ClassId,
				TeacherId:      result.TeacherId,
				Source:         result.Source,
				Retrain:        1,
			}
			childrenTopics = append(childrenTopics, childrenTopic)
		}
		if len(childrenTopics) != 0 {
			err = global.DB.Model(&share.ChildrenTopic{}).Create(&childrenTopics).Error
		}
		if err != nil {
			return nil, err
		}

	}
	data["retrain"] = 1
	return data, err
}

// 学习报告
func (tc *TaskCenter) StudyReportSer(ctx context.Context, req dto.StudyReportReq) (map[string]interface{}, error) {

	var results []map[string]interface{}
	//获得知识点信息
	err := global.DB.Raw(`  SELECT 
            k.knowledge_name,
            (SUM(s.score) / SUM(s.total_score)) * 100 AS score_rate
        FROM 
            knowledge_question k
        JOIN 
            student_topic s ON k.question_id = s.topic_id
        WHERE 
            s.task_id = ? and s.student_id = ? and s.topic_type >=0
        GROUP BY 
            k.knowledge_id, k.knowledge_name;				
		`, req.TaskId, req.StudentId).Scan(&results).Error
	if err != nil {
		return nil, err
	}
	//返回结果
	data := make(map[string]interface{})
	var knowledges []map[string]interface{}
	for _, result := range results {
		knowledge := make(map[string]interface{})
		knowledge["name"] = result["knowledge_name"]
		knowledge["score_rate"] = result["score_rate"]
		knowledges = append(knowledges, knowledge)
	}

	var questionInfo []map[string]interface{}
	err = global.DB.Raw(`select topic_id,score,total_score,complete_at from student_topic where task_id = ? and student_id = ? and topic_type > 0 order by id desc `, req.TaskId, req.StudentId).
		Scan(&questionInfo).Error
	if err != nil {
		return nil, err
	}
	topicArr := make([]int, 0)
	for _, value := range questionInfo {
		topicArr = append(topicArr, gconv.Int(value["topic_id"]))
	}
	//查找视频
	videoUrl := "v1/question/videos/summary"
	params := map[string]interface{}{
		"question_ids": topicArr,
		"area_id":      req.AreaId,
		"school_id":    req.SchoolId,
		"user": map[string]interface{}{
			"id":   req.StudentId,
			"name": req.StudentName,
		},
	}
	post, err := g.Client().Post(ctx, videoUrl, params)
	content, err := gjson.DecodeToJson(post.ReadAllString())
	if err != nil {
		return nil, err
	}
	//获取题目视频的结构体
	type getVideoStruct struct {
		Data []struct {
			QuestionId      int `json:"question_id"`
			PublicBindVideo struct {
				Id  int    `json:"id"`
				Url string `json:"url"`
			} `json:"public_bind_video"`
		} `json:"data"`
	}
	getVideo := new(getVideoStruct)
	err = content.Scan(getVideo)
	questionVideo := make(map[int]string)
	for _, videoInfo := range getVideo.Data {
		questionVideo[videoInfo.QuestionId] = videoInfo.PublicBindVideo.Url
	}
	var answers []map[string]interface{}
	totalTime := 0
	rightCount := 0
	score := 0
	totalScore := 0
	//对题目进行处理
	for _, question := range questionInfo {
		answer := make(map[string]interface{})
		if gconv.Int(question["score"]) == gconv.Int(question["total_score"]) {
			rightCount++
			answer["status"] = 2
		} else if gconv.Int(question["score"]) == 0 {
			answer["status"] = 0
		} else {
			answer["status"] = 1
		}
		answer["url"] = questionVideo[gconv.Int(question["topic_id"])]
		answers = append(answers, answer)
		totalTime += gconv.Int(question["complete_at"])
		score += gconv.Int(question["score"])
		totalScore += gconv.Int(question["total_score"])
	}
	data["question_status"] = answers       //答题情况
	data["total_count"] = len(questionInfo) //总数量
	data["right_count"] = rightCount
	data["total_time"] = totalTime
	data["knowledge"] = knowledges //知识点
	accuracy := gconv.Float64(score) / gconv.Float64(totalScore)
	value, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", accuracy), 64)
	data["right_rate"] = value
	return data, err
}

// GetKnowledgeAverageAccuracyAndRankSer 获取知识点的总平均正确率，各班的平均正确率及排名
func (tc *TaskCenter) GetKnowledgeAverageAccuracyAndRankSer(ctx context.Context, req dto.ClassComparisonReq) (interface{}, error) {
	var topicIDs []int64

	// Step 1: 获取指定任务ID下的所有题目ID
	topicQuery := `
		SELECT DISTINCT topic_id 
		FROM student_topic 
		WHERE task_id = ?;
	`
	err := global.DB.Raw(topicQuery, req.TaskID).Pluck("topic_id", &topicIDs).Error
	if err != nil {
		return nil, err
	}

	if len(topicIDs) == 0 {
		return nil, errors.New("no topics found for the given task ID")
	}

	// Step 2: 获取这些题目关联的知识点
	var knowledgeResults []struct {
		KnowledgeID   int64  `json:"knowledge_id"`
		KnowledgeName string `json:"knowledge_name"`
		TopicID       int64  `json:"topic_id"`
	}
	knowledgeQuery := `
		SELECT 
			DISTINCT k.knowledge_id,
			k.knowledge_name,
			k.question_id AS topic_id
		FROM knowledge_question k
		WHERE k.task_id = ? AND k.question_id IN (?);
	`
	err = global.DB.Raw(knowledgeQuery, req.TaskID, topicIDs).Scan(&knowledgeResults).Error
	if err != nil {
		return nil, err
	}

	if len(knowledgeResults) == 0 {
		return nil, errors.New("no knowledge points found for the topics")
	}

	// Step 3: 获取每个题目的平均正确率及排序序号
	questionAccuracies, err := tc.GetQuestionAverageAccuracy(ctx, req.TaskID)
	if err != nil {
		return nil, err
	}

	// Step 4: 按照知识点进行分组
	knowledgeMap := make(map[int64]map[int64]string)
	for _, kr := range knowledgeResults {
		if knowledgeMap[kr.KnowledgeID] == nil {
			knowledgeMap[kr.KnowledgeID] = make(map[int64]string)
		}
		knowledgeMap[kr.KnowledgeID][kr.TopicID] = kr.KnowledgeName
	}

	var finalResults []vo.KnowledgeResult
	var wg sync.WaitGroup
	var mu sync.Mutex
	errorsChan := make(chan error, len(knowledgeMap))

	for knowledgeID, topics := range knowledgeMap {
		wg.Add(1)
		go func(knowledgeID int64, topics map[int64]string) {
			defer wg.Done()

			var topicIDs []int64
			for topicID := range topics {
				topicIDs = append(topicIDs, topicID)
			}

			// Step 5: 计算知识点的总平均正确率
			overallAverage, err := tc.calculateOverallAverageAccuracy(ctx, topicIDs)
			if err != nil {
				errorsChan <- err
				return
			}

			// Step 6: 获取每个知识点在各个班级的平均正确率及排名
			classAverages, err := tc.getClassAveragesForKnowledge(ctx, req.TaskID, topicIDs, overallAverage)
			if err != nil {
				errorsChan <- err
				return
			}

			// Step 7: 获取题目的序号列表
			var serialNumbers []int64
			for _, q := range questionAccuracies {
				if _, exists := topics[q.TopicID]; exists {
					serialNumbers = append(serialNumbers, q.SerialNumber)
				}
			}

			mu.Lock()
			finalResults = append(finalResults, vo.KnowledgeResult{
				KnowledgeID:     knowledgeID,
				KnowledgeName:   topics[topicIDs[0]],
				TopicIDs:        topicIDs,
				AverageAccuracy: overallAverage,
				ClassAverages:   classAverages,
				SerialNumbers:   serialNumbers,
			})
			mu.Unlock()
		}(knowledgeID, topics)
	}

	wg.Wait()
	close(errorsChan)

	if len(errorsChan) > 0 {
		return nil, <-errorsChan
	}

	// 对结果按照 KnowledgeID 进行升序排序
	sort.Slice(finalResults, func(i, j int) bool {
		return finalResults[i].KnowledgeID < finalResults[j].KnowledgeID
	})

	return finalResults, nil
}

// calculateOverallAverageAccuracy 计算知识点的总平均正确率
func (tc *TaskCenter) calculateOverallAverageAccuracy(ctx context.Context, topicIDs []int64) (float64, error) {
	var result struct {
		AverageAccuracy float64 `json:"average_accuracy"`
	}
	query := `
		SELECT 
			AVG(CASE WHEN total_score > 0 THEN CAST(GREATEST(score, 0) AS DECIMAL(5, 2)) / total_score ELSE NULL END) AS average_accuracy
		FROM student_topic
		WHERE topic_id IN (?);
	`
	err := global.DB.Raw(query, topicIDs).Scan(&result).Error
	if err != nil {
		return 0, err
	}
	return result.AverageAccuracy, nil
}

// getClassAveragesForKnowledge 获取每个知识点在各个班级的平均正确率及排名
func (tc *TaskCenter) getClassAveragesForKnowledge(ctx context.Context, taskID int64, topicIDs []int64, overallAverage float64) ([]vo.ClassAverageData, error) {
	var classResults []struct {
		ClassID         int64   `json:"class_id"`
		ClassName       string  `json:"class_name"`
		AverageAccuracy float64 `json:"average_accuracy"`
	}

	classQuery := `
		SELECT 
			class_id,
			class_name,
			AVG(CASE WHEN total_score > 0 THEN CAST(GREATEST(score, 0) AS DECIMAL(5, 2)) / total_score ELSE NULL END) AS average_accuracy
		FROM student_topic
		WHERE task_id = ? AND topic_id IN (?)
		GROUP BY class_id, class_name;
	`
	err := global.DB.Raw(classQuery, taskID, topicIDs).Scan(&classResults).Error
	if err != nil {
		return nil, err
	}

	if len(classResults) == 0 {
		return nil, errors.New("no valid class data found")
	}

	// 排名计算
	sort.Slice(classResults, func(i, j int) bool {
		return classResults[i].AverageAccuracy > classResults[j].AverageAccuracy
	})

	var classAverages []vo.ClassAverageData
	for rank, classResult := range classResults {
		classAverages = append(classAverages, vo.ClassAverageData{
			ClassID:         classResult.ClassID,
			ClassName:       classResult.ClassName,
			AverageAccuracy: classResult.AverageAccuracy,
			Rank:            rank + 1,
			IsBelowOverall:  classResult.AverageAccuracy < overallAverage, // 判断是否低于总平均分
		})
	}

	// 按照 class_id 进行升序排序
	sort.Slice(classAverages, func(i, j int) bool {
		return classAverages[i].ClassID < classAverages[j].ClassID
	})

	return classAverages, nil
}

// GetQuestionAverageAccuracy 获取题目的平均正确率及序号
func (tc *TaskCenter) GetQuestionAverageAccuracy(ctx context.Context, taskID int64) ([]vo.ResultWithSerialNumber, error) {
	var results []struct {
		TopicID         int64   `json:"question_id"`
		AverageAccuracy float64 `json:"average_accuracy"`
		MinId           int64   `json:"min_id"`
	}

	// SQL 查询，确保将 score 为 -1 的情况视为 0，并且 total_score 不为 0 时进行计算
	query := `
		SELECT 
			topic_id,
			AVG(CASE WHEN total_score > 0 THEN CAST(GREATEST(score, 0) AS DECIMAL(5, 2)) / total_score ELSE NULL END) AS average_accuracy,
			MIN(id) as min_id
		FROM student_topic
		WHERE task_id = ?
		GROUP BY topic_id
		HAVING AVG(CASE WHEN total_score > 0 THEN 1 ELSE 0 END) > 0
		ORDER BY min_id DESC;
	`

	err := global.DB.Raw(query, taskID).Scan(&results).Error
	if err != nil {
		return nil, err
	}
	// 检查查询结果是否为空
	if len(results) == 0 {
		return nil, errors.New("no valid data found")
	}

	// 构造结果集，并生成从1开始的 serial_number
	var finalResults []vo.ResultWithSerialNumber
	for idx, result := range results {
		finalResults = append(finalResults, vo.ResultWithSerialNumber{
			SerialNumber:    int64(idx + 1), // 从1开始的序列号
			TopicID:         result.TopicID,
			AverageAccuracy: result.AverageAccuracy,
		})
	}

	return finalResults, nil
}

// 重练配置 :更新wrong_question_task中的重练信息
func (tc *TaskCenter) RetrainConfigSer(ctx context.Context, req dto.RetrainConfigReq) error {
	updateData := make(map[string]interface{})
	taskInfoUpdateData := make(map[string]interface{})

	if *req.IsOpen == 0 {
		updateData["cancel"] = 1
		taskInfoUpdateData["wrong_question_tag"] = 0
	} else {
		updateData["cancel"] = 0
		taskInfoUpdateData["wrong_question_tag"] = 1
		if req.PushMethod != 0 {
			updateData["push_method"] = req.PushMethod
		}
		if req.RetrainTime != 0 {
			updateData["retrain_time"] = gtime.New(req.RetrainTime).Time
		}
		if req.QuestionType != nil {
			updateData["question_type"] = *req.QuestionType
		}
	}

	// 检查数据库中是否有这个重练配置
	var existingTask share.WrongQuestionTask
	err := global.DB.Table("wrong_question_task").Where("task_id = ?", req.TaskId).First(&existingTask).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 如果记录不存在，插入新数据
			updateData["task_id"] = req.TaskId                            // 添加task_id到updateData中
			updateData["create_time"] = gtime.Now().Format("Y-m-d H:i:s") // 添加task_id到updateData中
			err = global.DB.Table("wrong_question_task").Create(&updateData).Error
			if err != nil {
				return err
			}
		} else {
			// 处理其他查询错误
			return err
		}
	} else {
		// 如果记录存在，则更新数据
		err = global.DB.Table("wrong_question_task").Where("task_id = ?", req.TaskId).Updates(updateData).Error
		if err != nil {
			return err
		}
	}

	// 更新task_info表
	err = global.DB.Table("task_info").Where("task_id = ?", req.TaskId).Updates(taskInfoUpdateData).Error
	if err != nil {
		return err
	}

	return nil

}

// 处理催交和未完成的任务
func (tc *TaskCenter) DealTaskListSer(ctx context.Context, req dto.DealTaskListReq) ([]share.Result, error) {

	var results []share.Result

	// 构建查询
	query := global.DB.Table("student_task st").
		Select(`DISTINCT ti.task_id,st.create_time, st.deadline, st.task_status as status, 
    ti.discipline AS subject_id, ti.task_description, st.task_id, ti.task_name, 

    ti.task_type, ti.teacher_id, ti.teacher_name, ti.urge, 
    wqt.id , wqt.task_id , 
    wqt.push_method, UNIX_TIMESTAMP(wqt.retrain_time)* 1000  AS retrain_time, UNIX_TIMESTAMP(wqt.create_time)* 1000  AS create_time,
    wqt.question_type`).
		Joins("JOIN task_info ti ON st.task_id = ti.task_id and ti.release = 1").
		Joins("JOIN task t ON ti.task_id = t.task_id AND t.is_delete = 0").
		Joins("LEFT JOIN wrong_question_task wqt ON wqt.task_id = st.task_id").
		Where("st.student_id = ? AND st.task_classification = ?", req.StudentId, req.TaskClassification).
		Order("ti.urge DESC").
		Order("st.create_time DESC")

	// 加入 StartTime 和 EndTime 限制
	if req.StartTime > 0 && req.EndTime > 0 {
		startTime := gtime.New(req.StartTime).Format("Y-m-d H:i:s")
		endTime := gtime.New(req.EndTime).Format("Y-m-d H:i:s")
		query = query.Where("ti.release_time >= ? AND ti.release_time <= ?", startTime, endTime)
	}

	// 加入 Subject 限制
	if req.Subject > 0 {
		query = query.Where("ti.discipline = ?", req.Subject)
	}

	// 执行查询并将结果扫描到结构体切片
	err := query.Scan(&results).Error
	if err != nil {
		return nil, err
	}

	// 格式化数据
	for i := range results {
		results[i].CreateTime = gtime.New(results[i].CreateTime).Format("Y-m-d H:i:s")
		results[i].Deadline = gtime.New(results[i].Deadline).Format("Y-m-d H:i:s")
		if results[i].Status != 1 {
			if gtime.New(results[i].Deadline).Before(gtime.Now()) {
				results[i].Status = 2
			}
		}
		// 检查是否有错题任务
		if results[i].WrongQuestionTask.ID == 0 {
			// 如果没有错题任务，返回空结构体
			results[i].WrongQuestionTask = share.WrongQuestionTaskInfo{}
		}
	}

	return results, nil

}

// 删除任务
func (tc *TaskCenter) DeleteTaskSer(ctx context.Context, req dto.DeleteTaskReq) error {
	updateData := map[string]interface{}{
		"is_delete": 1,
	}
	err := global.DB.Table("task").Where("task_id = ?", req.TaskId).Updates(updateData).Error
	err = global.DB.Table("pending_task").Where("task_id = ?", req.TaskId).Updates(updateData).Error
	err = global.DB.Table("task_info").Where("task_id = ?", req.TaskId).Updates(updateData).Error
	err = global.DB.Table("student_topic").Where("task_id = ?", req.TaskId).Updates(updateData).Error
	err = global.DB.Table("student_task").Where("task_id = ?", req.TaskId).Updates(updateData).Error
	return err
}

// 手机app靶向精准练统计
func (tc *TaskCenter) StatisticsTargetedTaskInformationSer(ctx context.Context, req dto.StatisticsTargetedTaskInformationReq) (res *vo.StatisticsTargetedTaskInformationRes, err error) {
	type dbResult struct {
		Count          int
		CompleteCount  int
		CompletionRate int
	}
	var result dbResult
	//统计靶向精准练，发布的，没有重做的正确率
	err = global.DB.Table("student_task as st").Select("count(*) as count, sum(case when task_status = 1 then 1 else 0 end) as complete_count,ROUND(100.0 * SUM(CASE WHEN st.task_status = 1 THEN 1 ELSE 0 END) / COUNT(*), 0) as completion_rate").
		Where("st.student_id = ? and st.task_classification = 2 and st.subject = ? and st.release_time >= ? and st.deadline <= ?", req.StudentId, req.Subject, gtime.New(req.StartTime).Format("Y-m-d H:i:s"), gtime.New(req.EndTime).Format("Y-m-d H:i:s")).
		Joins("left join task as ta on ta.task_id = ti.task_id and ta.is_delete = 0").Scan(result).Error
	if err != nil {
		return
	}
	res = &vo.StatisticsTargetedTaskInformationRes{
		Count:         result.Count,
		CompleteCount: result.CompleteCount,
		Accuracy:      result.CompletionRate,
	}
	return
}

// 改变发布任务的状态
func (tc *TaskCenter) ChangeTaskStatusSer(ctx context.Context, req dto.ChangeTaskStatusReq) error {
	updateData := map[string]interface{}{
		"release": req.Release,
	}
	err := global.DB.Table("task").Where("task_id = ?", req.TaskId).Updates(updateData).Error
	if err != nil {
		return err
	}
	err = global.DB.Table("task_info").Where("task_id = ?", req.TaskId).Updates(updateData).Error
	if err != nil {
		return err
	}
	return nil
}

// 获得待批改任务
func (tc *TaskCenter) GetPendingTaskSer(ctx context.Context, req dto.GetPendingTaskReq) (map[string]interface{}, error) {
	//查询待批改的所有数量
	queryCount := global.DB.Table("pending_task").Select("count(task_id)")
	queryInfo := global.DB.Table("pending_task").Select("request_param")

	type dbResult struct {
		requestParam string
	}
	var (
		count   int64
		results []map[string]interface{}
	)
	//查询具体信息
	err := queryInfo.Where("task_id = ?", req.TaskId).Scan(&results).Error
	//查询数量
	err = queryCount.Where("task_id = ?", req.TaskId).Count(&count).Error
	if err != nil {
		return nil, err
	}
	var requestParams []dto.TaskCommon
	for _, i2 := range results {
		var requestParam dto.TaskCommon
		fmt.Println(i2)
		err = json.Unmarshal([]byte(gconv.String(i2["request_param"])), &requestParam)
		if err != nil {
			return nil, err
		}
		requestParams = append(requestParams, requestParam)
	}
	data := make(map[string]interface{})
	data["request_param"] = requestParams
	data["count"] = count
	return data, err
}
