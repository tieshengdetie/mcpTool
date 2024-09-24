package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"dreamEbagCommand/common/kafka/kafkaStruct"
	"dreamEbagCommand/common/sendHttp"
	"dreamEbagCommand/global"
	"dreamEbagCommand/model/dream_model"
	"dreamEbagCommand/model/middle_model"
	"dreamEbagCommand/utils"
	"errors"
	"fmt"
	"github.com/goccy/go-json"
	uuid "github.com/satori/go.uuid"
	"gorm.io/gorm"
	"log"
	"regexp"
	"strconv"
	"time"
)

const (
	Insert              = "INSERT"
	Update              = "UPDATE"
	DefaultSchedule     = `[["","","","","","",""],["","","","","","",""],["","","","","","",""],["","","","","","",""],["","","","","","",""],["","","","","","",""],["","","","","","",""]]`
	AdministrativeClass = "class_category|1001" // 行政班级
	AcademicClass       = "class_category|1002" // 教学班级
	TypeSchool          = 1
	TypeClass           = 2
	TypeTeacher         = 3
	TypeStudent         = 4
	PasswordSalt        = "60e0bceb-8ee7-3522-a4fd-1a755fd1582e" //密码加密密钥
	DefaultPassword     = "123456"
	AdminId             = ""
)

var schoolSemMap = map[string]string{
	"semester_type|1001": "0", // 上学期
	"semester_type|1002": "1", // 下学期
}
var classTypeMap = map[string]int{
	AdministrativeClass: 0, // 行政班
	AcademicClass:       1, // 教学班
}

type SyncMiddleDataService struct{}

/**********************************************************START**************************************************************/

// SyncSchool
//
//	@Description: 同步学校(学校只关注更新就好)
//	@receiver s
//	@param ctx
//	@param classByte
//	@return err
func (s *SyncMiddleDataService) SyncSchool(ctx context.Context, classByte []byte) (err error) {
	var schoolEvent = kafkaStruct.SchoolEvent{}
	err = json.Unmarshal(classByte, &schoolEvent)
	if err != nil {
		log.Printf("解析json失败！%s\n", err.Error())
		return
	}
	//学校只更新就行
	if schoolEvent.Type == Update {
		for _, school := range schoolEvent.Data {
			// 验证当前学校在智慧课堂是否存在
			// 判断学校是否存在
			var isSchoolExist bool
			var schoolInfo SchoolMapping
			isSchoolExist, schoolInfo, err = CheckSchoolExist(school.SchoolID)
			if !isSchoolExist {
				fmt.Printf("当前学校Id(%s)在智慧课堂不存在!\n", school.SchoolID)
				continue
			}
			// 更新学校信息
			updateSchool := map[string]interface{}{
				"F_name": school.Name,
			}
			err = global.DreamDB.Model(dream_model.RbSchoolEntity{}).Where("F_id = ?", schoolInfo.FSchoolID).Updates(updateSchool).Error
			if err != nil {
				log.Printf("更新学校信息失败! err:%v \n", err)
			}
		}

	}
	return
}

// SyncClass
//
//	@Description: 同步班级
//	@receiver s
//	@param ctx
//	@param classByte
//	@return err
func (s *SyncMiddleDataService) SyncClass(ctx context.Context, classByte []byte) (err error) {
	var classEvent = kafkaStruct.ClassEvent{}
	err = json.Unmarshal(classByte, &classEvent)
	if err != nil {
		log.Printf("解析json失败！%s\n", err.Error())
		return
	}
	if classEvent.Type == Insert {
		err = InsertClass(ctx, classEvent)
	}
	if classEvent.Type == Update {
		err = UpdateClass(ctx, classEvent)
	}
	if err != nil {
		log.Printf("同步班级处理（%s）事件失败！%s\n", classEvent.Type, err.Error())
		return
	}
	return

}

// InsertClass 插入班级
func InsertClass(ctx context.Context, classEvent kafkaStruct.ClassEvent) (err error) {
	// 先循环一遍获得学校id和班级id
	var schoolIds []string
	var classIds []string
	var gradeIds []string
	var teacherIds []string
	for _, classF := range classEvent.Data {
		if !utils.Contains(schoolIds, classF.SchoolID) {
			schoolIds = append(schoolIds, classF.SchoolID)
		}
		classIds = append(classIds, classF.ClassID)
		if !utils.Contains(gradeIds, classF.GradeID) {
			gradeIds = append(gradeIds, classF.GradeID)
		}
		if !utils.Contains(teacherIds, classF.TeacherID) {
			teacherIds = append(teacherIds, classF.TeacherID)
		}

	}
	// 将中台学校id转换成智慧课堂学校id
	var dreamSchoolIds []string
	var schoolInfoMap map[string]SchoolMapping                         // 智慧课堂学校id和学校映射关系
	var classMappingInfoMap map[string]middle_model.SyncExternalData   // 中台映射表中的classMapping
	var schoolTermMap = map[string]dream_model.RbTermEntity{}          //智慧课堂学期
	var teacherMappingInfoMap map[string]middle_model.SyncExternalData // 中台映射表中的teacherMapping
	// 批量查询学校信息
	schoolInfoMap, dreamSchoolIds, err = CheckSchoolsExist(schoolIds)
	// 先判断学校,学校在智慧课堂不存在,后面的逻辑就不用走了
	if len(dreamSchoolIds) == 0 {
		fmt.Printf("班级数据所对应的学校在智慧课堂还不存在，不能处理！\n")
		return
	}
	if err != nil {
		log.Printf("批量查询学校信息失败！%s\n", err.Error())
		return
	}
	//(从中台映射表中查,如果存在智慧课堂的id,说明是从智慧课堂同步过去的，就不处理了)
	classMappingInfoMap, err = CheckDreamIdFromMiddle(classIds, TypeClass)
	if err != nil {
		log.Printf("批量查询班级信息失败！%s\n", err.Error())
		return
	}
	schoolTermMap, err = GetTermBySchoolIds(dreamSchoolIds)
	if err != nil {
		log.Printf("批量查询学校学期信息失败！%s\n", err.Error())
		return
	}
	// 批量获取中台的年级数据
	var middleGradeMap = map[string]middle_model.SchoolGrade{}
	middleGradeMap, err = GetMiddleGradeByGradeIds(gradeIds)
	if err != nil {
		log.Printf("批量查询中台年级信息失败！%s\n", err.Error())
		return
	}
	// 批量获取智慧课堂的教师id
	teacherMappingInfoMap, err = CheckDreamIdFromMiddle(teacherIds, TypeTeacher)
	if err != nil {
		log.Printf("批量查询教师信息失败！%s\n", err.Error())
		return
	}
	dataLength := len(classEvent.Data)
	var newClassData = make([]dream_model.RbClassesEntity, dataLength)
	var newClassMapping = make([]dream_model.RbDreamMiddleMappingEntity, dataLength)

	// 循环处理数据
	for key, class := range classEvent.Data {
		// 先验证学校是否存在
		schoolInfo, ok := schoolInfoMap[class.SchoolID]
		if !ok {
			fmt.Printf("当前学校Id(%s)在智慧课堂不存在,不能处理该班级(Id:%s,Name:%s)！\n", class.SchoolID, class.ClassID, class.Name)
			continue
		}
		currentTerm, termOk := schoolTermMap[class.SchoolID]
		if !termOk {
			fmt.Printf("当前学校Id(%s)没有学期信息,不能处理该班级(Id:%s,Name:%s)！\n", class.SchoolID, class.ClassID, class.Name)
			continue
		}

		// 判断是否已经存在
		if dreamClass, isOk := classMappingInfoMap[class.ClassID]; isOk {
			// 如果班级已经在智慧课堂存在了就不处理,但需要判断是否更新了中台id
			err = CreateMappingByDreamId(dreamClass.ExternalId, TypeClass, class.ClassID, schoolInfo.FSchoolID)
			if err != nil {
				log.Printf("id为 %s 的班级(%s)更新中台id失败: %s", dreamClass.ExternalId, class.Name, err.Error())
				continue
			}
			fmt.Printf("该班级(Id:%s,Name:%s) 在中台映射表中存在智慧课堂的id,直接更新中台id！\n", class.ClassID, class.Name)
			continue
		}
		// 获取学校下的年级
		classGrade, gradeOk := middleGradeMap[class.GradeID]
		if !gradeOk {
			fmt.Printf("该班级所在年级数据不存在,不能处理该班级(Id:%s,Name:%s)！\n", class.ClassID, class.Name)
			continue
		}
		// 年级id
		grade := ConvertGradeCodeInt(classGrade.GradeCode)
		if grade == 0 {
			fmt.Printf("该班级(Id:%s,Name:%s) 的年级code为空或者不符合小学初中高中的年级格式！\n", class.ClassID, class.Name)
			continue
		}
		classTeacher, teacherOk := teacherMappingInfoMap[class.TeacherID]
		var teacherId string
		if teacherOk {
			teacherId = currentTerm.FFlag + classTeacher.ExternalId
		}
		// 班级名称
		var classIdx string
		var isExistClass dream_model.RbClassesEntity
		classIdx, _ = ParseClassNameToGradeAndIndex(class.Name)
		// 班级名字没有匹配到数字的话,可能是教学班的名字
		var className string
		var classIdxInt int64
		// 如果是从智慧课堂同步过去的,班级名字都是带数字的（也有不带的情况)
		if class.ClassType == AcademicClass {
			classIdxInt = findMax(class.SchoolID) + int64(key) + 1
			className = class.Name
			err = global.DreamDB.Model(dream_model.RbClassesEntity{}).
				Where("schoolId = ? AND gradeId = ? AND name = ? AND islegacy = 0 AND isdel = 0", schoolInfo.FSchoolID, grade, className).First(&isExistClass).Error
		} else {
			classIdxInt, _ = strconv.ParseInt(classIdx, 10, 64)
			className = genClassName(grade, classIdxInt)
			err = global.DreamDB.Model(dream_model.RbClassesEntity{}).
				Where("schoolId = ? AND gradeId = ? AND classIndex = ? AND islegacy = 0 AND isdel = 0", schoolInfo.FSchoolID, grade, classIdxInt).First(&isExistClass).Error

		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Printf("id为 %s 的班级(%s) 查询班级信息失败: %s", class.ClassID, class.Name, err)
			continue
		}
		//如果已经创建了
		if isExistClass.ID != "" {
			fmt.Printf("id为 %s 的班级(%s) 已经存在无需创建！", class.ClassID, class.Name)
			//处理映射表中的数据
			err = CreateMappingByDreamId(isExistClass.ID, TypeClass, class.ClassID, schoolInfo.FSchoolID)
			if err != nil {
				log.Printf("id为 %s 的班级(%s) 维护映射表失败: %s", class.ClassID, class.Name, err.Error())
			}
			continue
		}
		now := GetNow()
		strUuid := genUuid()
		classId := currentTerm.FFlag + strUuid
		// 新增班级
		newClassData = append(newClassData, dream_model.RbClassesEntity{
			ID:         classId,
			SchoolID:   schoolInfo.FSchoolID,
			GradeID:    grade,
			ClassIndex: classIdxInt,
			Name:       className,
			TeacherID:  teacherId,
			// TeacherNum:         sql.NullInt64{Int64: 0, Valid: true},
			TeacherNum: 0,
			// StudentNum:         sql.NullInt64{Int64: 0, Valid: true},
			// 在创建班级时填充学生数量，后续添加学生时不再更新班级学生人数，仅针对中台1.0全量同步
			StudentNum:   0,
			Schedule:     DefaultSchedule,
			CacheMac:     "",
			Created:      now.Unix(),
			Isdel:        0,
			Islegacy:     0,
			IsMiddle:     1,
			MiddleID:     class.ClassID,
			TeachingType: int64(classTypeMap[class.ClassType]),
		})
		newClassMapping = append(newClassMapping, dream_model.RbDreamMiddleMappingEntity{
			DreamID:   strUuid,
			MiddleID:  class.ClassID,
			SchoolID:  schoolInfo.FSchoolID,
			Type:      TypeClass,
			CreatedAt: now,
			UpdatedAt: now,
		})

	}
	tx := global.DreamDB.Begin()
	if len(newClassData) > 0 {
		err = tx.Create(&newClassData).Error
		if err != nil {
			tx.Rollback()
			return
		}
	}
	if len(newClassMapping) > 0 {
		err = tx.Create(&newClassMapping).Error
		if err != nil {
			tx.Rollback()
			return
		}
	}
	tx.Commit()
	return
}

