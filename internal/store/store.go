package store

import (
	"errors"

	"track-geometry-service/internal/model"
)

var (
	ErrNotFound      = errors.New("记录不存在")
	ErrAlreadyExists = errors.New("记录已存在")
)

// Store 数据存储接口
type Store interface {
	CreateSection(section *model.Section) error
	GetSection(id string) (*model.Section, error)

	CreateTask(task *model.MeasurementTask) error
	GetTask(id string) (*model.MeasurementTask, error)
	UpdateTask(task *model.MeasurementTask) error
	ListTasksBySection(sectionID string) ([]model.MeasurementTask, error)

	AddReading(reading model.Reading) error
	ListReadings(taskID string) ([]model.Reading, error)
	GetLatestReading(taskID string) (*model.Reading, error)

	CreateReview(review *model.ReviewBatch) error
	GetReview(id string) (*model.ReviewBatch, error)
	UpdateReview(review *model.ReviewBatch) error

	CreateDisposal(disposal *model.DisposalOrder) error
	GetDisposal(id string) (*model.DisposalOrder, error)
	UpdateDisposal(disposal *model.DisposalOrder) error
	ListDisposalsBySection(sectionID string, onlyOpen bool) ([]model.DisposalOrder, error)

	NextVersion() int64
}
