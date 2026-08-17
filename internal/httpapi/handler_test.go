package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"track-geometry-service/internal/service"
	"track-geometry-service/internal/store"
)

func TestSectionRiskSummaryUsesSectionIDFromPath(t *testing.T) {
	svc := service.NewService(store.NewMemoryStore())
	if _, err := svc.CreateSection("S1", "测试区段", 100, 120); err != nil {
		t.Fatalf("创建区段失败: %v", err)
	}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/sections/S1/risk-summary", nil)
	NewRouter(svc).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("状态码 = %d, 响应 = %s", recorder.Code, recorder.Body.String())
	}
	var response struct {
		SectionID string `json:"section_id"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("解析响应失败: %v", err)
	}
	if response.SectionID != "S1" {
		t.Fatalf("区段 ID = %q, 期望 S1", response.SectionID)
	}
}
