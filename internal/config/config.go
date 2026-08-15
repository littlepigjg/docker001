// Package config provides configuration management for the file renamer service.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"file-renamer/internal/model"
)

// Manager is the configuration manager that loads and manages app settings.
type Manager struct {
	mu       sync.RWMutex
	config   *model.Config
	filePath string
	loaded   bool
}

var (
	instance *Manager
	once     sync.Once
)

// NewManager creates a new configuration manager.
func NewManager(filePath string) *Manager {
	return &Manager{
		config:   model.DefaultConfig(),
		filePath: filePath,
		loaded:   false,
	}
}

// GetInstance returns the singleton config manager instance.
func GetInstance() *Manager {
	once.Do(func() {
		instance = &Manager{
			config:   model.DefaultConfig(),
			filePath: "config.json",
			loaded:   false,
		}
	})
	return instance
}

// Load loads configuration from a file.
func (m *Manager) Load() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Try to load from file
	if m.filePath != "" {
		data, err := os.ReadFile(m.filePath)
		if err != nil {
			if !os.IsNotExist(err) {
				return fmt.Errorf("读取配置文件失败: %w", err)
			}
			// File doesn't exist, use defaults
		} else if len(data) > 0 {
			var config model.Config
			if err := json.Unmarshal(data, &config); err != nil {
				return fmt.Errorf("解析配置文件失败: %w", err)
			}
			m.config = &config
		}
	}

	// Override with environment variables
	m.loadFromEnv()

	m.loaded = true
	return nil
}

// loadFromEnv loads configuration from environment variables.
func (m *Manager) loadFromEnv() {
	if val := os.Getenv("SERVER_HOST"); val != "" {
		m.config.Server.Host = val
	}
	if val := os.Getenv("SERVER_PORT"); val != "" {
		var port int
		if _, err := fmt.Sscanf(val, "%d", &port); err == nil && port > 0 && port < 65536 {
			m.config.Server.Port = port
		}
	}
	if val := os.Getenv("LOG_LEVEL"); val != "" {
		m.config.Log.Level = val
	}
	if val := os.Getenv("API_KEY"); val != "" {
		m.config.Security.APIKey = val
		m.config.Security.EnableAuth = true
	}
	if val := os.Getenv("DATA_DIR"); val != "" {
		m.config.Storage.DataDir = val
	}
}

// Get returns the current configuration.
func (m *Manager) Get() *model.Config {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.config
}

// Update updates the configuration with the given values.
func (m *Manager) Update(newConfig *model.Config) error {
	if err := newConfig.Validate(); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.config = newConfig
	return nil
}

// Save writes the current configuration to file.
func (m *Manager) Save() error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	data, err := json.MarshalIndent(m.config, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}

	if err := os.WriteFile(m.filePath, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}

	return nil
}

// Validate checks if the current configuration is valid.
func (m *Manager) Validate() error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.config.Validate()
}

// IsLoaded returns whether the configuration has been loaded.
func (m *Manager) IsLoaded() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.loaded
}

// SetDefault sets the config to default values.
func (m *Manager) SetDefault() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.config = model.DefaultConfig()
	m.loaded = true
}

// GetServerAddress returns the full server address string.
func (m *Manager) GetServerAddress() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return fmt.Sprintf("%s:%d", m.config.Server.Host, m.config.Server.Port)
}

// GetServerTimeout returns the configured timeouts.
func (m *Manager) GetServerTimeout() (readTimeout, writeTimeout, shutdownTimeout time.Duration) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return time.Duration(m.config.Server.ReadTimeout) * time.Second,
		time.Duration(m.config.Server.WriteTimeout) * time.Second,
		time.Duration(m.config.Server.ShutdownTimeout) * time.Second
}

// GetLogLevel returns the configured log level string.
func (m *Manager) GetLogLevel() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.config.Log.Level
}

// GetDataDir returns the data directory path.
func (m *Manager) GetDataDir() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.config.Storage.DataDir
}

// SetPort sets the server port.
func (m *Manager) SetPort(port int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if port > 0 && port < 65536 {
		m.config.Server.Port = port
	}
}

// SetLogLevel sets the log level.
func (m *Manager) SetLogLevel(level string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.config.Log.Level = level
}

// EnableAuth enables or disables API authentication.
func (m *Manager) EnableAuth(enable bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.config.Security.EnableAuth = enable
}

// IsAuthEnabled returns whether authentication is enabled.
func (m *Manager) IsAuthEnabled() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.config.Security.EnableAuth
}

// GetAPIKey returns the configured API key.
func (m *Manager) GetAPIKey() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.config.Security.APIKey
}

// Reload reloads the configuration from the file.
func (m *Manager) Reload() error {
	return m.Load()
}

// Reset restores the configuration to defaults.
func (m *Manager) Reset() {
	m.SetDefault()
}
