package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"file-renamer/internal/model"
	"file-renamer/internal/store"
	"file-renamer/pkg/logger"
	"file-renamer/pkg/response"
)

// LogHandler handles operation log HTTP requests.
type LogHandler struct {
	store  *store.MemoryStore
	logger *logger.Logger
}

// NewLogHandler creates a new LogHandler instance.
func NewLogHandler(s *store.MemoryStore, log *logger.Logger) *LogHandler {
	return &LogHandler{
		store:  s,
		logger: log,
	}
}

// GetLogs handles GET /api/logs - retrieves operation logs with filtering.
func (h *LogHandler) GetLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteBadRequest(w, "仅支持 GET 方法")
		return
	}

	var query model.LogQuery

	// Parse query parameters
	if taskID := r.URL.Query().Get("task_id"); taskID != "" {
		query.TaskID = taskID
	}
	if op := r.URL.Query().Get("operation"); op != "" {
		query.Operation = model.OperationType(op)
	}
	if filePath := r.URL.Query().Get("file_path"); filePath != "" {
		query.FilePath = filePath
	}
	if successStr := r.URL.Query().Get("success"); successStr != "" {
		success := successStr == "true"
		query.Success = &success
	}
	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil {
			query.Page = page
		}
	}
	if pageSizeStr := r.URL.Query().Get("page_size"); pageSizeStr != "" {
		if pageSize, err := strconv.Atoi(pageSizeStr); err == nil {
			query.PageSize = pageSize
		}
	}

	// Set defaults
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}

	logs, total := h.store.ListLogs(query)

	resp := response.NewPaginatedResponse(logs, total, query.Page, query.PageSize)
	response.WritePaginatedJSON(w, http.StatusOK, resp)
}

// GetLog handles GET /api/logs/{id} - retrieves a single log entry.
func (h *LogHandler) GetLog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteBadRequest(w, "仅支持 GET 方法")
		return
	}

	logID := extractLogID(r.URL.Path)
	if logID == "" {
		response.WriteBadRequest(w, "日志 ID 不能为空")
		return
	}

	log, err := h.store.GetLog(logID)
	if err != nil {
		if strings.Contains(err.Error(), "不存在") {
			response.WriteNotFound(w, "日志不存在: "+logID)
		} else {
			response.WriteInternalErrorWithError(w, "获取日志失败", err)
		}
		return
	}

	response.WriteSuccess(w, log)
}

// DeleteLog handles DELETE /api/logs/{id} - deletes a log entry.
func (h *LogHandler) DeleteLog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		response.WriteBadRequest(w, "仅支持 DELETE 方法")
		return
	}

	logID := extractLogID(r.URL.Path)
	if logID == "" {
		response.WriteBadRequest(w, "日志 ID 不能为空")
		return
	}

	// Get the log first to find the task ID
	log, err := h.store.GetLog(logID)
	if err != nil {
		if strings.Contains(err.Error(), "不存在") {
			response.WriteNotFound(w, "日志不存在: "+logID)
		} else {
			response.WriteInternalErrorWithError(w, "获取日志失败", err)
		}
		return
	}

	// Delete by task ID (since logs are stored by task)
	if err := h.store.DeleteLogsByTaskID(log.TaskID); err != nil {
		response.WriteInternalErrorWithError(w, "删除日志失败", err)
		return
	}

	h.logger.Infof("日志删除成功: %s", logID)
	response.WriteSuccess(w, map[string]interface{}{
		"message": "日志删除成功",
		"log_id":  logID,
	})
}

// ClearLogs handles DELETE /api/logs - clears all logs.
func (h *LogHandler) ClearLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		response.WriteBadRequest(w, "仅支持 DELETE 方法")
		return
	}

	h.store.Clear()
	h.logger.Info("所有日志已清除")

	response.WriteSuccess(w, map[string]interface{}{
		"message": "所有日志已清除",
	})
}

