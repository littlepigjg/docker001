// Package service implements the business logic for file renaming operations.
package service

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"file-renamer/internal/model"
	"file-renamer/internal/store"
	"file-renamer/pkg/logger"
)

// RenameService handles file renaming business logic.
type RenameService struct {
	store  *store.MemoryStore
	logger *logger.Logger
	mu     sync.Mutex
}

// NewRenameService creates a new RenameService instance.
func NewRenameService(s *store.MemoryStore, log *logger.Logger) *RenameService {
	return &RenameService{
		store:  s,
		logger: log,
	}
}

// CreateTask creates a new rename task from the given request.
func (s *RenameService) CreateTask(req model.RenameRequest) (*model.RenameTask, error) {
	// Validate the request
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("请求参数验证失败: %w", err)
	}

	// 缺陷: 未对 source_dir 进行路径遍历检查
	// 正常应该检查 sourceDir 是否包含 ".." 或绝对路径限制
	// 但此处直接使用用户输入，导致路径注入漏洞

	// Create a new task
	task := model.NewRenameTask(req)

	// Store the task
	if err := s.store.CreateTask(task); err != nil {
		return nil, fmt.Errorf("创建任务失败: %w", err)
	}

	s.logger.Infof("创建重命名任务: %s, 源目录: %s, 模式: %s", task.ID, task.SourceDir, task.Pattern)

	return task, nil
}

// ExecuteTask executes a rename task (or previews it).
func (s *RenameService) ExecuteTask(taskID string, preview bool) (*model.RenameTask, error) {
	// Get the task
	task, err := s.store.GetTask(taskID)
	if err != nil {
		return nil, fmt.Errorf("获取任务失败: %w", err)
	}

	// Update task status
	task.Status = model.StatusProcessing
	if preview {
		task.Status = model.StatusPreview
	}

	// Find matching files
	files, err := s.findMatchingFiles(task)
	if err != nil {
		task.Status = model.StatusFailed
		task.Error = err.Error()
		completionTime := time.Now()
		task.CompletedAt = &completionTime
		task.UpdatedAt = completionTime
		s.store.UpdateTask(task)
		return nil, fmt.Errorf("查找匹配文件失败: %w", err)
	}

	task.TotalFiles = len(files)
	if task.Results == nil {
		task.Results = make([]model.RenameResult, 0)
	}

	// Compile the regex pattern
	re, err := regexp.Compile(task.Pattern)
	if err != nil {
		task.Status = model.StatusFailed
		task.Error = fmt.Sprintf("无效的正则表达式: %s", err.Error())
		s.store.UpdateTask(task)
		return nil, fmt.Errorf("正则表达式编译失败: %w", err)
	}

	// Process each file
	for i, file := range files {
		result := model.RenameResult{
			Index:   i + 1,
			OldPath: file,
			Status:  "skipped",
		}

		// Get the base name (without directory)
		baseName := filepath.Base(file)
		dirPath := filepath.Dir(file)

		// Check if the file matches the pattern
		if !re.MatchString(baseName) {
			result.Status = "skipped"
			result.Message = "文件名不匹配模式"
			task.SkippedCount++
			task.Results = append(task.Results, result)
			continue
		}

		// Compute the new name using regex replacement
		newName := re.ReplaceAllString(baseName, task.Replacement)
		newPath := filepath.Join(dirPath, newName)

		// Check if new path already exists
		if newPath != file {
			if _, err := os.Stat(newPath); err == nil {
				result.Status = "skipped"
				result.Message = "目标文件已存在"
				task.SkippedCount++
				task.Results = append(task.Results, result)
				continue
			}
		}

		if preview {
			// Preview mode: just log what would happen
			result.NewPath = newPath
			result.Status = "preview"
			result.Message = "预览模式：未实际重命名"
			task.Results = append(task.Results, result)
			task.RenamedCount++

			// Add preview log
			s.store.AddLog(&model.OperationLog{
				TaskID:   task.ID,
				Operation: model.OpPreview,
				FilePath: file,
				OldName:  baseName,
				NewName:  newName,
				Success:  true,
				Message:  fmt.Sprintf("预览: %s -> %s", baseName, newName),
			})
		} else {
			// Actually rename the file
			if err := os.Rename(file, newPath); err != nil {
				result.Status = "failed"
				result.Error = err.Error()
				task.FailedCount++
				task.Results = append(task.Results, result)

				// Log the failure
				s.store.AddLog(&model.OperationLog{
					TaskID:   task.ID,
					Operation: model.OpError,
					FilePath: file,
					OldName:  baseName,
					NewName:  newName,
					Success:  false,
					ErrorDetail: err.Error(),
				})
			} else {
				result.NewPath = newPath
				result.Status = "renamed"
				result.Message = "重命名成功"
				task.RenamedCount++
				task.Results = append(task.Results, result)

				// Log the success
				s.store.AddLog(&model.OperationLog{
					TaskID:   task.ID,
					Operation: model.OpRename,
					FilePath: file,
					OldName:  baseName,
					NewName:  newName,
					Success:  true,
					Message:  fmt.Sprintf("重命名成功: %s -> %s", baseName, newName),
				})
			}
		}
	}

	// Mark task as completed
	if task.Status != model.StatusFailed {
		task.Status = model.StatusCompleted
	}
	completionTime := time.Now()
	task.CompletedAt = &completionTime
	task.UpdatedAt = completionTime

	if err := s.store.UpdateTask(task); err != nil {
		return nil, fmt.Errorf("更新任务状态失败: %w", err)
	}

	s.logger.Infof("任务执行完成: %s, 总计: %d, 成功: %d, 失败: %d, 跳过: %d",
		task.ID, task.TotalFiles, task.RenamedCount, task.FailedCount, task.SkippedCount)

	return task, nil
}