// UpdateClass 更新班级
func UpdateClass(ctx context.Context, classEvent kafkaStruct.ClassEvent) (err error) {
	var newClassData dream_model.RbClassesEntity
	var newClassMapping dream_model.RbDreamMiddleMappingEntity
	for key, class := range classEvent.Data {
		// 判断学校是否存在
		var isSchoolExsit bool
		var schoolInfo SchoolMapping
		isSchoolExsit, schoolInfo, err = CheckSchoolExist(class.SchoolID)
		if !isSchoolExsit {
			fmt.Printf("当前学校Id(%s)在智慧课堂不存在,不能处理该班级(Id:%s,Name:%s)！\n", class.SchoolID, class.ClassID, class.Name)
			continue
		}
		// 获取当前学校的学期
		var currentTerm dream_model.RbTermEntity
		currentTerm, err = GetTermBySchoolId(schoolInfo.FSchoolID)
		if err != nil {
			log.Printf("当前学校Id(%s) 查询学期数据失败！ %s\n", class.SchoolID, err)
			continue
		}
		// 查询年级数据
		var gradeMiddle middle_model.SchoolGrade
		gradeMiddle, err = GetMiddleGradeByGradeId(class.GradeID)
		grade := ConvertGradeCodeInt(gradeMiddle.GradeCode)
		if grade == 0 {
			fmt.Printf("该班级(Id:%s,Name:%s) 的年级code为空或者不符合小学初中高中的年级格式！\n", class.ClassID, class.Name)
			continue
		}
		// 班级名字和索引
		// 班级名称
		var classIdx string
		classIdx, _ = ParseClassNameToGradeAndIndex(class.Name)
		// 班级名字没有匹配到数字的话,可能是教学班的名字
		var className string
		var classIdxInt int64
		// 如果是从智慧课堂同步过去的,班级名字都是带数字的（也有不带的情况)
		if class.ClassType == AcademicClass {
			classIdxInt = findMax(class.SchoolID) + int64(key) + 1
			className = class.Name
		} else {
			classIdxInt, _ = strconv.ParseInt(classIdx, 10, 64)
			className = genClassName(grade, classIdxInt)

		}
		// 查询这个班级在智慧课堂是否存在
		var isClassExist bool
		var classMappingInfo dream_model.RbDreamMiddleMappingEntity
		isClassExist, classMappingInfo, err = GetDreamIdFromDream(class.ClassID, TypeClass)
		if err != nil {
			log.Printf("查询当前班级(Id:%s,Name:%s)在智慧课堂是否存在失败%s！\n", class.ClassID, class.Name, err.Error())
			continue
		}
		if isClassExist {
			classId := currentTerm.FFlag + classMappingInfo.DreamID
			// 课程已经存在说明已经同步过了,直接更新即可
			var updateClass = map[string]interface{}{
				"name":    className,
				"gradeId": grade,
			}
			global.DreamDB.Model(dream_model.RbClassesEntity{}).Where("id = ?", classId).Updates(updateClass)
		} else {
			// 课程不存在,说明没有同步,需要新增
			var isTeacherExist bool
			var teacherMappingInfo dream_model.RbDreamMiddleMappingEntity
			var teacherId string
			var isExistClass dream_model.RbClassesEntity
			isTeacherExist, teacherMappingInfo, err = GetDreamIdFromDream(class.TeacherID, TypeTeacher)
			if isTeacherExist {
				teacherId = currentTerm.FFlag + teacherMappingInfo.DreamID
			}
			if class.ClassType == AcademicClass {
				classIdxInt = findMax(class.SchoolID) + int64(key) + 1
				className = class.Name
				err = global.DreamDB.Model(dream_model.RbClassesEntity{}).
					Where("schoolId = ? AND gradeId = ? AND name = ? AND islegacy = 0 AND isdel = 0", schoolInfo.FSchoolID, grade, className).First(&isExistClass).Error
			} else {
				classIdxInt, _ = strconv.ParseInt(classIdx, 10, 64)
				className = genClassName(grade, classIdxInt)
				err = global.DreamDB.Model(dream_model.RbClassesEntity{}).
					Where("schoolId = ? AND gradeId = ? AND classIndex = ? AND islegacy = 0 AND isdel = 0", schoolInfo.FSchoolID, grade, classIdxInt).First(&isExistClass).Error

			}
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				log.Printf("id为 %s 的班级(%s) 查询班级信息失败: %s", class.ClassID, class.Name, err)
				continue
			}
			//如果已经创建了
			if isExistClass.ID != "" {
				fmt.Printf("id为 %s 的班级(%s) 已经存在无需创建！", class.ClassID, class.Name)
				//处理映射表中的数据
				err = CreateMappingByDreamId(isExistClass.ID, TypeClass, class.ClassID, schoolInfo.FSchoolID)
				if err != nil {
					log.Printf("id为 %s 的班级(%s) 维护映射表失败: %s", class.ClassID, class.Name, err.Error())
				}
				continue
			}
			now := GetNow()
			strUuid := genUuid()
			classId := currentTerm.FFlag + strUuid
			// 新增班级
			newClassData = dream_model.RbClassesEntity{
				ID:         classId,
				SchoolID:   schoolInfo.FSchoolID,
				GradeID:    grade,
				ClassIndex: classIdxInt,
				Name:       className,
				TeacherID:  teacherId,
				// TeacherNum:         sql.NullInt64{Int64: 0, Valid: true},
				TeacherNum: 0,
				// StudentNum:         sql.NullInt64{Int64: 0, Valid: true},
				// 在创建班级时填充学生数量，后续添加学生时不再更新班级学生人数，仅针对中台1.0全量同步
				StudentNum:   0,
				Schedule:     DefaultSchedule,
				CacheMac:     "",
				Created:      now.Unix(),
				Isdel:        0,
				Islegacy:     0,
				IsMiddle:     1,
				MiddleID:     class.ClassID,
				TeachingType: int64(classTypeMap[class.ClassType]),
			}
			newClassMapping = dream_model.RbDreamMiddleMappingEntity{
				DreamID:   strUuid,
				MiddleID:  class.ClassID,
				SchoolID:  schoolInfo.FSchoolID,
				Type:      TypeClass,
				CreatedAt: now,
				UpdatedAt: now,
			}

			tx := global.DreamDB.Begin()
			err = tx.Create(&newClassData).Error
			if err != nil {
				tx.Rollback()
				return
			}

			err = tx.Create(&newClassMapping).Error
			if err != nil {
				tx.Rollback()
				return
			}

			tx.Commit()
		}

	}
	return
}

// SyncPerson
//
//	@Description: 同步人员 (包括老师和学生)
//	@receiver s
//	@param personByte
//	@return err
func (s *SyncMiddleDataService) SyncPerson(ctx context.Context, personByte []byte) (err error) {
	var personEvent = kafkaStruct.PersonEvent{}
	err = json.Unmarshal(personByte, &personEvent)
	if err != nil {
		log.Printf("解析json失败！%s\n", err.Error())
		return
	}
	var personIds = make([]string, 0)
	// 先判断是学生还是老师
	for _, person := range personEvent.Data {
		personIds = append(personIds, person.PersonId)
	}
	var isTeacherExist bool
	var teacherSchoolMap = make(map[string]middle_model.OrganizationPersonContact)
	var teacherSchoolIds []string
	isTeacherExist, teacherSchoolMap, teacherSchoolIds, err = GetTeacherSchoolsFromMiddle(personIds)
	if err != nil {
		log.Printf("批量查询判断是否是老师失败！%s\n", err.Error())
		return
	}
	if isTeacherExist && personEvent.Type == Insert {
		err = InsertTeacher(ctx, personEvent, teacherSchoolMap, teacherSchoolIds)
		if err != nil {
			return err
		}
		return
	}
	if isTeacherExist && personEvent.Type == Update {
		err = UpdateTeacher(ctx, personEvent)
		if err != nil {
			return err
		}
		return

	}
	var isStudentExist bool
	var studentSchoolMap = make(map[int64]middle_model.SchoolClassStudentContact)
	var studentSchoolIds []string
	isStudentExist, studentSchoolMap, studentSchoolIds, err = GetStudentSchoolsFromMiddle(personIds)

	if isStudentExist && personEvent.Type == Insert {
		err = InsertStudent(ctx, personEvent, studentSchoolMap, studentSchoolIds)
		if err != nil {
			return err
		}
		return
	}
	if isStudentExist && personEvent.Type == Update {
		err = UpdateStudent(ctx, personEvent, studentSchoolMap, studentSchoolIds)
		if err != nil {
			return err
		}
		return

	}
	return
}

// InsertTeacher 插入老师
func InsertTeacher(ctx context.Context, personEvent kafkaStruct.PersonEvent, teacherSchoolMap map[string]middle_model.OrganizationPersonContact, schoolIds []string) (err error) {
	var personIds []string
	for _, personF := range personEvent.Data {
		personIds = append(personIds, personF.PersonId)
	}
	// 判断学校在智慧课堂是否存在
	var dreamSchoolIds []string
	var schoolInfoMap map[string]SchoolMapping // 智慧课堂学校id和学校映射关系
	var teacherMappingInfo map[string]middle_model.SyncExternalData
	// 查询中台映射表判断老师是否在智慧课堂已经存在了
	teacherMappingInfo, err = CheckDreamIdFromMiddle(personIds, TypeTeacher)
	if err != nil {
		log.Printf("从中台映射表批量查询老师失败！%s\n", err.Error())
	}
	// 中台的学校id转换成智慧课堂的id了
	schoolInfoMap, dreamSchoolIds, err = CheckSchoolsExist(schoolIds)
	if err != nil {
		log.Printf("批量查询智慧课堂学校失败！%s\n", err.Error())
		return
	}
	if len(dreamSchoolIds) == 0 {
		log.Printf("老师所对应的学校在智慧课堂还不存在，不能处理！\n")
		return
	}
	// 批量查询学期信息
	var schoolTermMap = map[string]dream_model.RbTermEntity{} //智慧课堂学期
	schoolTermMap, err = GetTermBySchoolIds(dreamSchoolIds)
	if err != nil {
		log.Printf("批量查询智慧课堂学期失败！%s\n", err.Error())
		return
	}

	var newTeacherData = make([]dream_model.RbUserEntity, 0)
	var newTeacherPopData = make([]dream_model.RbTeacherPropEntity, 0)
	var newTeacherClassData = make([]dream_model.RbClassteacherEntity, 0)
	var newTeacherMapping = make([]dream_model.RbDreamMiddleMappingEntity, 0)
	for _, person := range personEvent.Data {
		// 判断学校
		teacherMiddleSchoolId := teacherSchoolMap[person.PersonId].OrganId
		stringTeacherMiddleSchoolId := strconv.FormatInt(teacherMiddleSchoolId, 10)
		teacherDreamSchool, schoolOk := schoolInfoMap[stringTeacherMiddleSchoolId]
		if !schoolOk {
			fmt.Printf("老师(Id:%s,Name:%s) 对应的学校(Id:%d) 在智慧课堂不存在,不处理该老师了！\n", person.PersonId, person.Username, teacherMiddleSchoolId)
			continue
		}
		// 判断老师是否在智慧课堂已经存在了
		dreamTeacher, personOk := teacherMappingInfo[person.PersonId]
		if personOk {
			fmt.Printf("该老师(Id:%s,Name:%s) 在中台映射表中存在智慧课堂的id,直接更新中台id！\n", person.PersonId, person.Username)
			err = CreateMappingByDreamId(dreamTeacher.ExternalId, TypeTeacher, person.PersonId, teacherDreamSchool.FSchoolID)
			if err != nil {
				log.Printf("id为 %s 的老师(%s)更新中台id失败: %s", person.PersonId, person.Username, err.Error())
				continue
			}
			continue
		}
		// 根据老师姓名和手机号查询老师是否存在
		var isTeacherExist bool
		var dreamTeacherInfo dream_model.RbUserEntity
		isTeacherExist, dreamTeacherInfo, err = GetTeacherByNameAndPhone(teacherDreamSchool.FSchoolID, person.Username, person.Phone)
		if err != nil {
			log.Printf("id为 %s 的老师(%s)根据姓名和手机查重失败: %s", person.PersonId, person.Username, err.Error())
			continue
		}
		if isTeacherExist {
			fmt.Printf("该老师(Id:%s,Name:%s) 在智慧课堂存在相同的名字和手机号用户,直接更新中台id！\n", person.PersonId, person.Username)
			err = CreateMappingByDreamId(dreamTeacherInfo.ID, TypeTeacher, person.PersonId, teacherDreamSchool.FSchoolID)
			if err != nil {
				log.Printf("id为 %s 的老师(%s)更新中台id失败: %s", person.PersonId, person.Username, err.Error())
				continue
			}
			continue
		}
		// 当前学期
		currentTerm, termOk := schoolTermMap[teacherDreamSchool.FSchoolID]
		if !termOk {
			fmt.Printf("当前学校Id(%s)没有学期信息,不能处理该老师(Id:%s,Name:%s)！\n", teacherDreamSchool.FSchoolID, person.PersonId, person.Username)
			continue
		}
		// 批量查询老师的班级信息
		var teacherClassInfo = make([]TeacherClassMiddle, 0)
		var classMiddleIds []string
		teacherClassInfo, classMiddleIds, err = GetTeacherClassesFromMiddle(person.PersonId)
		if err != nil {
			log.Printf("从中台批量查询老师的班级信息失败！%s\n", err.Error())
			continue
		}
		// 根据中台班级找到智慧课堂的班级
		var classDreamMappingInfo map[string]dream_model.RbDreamMiddleMappingEntity
		classDreamMappingInfo, err = GetDreamIdsFromDream(classMiddleIds, TypeClass)
		if err != nil {
			log.Printf("从智慧课堂批量查询老师的班级信息失败！%s\n", err.Error())
			continue
		}
		// 性别
		gender := ConvertSexCodeInt(person.SexCode)
		now := GetNow()
		strUuid := genUuid()
		teacherId := currentTerm.FFlag + strUuid
		// 新增老师
		newTeacherData = append(newTeacherData, dream_model.RbUserEntity{
			ID:           teacherId,
			Name:         person.Username,
			Passwd:       encryptPassword(DefaultPassword),
			Gender:       gender,
			Phone:        person.Phone,
			Avatar:       "",
			SchoolID:     teacherDreamSchool.FSchoolID,
			Type:         4,
			Created:      now.Unix(),
			Isdel:        0,
			CreatorID:    AdminId,
			DistrictInfo: "",
			Islegacy:     0,
			MiddleID:     person.PersonId,
			IsMiddle:     1,
		})
		newTeacherPopData = append(newTeacherPopData, dream_model.RbTeacherPropEntity{
			FTeacherID:      strUuid,
			FType:           1,
			FCreateDatetime: now,
			FModifyDatetime: now,
		})
		newTeacherMapping = append(newTeacherMapping, dream_model.RbDreamMiddleMappingEntity{
			DreamID:  strUuid,
			MiddleID: person.PersonId,
			SchoolID: teacherDreamSchool.FSchoolID,
			Type:     TypeTeacher,
		})
		for _, classT := range teacherClassInfo {
			if dreamClass, ok := classDreamMappingInfo[strconv.FormatInt(classT.ClassId, 10)]; ok {
				newTeacherClassData = append(newTeacherClassData, dream_model.RbClassteacherEntity{
					ID:        genUuid(),
					ClassID:   currentTerm.FFlag + dreamClass.DreamID,
					TeacherID: teacherId,
					SubjectID: strconv.Itoa(ConvertDisciplineCodeInt(classT.SubjectCode)),
					GradeID:   strconv.Itoa(int(ConvertGradeCodeInt(classT.GradeCode))),
				})
			} else {
				log.Printf("智慧课堂没有找到中台班级：%d\n", classT.ClassId)
				continue
			}

		}

	}
	tx := global.DreamDB.Begin()
	if len(newTeacherData) > 0 {
		err = tx.Create(&newTeacherData).Error
		if err != nil {
			log.Printf("批量创建老师记录失败！%s \n", err.Error())
			tx.Rollback()
			return
		}
	}
	if len(newTeacherPopData) > 0 {
		err = tx.Create(&newTeacherPopData).Error
		if err != nil {
			log.Printf("批量创建老师的账号属性记录失败！%s \n", err.Error())
			tx.Rollback()
			return
		}
	}
	if len(newTeacherClassData) > 0 {
		err = tx.Create(&newTeacherClassData).Error
		if err != nil {
			log.Printf("批量创建老师的教学关系(任课班级)记录失败！%s \n", err.Error())
			tx.Rollback()
			return
		}

	}
	if len(newTeacherMapping) > 0 {
		err = tx.Create(&newTeacherMapping).Error
		if err != nil {
			log.Printf("批量创建老师的映射关系表记录失败！%s \n", err.Error())
			tx.Rollback()
			return
		}

	}
	tx.Commit()
	return
}

