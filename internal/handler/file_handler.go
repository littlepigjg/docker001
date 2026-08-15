// Package handler provides HTTP request handlers for the file renamer service.
package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"file-renamer/internal/model"
	"file-renamer/internal/service"
	"file-renamer/pkg/logger"
	"file-renamer/pkg/response"
)

// FileHandler handles file-related HTTP requests.
type FileHandler struct {
	service *service.RenameService
	logger  *logger.Logger
}

// NewFileHandler creates a new FileHandler instance.
func NewFileHandler(svc *service.RenameService, log *logger.Logger) *FileHandler {
	return &FileHandler{
		service: svc,
		logger:  log,
	}
}

// CreateTask handles POST /api/tasks - creates a new rename task.
func (h *FileHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.WriteBadRequest(w, "仅支持 POST 方法")
		return
	}

	var req model.RenameRequest
	if err := response.ParseJSONBody(r, &req); err != nil {
		h.logger.Warnf("请求体解析失败: %v", err)
		response.WriteBadRequestWithError(w, "请求体格式错误", err)
		return
	}

	// Validate required fields
	if req.SourceDir == "" {
		response.WriteBadRequest(w, "源目录 (source_dir) 不能为空")
		return
	}
	if req.Pattern == "" {
		response.WriteBadRequest(w, "匹配模式 (pattern) 不能为空")
		return
	}

	task, err := h.service.CreateTask(req)
	if err != nil {
		h.logger.Errorf("创建任务失败: %v", err)
		response.WriteInternalErrorWithError(w, "创建任务失败", err)
		return
	}

	h.logger.Infof("任务创建成功: %s", task.ID)
	response.WriteCreated(w, task)
}

// ExecuteTask handles POST /api/tasks/{id}/execute - executes a rename task.
func (h *FileHandler) ExecuteTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.WriteBadRequest(w, "仅支持 POST 方法")
		return
	}

	// Extract task ID from URL path
	taskID := extractTaskID(r.URL.Path)
	if taskID == "" {
		response.WriteBadRequest(w, "任务 ID 不能为空")
		return
	}

	// Check if this is a preview request
	preview := false
	if r.URL.Query().Get("preview") == "true" {
		preview = true
	}

	task, err := h.service.ExecuteTask(taskID, preview)
	if err != nil {
		h.logger.Errorf("执行任务失败: %v", err)
		if strings.Contains(err.Error(), "不存在") {
			response.WriteNotFound(w, err.Error())
		} else {
			response.WriteInternalErrorWithError(w, "执行任务失败", err)
		}
		return
	}

	h.logger.Infof("任务执行成功: %s", task.ID)
	response.WriteSuccess(w, task)
}

// ExecuteRename handles POST /api/rename - creates and immediately executes a rename.
func (h *FileHandler) ExecuteRename(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.WriteBadRequest(w, "仅支持 POST 方法")
		return
	}

	var req model.RenameRequest
	if err := response.ParseJSONBody(r, &req); err != nil {
		h.logger.Warnf("请求体解析失败: %v", err)
		response.WriteBadRequestWithError(w, "请求体格式错误", err)
		return
	}

	task, err := h.service.ExecuteRename(req)
	if err != nil {
		h.logger.Errorf("执行重命名失败: %v", err)
		response.WriteInternalErrorWithError(w, "执行重命名失败", err)
		return
	}

	h.logger.Infof("重命名执行完成: %s", task.ID)
	response.WriteSuccess(w, task)
}

// PreviewRename handles POST /api/preview - previews a rename without executing.
func (h *FileHandler) PreviewRename(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.WriteBadRequest(w, "仅支持 POST 方法")
		return
	}

	var req model.RenameRequest
	if err := response.ParseJSONBody(r, &req); err != nil {
		h.logger.Warnf("请求体解析失败: %v", err)
		response.WriteBadRequestWithError(w, "请求体格式错误", err)
		return
	}

	req.Preview = true
	task, err := h.service.ExecuteRename(req)
	if err != nil {
		h.logger.Errorf("预览失败: %v", err)
		response.WriteInternalErrorWithError(w, "预览失败", err)
		return
	}

	h.logger.Infof("预览完成: %s, 共匹配 %d 个文件", task.ID, task.TotalFiles)
	response.WriteSuccess(w, task)
}

// GetTask handles GET /api/tasks/{id} - retrieves a single task.
func (h *FileHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteBadRequest(w, "仅支持 GET 方法")
		return
	}

	taskID := extractTaskID(r.URL.Path)
	if taskID == "" {
		response.WriteBadRequest(w, "任务 ID 不能为空")
		return
	}

	task, err := h.service.GetTask(taskID)
	if err != nil {
		if strings.Contains(err.Error(), "不存在") {
			response.WriteNotFound(w, "任务不存在: "+taskID)
		} else {
			response.WriteInternalErrorWithError(w, "获取任务失败", err)
		}
		return
	}

	response.WriteSuccess(w, task)
}

