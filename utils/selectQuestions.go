package utils

import (
	"dreamEbagCommand/api/syncPractice/dto"
	"dreamEbagCommand/model/sync_model"
	"fmt"
	"math/rand"
	"time"
)

// shuffleQuestions 随机打乱题目顺序
func shuffleQuestions(questions []dto.Question) []dto.Question {
	rand.Seed(time.Now().UnixNano())
	shuffled := make([]dto.Question, len(questions))
	copy(shuffled, questions)
	rand.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
	return shuffled
}

// convertDifficultyLevels 将题目难度等级进行转换
func convertDifficultyLevels(questions []dto.Question) []dto.Question {
	for i, q := range questions {
		switch q.Level {
		case "easy", "rel_easy":
			questions[i].Level = "basic"
		case "medium":
			questions[i].Level = "intermediate"
		case "rel_hard", "hard":
			questions[i].Level = "advanced"
		}
	}
	return questions
}

// ConvertSyncDifficultyLevels 将题目难度等级进行转换
func ConvertSyncDifficultyLevels(questions []*sync_model.SyncQuestionsEntity) []*sync_model.SyncQuestionsEntity {
	for _, q := range questions {
		switch q.Level {
		case "easy", "rel_easy":
			q.Level = "basic"
		case "medium":
			q.Level = "intermediate"
		case "rel_hard", "hard":
			q.Level = "advanced"
		}
	}
	return questions
}

// ConvertActualCounts 将题目难度统计进行转换
func ConvertActualCounts(actualCounts map[string]int64) map[string]int64 {
	convertedCounts := map[string]int64{
		"basic":        0,
		"intermediate": 0,
		"advanced":     0,
	}

	for level, count := range actualCounts {
		switch level {
		case "easy", "rel_easy":
			convertedCounts["basic"] += count
		case "medium":
			convertedCounts["intermediate"] += count
		case "rel_hard", "hard":
			convertedCounts["advanced"] += count
		}
	}

	return convertedCounts
}

