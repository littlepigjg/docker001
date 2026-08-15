package model

import (
	"time"
)

// HealthStatus represents the health status of a service component.
type HealthStatus struct {
	Status    string     `json:"status"`
	Message   string     `json:"message,omitempty"`
	CheckedAt time.Time  `json:"checked_at"`
	Duration  *int64     `json:"duration_ms,omitempty"`
	Details   *HealthDetails `json:"details,omitempty"`
}

// HealthDetails contains detailed health information.
type HealthDetails struct {
	Uptime           string `json:"uptime"`
	Version          string `json:"version"`
	GoVersion        string `json:"go_version"`
	NumGoroutines    int    `json:"num_goroutines"`
	MemoryAlloc      uint64 `json:"memory_alloc"`
	MemorySys        uint64 `json:"memory_sys"`
	NumGC            uint32 `json:"num_gc"`
	Processors       int    `json:"processors"`
}

// ReadyStatus represents the readiness status of the service.
type ReadyStatus struct {
	Status       string    `json:"status"`
	Message      string    `json:"message"`
	Dependencies map[string]bool `json:"dependencies"`
	CheckedAt    time.Time `json:"checked_at"`
}

// Config represents the application configuration.
type Config struct {
	Server   ServerConfig   `json:"server"`
	Log      LogConfig      `json:"log"`
	Storage  StorageConfig  `json:"storage"`
	Security SecurityConfig `json:"security"`
}

// ServerConfig holds server-related configuration.
type ServerConfig struct {
	Host            string `json:"host"`
	Port            int    `json:"port"`
	ReadTimeout     int    `json:"read_timeout"`
	WriteTimeout    int    `json:"write_timeout"`
	ShutdownTimeout int    `json:"shutdown_timeout"`
	MaxBodySize     int64  `json:"max_body_size"`
	EnableCORS      bool   `json:"enable_cors"`
}

// LogConfig holds logging-related configuration.
type LogConfig struct {
	Level      string `json:"level"`
	Format     string `json:"format"`
	OutputPath string `json:"output_path"`
	MaxSize    int    `json:"max_size"`
	MaxAge     int    `json:"max_age"`
	MaxBackups int    `json:"max_backups"`
}

// StorageConfig holds storage-related configuration.
type StorageConfig struct {
	Driver      string `json:"driver"`
	MaxEntries  int    `json:"max_entries"`
	DataDir     string `json:"data_dir"`
	BackupEnabled bool  `json:"backup_enabled"`
}

// SecurityConfig holds security-related configuration.
type SecurityConfig struct {
	EnableAuth   bool   `json:"enable_auth"`
	APIKey       string `json:"api_key"`
	RateLimit    int    `json:"rate_limit"`
	AllowedHosts []string `json:"allowed_hosts"`
}

// DefaultConfig returns the default configuration.
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Host:            "0.0.0.0",
			Port:            8080,
			ReadTimeout:     10,
			WriteTimeout:    30,
			ShutdownTimeout: 5,
			MaxBodySize:     1024 * 1024,
			EnableCORS:      true,
		},
		Log: LogConfig{
			Level:      "info",
			Format:     "json",
			OutputPath: "",
			MaxSize:    100,
			MaxAge:     7,
			MaxBackups: 3,
		},
		Storage: StorageConfig{
			Driver:       "memory",
			MaxEntries:   100000,
			DataDir:      "./data",
			BackupEnabled: false,
		},
		Security: SecurityConfig{
			EnableAuth:   false,
			APIKey:       "",
			RateLimit:    100,
			AllowedHosts: []string{"*"},
		},
	}
}

// Validate checks if the configuration is valid.
func (c *Config) Validate() error {
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return &ValidationError{
			Field:   "server.port",
			Message: "端口号必须在 1-65535 之间",
		}
	}
	if c.Server.ReadTimeout <= 0 {
		return &ValidationError{
			Field:   "server.read_timeout",
			Message: "读取超时必须大于 0",
		}
	}
	if c.Server.WriteTimeout <= 0 {
		return &ValidationError{
			Field:   "server.write_timeout",
			Message: "写入超时必须大于 0",
		}
	}
	if c.Log.Level != "debug" && c.Log.Level != "info" &&
		c.Log.Level != "warn" && c.Log.Level != "error" {
		return &ValidationError{
			Field:   "log.level",
			Message: "日志级别必须是 debug/info/warn/error",
		}
	}
	if c.Storage.MaxEntries <= 0 {
		return &ValidationError{
			Field:   "storage.max_entries",
			Message: "最大条目数必须大于 0",
		}
	}
	return nil
}

// AppInfo contains application metadata.
type AppInfo struct {
	Name        string    `json:"name"`
	Version     string    `json:"version"`
	BuildTime   string    `json:"build_time"`
	Description string    `json:"description"`
	Author      string    `json:"author"`
	Contact     string    `json:"contact"`
	Repository  string    `json:"repository"`
	StartedAt   time.Time `json:"started_at"`
}

// DefaultAppInfo returns the default application info.
func DefaultAppInfo() *AppInfo {
	return &AppInfo{
		Name:        "file-renamer",
		Version:     "1.0.0",
		BuildTime:   time.Now().Format(time.RFC3339),
		Description: "A lightweight file batch renaming tool with regex support and preview mode",
		Author:      "File Renamer Team",
		Contact:     "support@file-renamer.local",
		Repository:  "https://github.com/file-renamer/file-renamer",
		StartedAt:   time.Now(),
	}
}

// APIResponse represents a generic API response structure.
type APIResponse struct {
	StatusCode int         `json:"status_code"`
	Success    bool        `json:"success"`
	Data       interface{} `json:"data,omitempty"`
	Error      *APIError   `json:"error,omitempty"`
	Timestamp  time.Time   `json:"timestamp"`
	RequestID  string      `json:"request_id,omitempty"`
}

// APIError represents an API error detail.
type APIError struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// FileInfo represents basic information about a file.
type FileInfo struct {
	Path    string    `json:"path"`
	Name    string    `json:"name"`
	Size    int64     `json:"size"`
	Mode    string    `json:"mode"`
	ModTime time.Time `json:"mod_time"`
	IsDir   bool      `json:"is_dir"`
	NewName string    `json:"new_name,omitempty"`
	Matched bool      `json:"matched"`
}

// RenamePreview represents a preview of rename operations.
type RenamePreview struct {
	TotalMatched int             `json:"total_matched"`
	Operations   []RenamePreviewOp `json:"operations"`
	Warnings     []string        `json:"warnings,omitempty"`
}

// RenamePreviewOp represents a single rename operation preview.
type RenamePreviewOp struct {
	OldPath   string `json:"old_path"`
	NewPath   string `json:"new_path"`
	WillRename bool  `json:"will_rename"`
	Reason    string `json:"reason,omitempty"`
}
