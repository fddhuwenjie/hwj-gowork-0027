package store

import (
	"testing"
	"time"

	"track-geometry-service/internal/model"
)

func TestMemoryStoreDoesNotExposeMutableTaskPointers(t *testing.T) {
	storage := NewMemoryStore()
	task := &model.MeasurementTask{
		ID: "T1", SectionID: "S1", Status: model.TaskStatusCreated, CreatedAt: time.Now(),
	}
	if err := storage.CreateTask(task); err != nil {
		t.Fatalf("创建任务失败: %v", err)
	}

	task.Status = model.TaskStatusReviewed
	loaded, err := storage.GetTask("T1")
	if err != nil {
		t.Fatalf("读取任务失败: %v", err)
	}
	loaded.Status = model.TaskStatusSubmitted
	reloaded, err := storage.GetTask("T1")
	if err != nil {
		t.Fatalf("再次读取任务失败: %v", err)
	}
	if reloaded.Status != model.TaskStatusCreated {
		t.Fatalf("外部修改污染了存储状态: %s", reloaded.Status)
	}
}