// UpdateTeacher 更新老师
func UpdateTeacher(ctx context.Context, personEvent kafkaStruct.PersonEvent) (err error) {
	var newTeacherData dream_model.RbUserEntity
	var newTeacherPopData dream_model.RbTeacherPropEntity
	var newTeacherClassData = make([]dream_model.RbClassteacherEntity, 0)
	var newTeacherMapping dream_model.RbDreamMiddleMappingEntity
	for _, person := range personEvent.Data {
		// 查询当前人的中台学校id
		var teacherMiddleSchool middle_model.OrganizationPersonContact
		teacherMiddleSchool, err = GetTeacherSchoolFromMiddle(person.PersonId)
		if err != nil {
			log.Printf("查询当前老师(Id:%s,Name:%s)所对应的学校失败！\n", person.PersonId, person.Username)
			continue
		}
		if teacherMiddleSchool.OrganId == 0 {
			fmt.Printf("当前老师(Id:%s,Name:%s)所对应的学校不存在,不能处理该老师！\n", person.PersonId, person.Username)
			continue
		}
		// 判断学校是否存在
		var isSchoolExist bool
		var schoolInfo SchoolMapping
		isSchoolExist, schoolInfo, err = CheckSchoolExist(strconv.FormatInt(teacherMiddleSchool.OrganId, 10))
		if !isSchoolExist {
			fmt.Printf("当前学校Id(%d)在智慧课堂不存在,不能处理该老师(Id:%s,Name:%s)！\n", teacherMiddleSchool.OrganId, person.PersonId, person.Username)
			continue
		}
		// 获取当前学校的学期
		var currentTerm dream_model.RbTermEntity
		currentTerm, err = GetTermBySchoolId(schoolInfo.FSchoolID)
		if err != nil {
			log.Printf("当前学校Id(%s) 查询学期数据失败！ %s\n", schoolInfo.FSchoolID, err)
			continue
		}
		// 查询这个老师在智慧课堂是否存在
		var isTeacherExist bool
		var teacherMappingInfo dream_model.RbDreamMiddleMappingEntity
		isTeacherExist, teacherMappingInfo, err = GetDreamIdFromDream(person.PersonId, TypeTeacher)
		if err != nil {
			log.Printf("查询当前老师(Id:%s,Name:%s)在智慧课堂是否存在失败%s！\n", person.PersonId, person.Username, err.Error())
			continue
		}
		if isTeacherExist {
			//更新
			teacherId := currentTerm.FFlag + teacherMappingInfo.DreamID
			updateTeacher := map[string]interface{}{
				"name":  person.Username,
				"phone": person.Phone,
			}
			err = global.DreamDB.Model(dream_model.RbUserEntity{}).Where("id = ?", teacherId).Updates(updateTeacher).Error
			if err != nil {
				log.Printf("更新老师(Id:%s,Name:%s)失败！%s \n", person.PersonId, person.Username, err.Error())
				continue
			}
		} else {
			// 根据老师姓名和手机号查询老师是否存在
			var isTeacherDreamExist bool
			var dreamTeacherInfo dream_model.RbUserEntity
			isTeacherDreamExist, dreamTeacherInfo, err = GetTeacherByNameAndPhone(schoolInfo.FSchoolID, person.Username, person.Phone)
			if err != nil {
				log.Printf("id为 %s 的老师(%s)根据姓名和手机查重失败: %s", person.PersonId, person.Username, err.Error())
				continue
			}
			if isTeacherDreamExist {
				fmt.Printf("该老师(Id:%s,Name:%s) 在智慧课堂存在相同的名字和手机号用户,直接更新中台id！\n", person.PersonId, person.Username)
				err = CreateMappingByDreamId(dreamTeacherInfo.ID, TypeTeacher, person.PersonId, schoolInfo.FSchoolID)
				if err != nil {
					log.Printf("id为 %s 的老师(%s)更新中台id失败: %s", person.PersonId, person.Username, err.Error())
					continue
				}
				continue
			}
			// 批量查询老师的班级信息
			var teacherClassInfo = make([]TeacherClassMiddle, 0)
			var classMiddleIds []string
			teacherClassInfo, classMiddleIds, err = GetTeacherClassesFromMiddle(person.PersonId)
			if err != nil {
				log.Printf("从中台批量查询老师的班级信息失败！%s\n", err.Error())
				continue
			}
			// 根据中台班级找到智慧课堂的班级
			var classDreamMappingInfo map[string]dream_model.RbDreamMiddleMappingEntity
			classDreamMappingInfo, err = GetDreamIdsFromDream(classMiddleIds, TypeClass)
			if err != nil {
				log.Printf("从智慧课堂批量查询老师的班级信息失败！%s\n", err.Error())
				continue
			}
			// 性别
			gender := ConvertSexCodeInt(person.SexCode)
			now := GetNow()
			strUuid := genUuid()
			teacherId := currentTerm.FFlag + strUuid
			// 新增老师
			newTeacherData = dream_model.RbUserEntity{
				ID:           teacherId,
				Name:         person.Username,
				Passwd:       encryptPassword(DefaultPassword),
				Gender:       gender,
				Phone:        person.Phone,
				Avatar:       "",
				SchoolID:     schoolInfo.FSchoolID,
				Type:         4,
				Created:      now.Unix(),
				Isdel:        0,
				CreatorID:    AdminId,
				DistrictInfo: "",
				Islegacy:     0,
				MiddleID:     person.PersonId,
				IsMiddle:     1,
			}
			newTeacherPopData = dream_model.RbTeacherPropEntity{
				FTeacherID:      strUuid,
				FType:           1,
				FCreateDatetime: now,
				FModifyDatetime: now,
			}
			newTeacherMapping = dream_model.RbDreamMiddleMappingEntity{
				DreamID:  strUuid,
				MiddleID: person.PersonId,
				SchoolID: schoolInfo.FSchoolID,
				Type:     TypeTeacher,
			}
			for _, classT := range teacherClassInfo {
				if dreamClass, ok := classDreamMappingInfo[strconv.FormatInt(classT.ClassId, 10)]; ok {
					newTeacherClassData = append(newTeacherClassData, dream_model.RbClassteacherEntity{
						ID:        genUuid(),
						ClassID:   currentTerm.FFlag + dreamClass.DreamID,
						TeacherID: teacherId,
						SubjectID: strconv.Itoa(ConvertDisciplineCodeInt(classT.SubjectCode)),
						GradeID:   strconv.Itoa(int(ConvertGradeCodeInt(classT.GradeCode))),
					})
				} else {
					log.Printf("智慧课堂没有找到中台班级：%d\n", classT.ClassId)
					continue
				}

			}
			tx := global.DreamDB.Begin()
			if err = tx.Create(&newTeacherData).Error; err != nil {
				log.Printf("新增老师失败！%s\n", err.Error())
				tx.Rollback()
				continue
			}
			if err = tx.Create(&newTeacherPopData).Error; err != nil {
				log.Printf("新增老师属性失败！%s\n", err.Error())
				tx.Rollback()
				continue
			}
			if err = tx.Create(&newTeacherMapping).Error; err != nil {
				log.Printf("新增老师映射失败！%s\n", err.Error())
				tx.Rollback()
				continue
			}
			if len(newTeacherClassData) > 0 {
				err = tx.Create(&newTeacherClassData).Error
				if err != nil {
					log.Printf("新增老师班级失败！%s\n", err.Error())
					tx.Rollback()
					continue
				}

			}
			tx.Commit()

		}
	}
	return
}