// GetLogsByTask handles GET /api/tasks/{id}/logs - gets logs for a specific task.
func (h *LogHandler) GetLogsByTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteBadRequest(w, "仅支持 GET 方法")
		return
	}

	// Extract task ID from URL
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/tasks/"), "/")
	if len(pathParts) < 1 {
		response.WriteBadRequest(w, "任务 ID 不能为空")
		return
	}
	taskID := pathParts[0]

	var query model.LogQuery
	query.TaskID = taskID

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil {
			query.Page = page
		}
	}
	if pageSizeStr := r.URL.Query().Get("page_size"); pageSizeStr != "" {
		if pageSize, err := strconv.Atoi(pageSizeStr); err == nil {
			query.PageSize = pageSize
		}
	}

	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}

	logs, total := h.store.ListLogs(query)

	resp := response.NewPaginatedResponse(logs, total, query.Page, query.PageSize)
	response.WritePaginatedJSON(w, http.StatusOK, resp)
}

// GetLogSummary handles GET /api/logs/summary - returns log statistics summary.
func (h *LogHandler) GetLogSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteBadRequest(w, "仅支持 GET 方法")
		return
	}

	// Get all logs and compute summary
	logs, total := h.store.ListLogs(model.LogQuery{Page: 1, PageSize: 10000})

	summary := map[string]interface{}{
		"total_logs":    total,
		"successful":    0,
		"failed":        0,
		"renamed":       0,
		"previews":      0,
		"by_operation":  make(map[string]int),
	}

	for _, log := range logs {
		if log.Success {
			summary["successful"] = summary["successful"].(int) + 1
		} else {
			summary["failed"] = summary["failed"].(int) + 1
		}
		summary["by_operation"].(map[string]int)[string(log.Operation)]++

		if log.Operation == model.OpRename {
			summary["renamed"] = summary["renamed"].(int) + 1
		}
		if log.Operation == model.OpPreview {
			summary["previews"] = summary["previews"].(int) + 1
		}
	}

	response.WriteSuccess(w, summary)
}

// HandleLogRequests routes log-related requests to the appropriate handler.
func (h *LogHandler) HandleLogRequests(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	switch path {
	case "/api/logs":
		switch r.Method {
		case http.MethodGet:
			h.GetLogs(w, r)
		case http.MethodDelete:
			h.ClearLogs(w, r)
		default:
			response.WriteBadRequest(w, "不支持的请求方法")
		}
		return
	case "/api/logs/summary":
		if r.Method == http.MethodGet {
			h.GetLogSummary(w, r)
		} else {
			response.WriteBadRequest(w, "仅支持 GET 方法")
		}
		return
	}

	if strings.HasPrefix(path, "/api/logs/") {
		logID := strings.TrimPrefix(path, "/api/logs/")
		if logID == "" {
			response.WriteBadRequest(w, "日志 ID 不能为空")
			return
		}

		switch r.Method {
		case http.MethodGet:
			// Inject log ID for GetLog
			r.URL.Path = "/api/logs/" + logID
			h.GetLog(w, r)
		case http.MethodDelete:
			r.URL.Path = "/api/logs/" + logID
			h.DeleteLog(w, r)
		default:
			response.WriteBadRequest(w, "不支持的请求方法")
		}
		return
	}

	// Handle /api/tasks/{id}/logs
	if strings.HasPrefix(path, "/api/tasks/") && strings.HasSuffix(path, "/logs") {
		h.GetLogsByTask(w, r)
		return
	}

	response.WriteNotFound(w, "路径不存在: "+path)
}

// extractLogID extracts the log ID from a URL path.
func extractLogID(path string) string {
	prefix := "/api/logs/"
	if !strings.HasPrefix(path, prefix) {
		return ""
	}
	rest := strings.TrimPrefix(path, prefix)
	parts := strings.Split(rest, "/")
	if len(parts) > 0 {
		return parts[0]
	}
	return ""
}

// ValidateLogQuery validates the log query parameters.
func ValidateLogQuery(query model.LogQuery) error {
	if query.Page < 0 {
		return fmt.Errorf("页码不能为负数")
	}
	if query.PageSize < 0 || query.PageSize > 1000 {
		return fmt.Errorf("每页大小必须在 0-1000 之间")
	}
	return nil
}

// FormatLogEntry formats a log entry for display.
func FormatLogEntry(log *model.OperationLog) string {
	status := "成功"
	if !log.Success {
		status = "失败"
	}
	return fmt.Sprintf("[%s] %s | %s | %s -> %s | %s",
		log.ExecutedAt.Format("2006-01-02 15:04:05"),
		log.Operation,
		status,
		log.OldName,
		log.NewName,
		log.Message)
}