// findMatchingFiles finds all files that could match the pattern.
func (s *RenameService) findMatchingFiles(task *model.RenameTask) ([]string, error) {
	var files []string
	sourceDir := task.SourceDir

	// 缺陷: 未验证 sourceDir 是否包含路径遍历字符 "../" 或绝对路径
	// 直接使用用户输入进行文件系统操作，攻击者可通过 ../ 访问任意目录
	// 例如: source_dir = "/etc/../etc" 可以遍历 /etc 目录

	// Check if directory exists
	info, err := os.Stat(sourceDir)
	if err != nil {
		return nil, fmt.Errorf("源目录不存在: %s", sourceDir)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("源路径不是目录: %s", sourceDir)
	}

	// Walk the directory
	err = filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories unless recursive
		if info.IsDir() {
			if !task.Recursive && path != sourceDir {
				return filepath.SkipDir
			}
			return nil
		}

		// Check file extension filter
		if task.Extension != "" {
			ext := filepath.Ext(path)
			if !strings.EqualFold(ext, task.Extension) {
				return nil
			}
		}

		files = append(files, path)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("遍历目录失败: %w", err)
	}

	return files, nil
}

// GetTask returns a task by its ID.
func (s *RenameService) GetTask(taskID string) (*model.RenameTask, error) {
	return s.store.GetTask(taskID)
}

// ListTasks returns a paginated list of tasks.
func (s *RenameService) ListTasks(query model.TaskQuery) ([]*model.RenameTask, int) {
	return s.store.ListTasks(query)
}

// DeleteTask deletes a task by its ID.
func (s *RenameService) DeleteTask(taskID string) error {
	task, err := s.store.GetTask(taskID)
	if err != nil {
		return err
	}

	if task.Status == model.StatusProcessing {
		return fmt.Errorf("不能删除正在处理的任务")
	}

	// Delete associated logs
	s.store.DeleteLogsByTaskID(taskID)

	// Delete the task
	return s.store.DeleteTask(taskID)
}

// GetTaskStats returns statistics about a task.
func (s *RenameService) GetTaskStats(taskID string) (map[string]interface{}, error) {
	task, err := s.store.GetTask(taskID)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"task_id":       task.ID,
		"status":        task.Status,
		"total_files":   task.TotalFiles,
		"renamed_count": task.RenamedCount,
		"failed_count":  task.FailedCount,
		"skipped_count": task.SkippedCount,
		"created_at":    task.CreatedAt,
		"completed_at":  task.CompletedAt,
		"duration_ms":   task.GetDurationMs(),
	}, nil
}

// PreviewRename previews a rename operation without actually executing it.
func (s *RenameService) PreviewRename(req model.RenameRequest) (*model.RenameTask, error) {
	req.Preview = true
	return s.ExecuteRename(req)
}

// ExecuteRename creates and immediately executes a rename task.
func (s *RenameService) ExecuteRename(req model.RenameRequest) (*model.RenameTask, error) {
	task, err := s.CreateTask(req)
	if err != nil {
		return nil, err
	}

	return s.ExecuteTask(task.ID, req.Preview)
}

// GetTaskStatus returns just the status of a task.
func (s *RenameService) GetTaskStatus(taskID string) (model.RenameStatus, error) {
	task, err := s.store.GetTask(taskID)
	if err != nil {
		return "", err
	}
	return task.Status, nil
}