// InsertStudent 插入学生
func InsertStudent(ctx context.Context, personEvent kafkaStruct.PersonEvent, studentSchoolMap map[int64]middle_model.SchoolClassStudentContact, schoolIds []string) (err error) {
	var personIds []string
	for _, personF := range personEvent.Data {
		personIds = append(personIds, personF.PersonId)
	}
	// 判断学校在智慧课堂是否存在
	var dreamSchoolIds []string
	var schoolInfoMap map[string]SchoolMapping // 智慧课堂学校id和学校映射关系
	var studentMappingInfo map[string]middle_model.SyncExternalData
	// 查询中台映射表判断老师是否在智慧课堂已经存在了
	studentMappingInfo, err = CheckDreamIdFromMiddle(personIds, TypeStudent)
	if err != nil {
		log.Printf("从中台映射表批量查询学生失败！%s\n", err.Error())
	}
	// 中台的学校id转换成智慧课堂的id了
	schoolInfoMap, dreamSchoolIds, err = CheckSchoolsExist(schoolIds)
	if err != nil {
		log.Printf("批量查询智慧课堂学校失败！%s\n", err.Error())
		return
	}
	if len(dreamSchoolIds) == 0 {
		log.Printf("学生所对应的学校在智慧课堂还不存在，不能处理！\n")
		return
	}
	// 批量查询学期信息
	var schoolTermMap = map[string]dream_model.RbTermEntity{} //智慧课堂学期
	schoolTermMap, err = GetTermBySchoolIds(dreamSchoolIds)
	if err != nil {
		log.Printf("批量查询智慧课堂学期失败！%s\n", err.Error())
		return
	}
	var newStudentData = make([]dream_model.RbStudentEntity, 0)
	var NewCreateStuData = make([]dream_model.RbStudentEntity, 0)
	var newStudentPopData = make([]dream_model.RbStudentPropEntity, 0)
	var newStudentCourseData = make([]dream_model.RbStudentCourseEntity, 0)
	var newStudentMapping = make([]dream_model.RbDreamMiddleMappingEntity, 0)
	studentCardNumberList := make(map[string]string) // key: studentId value: cardNumber 身份证号
	for _, person := range personEvent.Data {

		// 判断学校
		intPersonId, _ := strconv.ParseInt(person.PersonId, 10, 64)
		studentMiddleSchoolId := studentSchoolMap[intPersonId].SchoolId
		studentMiddleClassId := studentSchoolMap[intPersonId].ClassId
		stringStudentMiddleSchoolId := strconv.FormatInt(studentMiddleSchoolId, 10)
		stringStudentMiddleClassId := strconv.FormatInt(studentMiddleClassId, 10)
		studentDreamSchool, schoolOk := schoolInfoMap[stringStudentMiddleSchoolId]

		if !schoolOk {
			fmt.Printf("该学生(Id:%s,Name:%s) 对应的学校(Id:%d) 在智慧课堂不存在,不处理该学生了！\n", person.PersonId, person.Username, studentMiddleSchoolId)
			continue
		}
		// 判断学生是否在智慧课堂已经存在了
		dreamStudent, personOk := studentMappingInfo[person.PersonId]
		if personOk {
			fmt.Printf("该学生(Id:%s,Name:%s) 在中台映射表中存在智慧课堂的id,直接更新中台id！\n", person.PersonId, person.Username)
			err = CreateMappingByDreamId(dreamStudent.ExternalId, TypeStudent, person.PersonId, studentDreamSchool.FSchoolID)
			if err != nil {
				log.Printf("id为 %s 的学生(%s)更新中台id失败: %s", person.PersonId, person.Username, err.Error())
				continue
			}
			continue
		}

		// 当前学期
		currentTerm, termOk := schoolTermMap[studentDreamSchool.FSchoolID]
		if !termOk {
			fmt.Printf("当前学校Id(%s)没有学期信息,不能处理该老师(Id:%s,Name:%s)！\n", studentDreamSchool.FSchoolID, person.PersonId, person.Username)
			continue
		}
		// 获取中台班级的年级
		var studentMiddleClass ClassGradeMiddle
		studentMiddleClass, err = GetClassGradeFromMiddle(stringStudentMiddleClassId)
		if err != nil {
			log.Printf("查询该学生(Id:%s,Name:%s)中台班级(班级Id:%s)失败！%s\n", person.PersonId, person.Username, stringStudentMiddleClassId, err.Error())
			continue
		}
		grade := ConvertGradeCodeInt(studentMiddleClass.GradeCode)
		// 将中台班级id转换成智慧课堂班级id
		var isClassExist bool
		var studentDreamClass dream_model.RbDreamMiddleMappingEntity
		isClassExist, studentDreamClass, err = GetDreamIdFromDream(stringStudentMiddleClassId, TypeClass)
		if err != nil {
			log.Printf("查询该学生(Id:%s,Name:%s)智慧课堂班级(班级Id:%s)失败！%s\n", person.PersonId, person.Username, stringStudentMiddleClassId, err.Error())
			continue
		}
		if !isClassExist {
			fmt.Printf("查询该学生(Id:%s,Name:%s)所在班级(班级Id:%s)在智慧课堂不存在,不能处理该学生！\n", person.PersonId, person.Username, stringStudentMiddleClassId)
			continue
		}
		// 判断同一个学校下同一个年级班级下是否存在该学生
		var isStudentDreamExist bool
		var studentDreamInfo dream_model.RbStudentEntity
		isStudentDreamExist, studentDreamInfo, err = CheckStudentIsExist(person.Username, studentDreamSchool.FSchoolID, currentTerm.FFlag+studentDreamClass.DreamID, grade)
		if err != nil {
			log.Printf("id为 %s 的学生(%s) 检查同名学生是否存在失败！%s\n", person.PersonId, person.Username, err.Error())
			continue
		}
		if isStudentDreamExist {
			err = CreateMappingByDreamId(studentDreamInfo.ID, TypeStudent, person.PersonId, studentDreamSchool.FSchoolID)
			if err != nil {
				log.Printf("id为 %s 的学生(%s)更新中台id失败: %s", person.PersonId, person.Username, err.Error())
				continue
			}
			continue
		}
		var active, client, paid int64
		var dl time.Time
		active, dl, client, paid, err = AutoActiveProc(studentDreamSchool)
		if err != nil {
			log.Printf("id为 %s 的学校 检查自动激活失败！%s\n", studentDreamSchool.FSchoolID, err.Error())
			continue
		}
		gender := ConvertSexCodeInt(person.SexCode)

		now := GetNow()
		strStudentId := genUuid()
		studentId := currentTerm.FFlag + strStudentId
		newStudentData = append(newStudentData, dream_model.RbStudentEntity{
			ID:              studentId,
			Account:         "", // 暂定为空，后续补充
			Passwd:          encryptPassword(DefaultPassword),
			Name:            person.Username,
			Gender:          gender,
			Avatar:          "",
			SchoolID:        studentDreamSchool.FSchoolID,
			GradeID:         strconv.FormatInt(grade, 10),
			ClassID:         currentTerm.FFlag + studentDreamClass.DreamID,
			NO:              "", // 暂定为空，后续补充
			Phone:           "",
			RawAccount:      0, // 暂定为空，后续补充
			Nickname:        GenStuNicknameByName(person.Username),
			NicknamePersist: 0,
			Created:         now.Unix(),
			Isdel:           0,
			Islegacy:        0,
			IsMiddle:        1,
			MiddleID:        person.PersonId,
		})

		newStudentPopData = append(newStudentPopData, dream_model.RbStudentPropEntity{
			FStudentID:      strStudentId,
			FClient:         client,
			FPaid:           paid,
			FActive:         active,
			FSn:             "",
			FDeadline:       dl,
			FCreateDatetime: now,
			FModifyDatetime: now,
		})
		newStudentMapping = append(newStudentMapping, dream_model.RbDreamMiddleMappingEntity{
			DreamID:  strStudentId,
			MiddleID: person.PersonId,
			SchoolID: studentDreamSchool.FSchoolID,
			Type:     TypeStudent,
		})
		studentCardNumberList[studentId] = person.CardNumber

	}
	// 统计各个学校的id 和出现的次数（为了批量获取学号做准备）
	schoolIdCountMap := make(map[string]int)
	newSchoolDataMap := make(map[string][]dream_model.RbStudentEntity)
	for _, studentI := range newStudentData {
		schoolIdCountMap[studentI.SchoolID]++
		newSchoolDataMap[studentI.SchoolID] = append(newSchoolDataMap[studentI.SchoolID], studentI)

	}
	var schoolIdIndex = 0
	for schoolId, total := range schoolIdCountMap {
		schoolIdIndex++
		var newAccounts []int64
		var AccountGenerator sendHttp.AccountGenerator
		_, newAccounts, err = AccountGenerator.StudentAccountGenerator(ctx, schoolId, total)
		if nil != err {
			log.Printf("获取学生账号失败！%s\n", err.Error())
			return
		}
		// 获取当前时间戳
		timestamp := time.Now().Unix()
		// 将时间戳转换为字符串
		timestampStr := strconv.FormatInt(timestamp, 10)
		// 获取后五位数字
		lastFive := timestampStr[len(timestampStr)-5:]
		now := GetNow()
		num, _ := strconv.Atoi(lastFive)
		for i, creatStudentI := range newSchoolDataMap[schoolId] {
			noInt := (num+schoolIdIndex)*10000 + i
			creatStudentI.NO = strconv.Itoa(noInt)
			creatStudentI.Account = strconv.Itoa(int(newAccounts[i]))
			creatStudentI.RawAccount = rawAccount(newAccounts[i])
			NewCreateStuData = append(NewCreateStuData, creatStudentI)

			gradeInt, _ := strconv.ParseInt(creatStudentI.GradeID, 10, 64)
			newStudentCourseData = append(newStudentCourseData, dream_model.RbStudentCourseEntity{
				ID:             creatStudentI.ID,
				SchoolID:       schoolId,
				ClassID:        creatStudentI.ClassID,
				GradeID:        gradeInt,
				CourseType:     0, // 默认为0
				Courses:        "[]",
				IdentityNumber: studentCardNumberList[creatStudentI.ID],
				ExamNum:        creatStudentI.NO,
				Created:        now.Unix(),
				Isdel:          0,
			})
		}

	}
	tx := global.DreamDB.Begin()
	if len(NewCreateStuData) > 0 {
		if err = tx.Create(NewCreateStuData).Error; err != nil {
			tx.Rollback()
			log.Printf("批量创建学生记录失败：%s", err)
			return
		}
	}
	if len(newStudentCourseData) > 0 {
		if err = tx.Create(newStudentCourseData).Error; err != nil {
			tx.Rollback()
			log.Printf("批量创建学生课程记录失败：%s", err)
		}
	}
	if len(newStudentPopData) > 0 {
		if err = tx.Create(newStudentPopData).Error; err != nil {
			tx.Rollback()
			log.Printf("批量创建学生pop记录失败：%s", err)
			return
		}
	}
	if len(newStudentMapping) > 0 {
		if err = tx.Create(newStudentMapping).Error; err != nil {
			tx.Rollback()
			log.Printf("批量创建学生映射记录失败：%s", err)
			return
		}
	}
	tx.Commit()

	return
}

