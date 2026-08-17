package model

import "time"

// TaskStatus 测量任务状态
type TaskStatus string

const (
	TaskStatusCreated     TaskStatus = "created"
	TaskStatusRecording   TaskStatus = "recording"
	TaskStatusSubmitted   TaskStatus = "submitted"
	TaskStatusUnderReview TaskStatus = "under_review"
	TaskStatusReviewed    TaskStatus = "reviewed"
)

// MeasurementTask 测量任务
type MeasurementTask struct {
	ID          string     `json:"id"`
	SectionID   string     `json:"section_id"`
	Status      TaskStatus `json:"status"`
	Version     int64      `json:"version"` // 提交时生成版本号
	CreatedAt   time.Time  `json:"created_at"`
	SubmittedAt *time.Time `json:"submitted_at,omitempty"`
}
