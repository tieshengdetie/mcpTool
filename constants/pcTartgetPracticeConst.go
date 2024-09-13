package constants

// SubjectIDs 定义了所有可能的 subject_id 列表
var SubjectIDs = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 21, 22}

var SubjectNameMap = map[int]string{
	1:  "语文",
	2:  "数学",
	3:  "英语",
	4:  "物理",
	5:  "化学",
	6:  "生物",
	7:  "道法",
	8:  "历史",
	9:  "地理",
	10: "科学",
}

var StageNameMap = map[int]string{
	1: "小学",
	2: "初中",
	3: "高中",
}
