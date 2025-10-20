package logging

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestInitLogging(t *testing.T) {
	tests := []struct {
		name     string
		logLevel string
		expected slog.Level
	}{
		{"debug Level Test", "debug", LevelDebug},
		{"Info Level Test", "info", LevelInfo},
		{"Warn Level Test", "warn", LevelWarn},
		{"Error Level Test", "error", LevelError},
		{"default", "boomer", LevelInfo},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			InitLogging(tt.logLevel, nil)
			if defaultLogger == nil {
				t.Fatalf("%s defaultlogger not set after InitLogging", tt.name)
			}
			handler := defaultLogger.Handler()
			handlerValue := reflect.ValueOf(handler).Elem()
			fmt.Printf("The handler extracted is : %v\n", handlerValue)
			commonHandlerField := handlerValue.Field(0)
			commonHandlerValue := commonHandlerField.Elem()
			fmt.Printf("The commonHandlerField extracted is : %v\n", commonHandlerField)

			optsField := commonHandlerValue.FieldByName("opts")
			fmt.Printf("The opts extracted is : %v\n", optsField)

			levelField := optsField.FieldByName("Level")
			fmt.Printf("The levelField is : [%v] and second value is :[%s]\n", levelField, optsField.Field(1))
			levelStr := fmt.Sprintf("%v", levelField)
			levelInt, err := strconv.Atoi(levelStr)
			if err != nil {
				t.Fatalf("failed to parse level, %v", err)
			}
			level := slog.Level(levelInt)
			fmt.Printf("The  level is : %v", level)

			if level != tt.expected {
				t.Fatalf("expected[%s] got[%s] Log level does not match.", tt.expected, level)
			}
			fmt.Printf("The value of the logger is :: %p, %v", defaultLogger, defaultLogger.Handler())
		})
	}
}

func TestLogLevels(t *testing.T) {
	tests := []struct {
		level        string
		expected     string
		writerStream *bytes.Buffer
		method       func(string, ...interface{})
	}{
		{"Debug", "DEBUG", &bytes.Buffer{}, Debug},
		{"Info", "INFO", &bytes.Buffer{}, Info},
		{"Warn", "WARN", &bytes.Buffer{}, Warn},
		{"Error", "ERROR", &bytes.Buffer{}, Error},
		{"BOOM", "INFO", &bytes.Buffer{}, Info},
	}
	for _, tt := range tests {
		t.Run(tt.level, func(t *testing.T) {
			InitLogging(tt.level, tt.writerStream)
			tt.method(fmt.Sprintf("Testing %s level", tt.level))

			output := tt.writerStream.String()
			if !strings.Contains(output, "Testing") {
				t.Errorf("expeceted 'Testing...' got :%s", output)
			}
			var logEntry map[string]interface{}
			json.Unmarshal([]byte(output), &logEntry)
			level, ok := logEntry["level"]
			if !ok {
				t.Errorf("Missing log level while logging, %v\n", logEntry)
			}
			if level != tt.expected {
				t.Errorf("Invalid log level while logging, %s, expected :%s\n", level, tt.expected)
			}
			fmt.Printf("The log entry extracted is : %s \n", logEntry)
		})
	}
}

// func TestInfo(t *testing.T) {
// 	var buf bytes.Buffer
// 	InitLogging("iNFO", &buf)
// 	defaultLogger.Info("Hey There  lets see whats this", "UserId", "ADP001", "Name", "Arun")
// 	output := buf.String()
// 	// [{"time":"2025-10-20T18:07:28.108767524+05:30","level":"INFO","msg":"Hey There  lets see whats this","UserId":"ADP001","Name":"Arun"}
// 	fmt.Printf("The output string is :: [%v]\n", output)
// 	if !strings.Contains(output, "Hey There") {
// 		t.Errorf("expeceted 'Hey There...' got :%s", output)
// 	}
// 	var logEntry map[string]interface{}
// 	json.Unmarshal([]byte(output), &logEntry)
// 	level, ok := logEntry["level"]
// 	if !ok {
// 		t.Errorf("Missing log level while logging, %v", logEntry)
// 	}
// 	if level != "INFO" {
// 		t.Errorf("Invalid log level while logging, %s", level)
// 	}
// 	fmt.Printf("The log entry extracted is : %s \n", logEntry)
// }

func TestPanics(t *testing.T) {
	tests := []struct {
		name   string
		method func(string, ...interface{})
	}{
		{"Debug testing", Debug},
		{"Info testing", Info},
		{"Warn testing", Warn},
		{"Error testing", Error},
	}

	for _, tt := range tests {
		defaultLogger = nil
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r == nil {
					t.Errorf("expected panic, but none occurred")

				}
			}()
			tt.method("Panicing Test case")
		})

	}
}
