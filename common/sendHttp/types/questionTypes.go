package types

type GetKnowledgeWrongQuestionStruct struct {
	Data  []WrongQuestionListVo `json:"data"`
	Total int64                 `json:"total"`
}
type WrongQuestionListVo struct {
	TaskID            string       `json:"task_id"`
	OriginFrom        int64        `json:"origin_from,optional"`          // 1 作业 2阅卷 3教学研
	OriginName        string       `json:"origin_name"`                   //作业/考试 名称
	Question          Question     `json:"question"`                      // 题目详情
	Grasp             int64        `json:"grasp"`                         //掌握程度
	Members           int64        `json:"members"`                       // 班级作答次数
	IsDownload        int64        `json:"is_download,omitempty"`         // 0未下载 1 已下载
	ScoreRate         float64      `json:"score_rate"`                    // 班级得分率
	GradeScoreRate    float64      `json:"grade_score_rate"`              //年级得分率
	PersonalScoreRate float64      `json:"personal_score_rate,omitempty"` //个人得分率 当传入student_id不为空时返回
	Urls              []string     `json:"urls,omitempty"`                //学生最后一次作答这个题目时的图片 现在只有平板返回
	ErrorReason       *ErrorReason `json:"error_reason,omitempty"`        //错题标注 现在只有平板返回
}
type ErrorReason struct {
	ReasonType int64  `json:"reason_type"` // 1完全不会 2粗心大意 3审题错误 4概念模糊 5思路错误 6其他
	ResonMsg   string `json:"reson_msg"`
}
type Question struct {
	CategoryName           string                     `json:"category_name,optional" doc:"题型名称"`
	CorrectAnswerAccessory *QstCorrectAnswerAccessory `bson:"correctAnswerAccessory" doc:"正确答案附加" json:"correct_answer_accessory,optional,omitempty"`
	Material               *QstMaterial               `bson:"material" doc:"大题题干" json:"material,optional,omitempty"`
	Summary                string                     `bson:"summary" doc:"总结" json:"summary,optional,omitempty"`
	Step                   string                     `bson:"step" doc:"解题步骤" json:"step,optional,omitempty"`
	Origin                 string                     `bson:"origin" doc:"题目来源" json:"origin,optional,omitempty"`
	ShortOrigin            string                     `bson:"shortOrigin" doc:"来源缩写" json:"short_origin,optional,omitempty"`
	Idea                   string                     `bson:"idea" doc:"解题思路" json:"idea,optional,omitempty"`
	Solution               string                     `bson:"solution" doc:"解题方法。包含step、idea" json:"solution,optional,omitempty"`
	Answer                 string                     `bson:"answer" doc:"参考答案。用于主观题展示" json:"answer,optional,omitempty"`
	Content                string                     `bson:"content" doc:"题干" json:"content,optional,omitempty"`
	CorrectAnswer          []string                   `bson:"correctAnswer" doc:"正确答案。用于比较" json:"correct_answer,optional,omitempty"`
	Section                []*SourceSection           `bson:"section" doc:"关联章节" json:"section,optional,omitempty"`
	Keypoint               []*Property                `bson:"keypoint" doc:"知识点" json:"keypoint,optional,omitempty"`
	Relation               []Question                 `bson:"relation" doc:"关联题。role=1,2时才有" json:"relation,optional,omitempty"`
	Region                 []QstRegion                `bson:"region" doc:"关联地区" json:"region,optional,omitempty"`
	Video2                 []int64                    `bson:"video2" doc:"解析视频id" json:"video2,optional,omitempty"`
	Accessory              []*QstAccessory            `bson:"accessory" doc:"题干附加" json:"accessory,optional,omitempty"`
	Grade                  int64                      `bson:"grade" doc:"年级。仅供参考" json:"grade,optional,omitempty"`
	RecommendTime          float64                    `bson:"recommendTime" doc:"推荐答题时间。秒" json:"recommend_time,optional,omitempty"`
	Subject                int64                      `bson:"subject" doc:"学科" json:"subject,optional,omitempty"`
	Category               int64                      `bson:"category" doc:"题目分类" json:"category,optional,omitempty"`
	Difficulty             int64                      `bson:"difficulty" doc:"难度。4-简单；6-中等；8-困难" json:"difficulty,optional,omitempty"`
	Type                   int64                      `bson:"type" doc:"题型。101-单选；102-多选；103-判断；201-客观填空；202-主观题；301-排序题；302-连线题" json:"type,optional,omitempty"`
	Role                   int64                      `bson:"role" doc:"1 大题 2 小题（大题里的小题） 0 普通题" json:"role,optional,omitempty"`
	CourseId               int64                      `bson:"courseId" doc:"课程id" json:"course_id,optional,omitempty"`
	ID                     int64                      `bson:"id" doc:"题目id" json:"id"`
	UpdateTime             int64                      `json:"update_time,optional"`
	Score                  float64                    `json:"score,optional"`
	IsCollected            int64                      `json:"is_collected,optional"`           // 0未收藏 1 已收藏  不需要传入
	Members                int64                      `json:"members,optional"`                //使用次数          不需要传入
	ScoreRate              float64                    `json:"score_rate,optional"`             //得分率0-1         不需要传入
	AreaId                 string                     `json:"area_id,omitemtpy,optional"`      // 题目来源          不需要传入
	QuestionWebsite        int64                      `json:"question_website,optional"`       // 0题目是中山题库的 1 题目是学科网的 2题目是菁优网的
	QuestionUrl            string                     `json:"question_url,optional,omitempty"` // 错题自己录入的 图片 如果有返回就不要考虑其他字段了 直接渲染图片
}