// UpdateStudent 更新学生
func UpdateStudent(ctx context.Context, personEvent kafkaStruct.PersonEvent, studentSchoolMap map[int64]middle_model.SchoolClassStudentContact, schoolIds []string) (err error) {

	for key, person := range personEvent.Data {
		// 查询当前人的中台学校id
		var studentMiddleSchool middle_model.SchoolClassStudentContact
		studentMiddleSchool, err = GetStudentSchoolFromMiddle(person.PersonId)
		if err != nil {
			log.Printf("查询当前学生(Id:%s,Name:%s)所对应的学校失败！\n", person.PersonId, person.Username)
			continue
		}
		if studentMiddleSchool.SchoolId == 0 {
			fmt.Printf("当前学生(Id:%s,Name:%s)所对应的学校不存在,不能处理该老师！\n", person.PersonId, person.Username)
			continue
		}
		// 判断学校是否存在
		var isSchoolExist bool
		var schoolInfo SchoolMapping
		isSchoolExist, schoolInfo, err = CheckSchoolExist(strconv.FormatInt(studentMiddleSchool.SchoolId, 10))
		if !isSchoolExist {
			fmt.Printf("当前学校Id(%d)在智慧课堂不存在,不能处理该学生(Id:%s,Name:%s)！\n", studentMiddleSchool.SchoolId, person.PersonId, person.Username)
			continue
		}
		// 获取当前学校的学期
		var currentTerm dream_model.RbTermEntity
		currentTerm, err = GetTermBySchoolId(schoolInfo.FSchoolID)
		if err != nil {
			log.Printf("当前学校Id(%s) 查询学期数据失败！ %s\n", schoolInfo.FSchoolID, err)
			continue
		}
		// 查询这个学生在智慧课堂是否存在
		var isStudentExist bool
		var studentMappingInfo dream_model.RbDreamMiddleMappingEntity
		isStudentExist, studentMappingInfo, err = GetDreamIdFromDream(person.PersonId, TypeStudent)
		if err != nil {
			log.Printf("查询当前学生(Id:%s,Name:%s)在智慧课堂是否存在失败%s！\n", person.PersonId, person.Username, err.Error())
			continue
		}
		if isStudentExist {
			// 如果存在，则更新
			studentId := currentTerm.FFlag + studentMappingInfo.DreamID
			updateStudent := map[string]interface{}{
				"name": person.Username,
			}
			err = global.DreamDB.Model(dream_model.RbStudentEntity{}).Where("id = ?", studentId).Updates(updateStudent).Error
			if err != nil {
				log.Printf("更新学生(Id:%s,Name:%s)失败！%s \n", person.PersonId, person.Username, err.Error())
				continue
			}
			if personEvent.Old[key].CardNumber != person.CardNumber {
				// 更新课程表中的身份证号
				updateStudentCourse := map[string]interface{}{
					"identityNumber": person.CardNumber,
				}
				err = global.DreamDB.Model(dream_model.RbStudentCourseEntity{}).Where("id = ?", studentId).Updates(updateStudentCourse).Error
				if err != nil {
					log.Printf("更新学生课程(Id:%s,Name:%s)失败！%s \n", person.PersonId, person.Username, err.Error())
					continue
				}
			}
		} else {
			// 不存在则创建
			var newStudentData dream_model.RbStudentEntity
			var newStudentPopData dream_model.RbStudentPropEntity
			var newStudentCourseData dream_model.RbStudentCourseEntity
			var newStudentMapping dream_model.RbDreamMiddleMappingEntity

			// 处理班级
			intPersonId, _ := strconv.ParseInt(person.PersonId, 10, 64)
			studentMiddleSchoolId := studentSchoolMap[intPersonId].SchoolId
			studentMiddleClassId := studentSchoolMap[intPersonId].ClassId
			stringStudentMiddleSchoolId := strconv.FormatInt(studentMiddleSchoolId, 10)
			stringStudentMiddleClassId := strconv.FormatInt(studentMiddleClassId, 10)

			// 获取中台班级的年级
			var studentMiddleClass ClassGradeMiddle
			studentMiddleClass, err = GetClassGradeFromMiddle(stringStudentMiddleClassId)
			if err != nil {
				log.Printf("查询该学生(Id:%s,Name:%s)中台班级(班级Id:%s)失败！%s\n", person.PersonId, person.Username, stringStudentMiddleClassId, err.Error())
				continue
			}
			grade := ConvertGradeCodeInt(studentMiddleClass.GradeCode)

			// 将中台班级id转换成智慧课堂班级id
			var isClassExist bool
			var studentDreamClass dream_model.RbDreamMiddleMappingEntity
			isClassExist, studentDreamClass, err = GetDreamIdFromDream(stringStudentMiddleClassId, TypeClass)
			if err != nil {
				log.Printf("查询该学生(Id:%s,Name:%s)智慧课堂班级(班级Id:%s)失败！%s\n", person.PersonId, person.Username, stringStudentMiddleClassId, err.Error())
				continue
			}
			if !isClassExist {
				fmt.Printf("查询该学生(Id:%s,Name:%s)所在班级(班级Id:%s)在智慧课堂不存在,不能处理该学生！\n", person.PersonId, person.Username, stringStudentMiddleClassId)
				continue
			}
			// 判断同一个学校下同一个年级班级下是否存在该学生
			var isStudentDreamExist bool
			var studentDreamInfo dream_model.RbStudentEntity
			isStudentDreamExist, studentDreamInfo, err = CheckStudentIsExist(person.Username, schoolInfo.FSchoolID, currentTerm.FFlag+studentDreamClass.DreamID, grade)
			if err != nil {
				log.Printf("id为 %s 的学生(%s) 检查同名学生是否存在失败！%s\n", person.PersonId, person.Username, err.Error())
				continue
			}
			if isStudentDreamExist {
				err = CreateMappingByDreamId(studentDreamInfo.ID, TypeStudent, person.PersonId, schoolInfo.FSchoolID)
				if err != nil {
					log.Printf("id为 %s 的学生(%s)更新中台id失败: %s", person.PersonId, person.Username, err.Error())
					continue
				}
				continue
			}
			var newAccounts []int64
			var AccountGenerator sendHttp.AccountGenerator
			_, newAccounts, err = AccountGenerator.StudentAccountGenerator(ctx, schoolInfo.FSchoolID, 1)
			if nil != err {
				log.Printf("获取学生账号失败！%s\n", err.Error())
				return
			}
			var active, client, paid int64
			var dl time.Time
			active, dl, client, paid, err = AutoActiveProc(schoolInfo)
			if err != nil {
				log.Printf("id为 %s 的学校 检查自动激活失败！%s\n", schoolInfo.FSchoolID, err.Error())
				continue
			}
			gender := ConvertSexCodeInt(person.SexCode)
			lastFive := stringStudentMiddleSchoolId[len(stringStudentMiddleSchoolId)-5:]
			num, _ := strconv.Atoi(lastFive)
			noInt := num*10000 + key
			NO := strconv.FormatInt(int64(noInt), 10)
			now := GetNow()
			strStudentId := genUuid()
			studentId := currentTerm.FFlag + strStudentId
			newStudentData = dream_model.RbStudentEntity{
				ID:              studentId,
				Account:         "", // 暂定为空，后续补充
				Passwd:          encryptPassword(DefaultPassword),
				Name:            person.Username,
				Gender:          gender,
				Avatar:          "",
				SchoolID:        schoolInfo.FSchoolID,
				GradeID:         strconv.FormatInt(grade, 10),
				ClassID:         currentTerm.FFlag + studentDreamClass.DreamID,
				NO:              NO,
				Phone:           "",
				RawAccount:      newAccounts[0],
				Nickname:        GenStuNicknameByName(person.Username),
				NicknamePersist: 0,
				Created:         now.Unix(),
				Isdel:           0,
				Islegacy:        0,
				IsMiddle:        1,
				MiddleID:        person.PersonId,
			}

			newStudentPopData = dream_model.RbStudentPropEntity{
				FStudentID:      strStudentId,
				FClient:         client,
				FPaid:           paid,
				FActive:         active,
				FSn:             "",
				FDeadline:       dl,
				FCreateDatetime: now,
				FModifyDatetime: now,
			}
			newStudentMapping = dream_model.RbDreamMiddleMappingEntity{
				DreamID:  strStudentId,
				MiddleID: person.PersonId,
				SchoolID: schoolInfo.FSchoolID,
				Type:     TypeStudent,
			}
			newStudentCourseData = dream_model.RbStudentCourseEntity{
				ID:             studentId,
				SchoolID:       schoolInfo.FSchoolID,
				ClassID:        currentTerm.FFlag + studentDreamClass.DreamID,
				GradeID:        grade,
				CourseType:     0, // 默认为0
				Courses:        "[]",
				IdentityNumber: person.CardNumber,
				ExamNum:        NO,
				Created:        now.Unix(),
				Isdel:          0,
			}

			tx := global.DreamDB.Begin()

			if err = tx.Create(newStudentData).Error; err != nil {
				tx.Rollback()
				log.Printf("创建学生记录失败：%s", err)
				return
			}

			if err = tx.Create(newStudentCourseData).Error; err != nil {
				tx.Rollback()
				log.Printf("创建学生课程记录失败：%s", err)
			}

			if err = tx.Create(newStudentPopData).Error; err != nil {
				tx.Rollback()
				log.Printf("创建学生pop记录失败：%s", err)
				return
			}

			if err = tx.Create(newStudentMapping).Error; err != nil {
				tx.Rollback()
				log.Printf("创建学生映射记录失败：%s", err)
				return
			}

			tx.Commit()
		}
	}
	return
}

