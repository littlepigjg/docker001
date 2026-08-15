package handler

import (
	"fmt"
	"net/http"
	"runtime"
	"time"

	"file-renamer/internal/config"
	"file-renamer/internal/model"
	"file-renamer/internal/store"
	"file-renamer/pkg/logger"
	"file-renamer/pkg/response"
)

// HealthHandler handles health check and readiness probe requests.
type HealthHandler struct {
	config   *config.Manager
	store    *store.MemoryStore
	logger   *logger.Logger
	startTime time.Time
}

// NewHealthHandler creates a new HealthHandler instance.
func NewHealthHandler(cfg *config.Manager, s *store.MemoryStore, log *logger.Logger) *HealthHandler {
	return &HealthHandler{
		config:    cfg,
		store:     s,
		logger:    log,
		startTime: time.Now(),
	}
}

// HealthCheck handles GET /health - returns basic health status.
func (h *HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteBadRequest(w, "仅支持 GET 方法")
		return
	}

	// Check basic system health
	status := model.HealthStatus{
		Status:    "healthy",
		Message:   "服务运行正常",
		CheckedAt: time.Now(),
	}

	// Check if store is accessible (simple operation)
	logCount := h.store.GetLogCount()
	if logCount < 0 {
		status.Status = "degraded"
		status.Message = "存储服务异常"
		status.Duration = int64Ptr(100)
		h.logger.Warn("健康检查发现存储异常")
	}

	// Compute uptime
	uptime := time.Since(h.startTime)
	uptimeStr := formatDuration(uptime)

	// Add detailed info
	memStats := &runtime.MemStats{}
	runtime.ReadMemStats(memStats)

	status.Details = &model.HealthDetails{
		Uptime:        uptimeStr,
		Version:       "1.0.0",
		GoVersion:     runtime.Version(),
		NumGoroutines: runtime.NumGoroutine(),
		MemoryAlloc:   memStats.Alloc,
		MemorySys:     memStats.Sys,
		NumGC:         memStats.NumGC,
		Processors:    runtime.NumCPU(),
	}

	response.WriteSuccess(w, status)
}

// ReadyCheck handles GET /ready - returns readiness status.
func (h *HealthHandler) ReadyCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteBadRequest(w, "仅支持 GET 方法")
		return
	}

	dependencies := make(map[string]bool)

	// Check store availability
	taskCount := h.store.GetTaskCount()
	dependencies["memory_store"] = taskCount >= 0

	// Check config availability
	dependencies["config"] = h.config.IsLoaded()

	// Check logger availability
	dependencies["logger"] = true // Logger is always available

	// Determine overall readiness
	allReady := true
	for _, ready := range dependencies {
		if !ready {
			allReady = false
			break
		}
	}

	status := model.ReadyStatus{
		Status:       "ready",
		Message:      "服务已就绪，可以接收请求",
		Dependencies: dependencies,
		CheckedAt:    time.Now(),
	}

	if !allReady {
		status.Status = "not_ready"
		status.Message = "部分依赖服务未就绪"
	}

	response.WriteSuccess(w, status)
}

// APIInfo handles GET / - returns API information.
func (h *HealthHandler) APIInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteBadRequest(w, "仅支持 GET 方法")
		return
	}

	info := model.DefaultAppInfo()
	response.WriteSuccess(w, info)
}

// RootHandler handles the root path request.
func (h *HealthHandler) RootHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteBadRequest(w, "仅支持 GET 方法")
		return
	}

	response.WriteSuccess(w, map[string]interface{}{
		"name":        "file-renamer",
		"version":     "1.0.0",
		"description": "A lightweight file batch renaming tool",
		"endpoints": []string{
			"POST   /api/tasks          - 创建重命名任务",
			"GET    /api/tasks          - 列出所有任务",
			"GET    /api/tasks/{id}     - 获取任务详情",
			"DELETE /api/tasks/{id}     - 删除任务",
			"POST   /api/tasks/{id}/execute - 执行任务",
			"GET    /api/tasks/{id}/stats   - 获取任务统计",
			"POST   /api/rename         - 立即执行重命名",
			"POST   /api/preview        - 预览重命名操作",
			"GET    /api/logs           - 列出操作日志",
			"GET    /api/logs/summary   - 日志统计摘要",
			"GET    /api/logs/{id}      - 获取单条日志",
			"DELETE /api/logs/{id}      - 删除日志",
			"GET    /health             - 健康检查",
			"GET    /ready              - 就绪检查",
		},
	})
}

// NotFoundHandler handles 404 requests.
func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
	response.WriteNotFound(w, fmt.Sprintf("路径不存在: %s %s", r.Method, r.URL.Path))
}

// MethodNotAllowedHandler handles 405 requests.
func MethodNotAllowedHandler(w http.ResponseWriter, r *http.Request) {
	response.WriteJSON(w, http.StatusMethodNotAllowed, response.NewErrorResponse(
		response.CodeBadRequest,
		fmt.Sprintf("方法 %s 不被允许", r.Method),
	))
}

// formatDuration formats a duration to a human-readable string.
func formatDuration(d time.Duration) string {
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm %ds", days, hours, minutes, seconds)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	}
	if minutes > 0 {
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
	return fmt.Sprintf("%ds", seconds)
}

// int64Ptr creates a pointer to an int64 value.
func int64Ptr(v int64) *int64 {
	return &v
}

// CORSHandler adds CORS headers to responses.
func CORSHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Expose-Headers", "Content-Length")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// RequestLogger logs incoming requests.
func RequestLogger(next http.Handler, log *logger.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a custom response writer to capture status code
		wrappedWriter := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(wrappedWriter, r)

		duration := time.Since(start)
		log.Infof("请求: %s %s | 状态: %d | 耗时: %v | 来源: %s",
			r.Method, r.URL.Path, wrappedWriter.statusCode, duration, r.RemoteAddr)
	})
}

// responseWriter wraps http.ResponseWriter to capture the status code.
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader captures the status code before writing.
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
