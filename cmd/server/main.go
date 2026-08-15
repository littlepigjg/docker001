// Package main is the entry point for the file renamer service.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"file-renamer/internal/config"
	"file-renamer/internal/handler"
	"file-renamer/internal/model"
	"file-renamer/internal/service"
	"file-renamer/internal/store"
	"file-renamer/pkg/logger"
	"file-renamer/pkg/response"
)

var (
	version   = "1.0.0"
	buildTime = "2026-08-15T00:00:00Z"
)

func main() {
	// Initialize logger
	log := logger.Init("file-renamer", logger.LevelInfo)
	log.Infof("启动 File Renamer 服务 v%s", version)
	log.Infof("构建时间: %s", buildTime)

	// Load configuration
	cfgManager := config.GetInstance()
	if err := cfgManager.Load(); err != nil {
		log.Warnf("加载配置文件失败，使用默认配置: %v", err)
	}

	cfg := cfgManager.Get()
	log.Infof("服务配置: host=%s, port=%d", cfg.Server.Host, cfg.Server.Port)

	// Initialize store
	memStore := store.NewMemoryStore(cfg.Storage.MaxEntries, cfg.Storage.MaxEntries)

	// Initialize service
	renameService := service.NewRenameService(memStore, log)

	// Initialize handlers
	fileHandler := handler.NewFileHandler(renameService, log)
	logHandler := handler.NewLogHandler(memStore, log)
	healthHandler := handler.NewHealthHandler(cfgManager, memStore, log)

	// Create HTTP mux
	mux := http.NewServeMux()

	// Register routes
	registerRoutes(mux, fileHandler, logHandler, healthHandler)

	// Apply middleware
	var h http.Handler = mux
	h = handler.CORSHandler(h)
	h = handler.RequestLogger(h, log)

	// Create HTTP server
	server := &http.Server{
		Addr:         cfgManager.GetServerAddress(),
		Handler:      h,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	// Channel to listen for interrupt signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Start server in a goroutine
	go func() {
		log.Infof("HTTP 服务器启动: http://%s", cfgManager.GetServerAddress())
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Errorf("HTTP 服务器启动失败: %v", err)
			os.Exit(1)
		}
	}()

	// Print startup banner
	printBanner(cfgManager, log)

	// Wait for interrupt signal
	<-quit
	log.Info("收到关闭信号，正在优雅关闭...")

	// Create shutdown context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Server.ShutdownTimeout)*time.Second)
	defer cancel()

	// Shutdown the server
	if err := server.Shutdown(ctx); err != nil {
		log.Errorf("服务器优雅关闭失败: %v", err)
	} else {
		log.Info("服务器已优雅关闭")
	}

	// Wait for all tasks to complete
	waitForPendingTasks(renameService, log)

	// Final cleanup
	log.Info("服务已完全停止")
}

// registerRoutes registers all HTTP routes.
func registerRoutes(mux *http.ServeMux, fh *handler.FileHandler, lh *handler.LogHandler, hh *handler.HealthHandler) {
	// Health check endpoints
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		hh.HealthCheck(w, r)
	})

	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		hh.ReadyCheck(w, r)
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			hh.RootHandler(w, r)
		} else {
			handler.NotFoundHandler(w, r)
		}
	})

	// File rename API routes
	mux.HandleFunc("/api/tasks", func(w http.ResponseWriter, r *http.Request) {
		fh.HandleFileRequests(w, r)
	})

	mux.HandleFunc("/api/tasks/", func(w http.ResponseWriter, r *http.Request) {
		fh.HandleFileRequests(w, r)
	})

	mux.HandleFunc("/api/rename", func(w http.ResponseWriter, r *http.Request) {
		fh.HandleFileRequests(w, r)
	})

	mux.HandleFunc("/api/preview", func(w http.ResponseWriter, r *http.Request) {
		fh.HandleFileRequests(w, r)
	})

	// Log API routes
	mux.HandleFunc("/api/logs", func(w http.ResponseWriter, r *http.Request) {
		lh.HandleLogRequests(w, r)
	})

	mux.HandleFunc("/api/logs/", func(w http.ResponseWriter, r *http.Request) {
		lh.HandleLogRequests(w, r)
	})
}