// ListTasks handles GET /api/tasks - lists tasks with pagination.
func (h *FileHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteBadRequest(w, "仅支持 GET 方法")
		return
	}

	var query model.TaskQuery

	// Parse query parameters
	if statusStr := r.URL.Query().Get("status"); statusStr != "" {
		status := model.RenameStatus(statusStr)
		query.Status = &status
	}
	if sourceDir := r.URL.Query().Get("source_dir"); sourceDir != "" {
		query.SourceDir = sourceDir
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

	tasks, total := h.service.ListTasks(query)

	resp := response.NewPaginatedResponse(tasks, total, query.Page, query.PageSize)
	response.WritePaginatedJSON(w, http.StatusOK, resp)
}

// DeleteTask handles DELETE /api/tasks/{id} - deletes a task.
func (h *FileHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		response.WriteBadRequest(w, "仅支持 DELETE 方法")
		return
	}

	taskID := extractTaskID(r.URL.Path)
	if taskID == "" {
		response.WriteBadRequest(w, "任务 ID 不能为空")
		return
	}

	if err := h.service.DeleteTask(taskID); err != nil {
		if strings.Contains(err.Error(), "不存在") {
			response.WriteNotFound(w, "任务不存在: "+taskID)
		} else if strings.Contains(err.Error(), "正在处理") {
			response.WriteBadRequest(w, err.Error())
		} else {
			response.WriteInternalErrorWithError(w, "删除任务失败", err)
		}
		return
	}

	h.logger.Infof("任务删除成功: %s", taskID)
	response.WriteSuccess(w, map[string]interface{}{
		"message": "任务删除成功",
		"task_id": taskID,
	})
}

// GetTaskStats handles GET /api/tasks/{id}/stats - gets task statistics.
func (h *FileHandler) GetTaskStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.WriteBadRequest(w, "仅支持 GET 方法")
		return
	}

	taskID := extractTaskID(r.URL.Path)
	if taskID == "" {
		response.WriteBadRequest(w, "任务 ID 不能为空")
		return
	}

	stats, err := h.service.GetTaskStats(taskID)
	if err != nil {
		if strings.Contains(err.Error(), "不存在") {
			response.WriteNotFound(w, "任务不存在: "+taskID)
		} else {
			response.WriteInternalErrorWithError(w, "获取统计失败", err)
		}
		return
	}

	response.WriteSuccess(w, stats)
}

// HandleFileRequests routes file-related requests to the appropriate handler.
func (h *FileHandler) HandleFileRequests(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	// Handle /api/tasks with methods
	switch path {
	case "/api/tasks":
		switch r.Method {
		case http.MethodPost:
			h.CreateTask(w, r)
		case http.MethodGet:
			h.ListTasks(w, r)
		default:
			response.WriteBadRequest(w, "不支持的请求方法")
		}
		return
	case "/api/rename":
		if r.Method == http.MethodPost {
			h.ExecuteRename(w, r)
		} else {
			response.WriteBadRequest(w, "仅支持 POST 方法")
		}
		return
	case "/api/preview":
		if r.Method == http.MethodPost {
			h.PreviewRename(w, r)
		} else {
			response.WriteBadRequest(w, "仅支持 POST 方法")
		}
		return
	}

	// Handle /api/tasks/{id} paths
	if strings.HasPrefix(path, "/api/tasks/") {
		pathParts := strings.Split(strings.TrimPrefix(path, "/api/tasks/"), "/")
		if len(pathParts) >= 1 {
			taskID := pathParts[0]
			if taskID == "" {
				response.WriteBadRequest(w, "任务 ID 不能为空")
				return
			}

			if len(pathParts) == 1 {
				// /api/tasks/{id}
				switch r.Method {
				case http.MethodGet:
					h.GetTask(w, r)
				case http.MethodDelete:
					h.DeleteTask(w, r)
				default:
					response.WriteBadRequest(w, "不支持的请求方法")
				}
			} else if len(pathParts) == 2 {
				action := pathParts[1]
				switch action {
				case "execute":
					if r.Method == http.MethodPost {
						// Inject task ID into URL query for ExecuteTask
						q := r.URL.Query()
						q.Set("task_id", taskID)
						r.URL.RawQuery = q.Encode()
						h.ExecuteTask(w, r)
					} else {
						response.WriteBadRequest(w, "仅支持 POST 方法")
					}
				case "stats":
					if r.Method == http.MethodGet {
						h.GetTaskStats(w, r)
					} else {
						response.WriteBadRequest(w, "仅支持 GET 方法")
					}
				default:
					response.WriteNotFound(w, fmt.Sprintf("未知的操作: %s", action))
				}
			}
		}
		return
	}

	response.WriteNotFound(w, "路径不存在: "+path)
}

// extractTaskID extracts the task ID from a URL path.
func extractTaskID(path string) string {
	// Match patterns like /api/tasks/{id} or /api/tasks/{id}/...
	prefix := "/api/tasks/"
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

// ValidateRequest validates that the request has proper content type.
func ValidateRequest(r *http.Request) error {
	if r.Method == http.MethodPost || r.Method == http.MethodPut {
		contentType := r.Header.Get("Content-Type")
		if !strings.Contains(contentType, "application/json") {
			return fmt.Errorf("Content-Type 必须为 application/json")
		}
	}
	return nil
}

// GetUserIP extracts the client IP address from the request.
func GetUserIP(r *http.Request) string {
	// Check X-Forwarded-For header first
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}
	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	// Fall back to remote addr
	return r.RemoteAddr
}

// WriteJSONResponse is a helper to write JSON response.
func WriteJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}
