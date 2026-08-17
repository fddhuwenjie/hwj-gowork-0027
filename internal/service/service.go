package service

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"track-geometry-service/internal/model"
	"track-geometry-service/internal/store"
)

var (
	ErrInvalidMileage    = errors.New("里程不在区段范围内或未严格递增")
	ErrTaskNotModifiable = errors.New("任务已提交，读数不可改动")
	ErrVersionMismatch   = errors.New("复核版本与当前任务版本不一致")
)

// RiskSummary 区段风险摘要
type RiskSummary struct {
	SectionID             string              `json:"section_id"`
	HighestOpenLevel      model.DisposalLevel `json:"highest_open_level"`
	LatestMeasurementTime *time.Time          `json:"latest_measurement_time,omitempty"`
	OpenDisposalCount     int                 `json:"open_disposal_count"`
}

// Service 业务服务
type Service struct {
	store store.Store
	mu    sync.RWMutex
}

// NewService 创建服务
func NewService(s store.Store) *Service {
	return &Service{store: s}
}

// CreateSection 创建区段
func (s *Service) CreateSection(id, name string, start, end float64) (*model.Section, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(id) == "" || strings.TrimSpace(name) == "" || !finite(start, end) {
		return nil, fmt.Errorf("区段 ID、名称和里程必须有效")
	}
	if start >= end {
		return nil, fmt.Errorf("起始里程必须小于结束里程")
	}
	sec := &model.Section{
		ID:           id,
		Name:         name,
		StartMileage: start,
		EndMileage:   end,
	}
	if err := s.store.CreateSection(sec); err != nil {
		return nil, err
	}
	return sec, nil
}

// CreateTask 创建测量任务
func (s *Service) CreateTask(id, sectionID string) (*model.MeasurementTask, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(id) == "" || strings.TrimSpace(sectionID) == "" {
		return nil, fmt.Errorf("任务 ID 和区段 ID 不能为空")
	}
	if _, err := s.store.GetSection(sectionID); err != nil {
		return nil, fmt.Errorf("区段不存在: %w", err)
	}
	task := &model.MeasurementTask{
		ID:        id,
		SectionID: sectionID,
		Status:    model.TaskStatusCreated,
		CreatedAt: time.Now(),
	}
	if err := s.store.CreateTask(task); err != nil {
		return nil, err
	}
	return task, nil
}

// AddReading 添加读数
func (s *Service) AddReading(taskID string, mileage, vertical, lateral float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(taskID) == "" || !finite(mileage, vertical, lateral) {
		return fmt.Errorf("任务 ID 和读数必须有效")
	}
	task, err := s.store.GetTask(taskID)
	if err != nil {
		return err
	}
	// 提交后不可改动
	if task.Status == model.TaskStatusSubmitted ||
		task.Status == model.TaskStatusUnderReview ||
		task.Status == model.TaskStatusReviewed {
		return ErrTaskNotModifiable
	}
	// 状态为 created 或 recording 才可添加
	if task.Status != model.TaskStatusCreated && task.Status != model.TaskStatusRecording {
		return fmt.Errorf("任务状态不允许添加读数")
	}

	section, err := s.store.GetSection(task.SectionID)
	if err != nil {
		return err
	}
	// 边界校验
	if mileage < section.StartMileage || mileage > section.EndMileage {
		return ErrInvalidMileage
	}
	// 严格递增校验
	latest, _ := s.store.GetLatestReading(taskID)
	if latest != nil && mileage <= latest.Mileage {
		return ErrInvalidMileage
	}

	reading := model.Reading{
		TaskID:   taskID,
		Mileage:  mileage,
		Vertical: vertical,
		Lateral:  lateral,
	}
	if err := s.store.AddReading(reading); err != nil {
		return err
	}

	// 若任务状态为 created，则更新为 recording
	if task.Status == model.TaskStatusCreated {
		task.Status = model.TaskStatusRecording
		if err := s.store.UpdateTask(task); err != nil {
			return err
		}
	}
	return nil
}

// SubmitTask 提交任务
func (s *Service) SubmitTask(taskID string) (*model.MeasurementTask, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	task, err := s.store.GetTask(taskID)
	if err != nil {
		return nil, err
	}
	if task.Status != model.TaskStatusRecording {
		return nil, fmt.Errorf("任务状态必须为 recording 才能提交，当前: %s", task.Status)
	}
	readings, _ := s.store.ListReadings(taskID)
	if len(readings) == 0 {
		return nil, fmt.Errorf("任务没有任何读数，无法提交")
	}

	now := time.Now()
	task.Version = s.store.NextVersion()
	task.Status = model.TaskStatusSubmitted
	task.SubmittedAt = &now
	if err := s.store.UpdateTask(task); err != nil {
		return nil, err
	}
	return task, nil
}

// CreateReview 创建复核批次
func (s *Service) CreateReview(taskID, reviewID string) (*model.ReviewBatch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(reviewID) == "" {
		return nil, fmt.Errorf("复核 ID 不能为空")
	}
	task, err := s.store.GetTask(taskID)
	if err != nil {
		return nil, err
	}
	if task.Status != model.TaskStatusSubmitted {
		return nil, fmt.Errorf("任务状态必须为 submitted 才能创建复核，当前: %s", task.Status)
	}

	review := &model.ReviewBatch{
		ID:          reviewID,
		TaskID:      taskID,
		TaskVersion: task.Version,
		Status:      model.ReviewStatusPending,
		CreatedAt:   time.Now(),
	}
	if err := s.store.CreateReview(review); err != nil {
		return nil, err
	}

	task.Status = model.TaskStatusUnderReview
	if err := s.store.UpdateTask(task); err != nil {
		return nil, err
	}
	return review, nil
}

