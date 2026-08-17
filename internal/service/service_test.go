package service

import (
	"math"
	"testing"
	"time"

	"track-geometry-service/internal/model"
	"track-geometry-service/internal/store"
)

func setupService() (*Service, *store.MemoryStore) {
	st := store.NewMemoryStore()
	svc := NewService(st)
	return svc, st
}

func TestFullBusinessChain(t *testing.T) {
	svc, _ := setupService()

	// 1. 创建区段
	_, err := svc.CreateSection("S1", "京沪线K100-K120", 100.0, 120.0)
	if err != nil {
		t.Fatalf("创建区段失败: %v", err)
	}

	// 2. 创建任务
	_, err = svc.CreateTask("T1", "S1")
	if err != nil {
		t.Fatalf("创建任务失败: %v", err)
	}

	// 3. 添加读数（严格递增）
	if err := svc.AddReading("T1", 101.0, 3.0, 2.0); err != nil {
		t.Fatalf("添加读数失败: %v", err)
	}
	if err := svc.AddReading("T1", 102.0, 5.0, 1.0); err != nil { // 高低超限 warning
		t.Fatalf("添加读数失败: %v", err)
	}
	if err := svc.AddReading("T1", 103.5, 4.0, 6.5); err != nil { // 轨向超限 minor
		t.Fatalf("添加读数失败: %v", err)
	}

	// 4. 提交任务
	task, err := svc.SubmitTask("T1")
	if err != nil {
		t.Fatalf("提交任务失败: %v", err)
	}
	if task.Version == 0 {
		t.Fatal("提交后版本号不应为 0")
	}

	// 5. 创建复核
	review, err := svc.CreateReview("T1", "R1")
	if err != nil {
		t.Fatalf("创建复核失败: %v", err)
	}
	if review.TaskVersion != task.Version {
		t.Fatalf("复核版本 %d 与任务版本 %d 不一致", review.TaskVersion, task.Version)
	}

	// 6. 完成复核，超限
	_, err = svc.CompleteReview("R1", "over_limit")
	if err != nil {
		t.Fatalf("完成复核失败: %v", err)
	}

	// 7. 检查处置单生成
	disposals, _ := svc.store.ListDisposalsBySection("S1", true)
	if len(disposals) != 1 {
		t.Fatalf("期望 1 个未关闭处置单，实际 %d", len(disposals))
	}
	if disposals[0].Level != "minor" { // max(warning, minor) -> minor
		t.Fatalf("处置等级应为 minor，实际 %s", disposals[0].Level)
	}

	// 8. 关闭处置单
	if err := svc.CloseDisposal(disposals[0].ID); err != nil {
		t.Fatalf("关闭处置单失败: %v", err)
	}

	// 9. 再次创建任务并测量，验证新风险可重新触发
	_, err = svc.CreateTask("T2", "S1")
	if err != nil {
		t.Fatalf("创建第二个任务失败: %v", err)
	}
	if err := svc.AddReading("T2", 110.0, 9.0, 3.0); err != nil { // major
		t.Fatalf("添加读数失败: %v", err)
	}
	if _, err = svc.SubmitTask("T2"); err != nil {
		t.Fatalf("提交第二个任务失败: %v", err)
	}
	if _, err = svc.CreateReview("T2", "R2"); err != nil {
		t.Fatalf("创建第二个复核失败: %v", err)
	}
	if _, err = svc.CompleteReview("R2", "over_limit"); err != nil {
		t.Fatalf("完成第二个复核失败: %v", err)
	}

	// 10. 风险摘要：最高未关闭等级应为 major，最近测量时间应为 T2 的提交时间
	summary, err := svc.GetSectionRiskSummary("S1")
	if err != nil {
		t.Fatalf("获取风险摘要失败: %v", err)
	}
	if summary.HighestOpenLevel != "major" {
		t.Fatalf("最高未关闭等级应为 major，实际 %s", summary.HighestOpenLevel)
	}
	if summary.OpenDisposalCount != 1 {
		t.Fatalf("未关闭处置单数量应为 1，实际 %d", summary.OpenDisposalCount)
	}
	if summary.LatestMeasurementTime == nil {
		t.Fatal("最近测量时间不应为空")
	}
}