func SelectQuestions(recordID int64, totalQuestions int64, basicQuestions int64, intermediateQuestions int64, advancedQuestions int64, questions []dto.Question) (selectedQuestions []*sync_model.SyncQuestionsEntity, actualBasic int64, actualIntermediate int64, actualAdvanced int64, err error) {
	sequence := int64(1) // 题目序号从1开始

	// 将题目按难度分组
	var basicQues []dto.Question        // 初级题目列表
	var intermediateQues []dto.Question // 中级题目列表
	var advancedQues []dto.Question     // 高级题目列表

	// 将题目难度等级进行转换
	questions = convertDifficultyLevels(questions)
	// 打乱所有的题目顺序
	shuffledQuestions := shuffleQuestions(questions)

	for _, q := range shuffledQuestions { // 遍历请求中的所有题目
		switch q.Level { // 根据题目的难度进行分类
		case "basic":
			basicQues = append(basicQues, q) // 加入到初级题目列表
		case "intermediate":
			intermediateQues = append(intermediateQues, q) // 加入到中级题目列表
		case "advanced":
			advancedQues = append(advancedQues, q) // 加入到高级题目列表
		}
	}

	// 从指定数量的题目中选择题目，如果题目数量不够则返回剩余题目，第二个返回值表示是否耗尽
	selectQuestions := func(questions *[]dto.Question, count int64) ([]dto.Question, bool) {
		var selected []dto.Question
		if int64(len(*questions)) <= count { // 如果题目数量小于等于需要的数量
			selected = append(selected, *questions...) // 全部选择
			*questions = nil                           // 清空原题目列表
			return selected, true                      // 返回已选题目和耗尽标志
		} else {
			selected = append(selected, (*questions)[:count]...) // 否则选择前count个题目
			*questions = (*questions)[count:]                    // 剩余题目更新为未选择的部分
			return selected, false                               // 返回已选题目和未耗尽标志
		}
	}

	totalQuestionsNeeded := totalQuestions

	remainingBasic := basicQuestions
	remainingIntermediate := intermediateQuestions
	remainingAdvanced := advancedQuestions

	addSelectedQuestions := func(level string, selected []dto.Question, totalNeeded *int64, remaining *int64) {
		for _, q := range selected {
			selectedQuestions = append(selectedQuestions, &sync_model.SyncQuestionsEntity{
				QuestionID: q.QuestionID,
				RecordID:   recordID,
				Level:      level,
				Sequence:   sequence,
			})
			sequence++     // 增加序号
			*totalNeeded-- // 减少剩余需要的题数
			*remaining--   // 减少该类型剩余需要的题数
		}
	}

	selectedBasic, basicExhausted := selectQuestions(&basicQues, remainingBasic)
	addSelectedQuestions("basic", selectedBasic, &totalQuestionsNeeded, &remainingBasic)

	selectedIntermediate, intermediateExhausted := selectQuestions(&intermediateQues, remainingIntermediate)
	addSelectedQuestions("intermediate", selectedIntermediate, &totalQuestionsNeeded, &remainingIntermediate)

	selectedAdvanced, advancedExhausted := selectQuestions(&advancedQues, remainingAdvanced)
	addSelectedQuestions("advanced", selectedAdvanced, &totalQuestionsNeeded, &remainingAdvanced)

	// 用其他类型的题目补足不足的部分
	if totalQuestionsNeeded > 0 {
		if basicExhausted || remainingBasic == 0 {
			selectedIntermediate, intermediateExhausted = selectQuestions(&intermediateQues, totalQuestionsNeeded)
			addSelectedQuestions("intermediate", selectedIntermediate, &totalQuestionsNeeded, &remainingIntermediate)
			if totalQuestionsNeeded > 0 {
				selectedAdvanced, _ = selectQuestions(&advancedQues, totalQuestionsNeeded)
				addSelectedQuestions("advanced", selectedAdvanced, &totalQuestionsNeeded, &remainingAdvanced)
			}
		}

		if intermediateExhausted || remainingIntermediate == 0 {
			selectedBasic, basicExhausted = selectQuestions(&basicQues, totalQuestionsNeeded)
			addSelectedQuestions("basic", selectedBasic, &totalQuestionsNeeded, &remainingBasic)
			if totalQuestionsNeeded > 0 {
				selectedAdvanced, _ = selectQuestions(&advancedQues, totalQuestionsNeeded)
				addSelectedQuestions("advanced", selectedAdvanced, &totalQuestionsNeeded, &remainingAdvanced)
			}
		}

		if advancedExhausted || remainingAdvanced == 0 {
			selectedBasic, basicExhausted = selectQuestions(&basicQues, totalQuestionsNeeded)
			addSelectedQuestions("basic", selectedBasic, &totalQuestionsNeeded, &remainingBasic)
			if totalQuestionsNeeded > 0 {
				selectedIntermediate, _ = selectQuestions(&intermediateQues, totalQuestionsNeeded)
				addSelectedQuestions("intermediate", selectedIntermediate, &totalQuestionsNeeded, &remainingIntermediate)
			}
		}
	}

	actualBasic = basicQuestions - remainingBasic                      // 实际插入的初级题目数量
	actualIntermediate = intermediateQuestions - remainingIntermediate // 实际插入的中级题目数量
	actualAdvanced = advancedQuestions - remainingAdvanced             // 实际插入的高级题目数量
	// 打印调试信息
	//fmt.Printf("Selected Basic Questions: %d\n", actualBasic)
	//fmt.Printf("Selected Intermediate Questions: %d\n", actualIntermediate)
	//fmt.Printf("Selected Advanced Questions: %d\n", actualAdvanced)
	return selectedQuestions, actualBasic, actualIntermediate, actualAdvanced, nil // 返回实际插入的题目数量
}

