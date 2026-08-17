package model

import "time"

// DisposalStatus 处置单状态
type DisposalStatus string

const (
	DisposalStatusOpen   DisposalStatus = "open"
	DisposalStatusClosed DisposalStatus = "closed"
)

// DisposalLevel 处置等级
type DisposalLevel string

const (
	DisposalLevelNone     DisposalLevel = "none"
	DisposalLevelWarning  DisposalLevel = "warning"
	DisposalLevelMinor    DisposalLevel = "minor"
	DisposalLevelMajor    DisposalLevel = "major"
	DisposalLevelCritical DisposalLevel = "critical"
)

// DisposalOrder 超限处置单
type DisposalOrder struct {
	ID            string         `json:"id"`
	SectionID     string         `json:"section_id"`
	TaskID        string         `json:"task_id"`
	ReviewBatchID string         `json:"review_batch_id"`
	Level         DisposalLevel  `json:"level"`
	Status        DisposalStatus `json:"status"`
	Description   string         `json:"description"`
	CreatedAt     time.Time      `json:"created_at"`
	ClosedAt      *time.Time     `json:"closed_at,omitempty"`
}
