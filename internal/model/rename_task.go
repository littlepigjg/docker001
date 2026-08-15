// Package model defines the data structures for the file renamer service.
package model

import (
	"time"
)

// RenameStatus represents the status of a rename task.
type RenameStatus string

const (
	// StatusPending indicates the task is waiting to be processed.
	StatusPending RenameStatus = "pending"
	// StatusProcessing indicates the task is currently being processed.
	StatusProcessing RenameStatus = "processing"
	// StatusCompleted indicates the task has been completed successfully.
	StatusCompleted RenameStatus = "completed"
	// StatusFailed indicates the task has failed.
	StatusFailed RenameStatus = "failed"
	// StatusPreview indicates the task is in preview mode only.
	StatusPreview RenameStatus = "preview"
)

// RenameRequest represents a request to rename files.
type RenameRequest struct {
	ID          string   `json:"id,omitempty"`
	SourceDir   string   `json:"source_dir"`
	Pattern     string   `json:"pattern"`
	Replacement string   `json:"replacement"`
	Recursive   bool     `json:"recursive"`
	Preview     bool     `json:"preview"`
	Extension   string   `json:"extension,omitempty"`
	MaxDepth    int      `json:"max_depth,omitempty"`
	CreatedAt   string   `json:"created_at,omitempty"`
}

// RenameTask represents a batch rename task.
type RenameTask struct {
	ID            string        `json:"id"`
	SourceDir     string        `json:"source_dir"`
	Pattern       string        `json:"pattern"`
	Replacement   string        `json:"replacement"`
	Recursive     bool          `json:"recursive"`
	Preview       bool          `json:"preview"`
	Extension     string        `json:"extension,omitempty"`
	MaxDepth      int           `json:"max_depth"`
	Status        RenameStatus  `json:"status"`
	TotalFiles    int           `json:"total_files"`
	RenamedCount  int           `json:"renamed_count"`
	FailedCount   int           `json:"failed_count"`
	SkippedCount  int           `json:"skipped_count"`
	Results       []RenameResult `json:"results,omitempty"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
	CompletedAt   *time.Time    `json:"completed_at,omitempty"`
	Error         string        `json:"error,omitempty"`
}

// RenameResult represents the result of a single file rename operation.
type RenameResult struct {
	Index       int    `json:"index"`
	OldPath     string `json:"old_path"`
	NewPath     string `json:"new_path,omitempty"`
	Status      string `json:"status"`
	Message     string `json:"message,omitempty"`
	Error       string `json:"error,omitempty"`
}

// OperationType represents the type of operation logged.
type OperationType string

const (
	// OpCreate indicates a create operation.
	OpCreate OperationType = "create"
	// OpUpdate indicates an update operation.
	OpUpdate OperationType = "update"
	// OpDelete indicates a delete operation.
	OpDelete OperationType = "delete"
	// OpRename indicates a rename operation.
	OpRename OperationType = "rename"
	// OpPreview indicates a preview operation.
	OpPreview OperationType = "preview"
	// OpError indicates an error operation.
	OpError OperationType = "error"
)

// OperationLog represents a log entry for a file operation.
type OperationLog struct {
	ID           string        `json:"id"`
	TaskID       string        `json:"task_id,omitempty"`
	Operation    OperationType `json:"operation"`
	FilePath     string        `json:"file_path"`
	OldName      string        `json:"old_name,omitempty"`
	NewName      string        `json:"new_name,omitempty"`
	UserAgent    string        `json:"user_agent,omitempty"`
	IPAddress    string        `json:"ip_address,omitempty"`
	Success      bool          `json:"success"`
	Message      string        `json:"message,omitempty"`
	ErrorDetail  string        `json:"error_detail,omitempty"`
	ExecutedAt   time.Time     `json:"executed_at"`
	Duration     time.Duration `json:"duration,omitempty"`
}

// LogQuery represents query parameters for operation logs.
type LogQuery struct {
	TaskID     string        `json:"task_id,omitempty"`
	Operation  OperationType `json:"operation,omitempty"`
	FilePath   string        `json:"file_path,omitempty"`
	Success    *bool         `json:"success,omitempty"`
	StartDate  *time.Time    `json:"start_date,omitempty"`
	EndDate    *time.Time    `json:"end_date,omitempty"`
	Page       int           `json:"page"`
	PageSize   int           `json:"page_size"`
}

// LogQueryResponse represents a paginated log query response.
type LogQueryResponse struct {
	Logs  []OperationLog `json:"logs"`
	Total int            `json:"total"`
	Page  int            `json:"page"`
	PageSize int          `json:"page_size"`
}

// TaskQuery represents query parameters for tasks.
type TaskQuery struct {
	Status    *RenameStatus `json:"status,omitempty"`
	SourceDir string        `json:"source_dir,omitempty"`
	Page      int           `json:"page"`
	PageSize  int           `json:"page_size"`
}

// Validate checks if a RenameRequest is valid.
func (r *RenameRequest) Validate() error {
	if r.SourceDir == "" {
		return &ValidationError{Field: "source_dir", Message: "源目录不能为空"}
	}
	if r.Pattern == "" {
		return &ValidationError{Field: "pattern", Message: "匹配模式不能为空"}
	}
	if r.MaxDepth <= 0 {
		r.MaxDepth = 10
	}
	return nil
}

// ValidationError represents a validation error.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

// NewRenameTask creates a new RenameTask from a RenameRequest.
func NewRenameTask(req RenameRequest) *RenameTask {
	now := time.Now()
	return &RenameTask{
		SourceDir:   req.SourceDir,
		Pattern:     req.Pattern,
		Replacement: req.Replacement,
		Recursive:   req.Recursive,
		Preview:     req.Preview,
		Extension:   req.Extension,
		MaxDepth:    req.MaxDepth,
		Status:      StatusPending,
		Results:     make([]RenameResult, 0),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// IsTerminal returns true if the status can no longer change.
func (s RenameStatus) IsTerminal() bool {
	return s == StatusCompleted || s == StatusFailed
}

// CanTransitionTo checks if the status can transition to the target status.
func (s RenameStatus) CanTransitionTo(target RenameStatus) bool {
	switch s {
	case StatusPending:
		return target == StatusProcessing || target == StatusFailed
	case StatusProcessing:
		return target == StatusCompleted || target == StatusFailed
	case StatusPreview:
		return target == StatusCompleted || target == StatusFailed
	default:
		return false
	}
}

// String returns the string representation of an OperationType.
func (o OperationType) String() string {
	return string(o)
}

// GetDurationMs returns the task execution duration in milliseconds.
func (t *RenameTask) GetDurationMs() int64 {
	if t.CompletedAt == nil {
		return 0
	}
	return t.CompletedAt.Sub(t.CreatedAt).Milliseconds()
}
