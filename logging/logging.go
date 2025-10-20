package logging

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

var defaultLogger *slog.Logger

const (
	LevelDebug = slog.LevelDebug
	LevelInfo  = slog.LevelInfo
	LevelWarn  = slog.LevelWarn
	LevelError = slog.LevelError
)

func Debug(msg string, args ...interface{}) {
	if defaultLogger == nil {
		panic("logger not initialized, call InitLogging first")
	}
	defaultLogger.Debug(msg, args...)
}

func Info(msg string, args ...interface{}) {
	if defaultLogger == nil {
		panic("logger not initialized, call InitLogging first")
	}
	defaultLogger.Info(msg, args...)
}

func Warn(msg string, args ...interface{}) {
	if defaultLogger == nil {
		panic("logger not initialized, call InitLogging first")
	}
	defaultLogger.Warn(msg, args...)
}

func Error(msg string, args ...interface{}) {
	if defaultLogger == nil {
		panic("logger not initialized, call InitLogging first")
	}
	defaultLogger.Error(msg, args...)
}

func InitLogging(logLevel string, logOutput io.Writer) {
	if logOutput == nil {
		logOutput = os.Stdout
	}
	lowerLogLevel := strings.ToLower(logLevel)
	var level slog.Level
	switch {
	case strings.Contains(lowerLogLevel, "debug"):
		level = LevelDebug

	case strings.Contains(lowerLogLevel, "info"):
		level = LevelInfo

	case strings.Contains(lowerLogLevel, "warn"):
		level = LevelWarn

	case strings.Contains(lowerLogLevel, "error"):
		level = LevelError
	default:
		level = LevelInfo
	}

	logOptions := &slog.HandlerOptions{
		Level: level,
	}

	jsonHandler := slog.NewJSONHandler(logOutput, logOptions)
	logger := slog.New(jsonHandler)
	defaultLogger = logger
}
