package types

import "time"

// GetOriginFromDetailResp 不同来源数据错题正确率统计
type OriginFromDetailList struct {
	List []OriginFromDetailItem `json:"list"`
}
type OriginFromDetailItem struct {
	OriginFrom    int `json:"origin_from"`
	ScoreRate     int `json:"score_rate"`
	QuestionCount int `json:"question_count"`
}

// GetKnowledgeRecent20Resp 最近20次的作答情况
type GetKnowledgeRecent20Resp struct {
	Status int                `json:"status"`
	Data   Recent20RecordList `json:"data"`
}
type Recent20RecordList struct {
	List []Recent20Record `json:"list"`
}
type Recent20Record struct {
	TaskID        string    `json:"task_id"`
	Title         string    `json:"title"`
	ScoreRate     float64   `json:"score_rate"`
	QuestionCount int       `json:"question_count"`
	CreateAt      time.Time `json:"create_at"`
}

type ClassScoreItem struct {
	ScoreRate     float64 `json:"score_rate"`
	QuestionCount int     `json:"question_count"`
}