type QstRegion struct {
	Province int64 `bson:"province" json:"province,optional,omitempty"`
	City     int64 `bson:"city" json:"city,optional,omitempty"`
	District int64 `bson:"district" json:"district,optional,omitempty"`
	School   int64 `bson:"school" json:"school,optional,omitempty"`
}

type SourceSection struct {
	Name   string `bson:"name" doc:"目录名称" json:"name,optional,omitempty"`
	ID     int64  `bson:"id" doc:"目录id" json:"id,omitempty"`
	Source int64  `bson:"source" doc:"来源书本id" json:"source,optional,omitempty"`
	Status int64  `bson:"status" doc:"目录状态" json:"status,optional,omitempty"`
}

type QstAccessory struct {
	Label       string   `bson:"label" doc:"内容的标签。对应 type=181" json:"label,optional,omitempty"`
	Content     string   `bson:"content" doc:"内容（富文本）。对应 type=181" json:"content,optional,omitempty"`
	Translation string   `bson:"translation" doc:"参考译文（富文本）。对应 type=151" json:"translation,optional,omitempty"`
	Options     []string `bson:"options" doc:"选项。type=101: 纯文本；type=102: 富文本" json:"options,optional,omitempty"`
	Groups      []int64  `bson:"groups" doc:"填空位置分组。表示填空题填空位置序号（从1开始）的分组关系， 相同分组内的填空位置对应的正确答案顺序可不唯一。对应type=301" json:"groups,optional,omitempty"`
	Speech      []string `bson:"speech" doc:"音频。对应 type=201 " json:"speech,optional,omitempty"`
	Words       []string `bson:"words" doc:"核心词汇。对应 type=151" json:"words,optional,omitempty"`
	TransWords  []string `bson:"transWords" doc:"核心词汇翻译。对应type=151" json:"trans_words,optional,omitempty"`
	Type        int64    `bson:"type" doc:"附加类型。取不同值时有不同的数据" json:"type,optional,omitempty"`
}

type QstMaterial struct {
	Content   string          `bson:"content" doc:"大题题干" json:"content,optional,omitempty"`
	Accessory []*QstAccessory `bson:"accessory" doc:"大题题干附加" json:"accessory,optional,omitempty"`
	ID        int64           `bson:"id" doc:"大题id" json:"id,omitempty"`
}

type QstCorrectAnswerAccessory struct {
	Equal [][]string `bson:"equal" doc:"equal" json:"equal,optional,omitempty"`
	Label []string   `bson:"label" doc:"label" json:"label,optional,omitempty"`
}

type Property struct {
	Name   string `bson:"name"  json:"name,optional,optional"`
	ID     int64  `bson:"id"  json:"id"`
	Status int64  `bson:"status" json:"status,optional,optional"`
}