func (s *SyncMiddleDataService) SyncSchoolClassTeacher(ctx context.Context, personByte []byte) (err error) {
	var schoolClassTeacherEvent = kafkaStruct.SchoolClassTeacherEvent{}
	err = json.Unmarshal(personByte, &schoolClassTeacherEvent)
	if err != nil {
		log.Printf("解析json失败！%s\n", err.Error())
		return
	}
	if schoolClassTeacherEvent.Type == Insert {
		err = InsertSchoolClassTeacher(ctx, schoolClassTeacherEvent)
	}
	if schoolClassTeacherEvent.Type == Update {
		err = UpdateSchoolClassTeacher(ctx, schoolClassTeacherEvent)
	}
	if err != nil {
		log.Printf("同步老师和班级关联表处理（%s）事件失败！%s\n", schoolClassTeacherEvent.Type, err.Error())
		return
	}
	return
}
func InsertSchoolClassTeacher(ctx context.Context, schoolClassTeacherEvent kafkaStruct.SchoolClassTeacherEvent) (err error) {

	var newTeacherClassData = make([]dream_model.RbClassteacherEntity, 0)
	// 直接循环处理
	for _, schoolClassTeacher := range schoolClassTeacherEvent.Data {
		// 先验证学校是否在智慧课堂存在
		var isSchoolExist bool
		var schoolInfo SchoolMapping
		isSchoolExist, schoolInfo, err = CheckSchoolExist(schoolClassTeacher.SchoolId)
		if !isSchoolExist {
			fmt.Printf("当前学校Id(%s)在智慧课堂不存在,不能处理该关联数据！ERR:%s \n", schoolClassTeacher.SchoolId, err.Error())
			continue
		}
		// 获取当前学期
		var currentTerm dream_model.RbTermEntity
		currentTerm, err = GetTermBySchoolId(schoolInfo.FSchoolID)
		if err != nil {
			log.Printf("当前学校Id(%s) 获取智慧课堂学期失败%s！\n", schoolClassTeacher.SchoolId, err.Error())
			continue
		}
		// 判断老师是否在智慧课堂存在
		var isTeacherExist bool
		var teacherMappingInfo dream_model.RbDreamMiddleMappingEntity
		isTeacherExist, teacherMappingInfo, err = GetDreamIdFromDream(schoolClassTeacher.TeacherId, TypeTeacher)
		if !isTeacherExist {
			log.Printf("该老师(Id:%s)在智慧课堂不存在,不能处理该关联数据！ERR:%s \n", schoolClassTeacher.TeacherId, err.Error())
			continue
		}
		// 判断班级是否在智慧课堂存在
		var isClassExist bool
		var classMappingInfo dream_model.RbDreamMiddleMappingEntity
		isClassExist, classMappingInfo, _ = GetDreamIdFromDream(schoolClassTeacher.ClassId, TypeClass)
		if !isClassExist {
			log.Printf("该班级(Id:%s)在智慧课堂不存在,不能处理该关联数据！\n", schoolClassTeacher.ClassId)
			continue
		}
		// 查询班级的年级
		var classGradeMiddle ClassGradeMiddle
		classGradeMiddle, err = GetClassGradeFromMiddle(schoolClassTeacher.ClassId)
		if err != nil {
			log.Printf("查询班级(Id:%s)年级失败！%s \n", schoolClassTeacher.ClassId, err.Error())
			continue
		}
		dreamClassId := currentTerm.FFlag + classMappingInfo.DreamID
		dreamTeacherId := currentTerm.FFlag + teacherMappingInfo.DreamID
		subjectId := strconv.Itoa(ConvertDisciplineCodeInt(schoolClassTeacher.SubjectCode))
		gardeId := strconv.Itoa(int(ConvertGradeCodeInt(classGradeMiddle.GradeCode)))
		// 查询该关联关系在智慧课堂是否存在
		var isTeacherClassIsExist bool
		isTeacherClassIsExist, _, err = CheckTeacherClassIsExist(dreamClassId, dreamTeacherId, subjectId, gardeId)
		if err != nil {
			log.Printf("从智慧课堂查询老师(Id:%s)和班级(Id:%s)的关联关系失败！%s \n", dreamTeacherId, dreamClassId, err.Error())
			continue
		}
		if isTeacherClassIsExist {
			log.Printf("从智慧课堂查询老师(Id:%s)和班级(Id:%s)的关联关系已经存在,不用处理了！\n", dreamTeacherId, dreamClassId)
			continue
		}
		// 构造插入数据
		newTeacherClassData = append(newTeacherClassData, dream_model.RbClassteacherEntity{
			ID:        genUuid(),
			ClassID:   dreamClassId,
			TeacherID: dreamTeacherId,
			SubjectID: subjectId,
			GradeID:   gardeId,
		})
	}
	tx := global.DreamDB

	if len(newTeacherClassData) > 0 {
		err = tx.Create(newTeacherClassData).Error
		if err != nil {
			log.Printf("插入老师班级关联数据失败！%s \n", err.Error())
			return
		}
	}

	return

}
func UpdateSchoolClassTeacher(ctx context.Context, schoolClassTeacherEvent kafkaStruct.SchoolClassTeacherEvent) (err error) {
	var newTeacherClassData dream_model.RbClassteacherEntity
	for key, schoolClassTeacher := range schoolClassTeacherEvent.Data {
		// 先验证学校是否在智慧课堂存在
		var isSchoolExist bool
		var schoolInfo SchoolMapping
		isSchoolExist, schoolInfo, err = CheckSchoolExist(schoolClassTeacher.SchoolId)
		if !isSchoolExist {
			fmt.Printf("当前学校Id(%s)在智慧课堂不存在,不能处理该关联数据！ \n", schoolClassTeacher.SchoolId)
			continue
		}
		// 获取当前学期
		var currentTerm dream_model.RbTermEntity
		currentTerm, err = GetTermBySchoolId(schoolInfo.FSchoolID)
		if err != nil {
			log.Printf("当前学校Id(%s) 获取智慧课堂学期失败%s！\n", schoolClassTeacher.SchoolId, err.Error())
			continue
		}
		// 判断老师是否在智慧课堂存在
		var isTeacherExist bool
		var teacherMappingInfo dream_model.RbDreamMiddleMappingEntity
		isTeacherExist, teacherMappingInfo, err = GetDreamIdFromDream(schoolClassTeacher.TeacherId, TypeTeacher)
		if !isTeacherExist {
			log.Printf("该老师(Id:%s)在智慧课堂不存在,不能处理该关联数据！ \n", schoolClassTeacher.TeacherId)
			continue
		}
		// 判断班级是否在智慧课堂存在
		var isClassExist bool
		var classMappingInfo dream_model.RbDreamMiddleMappingEntity
		isClassExist, classMappingInfo, _ = GetDreamIdFromDream(schoolClassTeacher.ClassId, TypeClass)
		if !isClassExist {
			log.Printf("该班级(Id:%s)在智慧课堂不存在,不能处理该关联数据！\n", schoolClassTeacher.ClassId)
			continue
		}
		// 查询班级的年级
		var classGradeMiddle ClassGradeMiddle
		classGradeMiddle, err = GetClassGradeFromMiddle(schoolClassTeacher.ClassId)
		if err != nil {
			log.Printf("查询班级(Id:%s)年级失败！%s \n", schoolClassTeacher.ClassId, err.Error())
			continue
		}
		dreamClassId := currentTerm.FFlag + classMappingInfo.DreamID
		dreamTeacherId := currentTerm.FFlag + teacherMappingInfo.DreamID
		subjectId := strconv.Itoa(ConvertDisciplineCodeInt(schoolClassTeacher.SubjectCode))
		gardeId := strconv.Itoa(int(ConvertGradeCodeInt(classGradeMiddle.GradeCode)))
		// 查询该关联关系在智慧课堂是否存在
		var isTeacherClassIsExist bool
		var teacherClassInfo dream_model.RbClassteacherEntity
		isTeacherClassIsExist, teacherClassInfo, err = CheckTeacherClassIsExist(dreamClassId, dreamTeacherId, subjectId, gardeId)
		if err != nil {
			log.Printf("从智慧课堂查询老师(Id:%s)和班级(Id:%s)的关联关系失败！%s \n", dreamTeacherId, dreamClassId, err.Error())
			continue
		}
		if isTeacherClassIsExist {
			if schoolClassTeacherEvent.Old[key].Status > 0 && schoolClassTeacher.Status == 2 {
				// 如果智慧课堂存在,但是智慧校园删除了,则删除智慧课堂的关联关系
				err = global.DreamDB.Model(dream_model.RbClassteacherEntity{}).Where("id = ?", teacherClassInfo.ID).Delete(&teacherClassInfo).Error
				if err != nil {
					log.Printf("删除老师(Id:%s)和班级(Id:%s)的关联关系失败！\n", dreamTeacherId, dreamClassId)
					continue
				}

			} else {
				// 如果存在关联关系,更新
				var updateData = map[string]interface{}{
					"SubjectID": subjectId,
					"GradeID":   gardeId,
				}
				err = global.DreamDB.Model(dream_model.RbClassteacherEntity{}).Where("id = ?", teacherClassInfo.ID).Updates(updateData).Error
				if err != nil {
					log.Printf("更新老师(Id:%s)和班级(Id:%s)的关联关系失败！\n", dreamTeacherId, dreamClassId)
					continue
				}
			}

		} else {
			// 构造插入数据
			newTeacherClassData = dream_model.RbClassteacherEntity{
				ID:        genUuid(),
				ClassID:   dreamClassId,
				TeacherID: dreamTeacherId,
				SubjectID: subjectId,
				GradeID:   gardeId,
			}
			tx := global.DreamDB
			err = tx.Create(newTeacherClassData).Error
			if err != nil {
				log.Printf("插入老师班级关联数据失败！%s \n", err.Error())
				continue
			}
		}

	}
	return

}
func (s *SyncMiddleDataService) SyncSchoolClassStudent(ctx context.Context, personByte []byte) (err error) {
	var schoolClassStudentEvent = kafkaStruct.SchoolClassStudentEvent{}
	err = json.Unmarshal(personByte, &schoolClassStudentEvent)
	if err != nil {
		log.Printf("解析json失败！%s\n", err.Error())
		return
	}
	if schoolClassStudentEvent.Type == Insert {
		err = InsertSchoolClassStudent(ctx, schoolClassStudentEvent)
	}
	if schoolClassStudentEvent.Type == Update {
		err = UpdateSchoolClassStudent(ctx, schoolClassStudentEvent)
	}
	if err != nil {
		log.Printf("同步学生和班级关联表处理（%s）事件失败！%s\n", schoolClassStudentEvent.Type, err.Error())
		return
	}
	return
}
func InsertSchoolClassStudent(ctx context.Context, schoolClassStudentEvent kafkaStruct.SchoolClassStudentEvent) (err error) {

	for _, schoolClassStudent := range schoolClassStudentEvent.Data {
		// 先验证学校是否在智慧课堂存在
		var isSchoolExist bool
		var schoolInfo SchoolMapping
		isSchoolExist, schoolInfo, err = CheckSchoolExist(schoolClassStudent.SchoolId)
		if !isSchoolExist {
			fmt.Printf("当前学校Id(%s)在智慧课堂不存在,不能处理该关联数据！ \n", schoolClassStudent.SchoolId)
			continue
		}
		// 获取当前学期
		var currentTerm dream_model.RbTermEntity
		currentTerm, err = GetTermBySchoolId(schoolInfo.FSchoolID)
		if err != nil {
			log.Printf("当前学校Id(%s) 获取智慧课堂学期失败%s！\n", schoolClassStudent.SchoolId, err.Error())
			continue
		}

		// 判断班级是否在智慧课堂存在
		var isClassExist bool
		var classMappingInfo dream_model.RbDreamMiddleMappingEntity
		isClassExist, classMappingInfo, err = GetDreamIdFromDream(schoolClassStudent.ClassId, TypeClass)
		if err != nil {
			log.Printf("从智慧课堂查询班级(Id:%s)失败！%s \n", schoolClassStudent.ClassId, err.Error())
			continue
		}
		if !isClassExist {
			log.Printf("该班级(Id:%s)在智慧课堂不存在,不能处理该关联数据！\n", schoolClassStudent.ClassId)
			continue
		}
		dreamClassId := currentTerm.FFlag + classMappingInfo.DreamID
		// 查询当前学生在智慧课堂是否存在
		var isStudentExist bool
		var studentMappingInfo dream_model.RbDreamMiddleMappingEntity
		isStudentExist, studentMappingInfo, err = GetDreamIdFromDream(schoolClassStudent.StudentId, TypeStudent)
		if err != nil {
			log.Printf("从智慧课堂查询该学生(Id:%s)失败！%s \n", schoolClassStudent.StudentId, err.Error())
			continue
		}
		if isStudentExist {
			dreamStudentId := currentTerm.FFlag + studentMappingInfo.DreamID
			// 如果存在直接更新
			err = global.DreamDB.Model(dream_model.RbStudentEntity{}).Where("id = ?", dreamStudentId).Update("classId", dreamClassId).Error
			if err != nil {
				log.Printf("更新学生(Id:%s)和班级(Id:%s)的关联关系失败！\n", dreamStudentId, dreamClassId)
				continue
			}
		} else {
			log.Printf("此学生(Id:%s)在智慧课堂还不存在,不处理该关联关系！\n", schoolClassStudent.StudentId)
			continue
		}

	}

	return

}
func UpdateSchoolClassStudent(ctx context.Context, schoolClassStudentEvent kafkaStruct.SchoolClassStudentEvent) (err error) {
	for key, schoolClassStudent := range schoolClassStudentEvent.Data {
		// 先验证学校是否在智慧课堂存在
		var isSchoolExist bool
		var schoolInfo SchoolMapping
		isSchoolExist, schoolInfo, err = CheckSchoolExist(schoolClassStudent.SchoolId)
		if !isSchoolExist {
			fmt.Printf("当前学校Id(%s)在智慧课堂不存在,不能处理该关联数据！ \n", schoolClassStudent.SchoolId)
			continue
		}
		// 获取当前学期
		var currentTerm dream_model.RbTermEntity
		currentTerm, err = GetTermBySchoolId(schoolInfo.FSchoolID)
		if err != nil {
			log.Printf("当前学校Id(%s) 获取智慧课堂学期失败%s！\n", schoolClassStudent.SchoolId, err.Error())
			continue
		}

		// 判断班级是否在智慧课堂存在
		var isClassExist bool
		var classMappingInfo dream_model.RbDreamMiddleMappingEntity
		isClassExist, classMappingInfo, err = GetDreamIdFromDream(schoolClassStudent.ClassId, TypeClass)
		if err != nil {
			log.Printf("从智慧课堂查询班级(Id:%s)失败！%s \n", schoolClassStudent.ClassId, err.Error())
			continue
		}
		if !isClassExist {
			log.Printf("该班级(Id:%s)在智慧课堂不存在,不能处理该关联数据！\n", schoolClassStudent.ClassId)
			continue
		}
		dreamClassId := currentTerm.FFlag + classMappingInfo.DreamID
		// 查询当前学生在智慧课堂是否存在
		var isStudentExist bool
		var studentMappingInfo dream_model.RbDreamMiddleMappingEntity
		isStudentExist, studentMappingInfo, err = GetDreamIdFromDream(schoolClassStudent.StudentId, TypeStudent)
		if err != nil {
			log.Printf("从智慧课堂查询该学生(Id:%s)失败！%s \n", schoolClassStudent.StudentId, err.Error())
			continue
		}
		if isStudentExist {
			dreamStudentId := currentTerm.FFlag + studentMappingInfo.DreamID

			if schoolClassStudentEvent.Old[key].Status > 0 && schoolClassStudent.Status == 2 {
				// 如果存在直接更新
				err = global.DreamDB.Model(dream_model.RbStudentEntity{}).Where("id = ?", dreamStudentId).Update("isdel", 1).Error
				if err != nil {
					log.Printf("将此学生(Id:%s)的isdel字段设置为1失败！\n", dreamStudentId)
					continue
				}

			} else {
				// 可能是学生转班级的更新
				err = global.DreamDB.Model(dream_model.RbStudentEntity{}).Where("id = ?", dreamStudentId).Update("classId", dreamClassId).Error
				if err != nil {
					log.Printf("更新学生(Id:%s)和班级(Id:%s)的关联关系失败！\n", dreamStudentId, dreamClassId)
					continue
				}
			}

		} else {
			log.Printf("此学生(Id:%s)在智慧课堂还不存在,不处理该关联关系！\n", schoolClassStudent.StudentId)
			continue
		}

	}

	return

}

/**********************************************************从中台查库的方法**************************************************************/
// 批量查中台库判断person是否是老师,并返回person的学校信息

func GetTeacherSchoolsFromMiddle(personIds []string) (bool, map[string]middle_model.OrganizationPersonContact, []string, error) {
	var err error
	var middleSchoolInfo = make([]middle_model.OrganizationPersonContact, 0)
	var middleSchoolMap = make(map[string]middle_model.OrganizationPersonContact)
	var schoolIds = make([]string, 0)
	err = global.MiddleDB.Model(middle_model.OrganizationPersonContact{}).Where("person_id IN (?)", personIds).Find(&middleSchoolInfo).Error
	if err != nil {
		return false, nil, nil, err
	}
	for _, school := range middleSchoolInfo {
		middleSchoolMap[strconv.FormatInt(school.PersonId, 10)] = school
		if !utils.Contains(schoolIds, strconv.FormatInt(school.OrganId, 10)) {
			schoolIds = append(schoolIds, strconv.FormatInt(school.OrganId, 10))
		}

	}
	return len(middleSchoolInfo) > 0, middleSchoolMap, schoolIds, nil
}
func GetTeacherSchoolFromMiddle(personId string) (middle_model.OrganizationPersonContact, error) {
	var err error
	var middleSchoolInfo middle_model.OrganizationPersonContact
	err = global.MiddleDB.Model(middle_model.OrganizationPersonContact{}).Where("person_id = ?", personId).Scan(&middleSchoolInfo).Error
	if err != nil {
		return middleSchoolInfo, err
	}
	return middleSchoolInfo, nil
}

