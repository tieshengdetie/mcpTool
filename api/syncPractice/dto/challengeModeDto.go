package dto

// ChallengeModeRequest represents the request payload for entering challenge mode
type ChallengeModeRequest struct {
	RecordID        int64      `json:"record_id" binding:"required"`        // 记录ID
	DifficultyLevel string     `json:"difficulty_level" binding:"required"` // 挑战难度等级
	Questions       []Question `json:"questions"`                           // 题目ID列表
}