func TestAddReadingInvalidMileage(t *testing.T) {
	svc, _ := setupService()

	_, _ = svc.CreateSection("S1", "测试区段", 100.0, 120.0)
	_, _ = svc.CreateTask("T1", "S1")

	// 越界
	if err := svc.AddReading("T1", 99.0, 1.0, 1.0); err == nil {
		t.Fatal("越界读数应失败")
	}
	// 第一个合法
	if err := svc.AddReading("T1", 101.0, 1.0, 1.0); err != nil {
		t.Fatalf("合法读数失败: %v", err)
	}
	// 非递增
	if err := svc.AddReading("T1", 100.5, 1.0, 1.0); err == nil {
		t.Fatal("非递增读数应失败")
	}
	// 相等
	if err := svc.AddReading("T1", 101.0, 1.0, 1.0); err == nil {
		t.Fatal("相等里程应失败")
	}

	// 检查状态仍为 recording（因为已有读数，状态从 created 变为 recording），且读数数量为 1
	task, _ := svc.store.GetTask("T1")
	if task.Status != "recording" {
		t.Fatalf("任务状态应为 recording，实际 %s", task.Status)
	}
	readings, _ := svc.store.ListReadings("T1")
	if len(readings) != 1 {
		t.Fatalf("读数数量应为 1，实际 %d", len(readings))
	}
}

func TestSubmitThenAddReadingFails(t *testing.T) {
	svc, _ := setupService()

	_, _ = svc.CreateSection("S1", "测试区段", 100.0, 120.0)
	_, _ = svc.CreateTask("T1", "S1")
	_ = svc.AddReading("T1", 101.0, 1.0, 1.0)
	_, err := svc.SubmitTask("T1")
	if err != nil {
		t.Fatalf("提交失败: %v", err)
	}

	if err := svc.AddReading("T1", 102.0, 1.0, 1.0); err == nil {
		t.Fatal("提交后添加读数应失败")
	} else if err != ErrTaskNotModifiable {
		t.Fatalf("错误应为 ErrTaskNotModifiable，实际 %v", err)
	}
}

func TestVersionIsolation(t *testing.T) {
	svc, st := setupService()

	_, _ = svc.CreateSection("S1", "测试区段", 100.0, 120.0)
	_, _ = svc.CreateTask("T1", "S1")
	_ = svc.AddReading("T1", 101.0, 5.0, 5.0)
	task, _ := svc.SubmitTask("T1")
	if _, err := svc.CreateReview("T1", "R1"); err != nil {
		t.Fatalf("创建复核失败: %v", err)
	}

	// 模拟版本变化（直接修改存储）
	task.Version = 999
	if err := st.UpdateTask(task); err != nil {
		t.Fatalf("更新任务失败: %v", err)
	}

	// 应拒绝完成复核
	if _, err := svc.CompleteReview("R1", "passed"); err == nil {
		t.Fatal("版本不匹配应拒绝完成复核")
	} else if err != ErrVersionMismatch {
		t.Fatalf("错误应为 ErrVersionMismatch，实际 %v", err)
	}
}

func TestRiskSummaryCalculation(t *testing.T) {
	svc, _ := setupService()

	_, _ = svc.CreateSection("S1", "测试区段", 100.0, 120.0)

	// 任务1 提交，无超限
	_, _ = svc.CreateTask("T1", "S1")
	_ = svc.AddReading("T1", 101.0, 1.0, 1.0)
	t1, _ := svc.SubmitTask("T1")
	time.Sleep(1 * time.Millisecond)

	// 任务2 提交，产生 warning 处置并保持 open
	_, _ = svc.CreateTask("T2", "S1")
	_ = svc.AddReading("T2", 110.0, 4.5, 2.0)
	t2, _ := svc.SubmitTask("T2")
	_, _ = svc.CreateReview("T2", "R2")
	_, _ = svc.CompleteReview("R2", "over_limit")

	// 任务3 提交，产生 major 处置但关闭
	_, _ = svc.CreateTask("T3", "S1")
	_ = svc.AddReading("T3", 115.0, 9.0, 1.0)
	_, _ = svc.SubmitTask("T3")
	_, _ = svc.CreateReview("T3", "R3")
	_, _ = svc.CompleteReview("R3", "over_limit")
	disposals, _ := svc.store.ListDisposalsBySection("S1", true)
	for _, d := range disposals {
		if d.Level == "major" {
			_ = svc.CloseDisposal(d.ID)
		}
	}

	summary, err := svc.GetSectionRiskSummary("S1")
	if err != nil {
		t.Fatalf("获取摘要失败: %v", err)
	}
	// 最高未关闭等级应为 warning
	if summary.HighestOpenLevel != "warning" {
		t.Fatalf("最高未关闭等级应为 warning，实际 %s", summary.HighestOpenLevel)
	}
	if summary.OpenDisposalCount != 1 {
		t.Fatalf("未关闭处置单数量应为 1，实际 %d", summary.OpenDisposalCount)
	}
	// 最近测量时间应为任务3的提交时间（即使其处置已关闭）
	if summary.LatestMeasurementTime == nil || !summary.LatestMeasurementTime.After(*t1.SubmittedAt) || !summary.LatestMeasurementTime.After(*t2.SubmittedAt) {
		t.Fatal("最近测量时间计算错误")
	}
}