//批量查询中台库判断person是否是学生,并返回person的学校信息

func GetStudentSchoolsFromMiddle(personIds []string) (bool, map[int64]middle_model.SchoolClassStudentContact, []string, error) {
	var err error
	var middleSchoolInfo = make([]middle_model.SchoolClassStudentContact, 0)
	var middleSchoolMap = make(map[int64]middle_model.SchoolClassStudentContact)
	var schoolIds = make([]string, 0)
	err = global.MiddleDB.Model(middle_model.SchoolClassStudentContact{}).Where("student_id IN (?) AND status = 1", personIds).Find(&middleSchoolInfo).Error
	if err != nil {
		return false, nil, nil, err
	}
	for _, school := range middleSchoolInfo {
		middleSchoolMap[school.StudentId] = school
		if !utils.Contains(schoolIds, strconv.FormatInt(school.SchoolId, 10)) {
			schoolIds = append(schoolIds, strconv.FormatInt(school.SchoolId, 10))
		}

	}
	return len(middleSchoolInfo) > 0, middleSchoolMap, schoolIds, nil
}
func GetStudentSchoolFromMiddle(personId string) (middle_model.SchoolClassStudentContact, error) {
	var err error
	var middleSchoolInfo middle_model.SchoolClassStudentContact
	err = global.MiddleDB.Model(middle_model.SchoolClassStudentContact{}).Where("student_id = ? AND status = 1", personId).Scan(&middleSchoolInfo).Error
	if err != nil {
		return middleSchoolInfo, err
	}
	return middleSchoolInfo, nil
}

func GetMiddleGradeByGradeId(gradeId string) (middle_model.SchoolGrade, error) {
	var err error
	var middleGradeInfo middle_model.SchoolGrade
	err = global.MiddleDB.Model(middle_model.SchoolGrade{}).Where("grade_id = ?", gradeId).Find(&middleGradeInfo).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return middleGradeInfo, err
	}

	return middleGradeInfo, nil

}

// 批量查询中台表获取年级数据

func GetMiddleGradeByGradeIds(gradeIds []string) (map[string]middle_model.SchoolGrade, error) {
	var err error
	var middleGradeInfo = make([]middle_model.SchoolGrade, 0)
	var middleGradeMap = make(map[string]middle_model.SchoolGrade)
	err = global.MiddleDB.Model(middle_model.SchoolGrade{}).Where("grade_id IN (?)", gradeIds).Find(&middleGradeInfo).Error
	if err != nil {
		return nil, err
	}
	for _, grade := range middleGradeInfo {
		middleGradeMap[strconv.FormatInt(grade.GradeId, 10)] = grade
	}
	return middleGradeMap, nil
}

type TeacherClassMiddle struct {
	TeacherId   int64  `json:"teacher_id"`
	ClassId     int64  `json:"class_id"`
	GradeId     int64  `json:"grade_id"`
	GradeCode   string `json:"grade_code"`
	SubjectCode string `json:"subject_code"`
}

func GetTeacherClassesFromMiddle(teacherId string) ([]TeacherClassMiddle, []string, error) {
	var err error
	var middleTeacherClassInfo = make([]TeacherClassMiddle, 0)
	err = global.MiddleDB.Table("t_school_class_teacher_contact as a").
		Select("a.teacher_id,a.class_id,c.grade_id,c.grade_code,b.subject_code").
		Joins("left join t_school_class as b on a.class_id = b.class_id").
		Joins("left join t_school_grade as c on b.grade_id = c.grade_id").
		Where("a.teacher_id = ? AND a.status = 1", teacherId).Find(&middleTeacherClassInfo).Error
	if err != nil {
		return nil, nil, err
	}
	var classIds []string
	for _, middle := range middleTeacherClassInfo {
		if !utils.Contains(classIds, strconv.FormatInt(middle.ClassId, 10)) {
			classIds = append(classIds, strconv.FormatInt(middle.ClassId, 10))
		}
	}
	return middleTeacherClassInfo, classIds, nil
}

type ClassGradeMiddle struct {
	ClassId   int64  `json:"class_id"`
	GradeId   int64  `json:"grade_id"`
	GradeCode string `json:"grade_code"`
}

func GetClassGradeFromMiddle(classId string) (ClassGradeMiddle, error) {
	var err error
	var middleClassGradeInfo ClassGradeMiddle
	err = global.MiddleDB.Table("t_school_class as a").
		Select("a.class_id,a.grade_id,b.grade_code").
		Joins("left join t_school_grade as b on a.grade_id = b.grade_id").
		Where("a.class_id = ?", classId).Scan(&middleClassGradeInfo).Error
	if err != nil {
		return middleClassGradeInfo, err
	}
	return middleClassGradeInfo, nil
}

// 从中台映射表中查询是否存在智慧课堂的id

func CheckDreamIdFromMiddle(middleIds []string, dataType int64) (map[string]middle_model.SyncExternalData, error) {
	var err error
	var middleMappingInfo = make([]middle_model.SyncExternalData, 0)
	var MiddleMappingMap = make(map[string]middle_model.SyncExternalData)
	err = global.MiddleDB.Model(middle_model.SyncExternalData{}).Where("zhongtai_id IN (?) AND data_type = ? AND data_sources = 1", middleIds, dataType).Find(&middleMappingInfo).Error
	if err != nil {
		return nil, err
	}
	for _, mapping := range middleMappingInfo {
		MiddleMappingMap[mapping.ZhongtaiId] = mapping
	}
	return MiddleMappingMap, nil
}

/**********************************************************从智慧课堂查库的方法**************************************************************/

type SchoolMapping struct {
	dream_model.RbSchoolEntity
	MiddleId string `json:"middle_id"`
	Type     int64  `json:"type"`
}

// 获取当前学校下班级索引的最大值

func findMax(schoolId string) int64 {
	// 使用结构体指针来接收查询结果
	var rbClassesEntity dream_model.RbClassesEntity
	// 查询最大值
	global.DreamDB.Model(dream_model.RbClassesEntity{}).
		Where("schoolId = ?", schoolId).
		Order("classIndex desc").
		Select("classIndex").
		First(&rbClassesEntity)

	// 将查询结果的 classIndex 赋值给 maxClassIndex
	return rbClassesEntity.ClassIndex
}

func CheckTeacherClassIsExist(teacherId, classId, gradeId, subjectId string) (bool, dream_model.RbClassteacherEntity, error) {
	var teacherClassInfo dream_model.RbClassteacherEntity
	err := global.DreamDB.Model(dream_model.RbClassteacherEntity{}).Where("teacherId = ? AND classId = ? AND gradeId = ? AND subjectId = ?", teacherId, classId, gradeId, subjectId).First(&teacherClassInfo).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, teacherClassInfo, err
	}
	return teacherClassInfo.ID != "", teacherClassInfo, nil
}

func CheckStudentIsExist(name, schoolId, classId string, grade int64) (bool, dream_model.RbStudentEntity, error) {
	var studentInfo dream_model.RbStudentEntity
	err := global.DreamDB.Model(dream_model.RbStudentEntity{}).Where("schoolId = ? AND grade = ? AND classId = ? AND  name = ? AND  isdel = 0 AND islegacy = 0", schoolId, grade, classId, name).First(&studentInfo).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, studentInfo, err
	}
	return studentInfo.ID != "", studentInfo, nil
}

func GetTeacherByNameAndPhone(name, phone, schoolId string) (bool, dream_model.RbUserEntity, error) {
	var teacherInfo dream_model.RbUserEntity
	err := global.DreamDB.Model(dream_model.RbUserEntity{}).Where("schoolId = ? AND name = ? AND phone = ? AND isdel = 0 AND islegacy = 0", schoolId, name, phone).First(&teacherInfo).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, teacherInfo, err
	}
	return teacherInfo.ID != "", teacherInfo, nil
}

func CreateMappingByDreamId(dreamId string, dataType int64, middleId string, schoolId string) (err error) {
	var isExist bool
	var classMappingInfo dream_model.RbDreamMiddleMappingEntity
	// 查映射表中是否存在映射关系
	isExist, classMappingInfo, err = isExistMappingByDreamId(dreamId, dataType, schoolId)
	if err != nil {
		return
	}
	// 如果存在直接更新中台的id
	if isExist {
		err = global.DreamDB.Model(dream_model.RbDreamMiddleMappingEntity{}).Where("id = ?", classMappingInfo.ID).Update("middle_id", middleId).Error
	} else {
		// 不存在则创建映射关系
		newClassMapping := dream_model.RbDreamMiddleMappingEntity{
			DreamID:  ClearIdPrefix(dreamId),
			MiddleID: middleId,
			SchoolID: schoolId,
			Type:     dataType,
		}
		err = global.DreamDB.Create(&newClassMapping).Error

	}
	return
}
func isExistMappingByDreamId(dreamId string, datatype int64, schoolId string) (isExist bool, resp dream_model.RbDreamMiddleMappingEntity, err error) {
	var existMapping = dream_model.RbDreamMiddleMappingEntity{}
	err = global.DreamDB.Model(dream_model.RbDreamMiddleMappingEntity{}).Where("dream_id = ? AND type = ? AND school_id = ?", ClearIdPrefix(dreamId), datatype, schoolId).First(&existMapping).Error
	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		return false, existMapping, err
	}
	return existMapping.ID > 0, existMapping, nil
}

// 单个学校查看是否存在

func CheckSchoolExist(schoolId string) (bool, SchoolMapping, error) {
	var err error
	// 判断是否存在该学校
	schInfo := SchoolMapping{}
	err = global.DreamDB.Table("rb_school").Select(`rb_school.*,rb_dream_middle_mapping.*`).
		Joins("left join rb_dream_middle_mapping ON rb_school.F_school_id = rb_dream_middle_mapping.dream_id").
		Where("rb_dream_middle_mapping.middle_id = ?", schoolId).First(&schInfo).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, SchoolMapping{}, errors.New("查询学校信息失败")
	}
	return schInfo.FID > 0, schInfo, nil
}

// 批量学校查看是否存在

func CheckSchoolsExist(schoolIds []string) (map[string]SchoolMapping, []string, error) {
	var err error
	// 判断是否存在该学校
	schInfo := make([]SchoolMapping, 0)
	err = global.DreamDB.Table("rb_school").Select(`rb_school.*,rb_dream_middle_mapping.*`).
		Joins("left join rb_dream_middle_mapping ON rb_school.F_school_id = rb_dream_middle_mapping.dream_id").
		Where("rb_dream_middle_mapping.middle_id IN (?)", schoolIds).Find(&schInfo).Error
	var SchoolMappingMap = make(map[string]SchoolMapping)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, errors.New("查询学校信息失败")
	}
	var dreamIds []string
	for _, mapping := range schInfo {
		SchoolMappingMap[mapping.MiddleId] = mapping
		dreamIds = append(dreamIds, mapping.FSchoolID)
	}
	return SchoolMappingMap, dreamIds, nil
}
func GetDreamIdFromDream(middleId string, dataType int64) (bool, dream_model.RbDreamMiddleMappingEntity, error) {
	var err error
	var middleMappingInfo dream_model.RbDreamMiddleMappingEntity
	err = global.DreamDB.Model(dream_model.RbDreamMiddleMappingEntity{}).Where("middle_id = ? AND type = ?", middleId, dataType).First(&middleMappingInfo).Error
	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		return false, middleMappingInfo, nil
	}
	return middleMappingInfo.ID > 0, middleMappingInfo, nil
}

// 批量查询班级是否存在映射表中(查智慧课堂映射表)

func GetDreamIdsFromDream(middleIds []string, dataType int64) (map[string]dream_model.RbDreamMiddleMappingEntity, error) {
	var err error
	var middleMappingInfo = make([]dream_model.RbDreamMiddleMappingEntity, 0)
	var MiddleMappingMap = make(map[string]dream_model.RbDreamMiddleMappingEntity)
	err = global.DreamDB.Model(dream_model.RbDreamMiddleMappingEntity{}).Where("middle_id IN (?) AND type = ?", middleIds, dataType).Find(&middleMappingInfo).Error
	if err != nil {
		return nil, err
	}
	for _, mapping := range middleMappingInfo {
		MiddleMappingMap[mapping.MiddleID] = mapping
	}
	return MiddleMappingMap, nil
}

// 中台学校id 转智慧课堂id

