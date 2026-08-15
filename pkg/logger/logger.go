// Package logger provides a structured logging utility for the file renamer service.
package logger

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// LogLevel represents the severity level of a log message.
type LogLevel int

const (
	// LevelDebug is for development and debugging messages.
	LevelDebug LogLevel = iota
	// LevelInfo is for general operational messages.
	LevelInfo
	// LevelWarn is for warning messages that need attention.
	LevelWarn
	// LevelError is for error messages that need immediate attention.
	LevelError
	// LevelFatal is for critical errors that cause program termination.
	LevelFatal
)

// String returns the string representation of a log level.
func (l LogLevel) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	case LevelFatal:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// LogEntry represents a single log entry.
type LogEntry struct {
	Level       LogLevel               `json:"level"`
	Time        time.Time              `json:"time"`
	Message     string                 `json:"message"`
	Service     string                 `json:"service,omitempty"`
	RequestID   string                 `json:"request_id,omitempty"`
	UserID      string                 `json:"user_id,omitempty"`
	Error       string                 `json:"error,omitempty"`
	Fields      map[string]interface{} `json:"fields,omitempty"`
	Caller      string                 `json:"caller,omitempty"`
}

// Logger provides structured logging capabilities.
type Logger struct {
	mu       sync.Mutex
	output   io.Writer
	level    LogLevel
	service  string
	entries  []LogEntry
	maxEntries int
}

var (
	defaultLogger     *Logger
	defaultLoggerOnce sync.Once
)

// Init initializes the global logger with the given parameters.
func Init(service string, level LogLevel) *Logger {
	logger := NewLogger(os.Stdout, level, service)
	SetDefaultLogger(logger)
	return logger
}

// NewLogger creates a new Logger instance.
func NewLogger(output io.Writer, level LogLevel, service string) *Logger {
	return &Logger{
		output:     output,
		level:      level,
		service:    service,
		entries:    make([]LogEntry, 0),
		maxEntries: 10000,
	}
}

// SetDefaultLogger sets the global default logger.
func SetDefaultLogger(l *Logger) {
	defaultLoggerOnce = sync.Once{}
	defaultLogger = l
}

// Default returns the global default logger.
func Default() *Logger {
	if defaultLogger == nil {
		return NewLogger(os.Stdout, LevelInfo, "default")
	}
	return defaultLogger
}

// SetLevel changes the minimum log level.
func (l *Logger) SetLevel(level LogLevel) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = level
}

// GetLevel returns the current log level.
func (l *Logger) GetLevel() LogLevel {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.level
}

// log writes a log entry if the level is sufficient.
func (l *Logger) log(level LogLevel, message string, caller string, fields map[string]interface{}) {
	if level < l.level {
		return
	}

	entry := LogEntry{
		Level:   level,
		Time:    time.Now(),
		Message: message,
		Service: l.service,
		Fields:  fields,
		Caller:  caller,
	}

	l.mu.Lock()
	// Store entry for querying
	l.entries = append(l.entries, entry)
	if len(l.entries) > l.maxEntries {
		l.entries = l.entries[len(l.entries)-l.maxEntries:]
	}
	l.mu.Unlock()

	// Write to output
	data, err := json.Marshal(entry)
	if err != nil {
		fmt.Fprintf(l.output, "[%s] %s: %s\n", level.String(), time.Now().Format(time.RFC3339), message)
		return
	}
	fmt.Fprintf(l.output, "%s\n", string(data))
}

// Debug logs a debug message.
func (l *Logger) Debug(message string) {
	l.log(LevelDebug, message, "", nil)
}

// Info logs an info message.
func (l *Logger) Info(message string) {
	l.log(LevelInfo, message, "", nil)
}

// Warn logs a warning message.
func (l *Logger) Warn(message string) {
	l.log(LevelWarn, message, "", nil)
}

// Error logs an error message.
func (l *Logger) Error(message string) {
	l.log(LevelError, message, "", nil)
}

// Fatal logs a fatal message and exits.
func (l *Logger) Fatal(message string) {
	l.log(LevelFatal, message, "", nil)
	os.Exit(1)
}

// WithFields returns a new logger with additional fields.
func (l *Logger) WithFields(fields map[string]interface{}) *LoggerWithFields {
	return &LoggerWithFields{logger: l, fields: fields}
}

// Debugf logs a formatted debug message.
func (l *Logger) Debugf(format string, args ...interface{}) {
	l.log(LevelDebug, fmt.Sprintf(format, args...), "", nil)
}

// Infof logs a formatted info message.
func (l *Logger) Infof(format string, args ...interface{}) {
	l.log(LevelInfo, fmt.Sprintf(format, args...), "", nil)
}

// Warnf logs a formatted warning message.
func (l *Logger) Warnf(format string, args ...interface{}) {
	l.log(LevelWarn, fmt.Sprintf(format, args...), "", nil)
}

// Errorf logs a formatted error message.
func (l *Logger) Errorf(format string, args ...interface{}) {
	l.log(LevelError, fmt.Sprintf(format, args...), "", nil)
}

// GetEntries returns stored log entries (for querying).
func (l *Logger) GetEntries(limit int) []LogEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	if limit <= 0 || limit > len(l.entries) {
		limit = len(l.entries)
	}
	result := make([]LogEntry, limit)
	copy(result, l.entries[len(l.entries)-limit:])
	return result
}

// ClearEntries clears all stored log entries.
func (l *Logger) ClearEntries() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = make([]LogEntry, 0)
}

// LoggerWithFields wraps a logger with additional fields.
type LoggerWithFields struct {
	logger *Logger
	fields map[string]interface{}
}

// Debug logs a debug message with fields.
func (l *LoggerWithFields) Debug(message string) {
	l.logger.log(LevelDebug, message, "", l.fields)
}

// Info logs an info message with fields.
func (l *LoggerWithFields) Info(message string) {
	l.logger.log(LevelInfo, message, "", l.fields)
}

// Warn logs a warning message with fields.
func (l *LoggerWithFields) Warn(message string) {
	l.logger.log(LevelWarn, message, "", l.fields)
}

// Error logs an error message with fields.
func (l *LoggerWithFields) Error(message string) {
	l.logger.log(LevelError, message, "", l.fields)
}

// ErrorWithError logs an error message with an error object.
func (l *LoggerWithFields) ErrorWithError(message string, err error) {
	l.fields["error"] = err.Error()
	l.logger.log(LevelError, message, "", l.fields)
	delete(l.fields, "error")
}
