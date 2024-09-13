package constants

// 练习时间常量
const (
	//PracticeAll     = "all"               // 全部
	ThisWeek        = "this_week"         // 本周
	ThisMonth       = "this_month"        // 本月
	LastOneMonth    = "last_one_month"    // 近一月
	LastThreeMonths = "last_three_months" // 近三月
	ThisSemester    = "this_semester"     // 本学期
)

// PracticeTimeMap 调用第三方接口时参数的映射关系(常量对应的字符串调用接口时再定义)
var PracticeTimeMap = map[string]string{
	//PracticeAll:     "全部",
	ThisWeek:        "本周",
	ThisMonth:       "本月",
	LastOneMonth:    "近一月",
	LastThreeMonths: "近三月",
	ThisSemester:    "本学期",
}

// 练习范围常量
const (
	ScopeAll = "all"     // 全部
	Last10   = "last_10" // 近10次
	Last5    = "last_5"  // 近5次
	Last3    = "last_3"  // 近3次
)

var PracticeScopeMap = map[string]int64{
	ScopeAll: 0,
	Last10:   10,
	Last5:    5,
	Last3:    3,
}

// 练习类型常量
const (
	Homework            = iota + 1 // 作业
	Exam                           // 考试
	TeachingResearch               // 教学研
	TargetedImprovement            // 靶向提升
	DailyPractice                  // 同步天天练
	SchoolCurriculum               // 校本课程
	WeakPointPractice              // 知识点薄弱练
	WrongAnswerLearning            // 错题AI学习
	WrongAnswerTraining            // 错题攻克训练
	VariationTraining              // 阅卷个测变式训练
)

var PracticeTypeMap = map[int]string{
	Homework:            "作业",       // 作业
	Exam:                "考试",       // 考试
	TeachingResearch:    "教学研",      // 教学研
	TargetedImprovement: "靶向提升",     // 靶向提升
	DailyPractice:       "同步天天练",    // 同步天天练
	SchoolCurriculum:    "校本课程",     // 校本课程
	WeakPointPractice:   "知识点薄弱练",   // 知识点薄弱练
	WrongAnswerLearning: "错题AI学习",   // 错题AI学习
	WrongAnswerTraining: "错题攻克训练",   // 错题攻克训练
	VariationTraining:   "阅卷个测变式训练", // 阅卷个测变式训练
}

const (
	HomeWorkReq  = iota + 1 //作业入参
	ExamReq                 //考试入参
	QuizReq                 // 测验入参
	SelfStudyReq            //自学入参
)
const Quiz = 110      //测验
const SelfStudy = 120 // 自主学习
// TaskTypeMap 需要单独计算的
var TaskTypeMap = map[int]string{
	Homework: "作业", // 作业
	Exam:     "考试", //考试
}
var TaskTypeSlice = []int{
	Homework, // 作业
	Exam,     //考试
}

// QuizTypeMap QuizTypeSlice  测验包含的任务类型
var QuizTypeMap = map[int]string{
	TeachingResearch:    "教学研",  // 教学研
	TargetedImprovement: "靶向提升", // 靶向提升
}
var QuizTypeSlice = []int{
	TeachingResearch,    // 教学研
	TargetedImprovement, // 靶向提升
}

// SelfStudyTypeMap  自主学习的类型包括
var SelfStudyTypeMap = map[int]string{
	DailyPractice:       "同步天天练",    // 同步天天练
	SchoolCurriculum:    "校本课程",     // 校本课程
	WeakPointPractice:   "知识点薄弱练",   // 知识点薄弱练
	WrongAnswerLearning: "错题AI学习",   // 错题AI学习
	WrongAnswerTraining: "错题攻克训练",   // 错题攻克训练
	VariationTraining:   "阅卷个测变式训练", // 阅卷个测变式训练
}
var SelfStudyTypeSlice = []int{
	DailyPractice,       // 同步天天练
	SchoolCurriculum,    // 校本课程
	WeakPointPractice,   // 知识点薄弱练
	WrongAnswerLearning, // 错题AI学习
	WrongAnswerTraining, // 错题攻克训练
	VariationTraining,   // 阅卷个测变式训练
}

// 比较范围常量
const (
	ClassAverage = "class_average" // 班级平均正确率
	GradeAverage = "grade_average" // 年级平均正确率
	GradeTop10   = "grade_top10"   // 年级前10%学生平均正确率
	GradeTop30   = "grade_top30"   // 年级前30%学生平均正确率
)

var CompareScopeMap = map[string]int{
	ClassAverage: 0,
	GradeAverage: 0,
	GradeTop10:   10,
	GradeTop30:   30,
}

// 题目答题状态
const (
	AllCorrect       = 2 // 全对
	PartiallyCorrect = 1 // 半对
	AllIncorrect     = 0 // 全错
	EveryScore       = 2 //每道题的分数
)

var AnswerStatusScoreMap = map[int64]float32{
	AllCorrect:       2, // 2分
	PartiallyCorrect: 1, // 1分
	AllIncorrect:     0, // 0分
}

// 年级和学段的对应关系
var GradeAndStageMap = map[int]int{
	1:  1, // 一年级
	2:  1, // 二年级
	3:  1, // 三年级
	4:  1, // 四年级
	5:  1, // 五年级
	6:  1, // 六年级
	7:  2, // 七年级
	8:  2, // 八年级
	9:  2, // 九年级
	10: 3, // 高一
	11: 3, // 高二
	12: 3, // 高三
}
