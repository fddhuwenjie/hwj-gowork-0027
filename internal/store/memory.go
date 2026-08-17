package store

import (
	"sort"
	"sync"

	"track-geometry-service/internal/model"
)

// MemoryStore 线程安全内存存储实现
type MemoryStore struct {
	mu             sync.RWMutex
	sections       map[string]*model.Section
	tasks          map[string]*model.MeasurementTask
	readings       map[string][]model.Reading
	reviews        map[string]*model.ReviewBatch
	disposals      map[string]*model.DisposalOrder
	versionCounter int64
}

// NewMemoryStore 创建内存存储
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		sections:  make(map[string]*model.Section),
		tasks:     make(map[string]*model.MeasurementTask),
		readings:  make(map[string][]model.Reading),
		reviews:   make(map[string]*model.ReviewBatch),
		disposals: make(map[string]*model.DisposalOrder),
	}
}

func (s *MemoryStore) CreateSection(section *model.Section) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.sections[section.ID]; ok {
		return ErrAlreadyExists
	}
	s.sections[section.ID] = cloneSection(section)
	return nil
}

func (s *MemoryStore) GetSection(id string) (*model.Section, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sec, ok := s.sections[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneSection(sec), nil
}

func (s *MemoryStore) CreateTask(task *model.MeasurementTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[task.ID]; ok {
		return ErrAlreadyExists
	}
	s.tasks[task.ID] = cloneTask(task)
	return nil
}

func (s *MemoryStore) GetTask(id string) (*model.MeasurementTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	task, ok := s.tasks[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneTask(task), nil
}

func (s *MemoryStore) UpdateTask(task *model.MeasurementTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[task.ID]; !ok {
		return ErrNotFound
	}
	s.tasks[task.ID] = cloneTask(task)
	return nil
}

func (s *MemoryStore) ListTasksBySection(sectionID string) ([]model.MeasurementTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var tasks []model.MeasurementTask
	for _, t := range s.tasks {
		if t.SectionID == sectionID {
			tasks = append(tasks, *cloneTask(t))
		}
	}
	// 按创建时间排序
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].CreatedAt.Before(tasks[j].CreatedAt)
	})
	return tasks, nil
}

func (s *MemoryStore) AddReading(reading model.Reading) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.readings[reading.TaskID] = append(s.readings[reading.TaskID], reading)
	return nil
}

func (s *MemoryStore) ListReadings(taskID string) ([]model.Reading, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	readings := s.readings[taskID]
	// 返回副本，避免外部修改
	result := make([]model.Reading, len(readings))
	copy(result, readings)
	return result, nil
}

func (s *MemoryStore) GetLatestReading(taskID string) (*model.Reading, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	readings := s.readings[taskID]
	if len(readings) == 0 {
		return nil, ErrNotFound
	}
	// 因录入保证严格递增，最后一条即为最新
	latest := readings[len(readings)-1]
	return &latest, nil
}

func (s *MemoryStore) CreateReview(review *model.ReviewBatch) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.reviews[review.ID]; ok {
		return ErrAlreadyExists
	}
	s.reviews[review.ID] = cloneReview(review)
	return nil
}

func (s *MemoryStore) GetReview(id string) (*model.ReviewBatch, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	review, ok := s.reviews[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneReview(review), nil
}

func (s *MemoryStore) UpdateReview(review *model.ReviewBatch) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.reviews[review.ID]; !ok {
		return ErrNotFound
	}
	s.reviews[review.ID] = cloneReview(review)
	return nil
}

func (s *MemoryStore) CreateDisposal(disposal *model.DisposalOrder) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.disposals[disposal.ID]; ok {
		return ErrAlreadyExists
	}
	s.disposals[disposal.ID] = cloneDisposal(disposal)
	return nil
}

func (s *MemoryStore) GetDisposal(id string) (*model.DisposalOrder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	disposal, ok := s.disposals[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneDisposal(disposal), nil
}

func (s *MemoryStore) UpdateDisposal(disposal *model.DisposalOrder) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.disposals[disposal.ID]; !ok {
		return ErrNotFound
	}
	s.disposals[disposal.ID] = cloneDisposal(disposal)
	return nil
}

func (s *MemoryStore) ListDisposalsBySection(sectionID string, onlyOpen bool) ([]model.DisposalOrder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []model.DisposalOrder
	for _, d := range s.disposals {
		if d.SectionID != sectionID {
			continue
		}
		if onlyOpen && d.Status != model.DisposalStatusOpen {
			continue
		}
		result = append(result, *cloneDisposal(d))
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})
	return result, nil
}

func (s *MemoryStore) NextVersion() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.versionCounter++
	return s.versionCounter
}

func cloneSection(section *model.Section) *model.Section {
	copy := *section
	return &copy
}

func cloneTask(task *model.MeasurementTask) *model.MeasurementTask {
	copy := *task
	if task.SubmittedAt != nil {
		submittedAt := *task.SubmittedAt
		copy.SubmittedAt = &submittedAt
	}
	return &copy
}

func cloneReview(review *model.ReviewBatch) *model.ReviewBatch {
	copy := *review
	if review.CompletedAt != nil {
		completedAt := *review.CompletedAt
		copy.CompletedAt = &completedAt
	}
	return &copy
}

func cloneDisposal(disposal *model.DisposalOrder) *model.DisposalOrder {
	copy := *disposal
	if disposal.ClosedAt != nil {
		closedAt := *disposal.ClosedAt
		copy.ClosedAt = &closedAt
	}
	return &copy
}
