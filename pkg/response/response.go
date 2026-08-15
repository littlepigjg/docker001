// Package response provides unified API response format for the file renamer service.
package response

import (
	"encoding/json"
	"net/http"
	"time"
)

// Response represents a standard API response wrapper.
type Response struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
	RequestID string      `json:"request_id,omitempty"`
}

// PaginatedResponse represents a paginated list response.
type PaginatedResponse struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data"`
	Total     int         `json:"total"`
	Page      int         `json:"page"`
	PageSize  int         `json:"page_size"`
	Timestamp time.Time   `json:"timestamp"`
}

// ErrorResponse represents an error detail response.
type ErrorResponse struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Error     string `json:"error,omitempty"`
	Timestamp string `json:"timestamp"`
}

// Common API response codes.
const (
	CodeSuccess          = 0
	CodeCreated          = 1
	CodeBadRequest       = 400
	CodeUnauthorized     = 401
	CodeForbidden        = 403
	CodeNotFound         = 404
	CodeConflict         = 409
	CodeInternalError    = 500
	CodeNotImplemented   = 501
	CodeServiceUnavailable = 503
)

// Common error messages.
const (
	MsgSuccess           = "操作成功"
	MsgCreated            = "资源创建成功"
	MsgBadRequest         = "请求参数错误"
	MsgUnauthorized       = "未授权访问"
	MsgForbidden          = "禁止访问"
	MsgNotFound           = "资源不存在"
	MsgConflict           = "资源冲突"
	MsgInternalError      = "服务器内部错误"
	MsgNotImplemented     = "功能未实现"
	MsgServiceUnavailable = "服务暂不可用"
)

// NewSuccessResponse creates a successful response with data.
func NewSuccessResponse(data interface{}) *Response {
	return &Response{
		Code:      CodeSuccess,
		Message:   MsgSuccess,
		Data:      data,
		Timestamp: time.Now(),
	}
}

// NewCreatedResponse creates a response for resource creation.
func NewCreatedResponse(data interface{}) *Response {
	return &Response{
		Code:      CodeCreated,
		Message:   MsgCreated,
		Data:      data,
		Timestamp: time.Now(),
	}
}

// NewErrorResponse creates an error response with the given code and message.
func NewErrorResponse(code int, message string) *Response {
	return &Response{
		Code:      code,
		Message:   message,
		Timestamp: time.Now(),
	}
}

// NewErrorResponseWithError creates an error response including the underlying error.
func NewErrorResponseWithError(code int, message string, err error) *Response {
	errMsg := message
	if err != nil {
		errMsg = message + ": " + err.Error()
	}
	return &Response{
		Code:      code,
		Message:   errMsg,
		Timestamp: time.Now(),
	}
}

// NewPaginatedResponse creates a paginated response.
func NewPaginatedResponse(data interface{}, total, page, pageSize int) *PaginatedResponse {
	return &PaginatedResponse{
		Code:      CodeSuccess,
		Message:   MsgSuccess,
		Data:      data,
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
		Timestamp: time.Now(),
	}
}

// WriteJSON writes a JSON response to the HTTP response writer.
func WriteJSON(w http.ResponseWriter, statusCode int, resp *Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(resp)
}

// WritePaginatedJSON writes a paginated JSON response.
func WritePaginatedJSON(w http.ResponseWriter, statusCode int, resp *PaginatedResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(resp)
}

// WriteSuccess writes a successful response with data.
func WriteSuccess(w http.ResponseWriter, data interface{}) {
	resp := NewSuccessResponse(data)
	WriteJSON(w, http.StatusOK, resp)
}

// WriteCreated writes a created response with data.
func WriteCreated(w http.ResponseWriter, data interface{}) {
	resp := NewCreatedResponse(data)
	WriteJSON(w, http.StatusCreated, resp)
}

// WriteBadRequest writes a bad request error response.
func WriteBadRequest(w http.ResponseWriter, message string) {
	resp := NewErrorResponse(CodeBadRequest, message)
	WriteJSON(w, http.StatusBadRequest, resp)
}

// WriteBadRequestWithError writes a bad request response with the underlying error.
func WriteBadRequestWithError(w http.ResponseWriter, message string, err error) {
	resp := NewErrorResponseWithError(CodeBadRequest, message, err)
	WriteJSON(w, http.StatusBadRequest, resp)
}

// WriteNotFound writes a not found error response.
func WriteNotFound(w http.ResponseWriter, message string) {
	resp := NewErrorResponse(CodeNotFound, message)
	WriteJSON(w, http.StatusNotFound, resp)
}

// WriteInternalError writes an internal server error response.
func WriteInternalError(w http.ResponseWriter, message string) {
	resp := NewErrorResponse(CodeInternalError, message)
	WriteJSON(w, http.StatusInternalServerError, resp)
}

// WriteInternalErrorWithError writes an internal server error with the underlying error.
func WriteInternalErrorWithError(w http.ResponseWriter, message string, err error) {
	resp := NewErrorResponseWithError(CodeInternalError, message, err)
	WriteJSON(w, http.StatusInternalServerError, resp)
}

// WriteUnauthorized writes an unauthorized error response.
func WriteUnauthorized(w http.ResponseWriter, message string) {
	resp := NewErrorResponse(CodeUnauthorized, message)
	WriteJSON(w, http.StatusUnauthorized, resp)
}

// WriteForbidden writes a forbidden error response.
func WriteForbidden(w http.ResponseWriter, message string) {
	resp := NewErrorResponse(CodeForbidden, message)
	WriteJSON(w, http.StatusForbidden, resp)
}

// ParseJSONBody parses a JSON request body into the given struct.
func ParseJSONBody(r *http.Request, v interface{}) error {
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	return decoder.Decode(v)
}

// IsSuccessCode checks if a response code indicates success.
func IsSuccessCode(code int) bool {
	return code >= 0 && code < 400
}

// ErrorResponseBody returns an error response body string for logging.
func ErrorResponseBody(code int, message string) string {
	resp := NewErrorResponse(code, message)
	data, err := json.Marshal(resp)
	if err != nil {
		return `{"code":` + string(rune(code)) + `,"message":"` + message + `"}`
	}
	return string(data)
}
