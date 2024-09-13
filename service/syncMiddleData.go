package service

import (
	"context"
	"dreamEbagCommand/common/kafka/kafkaStruct"
	"dreamEbagCommand/global"
	"dreamEbagCommand/model/dream_model"
	"dreamEbagCommand/model/middle_model"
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
)

var schoolSemMap = map[string]string{
	"semester_type|1001": "0", // 上学期
	"semester_type|1002": "1", // 下学期
}
var classTypeMap = map[string]int{
	"class_category|1001": 0, // 行政班
	"class_category|1002": 1, // 教学班
}

type SyncMiddleDataService struct{}

func (s *SyncMiddleDataService) SyncClass(ctx context.Context, classByte []byte) (err error) {
	var classEvent = kafkaStruct.ClassEvent{}
	_ = json.Unmarshal(classByte, &classEvent)

	if classEvent.Type == Insert {
		err = InsertClass(classEvent)
	}
	if classEvent.Type == Update {
		// 更新
		err = UpdateClass(classEvent)
	}
	return

}
func InsertClass(classEvent kafkaStruct.ClassEvent) (err error) {
	// 先循环一遍获得学校id和班级id
	var schoolIds []string
	var classIds []string
	var gradeIds []int64
	for _, classF := range classEvent.Data {
		schoolIds = append(schoolIds, strconv.FormatInt(classF.SchoolID, 10))
		classIds = append(classIds, strconv.FormatInt(classF.ClassID, 10))
		gradeIds = append(gradeIds, classF.GradeID)
	}
	// 将中台学校id转换成智慧课堂学校id
	var dreamSchoolIds []string
	var schoolInfoMap map[string]SchoolMapping                       // 智慧课堂学校id和学校映射关系
	var classMappingInfoMap map[string]middle_model.SyncExternalData // 中台映射表中的classMapping
	var schoolTermMap = map[string]dream_model.RbTermEntity{}        //智慧课堂学期
	// 批量查询学校信息
	schoolInfoMap, dreamSchoolIds, err = CheckSchoolsExist(schoolIds)
	if err != nil {
		log.Printf("批量查询学校信息失败！%s\n", err.Error())
		return
	}
	//(从中台映射表中查,如果存在智慧课堂的id,说明是从智慧课堂同步过去的，就不处理了)
	classMappingInfoMap, err = CheckMiddleClassExist(classIds)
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
	var middleGradeMap = map[int64]middle_model.SchoolGrade{}
	middleGradeMap, err = GetMiddleGrade(gradeIds)
	if err != nil {
		log.Printf("批量查询中台年级信息失败！%s\n", err.Error())
		return
	}
	dataLength := len(classEvent.Data)
	var newClassData = make([]dream_model.RbClassesEntity, 0, dataLength)
	var newClassMapping = make([]dream_model.RbDreamMiddleMappingEntity, 0, dataLength)

	// 循环处理数据
	for key, class := range classEvent.Data {
		// 先验证学校是否存在
		schoolInfo, ok := schoolInfoMap[strconv.FormatInt(class.SchoolID, 10)]
		if !ok {
			fmt.Printf("当前学校Id(%d)在智慧课堂不存在,不能处理该班级(Id:%d,Name:%s)！\n", class.SchoolID, class.ClassID, class.Name)
			continue
		}
		currentTerm, termOk := schoolTermMap[strconv.FormatInt(class.SchoolID, 10)]
		if !termOk {
			fmt.Printf("当前学校Id(%d)没有学期信息,不能处理该班级(Id:%d,Name:%s)！\n", class.SchoolID, class.ClassID, class.Name)
			continue
		}

		// 判断是否已经存在
		if _, isOk := classMappingInfoMap[strconv.FormatInt(class.ClassID, 10)]; isOk {
			// 如果班级已经在智慧课堂存在了就不处理
			fmt.Printf("该班级(Id:%d,Name:%s) 在中台映射表中存在智慧课堂的id,不用处理了！\n", class.ClassID, class.Name)
			continue
		}
		// 获取学校下的年级
		classGrade, gradeOk := middleGradeMap[class.GradeID]
		if !gradeOk {
			fmt.Printf("该班级所在年级数据不存在,不能处理该班级(Id:%d,Name:%s)！\n", class.ClassID, class.Name)
			continue
		}
		// 年级id
		grade := ConvertGradeCodeInt(classGrade.GradeCode)
		if grade == 0 {
			fmt.Printf("该班级(Id:%d,Name:%s) 的年级code为空或者不符合小学初中高中的年级格式！", class.ClassID, class.Name)
			continue
		}
		// 班级名称
		var classIdx string
		classIdx, _ = ParseClassNameToGradeAndIndex(class.Name)
		// 班级名字没有匹配到数字的话,可能是教学班的名字
		var className string
		var classIdxInt int64
		// 如果是从智慧课堂同步过去的,班级名字都是带数字的（也有不带的情况)
		if class.ClassType == AcademicClass {
			classIdxInt = findMax(strconv.FormatInt(class.SchoolID, 10)) + int64(key)
			className = class.Name
		} else {
			classIdxInt, _ = strconv.ParseInt(classIdx, 10, 64)
			className = genClassName(grade, classIdxInt)

		}
		now := GetNow()
		classId := currentTerm.FFlag + genUuid()
		// 新增班级
		newClassData = append(newClassData, dream_model.RbClassesEntity{
			ID:         classId,
			SchoolID:   schoolInfo.FSchoolID,
			GradeID:    grade,
			ClassIndex: classIdxInt,
			Name:       className,
			TeacherID:  "",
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
			MiddleID:     strconv.FormatInt(class.ClassID, 10),
			TeachingType: int64(classTypeMap[class.ClassType]),
		})
		newClassMapping = append(newClassMapping, dream_model.RbDreamMiddleMappingEntity{
			DreamID:   classId,
			MiddleID:  strconv.FormatInt(class.ClassID, 10),
			Type:      1,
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
func UpdateClass(classEvent kafkaStruct.ClassEvent) (err error) {

	return
}
func (s *SyncMiddleDataService) SyncPerson(personByte []byte) {

}
func (s *SyncMiddleDataService) SyncTeacher() {

}
func (s *SyncMiddleDataService) SyncStudent() {

}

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

// 批量查询中台表获取年级数据

func GetMiddleGrade(gradeIds []int64) (map[int64]middle_model.SchoolGrade, error) {
	var err error
	var middleGradeInfo = make([]middle_model.SchoolGrade, 0)
	var middleGradeMap = make(map[int64]middle_model.SchoolGrade)
	err = global.MiddleDB.Model(middle_model.SchoolGrade{}).Where("grade_id IN (?)", gradeIds).Find(&middleGradeInfo).Error
	if err != nil {
		return nil, err
	}
	for _, grade := range middleGradeInfo {
		middleGradeMap[grade.GradeId] = grade
	}
	return middleGradeMap, nil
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

// 批量查询班级是否存在映射表中(查智慧课堂映射表)

func CheckClassExist(classIds []string) (map[string]dream_model.RbDreamMiddleMappingEntity, error) {
	var err error
	var classMappingInfo = make([]dream_model.RbDreamMiddleMappingEntity, 0)
	var classMappingMap = make(map[string]dream_model.RbDreamMiddleMappingEntity)
	err = global.DreamDB.Model(dream_model.RbDreamMiddleMappingEntity{}).Where("middle_id IN (?)", classIds).Find(&classMappingInfo).Error
	if err != nil {
		return nil, err
	}
	for _, mapping := range classMappingInfo {
		classMappingMap[mapping.MiddleID] = mapping
	}
	return classMappingMap, nil
}

// 从中台映射表中查询是否存在智慧课堂的id

func CheckMiddleClassExist(classIds []string) (map[string]middle_model.SyncExternalData, error) {
	var err error
	var classMappingInfo = make([]middle_model.SyncExternalData, 0)
	var classMappingMap = make(map[string]middle_model.SyncExternalData)
	err = global.MiddleDB.Model(middle_model.SyncExternalData{}).Where("zhongtai_id IN (?) AND data_type = 2 AND data_sources = 1", classIds).Find(&classMappingInfo).Error
	if err != nil {
		return nil, err
	}
	for _, mapping := range classMappingInfo {
		classMappingMap[mapping.ZhongtaiId] = mapping
	}
	return classMappingMap, nil
}

// 生成uuid
func genUuid() string {
	id := uuid.NewV4()
	return id.String()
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
func ConvertSexCodeInt(sexCode string) int {
	sexCodeMap := map[string]int{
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
