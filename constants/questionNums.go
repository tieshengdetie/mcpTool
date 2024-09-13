package constants

const (
	TotalQuestions        = 20
	BasicQuestions        = 10
	IntermediateQuestions = 7
	AdvancedQuestions     = 3
)
const (
	Easy           = "easy"
	RelativelyEasy = "rel_easy"
	Medium         = "medium"
	RelativelyHard = "rel_hard"
	Hard           = "hard"
)

var DifficultyLevels = map[string]string{
	Easy:           "简单",
	RelativelyEasy: "较简单",
	Medium:         "中等",
	RelativelyHard: "较困难",
	Hard:           "困难",
}
