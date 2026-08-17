package model

import "time"

// ReviewStatus 复核批次状态
type ReviewStatus string

const (
	ReviewStatusPending   ReviewStatus = "pending"
	ReviewStatusCompleted ReviewStatus = "completed"
)

// ReviewBatch 复核批次
type ReviewBatch struct {
	ID          string        `json:"id"`
	TaskID      string        `json:"task_id"`
	TaskVersion int64         `json:"task_version"` // 复核所基于的任务版本
	Status      ReviewStatus  `json:"status"`
	Conclusion  string        `json:"conclusion,omitempty"` // passed / over_limit
	CreatedAt   time.Time     `json:"created_at"`
	CompletedAt *time.Time    `json:"completed_at,omitempty"`
}