func TestCloseDisposalOnlyAffectsSpecified(t *testing.T) {
	svc, _ := setupService()

	_, _ = svc.CreateSection("S1", "测试区段", 100.0, 120.0)

	// 任务1 产生 critical 处置并保持 open
	_, _ = svc.CreateTask("T1", "S1")
	_ = svc.AddReading("T1", 101.0, 10.0, 2.0)
	_, _ = svc.SubmitTask("T1")
	_, _ = svc.CreateReview("T1", "R1")
	_, _ = svc.CompleteReview("R1", "over_limit")

	// 任务2 产生 warning 处置并保持 open（与 critical 处置同处一个区段）
	_, _ = svc.CreateTask("T2", "S1")
	_ = svc.AddReading("T2", 110.0, 4.5, 2.0)
	_, _ = svc.SubmitTask("T2")
	_, _ = svc.CreateReview("T2", "R2")
	_, _ = svc.CompleteReview("R2", "over_limit")

	disposals, _ := svc.store.ListDisposalsBySection("S1", true)
	if len(disposals) != 2 {
		t.Fatalf("期望 2 个未关闭处置单，实际 %d", len(disposals))
	}
	var criticalID, warningID string
	for _, d := range disposals {
		if d.Level == "critical" {
			criticalID = d.ID
		}
		if d.Level == "warning" {
			warningID = d.ID
		}
	}
	if criticalID == "" || warningID == "" {
		t.Fatalf("缺少 critical 或 warning 处置单: critical=%q warning=%q", criticalID, warningID)
	}

	// 仅关闭 critical 处置单
	if err := svc.CloseDisposal(criticalID); err != nil {
		t.Fatalf("关闭 critical 处置单失败: %v", err)
	}

	// warning 处置单仍应为 open
	warning, _ := svc.store.GetDisposal(warningID)
	if warning.Status != model.DisposalStatusOpen {
		t.Fatalf("warning 处置单不应被连带关闭，实际状态: %s", warning.Status)
	}

	// 风险摘要应保留 warning，而非清空
	summary, err := svc.GetSectionRiskSummary("S1")
	if err != nil {
		t.Fatalf("获取风险摘要失败: %v", err)
	}
	if summary.HighestOpenLevel != "warning" {
		t.Fatalf("最高未关闭等级应为 warning，实际 %s", summary.HighestOpenLevel)
	}
	if summary.OpenDisposalCount != 1 {
		t.Fatalf("未关闭处置单数量应为 1，实际 %d", summary.OpenDisposalCount)
	}

	// critical 处置单应已关闭
	critical, _ := svc.store.GetDisposal(criticalID)
	if critical.Status != model.DisposalStatusClosed {
		t.Fatalf("critical 处置单应为 closed，实际 %s", critical.Status)
	}
}

func TestReviewConclusionMustMatchSubmittedReadings(t *testing.T) {
	svc, _ := setupService()
	_, _ = svc.CreateSection("S1", "测试区段", 100, 120)
	_, _ = svc.CreateTask("T1", "S1")
	_ = svc.AddReading("T1", 101, 1, 1)
	_, _ = svc.SubmitTask("T1")
	_, _ = svc.CreateReview("T1", "R1")

	if _, err := svc.CompleteReview("R1", "unknown"); err == nil {
		t.Fatal("未知复核结论应失败")
	}
	if _, err := svc.CompleteReview("R1", "over_limit"); err == nil {
		t.Fatal("正常读数不能复核为超限")
	}
	review, _ := svc.store.GetReview("R1")
	task, _ := svc.store.GetTask("T1")
	if review.Status != "pending" || task.Status != "under_review" {
		t.Fatalf("失败复核改变了状态: review=%s task=%s", review.Status, task.Status)
	}
	if _, err := svc.CompleteReview("R1", "passed"); err != nil {
		t.Fatalf("正常读数应能通过复核: %v", err)
	}
}

func TestRejectsInvalidIdentifiersAndNonFiniteReadings(t *testing.T) {
	svc, _ := setupService()
	if _, err := svc.CreateSection("", "测试区段", 100, 120); err == nil {
		t.Fatal("空区段 ID 应失败")
	}
	_, _ = svc.CreateSection("S1", "测试区段", 100, 120)
	if _, err := svc.CreateTask("", "S1"); err == nil {
		t.Fatal("空任务 ID 应失败")
	}
	_, _ = svc.CreateTask("T1", "S1")
	if err := svc.AddReading("T1", math.NaN(), 1, 1); err == nil {
		t.Fatal("非有限读数应失败")
	}
	readings, _ := svc.store.ListReadings("T1")
	if len(readings) != 0 {
		t.Fatalf("失败录入留下了 %d 条读数", len(readings))
	}
}