// SelectQuestionsWithoutSupplement 处理题目数小于20的情况
func SelectQuestionsWithoutSupplement(recordID int64, totalQuestions int64, basicQuestions int64, intermediateQuestions int64, advancedQuestions int64, questions []dto.Question) (selectedQuestions []*sync_model.SyncQuestionsEntity, actualBasic int64, actualIntermediate int64, actualAdvanced int64, err error) {
	sequence := int64(1) // 题目序号从1开始

	var basicQues []dto.Question        // 初级题目列表
	var intermediateQues []dto.Question // 中级题目列表
	var advancedQues []dto.Question     // 高级题目列表

	// 将题目难度等级进行转换
	questions = convertDifficultyLevels(questions)
	// 打乱所有的题目顺序
	shuffledQuestions := shuffleQuestions(questions)

	for _, q := range shuffledQuestions { // 遍历请求中的所有题目
		switch q.Level { // 根据题目的难度进行分类
		case "basic":
			basicQues = append(basicQues, q) // 加入到初级题目列表
		case "intermediate":
			intermediateQues = append(intermediateQues, q) // 加入到中级题目列表
		case "advanced":
			advancedQues = append(advancedQues, q) // 加入到高级题目列表
		}
	}

	totalQuestionsNeeded := totalQuestions

	remainingBasic := basicQuestions
	remainingIntermediate := intermediateQuestions
	remainingAdvanced := advancedQuestions

	addSelectedQuestions := func(level string, selected []dto.Question, totalNeeded *int64, remaining *int64) {
		for _, q := range selected {
			selectedQuestions = append(selectedQuestions, &sync_model.SyncQuestionsEntity{
				QuestionID: q.QuestionID,
				RecordID:   recordID,
				Level:      level,
				Sequence:   sequence,
			})
			sequence++     // 增加序号
			*totalNeeded-- // 减少剩余需要的题数
			*remaining--   // 减少该类型剩余需要的题数
		}
	}

	selectQuestions := func(questions *[]dto.Question, count int64) ([]dto.Question, bool) {
		var selected []dto.Question
		if int64(len(*questions)) <= count { // 如果题目数量小于等于需要的数量
			selected = append(selected, *questions...) // 全部选择
			return selected, true                      // 返回已选题目和耗尽标志
		} else {
			selected = append(selected, (*questions)[:count]...) // 否则选择前count个题目
			*questions = (*questions)[count:]                    // 剩余题目更新为未选择的部分
			return selected, false                               // 返回已选题目和未耗尽标志
		}
	}

	selectedBasic, _ := selectQuestions(&basicQues, remainingBasic)
	addSelectedQuestions("basic", selectedBasic, &totalQuestionsNeeded, &remainingBasic)

	selectedIntermediate, _ := selectQuestions(&intermediateQues, remainingIntermediate)
	addSelectedQuestions("intermediate", selectedIntermediate, &totalQuestionsNeeded, &remainingIntermediate)

	selectedAdvanced, _ := selectQuestions(&advancedQues, remainingAdvanced)
	addSelectedQuestions("advanced", selectedAdvanced, &totalQuestionsNeeded, &remainingAdvanced)

	actualBasic = basicQuestions - remainingBasic
	actualIntermediate = intermediateQuestions - remainingIntermediate
	actualAdvanced = advancedQuestions - remainingAdvanced

	return selectedQuestions, actualBasic, actualIntermediate, actualAdvanced, nil
}

