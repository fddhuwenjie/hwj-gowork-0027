package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"track-geometry-service/internal/service"
)

// Handler HTTP 处理器
type Handler struct {
	svc *service.Service
}

// NewHandler 创建 Handler
func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}

// parseIDFromPath 从路径中提取最后一个段作为 ID
func parseIDFromPath(path, prefix string) (string, bool) {
	if !strings.HasPrefix(path, prefix) {
		return "", false
	}
	rest := strings.TrimPrefix(path, prefix)
	rest = strings.Trim(rest, "/")
	if rest == "" {
		return "", false
	}
	// 取最后一段
	parts := strings.Split(rest, "/")
	return parts[len(parts)-1], true
}

// handleSections POST /sections, GET /sections/{id}/risk-summary
func (h *Handler) handleSections(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req struct {
			ID           string  `json:"id"`
			Name         string  `json:"name"`
			StartMileage float64 `json:"start_mileage"`
			EndMileage   float64 `json:"end_mileage"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "无效请求体")
			return
		}
		sec, err := h.svc.CreateSection(req.ID, req.Name, req.StartMileage, req.EndMileage)
		if err != nil {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, sec)
	case http.MethodGet:
		path := strings.TrimSuffix(r.URL.Path, "/risk-summary")
		id, ok := parseIDFromPath(path, "/sections/")
		if !ok {
			writeError(w, http.StatusBadRequest, "缺少区段 ID")
			return
		}
		if strings.HasSuffix(r.URL.Path, "/risk-summary") {
			summary, err := h.svc.GetSectionRiskSummary(id)
			if err != nil {
				writeError(w, http.StatusNotFound, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, summary)
		} else {
			writeError(w, http.StatusNotFound, "未知路径")
		}
	default:
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
	}
}

// handleTasks POST /tasks, 其他操作在 handleTaskAction
func (h *Handler) handleTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}
	var req struct {
		ID        string `json:"id"`
		SectionID string `json:"section_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "无效请求体")
		return
	}
	task, err := h.svc.CreateTask(req.ID, req.SectionID)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, task)
}

// handleTaskAction 处理 /tasks/{id}/readings, /tasks/{id}/submit, /tasks/{id}/review
func (h *Handler) handleTaskAction(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if strings.HasSuffix(path, "/readings") {
		h.handleAddReading(w, r)
	} else if strings.HasSuffix(path, "/submit") {
		h.handleSubmitTask(w, r)
	} else if strings.HasSuffix(path, "/review") {
		h.handleCreateReview(w, r)
	} else {
		writeError(w, http.StatusNotFound, "未知任务操作")
	}
}

func (h *Handler) handleAddReading(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}
	taskID, ok := extractIDFromTaskPath(r.URL.Path, "/tasks/", "/readings")
	if !ok {
		writeError(w, http.StatusBadRequest, "无效任务 ID")
		return
	}
	var req struct {
		Mileage  float64 `json:"mileage"`
		Vertical float64 `json:"vertical"`
		Lateral  float64 `json:"lateral"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "无效请求体")
		return
	}
	if err := h.svc.AddReading(taskID, req.Mileage, req.Vertical, req.Lateral); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}

func (h *Handler) handleSubmitTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}
	taskID, ok := extractIDFromTaskPath(r.URL.Path, "/tasks/", "/submit")
	if !ok {
		writeError(w, http.StatusBadRequest, "无效任务 ID")
		return
	}
	task, err := h.svc.SubmitTask(taskID)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (h *Handler) handleCreateReview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}
	taskID, ok := extractIDFromTaskPath(r.URL.Path, "/tasks/", "/review")
	if !ok {
		writeError(w, http.StatusBadRequest, "无效任务 ID")
		return
	}
	var req struct {
		ReviewID string `json:"review_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "无效请求体")
		return
	}
	review, err := h.svc.CreateReview(taskID, req.ReviewID)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, review)
}

func extractIDFromTaskPath(path, prefix, suffix string) (string, bool) {
	if !strings.HasPrefix(path, prefix) || !strings.HasSuffix(path, suffix) {
		return "", false
	}
	middle := strings.TrimPrefix(path, prefix)
	middle = strings.TrimSuffix(middle, suffix)
	middle = strings.Trim(middle, "/")
	if middle == "" {
		return "", false
	}
	return middle, true
}

// handleReviews 处理 /reviews/{id}/complete
func (h *Handler) handleReviews(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}
	if !strings.HasSuffix(r.URL.Path, "/complete") {
		writeError(w, http.StatusNotFound, "未知路径")
		return
	}
	reviewID, ok := parseIDFromPath(strings.TrimSuffix(r.URL.Path, "/complete"), "/reviews/")
	if !ok {
		writeError(w, http.StatusBadRequest, "无效复核 ID")
		return
	}
	var req struct {
		Conclusion string `json:"conclusion"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "无效请求体")
		return
	}
	review, err := h.svc.CompleteReview(reviewID, req.Conclusion)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, review)
}

// handleDisposals 处理 /disposals/{id}/close
func (h *Handler) handleDisposals(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}
	if !strings.HasSuffix(r.URL.Path, "/close") {
		writeError(w, http.StatusNotFound, "未知路径")
		return
	}
	disposalID, ok := parseIDFromPath(strings.TrimSuffix(r.URL.Path, "/close"), "/disposals/")
	if !ok {
		writeError(w, http.StatusBadRequest, "无效处置单 ID")
		return
	}
	if err := h.svc.CloseDisposal(disposalID); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}
