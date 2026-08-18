// Package store provides the storage layer for persisting tasks and logs.
package store

import (
	"fmt"
	"sync"
	"time"

	"file-renamer/internal/model"
)

// MemoryStore implements an in-memory storage backend.
type MemoryStore struct {
	mu       sync.RWMutex
	tasks    map[string]*model.RenameTask
	logs     map[string][]*model.OperationLog
	nextID   int64
	maxTasks int
	maxLogs  int
}

// NewMemoryStore creates a new in-memory store with the given capacity.
func NewMemoryStore(maxTasks, maxLogs int) *MemoryStore {
	return &MemoryStore{
		tasks:    make(map[string]*model.RenameTask),
		logs:     make(map[string][]*model.OperationLog),
		nextID:   1,
		maxTasks: maxTasks,
		maxLogs:  maxLogs,
	}
}

// generateID creates a unique ID for tasks and logs (caller must hold lock).
func (s *MemoryStore) generateIDLocked(prefix string) string {
	id := fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixNano(), s.nextID)
	s.nextID++
	return id
}

// generateID creates a unique ID for tasks and logs.
func (s *MemoryStore) generateID(prefix string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.generateIDLocked(prefix)
}

// CreateTask creates a new rename task.
func (s *MemoryStore) CreateTask(task *model.RenameTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if task.ID == "" {
		task.ID = s.generateIDLocked("task")
	}

	// Check capacity
	if len(s.tasks) >= s.maxTasks {
		return fmt.Errorf("任务存储已满，最多支持 %d 个任务", s.maxTasks)
	}

	task.CreatedAt = time.Now()
	task.UpdatedAt = time.Now()
	s.tasks[task.ID] = task

	return nil
}

// GetTask retrieves a task by its ID.
func (s *MemoryStore) GetTask(id string) (*model.RenameTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, exists := s.tasks[id]
	if !exists {
		return nil, fmt.Errorf("任务不存在: %s", id)
	}

	return task, nil
}

// UpdateTask updates an existing task.
func (s *MemoryStore) UpdateTask(task *model.RenameTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[task.ID]; !exists {
		return fmt.Errorf("任务不存在: %s", task.ID)
	}

	task.UpdatedAt = time.Now()
	s.tasks[task.ID] = task

	return nil
}

// DeleteTask removes a task by its ID.
func (s *MemoryStore) DeleteTask(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[id]; !exists {
		return fmt.Errorf("任务不存在: %s", id)
	}

	delete(s.tasks, id)
	return nil
}

// ListTasks returns a paginated list of tasks.
func (s *MemoryStore) ListTasks(query model.TaskQuery) ([]*model.RenameTask, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var allTasks []*model.RenameTask
	for _, task := range s.tasks {
		// Apply filters
		if query.Status != nil && task.Status != *query.Status {
			continue
		}
		if query.SourceDir != "" && task.SourceDir != query.SourceDir {
			continue
		}
		allTasks = append(allTasks, task)
	}

	total := len(allTasks)

	// Sort by creation time (newest first)
	sortTasksByCreatedAt(allTasks)

	// Apply pagination
	page := query.Page
	if page <= 0 {
		page = 1
	}
	pageSize := query.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}

	start := (page - 1) * pageSize
	if start >= total {
		return nil, total
	}

	end := start + pageSize
	if end > total {
		end = total
	}

	return allTasks[start:end], total
}

// sortTasksByCreatedAt sorts tasks by creation time descending.
func sortTasksByCreatedAt(tasks []*model.RenameTask) {
	for i := 0; i < len(tasks); i++ {
		for j := i + 1; j < len(tasks); j++ {
			if tasks[i].CreatedAt.Before(tasks[j].CreatedAt) {
				tasks[i], tasks[j] = tasks[j], tasks[i]
			}
		}
	}
}

// AddLog adds an operation log entry.
func (s *MemoryStore) AddLog(log *model.OperationLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if log.ID == "" {
		log.ID = s.generateIDLocked("log")
	}

	if log.ExecutedAt.IsZero() {
		log.ExecutedAt = time.Now()
	}

	taskID := log.TaskID
	if taskID == "" {
		taskID = "_global"
	}

	s.logs[taskID] = append(s.logs[taskID], log)

	// Trim logs if exceeding maxLogs
	if len(s.logs[taskID]) > s.maxLogs {
		s.logs[taskID] = s.logs[taskID][len(s.logs[taskID])-s.maxLogs:]
	}

	return nil
}

// GetLog retrieves a log entry by its ID.
func (s *MemoryStore) GetLog(id string) (*model.OperationLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, logs := range s.logs {
		for _, log := range logs {
			if log.ID == id {
				return log, nil
			}
		}
	}

	return nil, fmt.Errorf("日志不存在: %s", id)
}

// ListLogs returns a paginated list of operation logs based on query parameters.
func (s *MemoryStore) ListLogs(query model.LogQuery) ([]*model.OperationLog, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var allLogs []*model.OperationLog

	// Collect logs from all tasks or specific task
	if query.TaskID != "" {
		allLogs = s.logs[query.TaskID]
	} else {
		for _, logs := range s.logs {
			allLogs = append(allLogs, logs...)
		}
	}

	// Apply filters
	var filteredLogs []*model.OperationLog
	for _, log := range allLogs {
		if query.Operation != "" && log.Operation != query.Operation {
			continue
		}
		if query.FilePath != "" && log.FilePath != query.FilePath {
			continue
		}
		if query.Success != nil && log.Success != *query.Success {
			continue
		}
		if query.StartDate != nil && log.ExecutedAt.Before(*query.StartDate) {
			continue
		}
		if query.EndDate != nil && log.ExecutedAt.After(*query.EndDate) {
			continue
		}
		filteredLogs = append(filteredLogs, log)
	}

	total := len(filteredLogs)

	// Sort by execution time (newest first)
	sortLogsByExecutedAt(filteredLogs)

	// Apply pagination
	page := query.Page
	if page <= 0 {
		page = 1
	}
	pageSize := query.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}

	start := (page - 1) * pageSize
	if start >= total {
		return nil, total
	}

	end := start + pageSize
	if end > total {
		end = total
	}

	return filteredLogs[start:end], total
}

// sortLogsByExecutedAt sorts logs by execution time descending.
func sortLogsByExecutedAt(logs []*model.OperationLog) {
	for i := 0; i < len(logs); i++ {
		for j := i + 1; j < len(logs); j++ {
			if logs[i].ExecutedAt.Before(logs[j].ExecutedAt) {
				logs[i], logs[j] = logs[j], logs[i]
			}
		}
	}
}

// DeleteLogsByTaskID deletes all logs for a specific task.
func (s *MemoryStore) DeleteLogsByTaskID(taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.logs[taskID]; !exists {
		return fmt.Errorf("任务日志不存在: %s", taskID)
	}

	delete(s.logs, taskID)
	return nil
}

// GetTaskCount returns the total number of tasks.
func (s *MemoryStore) GetTaskCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.tasks)
}

// GetLogCount returns the total number of logs across all tasks.
func (s *MemoryStore) GetLogCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, logs := range s.logs {
		count += len(logs)
	}
	return count
}

// Clear removes all tasks and logs from the store.
func (s *MemoryStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks = make(map[string]*model.RenameTask)
	s.logs = make(map[string][]*model.OperationLog)
}