//// SelectChallengeQuestions 选择挑战模式下的题目
//func SelectChallengeQuestions(recordID int64, difficultyLevel string, questions []dto.Question) (selectedQuestions []*model.SyncQuestionsEntity, actualCounts map[string]int64, err error) {
//	const totalQuestionsNeeded = 20
//	sequence := int64(1) // 题目序号从1开始
//
//	// 打乱所有的题目顺序
//	shuffledQuestions := shuffleQuestions(questions)
//
//	// 将题目按难度分组
//	var easyQues []dto.Question
//	var relEasyQues []dto.Question
//	var mediumQues []dto.Question
//	var relHardQues []dto.Question
//	var hardQues []dto.Question
//
//	for _, q := range shuffledQuestions {
//		switch q.Level {
//		case "easy":
//			easyQues = append(easyQues, q)
//		case "rel_easy":
//			relEasyQues = append(relEasyQues, q)
//		case "medium":
//			mediumQues = append(mediumQues, q)
//		case "rel_hard":
//			relHardQues = append(relHardQues, q)
//		case "hard":
//			hardQues = append(hardQues, q)
//		}
//	}
//
//	// 根据挑战等级来确定优先级和相邻等级
//	var primaryQues, secondaryQues, tertiaryQues, quaternaryQues, quinaryQues []dto.Question
//	var adjacentFirst, adjacentSecond []dto.Question
//
//	switch difficultyLevel {
//	case "easy":
//		primaryQues, secondaryQues, tertiaryQues, quaternaryQues, quinaryQues = easyQues, relEasyQues, mediumQues, relHardQues, hardQues
//		adjacentFirst = relEasyQues
//	case "rel_easy":
//		primaryQues, secondaryQues, tertiaryQues, quaternaryQues, quinaryQues = relEasyQues, easyQues, mediumQues, relHardQues, hardQues
//		adjacentFirst, adjacentSecond = easyQues, mediumQues
//	case "medium":
//		primaryQues, secondaryQues, tertiaryQues, quaternaryQues, quinaryQues = mediumQues, relEasyQues, easyQues, relHardQues, hardQues
//		adjacentFirst, adjacentSecond = relEasyQues, relHardQues
//	case "rel_hard":
//		primaryQues, secondaryQues, tertiaryQues, quaternaryQues, quinaryQues = relHardQues, mediumQues, relEasyQues, easyQues, hardQues
//		adjacentFirst, adjacentSecond = mediumQues, hardQues
//	case "hard":
//		primaryQues, secondaryQues, tertiaryQues, quaternaryQues, quinaryQues = hardQues, relHardQues, mediumQues, relEasyQues, easyQues
//		adjacentFirst = relHardQues
//	default:
//		err = fmt.Errorf("invalid difficulty level: %s", difficultyLevel)
//		return nil, nil, err
//	}
//
//	actualCounts = map[string]int64{
//		"easy":     0,
//		"rel_easy": 0,
//		"medium":   0,
//		"rel_hard": 0,
//		"hard":     0,
//	}
//
//	selectedSet := make(map[string]bool) // 用于记录已经被选择过的题目
//
//	addSelectedQuestions := func(selected []dto.Question) {
//		for _, q := range selected {
//			if !selectedSet[q.QuestionID] { // 检查题目是否已经被选择过
//				selectedQuestions = append(selectedQuestions, &model.SyncQuestionsEntity{
//					QuestionID: q.QuestionID,
//					RecordID:   recordID,
//					Level:      q.Level,
//					Sequence:   sequence,
//				})
//				sequence++
//				actualCounts[q.Level]++
//				selectedSet[q.QuestionID] = true // 标记该题目已经被选择过
//			}
//		}
//	}
//
//	selectQuestions := func(source *[]dto.Question, count int64) []dto.Question {
//		var selected []dto.Question
//		for count > 0 && len(*source) > 0 {
//			q := (*source)[0]
//			*source = (*source)[1:]
//			if !selectedSet[q.QuestionID] {
//				selected = append(selected, q)
//				count--
//			}
//		}
//		return selected
//	}
//
//	remainingQuestions := int64(totalQuestionsNeeded)
//
//	// 选择主难度的题目
//	selectedPrimary := selectQuestions(&primaryQues, remainingQuestions)
//	addSelectedQuestions(selectedPrimary)
//	remainingQuestions -= int64(len(selectedPrimary))
//
//	// 优先从相邻第一级获取题目
//	if remainingQuestions > 0 && adjacentFirst != nil {
//		selectedAdjacentFirst := selectQuestions(&adjacentFirst, remainingQuestions)
//		addSelectedQuestions(selectedAdjacentFirst)
//		remainingQuestions -= int64(len(selectedAdjacentFirst))
//	}
//
//	// 其次从相邻第二级获取题目
//	if remainingQuestions > 0 && adjacentSecond != nil {
//		selectedAdjacentSecond := selectQuestions(&adjacentSecond, remainingQuestions)
//		addSelectedQuestions(selectedAdjacentSecond)
//		remainingQuestions -= int64(len(selectedAdjacentSecond))
//	}
//
//	// 从次优难度获取题目
//	if remainingQuestions > 0 {
//		selectedSecondary := selectQuestions(&secondaryQues, remainingQuestions)
//		addSelectedQuestions(selectedSecondary)
//		remainingQuestions -= int64(len(selectedSecondary))
//
//		if remainingQuestions > 0 {
//			selectedTertiary := selectQuestions(&tertiaryQues, remainingQuestions)
//			addSelectedQuestions(selectedTertiary)
//			remainingQuestions -= int64(len(selectedTertiary))
//
//			if remainingQuestions > 0 {
//				selectedQuaternary := selectQuestions(&quaternaryQues, remainingQuestions)
//				addSelectedQuestions(selectedQuaternary)
//				remainingQuestions -= int64(len(selectedQuaternary))
//
//				if remainingQuestions > 0 {
//					selectedQuinary := selectQuestions(&quinaryQues, remainingQuestions)
//					addSelectedQuestions(selectedQuinary)
//					remainingQuestions -= int64(len(selectedQuinary))
//				}
//			}
//		}
//	}
//
//	if remainingQuestions > 0 {
//		return nil, nil, fmt.Errorf("not enough questions to meet the required number of %d", totalQuestionsNeeded)
//	}
//
//	return selectedQuestions, actualCounts, nil
//}