// CompleteReview 完成复核，conclusion 为 passed 或 over_limit
func (s *Service) CompleteReview(reviewID, conclusion string) (*model.ReviewBatch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	review, err := s.store.GetReview(reviewID)
	if err != nil {
		return nil, err
	}
	if review.Status != model.ReviewStatusPending {
		return nil, fmt.Errorf("复核状态必须为 pending")
	}
	task, err := s.store.GetTask(review.TaskID)
	if err != nil {
		return nil, err
	}
	// 版本隔离：必须基于同一版本数据
	tasks, err := s.store.ListTasksBySection(task.SectionID)
	if err != nil {
		return nil, err
	}
	latestVersion := task.Version
	for _, candidate := range tasks {
		if candidate.Version > latestVersion {
			latestVersion = candidate.Version
		}
	}
	if latestVersion != review.TaskVersion {
		return nil, ErrVersionMismatch
	}
	readings, err := s.store.ListReadings(review.TaskID)
	if err != nil {
		return nil, err
	}
	level, desc := maxDisposalLevel(readings)
	switch conclusion {
	case "passed":
		if level != model.DisposalLevelNone {
			return nil, fmt.Errorf("读数存在超限，复核结论不能为 passed")
		}
	case "over_limit":
		if level == model.DisposalLevelNone {
			return nil, fmt.Errorf("读数未超限，复核结论不能为 over_limit")
		}
	default:
		return nil, fmt.Errorf("复核结论必须为 passed 或 over_limit")
	}

	now := time.Now()
	review.Status = model.ReviewStatusCompleted
	review.Conclusion = conclusion
	review.CompletedAt = &now
	if err := s.store.UpdateReview(review); err != nil {
		return nil, err
	}

	task.Status = model.TaskStatusReviewed
	if err := s.store.UpdateTask(task); err != nil {
		return nil, err
	}

	// 如果超限，生成处置单
	if conclusion == "over_limit" {
		id := fmt.Sprintf("D-%s", reviewID)
		disposal := &model.DisposalOrder{
			ID:            id,
			SectionID:     task.SectionID,
			TaskID:        task.ID,
			ReviewBatchID: review.ID,
			Level:         level,
			Status:        model.DisposalStatusOpen,
			Description:   desc,
			CreatedAt:     now,
		}
		if err := s.store.CreateDisposal(disposal); err != nil {
			return nil, err
		}
	}
	return review, nil
}

// CloseDisposal 关闭处置单
func (s *Service) CloseDisposal(disposalID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	disposal, err := s.store.GetDisposal(disposalID)
	if err != nil {
		return err
	}
	if disposal.Status != model.DisposalStatusOpen {
		return fmt.Errorf("处置单状态必须为 open 才能关闭")
	}
	now := time.Now()
	disposal.Status = model.DisposalStatusClosed
	disposal.ClosedAt = &now
	return s.store.UpdateDisposal(disposal)
}

// GetSectionRiskSummary 获取区段风险摘要
func (s *Service) GetSectionRiskSummary(sectionID string) (*RiskSummary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, err := s.store.GetSection(sectionID); err != nil {
		return nil, err
	}

	// 最近测量时间
	var latestTime *time.Time
	tasks, _ := s.store.ListTasksBySection(sectionID)
	for _, t := range tasks {
		if t.SubmittedAt != nil {
			if latestTime == nil || t.SubmittedAt.After(*latestTime) {
				latestTime = t.SubmittedAt
			}
		}
	}

	// 未关闭处置单
	openDisposals, _ := s.store.ListDisposalsBySection(sectionID, true)
	highest := model.DisposalLevelNone
	for _, d := range openDisposals {
		if levelRank(d.Level) > levelRank(highest) {
			highest = d.Level
		}
	}

	return &RiskSummary{
		SectionID:             sectionID,
		HighestOpenLevel:      highest,
		LatestMeasurementTime: latestTime,
		OpenDisposalCount:     len(openDisposals),
	}, nil
}

// maxDisposalLevel 根据读数计算最大超限等级
func maxDisposalLevel(readings []model.Reading) (model.DisposalLevel, string) {
	highest := model.DisposalLevelNone
	desc := ""
	for _, r := range readings {
		vLevel, vDesc := classifyValue(r.Vertical, "高低")
		lLevel, lDesc := classifyValue(r.Lateral, "轨向")
		if levelRank(vLevel) > levelRank(highest) {
			highest = vLevel
			desc = vDesc
		}
		if levelRank(lLevel) > levelRank(highest) {
			highest = lLevel
			desc = lDesc
		}
	}
	return highest, desc
}

func classifyValue(value float64, metric string) (model.DisposalLevel, string) {
	abs := value
	if abs < 0 {
		abs = -abs
	}
	switch {
	case abs >= 10:
		return model.DisposalLevelCritical, fmt.Sprintf("%s超限危急 %.2fmm", metric, abs)
	case abs >= 8:
		return model.DisposalLevelMajor, fmt.Sprintf("%s超限严重 %.2fmm", metric, abs)
	case abs >= 6:
		return model.DisposalLevelMinor, fmt.Sprintf("%s超限轻微 %.2fmm", metric, abs)
	case abs >= 4:
		return model.DisposalLevelWarning, fmt.Sprintf("%s超限预警 %.2fmm", metric, abs)
	default:
		return model.DisposalLevelNone, ""
	}
}

func levelRank(l model.DisposalLevel) int {
	switch l {
	case model.DisposalLevelNone:
		return 0
	case model.DisposalLevelWarning:
		return 1
	case model.DisposalLevelMinor:
		return 2
	case model.DisposalLevelMajor:
		return 3
	case model.DisposalLevelCritical:
		return 4
	default:
		return 0
	}
}

func finite(values ...float64) bool {
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
	}
	return true
}
