package httpapi

import (
	"net/http"

	"track-geometry-service/internal/service"
)

// NewRouter 创建路由
func NewRouter(svc *service.Service) *http.ServeMux {
	h := NewHandler(svc)
	mux := http.NewServeMux()
	mux.HandleFunc("/sections", h.handleSections)
	mux.HandleFunc("/sections/", h.handleSections)
	mux.HandleFunc("/tasks", h.handleTasks)
	mux.HandleFunc("/tasks/", h.handleTaskAction)
	mux.HandleFunc("/reviews/", h.handleReviews)
	mux.HandleFunc("/disposals/", h.handleDisposals)
	return mux
}