func SelectChallengeQuestions(recordID int64, difficultyLevel string, questions []dto.Question) (selectedQuestions []*sync_model.SyncQuestionsEntity, actualCounts map[string]int64, err error) {
	const totalQuestionsNeeded = 20
	sequence := int64(1) // 题目序号从1开始

	// 打乱所有的题目顺序
	shuffledQuestions := shuffleQuestions(questions)

	// 将题目按难度分组
	var easyQues []dto.Question
	var mediumQues []dto.Question
	var hardQues []dto.Question

	for _, q := range shuffledQuestions {
		switch q.Level {
		case "easy":
			easyQues = append(easyQues, q)
		case "medium":
			mediumQues = append(mediumQues, q)
		case "hard":
			hardQues = append(hardQues, q)
		}
	}

	actualCounts = map[string]int64{
		"easy":   0,
		"medium": 0,
		"hard":   0,
	}

	selectedSet := make(map[string]bool) // 用于记录已经被选择过的题目

	addSelectedQuestions := func(selected []dto.Question) {
		for _, q := range selected {
			if !selectedSet[q.QuestionID] { // 检查题目是否已经被选择过
				selectedQuestions = append(selectedQuestions, &sync_model.SyncQuestionsEntity{
					QuestionID: q.QuestionID,
					RecordID:   recordID,
					Level:      q.Level,
					Sequence:   sequence,
				})
				sequence++
				actualCounts[q.Level]++
				selectedSet[q.QuestionID] = true // 标记该题目已经被选择过
			}
		}
	}

	selectQuestions := func(source *[]dto.Question, count int64) []dto.Question {
		var selected []dto.Question
		for count > 0 && len(*source) > 0 {
			q := (*source)[0]
			*source = (*source)[1:]
			if !selectedSet[q.QuestionID] {
				selected = append(selected, q)
				count--
			}
		}
		return selected
	}

	allocateQuestions := func(primarySource *[]dto.Question, primaryCount int64, secondarySource *[]dto.Question, secondaryCount int64, tertiarySource *[]dto.Question, tertiaryCount int64) error {
		remainingQuestions := totalQuestionsNeeded

		// Primary allocation
		selectedPrimary := selectQuestions(primarySource, primaryCount)
		addSelectedQuestions(selectedPrimary)
		primaryShortage := primaryCount - int64(len(selectedPrimary))
		remainingQuestions -= len(selectedPrimary)

		// Secondary allocation
		selectedSecondary := selectQuestions(secondarySource, secondaryCount+primaryShortage)
		addSelectedQuestions(selectedSecondary)
		secondaryShortage := secondaryCount + primaryShortage - int64(len(selectedSecondary))
		remainingQuestions -= len(selectedSecondary)

		// Tertiary allocation
		if remainingQuestions > 0 {
			selectedTertiary := selectQuestions(tertiarySource, tertiaryCount+secondaryShortage)
			addSelectedQuestions(selectedTertiary)
			if len(selectedTertiary) < int(tertiaryCount+secondaryShortage) {
				return fmt.Errorf("not enough questions to meet the required number of %d", totalQuestionsNeeded)
			}
		}

		return nil
	}

	switch difficultyLevel {
	case "easy":
		err = allocateQuestions(&easyQues, 12, &mediumQues, 8, &hardQues, 0)
	case "rel_easy":
		err = allocateQuestions(&easyQues, 8, &mediumQues, 12, &hardQues, 0)
	case "medium":
		err = allocateQuestions(&mediumQues, 16, &hardQues, 4, &easyQues, 0)
	case "rel_hard":
		err = allocateQuestions(&mediumQues, 14, &hardQues, 6, &easyQues, 0)
	case "hard":
		err = allocateQuestions(&hardQues, 12, &mediumQues, 8, &easyQues, 0)
	default:
		err = fmt.Errorf("invalid difficulty level: %s", difficultyLevel)
	}

	if err != nil {
		return nil, nil, err
	}

	return selectedQuestions, actualCounts, nil
}