func ExchangeMiddleIdToDreamId(middleIds []string) ([]string, error) {
	var err error
	type schoolMappingStruct struct {
		DreamId string `gorm:"column:dream_id" json:"dream_id"`
	}
	var schoolMappingId = make([]schoolMappingStruct, len(middleIds))
	err = global.DreamDB.Model(dream_model.RbDreamMiddleMappingEntity{}).Select("dream_id").Where("middle_id IN (?) AND type = 1", middleIds).Scan(&schoolMappingId).Error
	if err != nil {
		return nil, err
	}
	var dreamIds = make([]string, len(schoolMappingId))
	for _, id := range schoolMappingId {
		dreamIds = append(dreamIds, id.DreamId)
	}
	return dreamIds, nil
}
func GetTermBySchoolId(schoolId string) (dream_model.RbTermEntity, error) {
	var termInfo dream_model.RbTermEntity
	var err error
	err = global.DreamDB.Model(dream_model.RbTermEntity{}).Where("F_school = ? AND F_type = 0 AND F_isdel= 0", schoolId).First(&termInfo).Error
	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		return termInfo, err
	}
	return termInfo, nil
}

// 批量获取学校的最新学期数据

func GetTermBySchoolIds(schoolIds []string) (map[string]dream_model.RbTermEntity, error) {
	var termInfo = make([]dream_model.RbTermEntity, 0)
	var err error
	err = global.DreamDB.Model(dream_model.RbTermEntity{}).Where("F_school IN (?) AND F_type = 0 AND F_isdel= 0", schoolIds).Find(&termInfo).Error
	if err != nil {
		return nil, err
	}
	var termInfoMap = make(map[string]dream_model.RbTermEntity)
	for _, term := range termInfo {
		termInfoMap[term.FSchool] = term
	}
	return termInfoMap, nil
}

// 获取单个学校学生人数
func GetStudentNumBySchool(schoolId string) (int64, error) {
	// 学生人数
	var stuNum int64
	err := global.DreamDB.Model(dream_model.RbStudentEntity{}).Where("schoolId = ? AND isdel = 0 AND islegacy = 0").Count(&stuNum).Error
	if nil != err {
		return 0, err
	}

	return stuNum, nil
}

const (
	STUDENT_ACCOUNT_CLIENT_EBAG        = 1 // 平板类型：电子书包平板
	STUDENT_ACCOUNT_CLIENT_READBOY     = 2 // 平板类型：读书郎平板
	STUDENT_ACCOUNT_CLIENT_THIRD_PARTY = 3 // 平板类型：第三方平板

	STUDENT_ACCOUNT_PAID   = 1 // 学生账号付费状态：已付费
	STUDENT_ACCOUNT_UNPAID = 2 // 学生账号付费状态：未付费（体验）

	STUDENT_ACCOUNT_ACTIVE   = 1 // 学生账号激活状态：已激活
	STUDENT_ACCOUNT_INACTIVE = 2 // 学生账号激活状态：未激活

	COURSE_TYPE_NONE    = 0 // 选修类别：无
	COURSE_TYPE_PHYSICS = 1 // 选修类别：物理类
	COURSE_TYPE_HISTORY = 2 // 选修类别：历史类
)

func AutoActiveProc(sch SchoolMapping) (active int64, dl time.Time, client int64, paid int64, err error) {
	// 当前学生数量（包含已创建但未激活账号，有建号需求优先处理已存在账号）
	existNum, err := GetStudentNumBySchool(sch.FSchoolID)
	if nil != err {
		return
	}
	now := GetNow()

	// 默认学生账号属性
	client = STUDENT_ACCOUNT_CLIENT_EBAG
	paid = STUDENT_ACCOUNT_UNPAID
	active = STUDENT_ACCOUNT_INACTIVE
	dl = now
	is := func(val int64, cols []int64) bool {
		for _, col := range cols {
			if val == col {
				return true
			}
		}
		return false
	}

	if sch.FAutoActiveNum > existNum {
		paid = STUDENT_ACCOUNT_PAID
		active = STUDENT_ACCOUNT_ACTIVE
		dl = now.AddDate(6, 0, 0) // 自动激活账号默认截止日期六年

		if !sch.FAutoActiveDeadline.IsZero() {
			dl = sch.FAutoActiveDeadline
		}
		if is(sch.FAutoStudentClient, []int64{
			STUDENT_ACCOUNT_CLIENT_EBAG,
			STUDENT_ACCOUNT_CLIENT_READBOY,
			STUDENT_ACCOUNT_CLIENT_THIRD_PARTY}) {
			client = sch.FAutoStudentClient
		}
		if is(sch.FAutoStudentPaid, []int64{
			STUDENT_ACCOUNT_PAID,
			STUDENT_ACCOUNT_UNPAID,
		}) {
			paid = sch.FAutoStudentPaid
		}
	}
	return
}

/**********************************************************工具方法**************************************************************/

const (
	// 账号基数
	accountBase = 100000
	// 账号异或秘钥
	accountCipher = 0x640edf50
)

// 根据账号获取原始账号基数
func rawAccount(account int64) int64 {
	return (account ^ accountCipher) - accountBase
}

// 根据学生姓名生成昵称
func GenStuNicknameByName(name string) string {
	nickname := []rune(name)
	maxLen := 8 // 纯英文昵称保留8位
	if regexp.MustCompile(`[^a-zA-Z]+`).MatchString(name) {
		maxLen = 4 // 其他昵称长度4位
	}

	if maxLen < len(nickname) {
		nickname = nickname[:maxLen]
	}
	return string(nickname)
}

// 去除id前缀

func ClearIdPrefix(id string) (newId string) {
	newId = id
	if id != "" {
		matched, err := regexp.MatchString("^[0-9]-[0-9]{4}-[0-9]-", newId)
		if err == nil && matched {
			newId = id[9:]
		}
	}
	return
}

// 生成uuid
func genUuid() string {
	id := uuid.NewV4()
	return id.String()
}

// 加密密码
func encryptPassword(passwd string) string {
	mac := hmac.New(sha256.New, []byte(PasswordSalt))
	mac.Write([]byte(passwd))
	return fmt.Sprintf("%x", mac.Sum(nil))
}
func ParseClassNameToGradeAndIndex(className string) (string, error) {
	if className == "" {
		return "", errors.New("班级名称不能为空！")
	}

	re := regexp.MustCompile(`\d+`)
	match := re.FindString(className)
	if match != "" {
		return match, nil
	} else {
		return "0", nil
	}

}

var timeLocal *time.Location

func GetNow() time.Time {
	return time.Now().In(timeLocal)
}

// ConvertGradeCodeInt 中台1.0的年级映射 ->int
func ConvertGradeCodeInt(gradeCode string) int64 {
	gradeCodeMap := map[string]int64{
		// "grade|1001": ,  // 托儿班
		// "grade|1002": ,  // 小班
		// "grade|1003": ,  // 中班
		// "grade|1004": ,  // 大班
		"grade|1005": 1,  // 一年级
		"grade|1006": 2,  // 二年级
		"grade|1007": 3,  // 三年级
		"grade|1008": 4,  // 四年级
		"grade|1009": 5,  // 五年级
		"grade|1010": 6,  // 六年级
		"grade|1011": 7,  // 七年级
		"grade|1012": 8,  // 八年级
		"grade|1013": 9,  // 九年级
		"grade|1014": 10, // 高一
		"grade|1015": 11, // 高二
		"grade|1016": 12, // 高三
		// "grade|1017": ,  // 混龄班
		// "grade|1018": ,  // 学前班
		// "grade|1000": ,  // 其他
		// 上面注释的待定
	}

	res, exist := gradeCodeMap[gradeCode]
	if !exist {
		return 0
	}
	return res
}

// 按年级和班级序号构造班级名称
func genClassName(grade int64, index int64) string {
	gradeMap := map[int64]string{
		1:  "一年级",
		2:  "二年级",
		3:  "三年级",
		4:  "四年级",
		5:  "五年级",
		6:  "六年级",
		7:  "初一",
		8:  "初二",
		9:  "初三",
		10: "高一",
		11: "高二",
		12: "高三",
	}

	return gradeMap[grade] + "（" + strconv.FormatInt(index, 10) + "）班"
}

// ConvertSchoolCategoryInt 中台1.0的学段映射 ->int
func ConvertSchoolCategoryInt(schoolCategory string) int {
	schoolCategoryMap := map[string]int{
		"school_category|1001": 1, // 小学
		"school_category|1002": 2, // 普通初中
		"school_category|1003": 3, // 普通高中
		"school_category|1004": 4, // 完全中学
		"school_category|1005": 5, // 九年一贯制
		"school_category|1006": 6, // 十二年一贯制
		"school_category|1007": 7, // 职业高中
		"school_category|1008": 8, // 幼儿园
		"school_category|1009": 9, // 特殊教育
	}

	res, exist := schoolCategoryMap[schoolCategory]
	if !exist {
		return 0
	}

	// 完全中学(包括初中和高中)，默认学段为其最小的学段
	if res == 4 {
		res = 2
	}
	// 九年一贯制，十二年一贯制，默认学段为其最小的学段
	if res == 5 || res == 6 {
		res = 1
	}

	return res
}

// ConvertSexCodeInt 中台1.0的性别映射 ->int
func ConvertSexCodeInt(sexCode string) int64 {
	sexCodeMap := map[string]int64{
		"gender|1001": 1, // 男
		"gender|1002": 2, // 女
	}

	res, exist := sexCodeMap[sexCode]
	if !exist {
		return 0
	}
	return res
}

// ConvertDisciplineCodeInt 中台1.0的科目映射 ->int
func ConvertDisciplineCodeInt(disciplineCode string) int {
	disciplineCodeMap := map[string]int{
		"discipline|1000": 79, // 其他
		"discipline|1001": 1,  // 语文
		"discipline|1002": 2,  // 数学
		"discipline|1003": 3,  // 英语
		"discipline|1004": 4,  // 物理
		"discipline|1005": 5,  // 化学
		"discipline|1006": 6,  // 生物
		"discipline|1007": 7,  // 政治
		"discipline|1008": 8,  // 历史
		"discipline|1009": 9,  // 地理
		// "discipline|1010": 10,  // 体育
		"discipline|1011": 15, // 音乐
		"discipline|1012": 14, // 美术
		"discipline|1013": 10, // 科学
		"discipline|1014": 7,  // 道德与法治
		"discipline|1015": 11, // 综合实践
		// "discipline|1016": 16,  // 信息技术
		// "discipline|1017": 17,  // 手工课
		// "discipline|1018": 18,  // 舞蹈
		// "discipline|1019": 19,  // 识字
		// "discipline|1020": 20,  // 拼音
		"discipline|1021": 7,  // 思想政治
		"discipline|1022": 70, // 日语
		// "discipline|1023": 23,  // 俄语
		// "discipline|1024": 24,  // 德语
		// "discipline|1025": 25,  // 法语
		// "discipline|1026": 26,  // 西班牙语
		// "discipline|1027": 27,  // 其他语种
		// "discipline|1031": 31,  // 通用技术
		// "discipline|1032": 32,  // 艺术
		// "discipline|1033": 33,  // 体育与健康
		// "discipline|1034": 34,  // 研究性学习活动（综合实践活动)
		// "discipline|1035": 35,  // 社区服务（综合实践活动）
		// "discipline|1036": 36,  // 通用技术（劳技）
		// "discipline|1041": 41,  // 地方课程
		// "discipline|1051": 51,  // 学校课程
		// "discipline|1061": 61,  // 心理健康教育
		// "discipline|1071": 71,  // 社会实践（综合实践活动）
		// "discipline|1081": 81,  // 生涯规划
		// "discipline|1091": 91,  // 医药卫生类
		// "discipline|1101": 101, // 计算机应用基础
		// "discipline|1111": 111, // 体育与健身
		// "discipline|1121": 121, // 加工制造类
		// "discipline|1131": 36,  // 信息技术类
		// "discipline|1141": 41,  // 旅游服务类
		// "discipline|1151": 51,  // 财经商贸类
		// "discipline|1161": 61,  // 轻纺食品类
		// "discipline|1171": 71,  // 文化艺术类
		// "discipline|1181": 81,  // 公共管理与服务类
		// "discipline|1191": 91,  // 交通运输类
		// "discipline|1201": 101, // 农林牧渔类
		"discipline|1211": 7, // 思想政治
		// "discipline|1221": 221, // 地方课程
		// "discipline|1231": 231, // 心理健康教育
		// "discipline|1232": 232, // 历史与社会
		// "discipline|1233": 233, // 书法
		// "discipline|1234": 234, // 社会•法治
		// "discipline|1235": 235, // 团队活动
		// "discipline|1236": 236, // 校本课程
		// "discipline|1237": 237, // 外语
		// "discipline|1238": 238, // 劳动
		// 上面注释的待定
	}

	res, exist := disciplineCodeMap[disciplineCode]
	if !exist {
		return 79
	}
	return res
}