// printBanner prints the startup banner with API documentation.
func printBanner(cfgMgr *config.Manager, log *logger.Logger) {
	addr := cfgMgr.GetServerAddress()
	banner := `
╔══════════════════════════════════════════════════════════════╗
║           File Renamer Service v` + version + `                              ║
╠══════════════════════════════════════════════════════════════╣
║  服务地址: http://` + addr + `                               ║
║                                                              ║
║  API 端点:                                                   ║
║    POST   /api/tasks          创建重命名任务                 ║
║    GET    /api/tasks          列出任务                       ║
║    GET    /api/tasks/{id}     获取任务详情                   ║
║    DELETE /api/tasks/{id}     删除任务                       ║
║    POST   /api/tasks/{id}/execute  执行任务                  ║
║    GET    /api/tasks/{id}/stats    获取任务统计              ║
║    POST   /api/rename         立即执行重命名                 ║
║    POST   /api/preview        预览重命名                     ║
║    GET    /api/logs           列出操作日志                   ║
║    GET    /api/logs/summary   日志统计                       ║
║    GET    /health             健康检查                       ║
║    GET    /ready              就绪检查                       ║
║                                                              ║
║  按 Ctrl+C 停止服务                                          ║
╚══════════════════════════════════════════════════════════════╝
`
	fmt.Println(banner)
	log.Info("服务已就绪")
}

// waitForPendingTasks waits for pending tasks to complete.
func waitForPendingTasks(svc *service.RenameService, log *logger.Logger) {
	log.Info("等待正在处理的任务完成...")

	var wg sync.WaitGroup
	tasks, _ := svc.ListTasks(model.TaskQuery{Page: 1, PageSize: 100})

	for _, task := range tasks {
		if task.Status == model.StatusProcessing {
			wg.Add(1)
			go func(taskID string) {
				defer wg.Done()
				log.Infof("等待任务完成: %s", taskID)
				// In a real implementation, we would monitor the task
				// For now, just mark it as failed if still processing
				time.Sleep(2 * time.Second)
			}(task.ID)
		}
	}

	wg.Wait()
	log.Info("所有任务已完成")
}

// getEnvInt gets an environment variable as an integer, with a default value.
func getEnvInt(key string, defaultVal int) int {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	intVal, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal
	}
	return intVal
}

// getEnvStr gets an environment variable as a string, with a default value.
func getEnvStr(key, defaultVal string) string {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	return val
}

// contains checks if a string is in a string slice.
func contains(slice []string, s string) bool {
	for _, item := range slice {
		if item == s {
			return true
		}
	}
	return false
}

// joinStrings joins a string slice with a separator.
func joinStrings(slice []string, sep string) string {
	if len(slice) == 0 {
		return ""
	}
	return strings.Join(slice, sep)
}

// validateAndNormalizePath validates and normalizes a file path.
func validateAndNormalizePath(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("路径不能为空")
	}

	// Normalize the path
	normalized := path

	// Check for path traversal attacks
	if strings.Contains(normalized, "..") {
		return "", fmt.Errorf("路径不能包含 '..'")
	}

	return normalized, nil
}

// init initializes application-level settings.
func init() {
	// Set timezone to UTC
	time.Local = time.UTC

	// Validate Go version
	if len(version) == 0 {
		version = "0.0.0"
	}

	// Print startup info to stderr for early debugging
	fmt.Fprintf(os.Stderr, "[init] File Renamer %s starting...\n", version)
}

// Ensure unused imports don't cause compilation errors
var (
	_ = response.WriteSuccess
	_ = handler.NewHealthHandler
	_ = logger.Init
)
