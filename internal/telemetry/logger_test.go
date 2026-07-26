package telemetry

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestNewLoggerCreatesJSONLogger(t *testing.T) {
	var output bytes.Buffer

	logger, err := NewLogger(LoggerConfig{
		ServiceName: "test-api",
		Environment: "test",
		Level:       "info",
		Format:      "json",
		Output:      &output,
	})
	if err != nil {
		t.Fatalf("NewLogger() returned error: %v", err)
	}

	logger.Info(
		"application started",
		slog.String("address", ":8080"),
	)

	var entry map[string]any

	if err := json.Unmarshal(output.Bytes(), &entry); err != nil {
		t.Fatalf("failed to decode JSON log: %v", err)
	}

	if got := entry["message"]; got != "application started" {
		t.Errorf(
			"message = %v, want %q",
			got,
			"application started",
		)
	}

	if got := entry["service"]; got != "test-api" {
		t.Errorf("service = %v, want %q", got, "test-api")
	}

	if got := entry["environment"]; got != "test" {
		t.Errorf("environment = %v, want %q", got, "test")
	}

	if got := entry["address"]; got != ":8080" {
		t.Errorf("address = %v, want %q", got, ":8080")
	}
}

func TestNewLoggerFiltersDebugMessages(t *testing.T) {
	var output bytes.Buffer

	logger, err := NewLogger(LoggerConfig{
		ServiceName: "test-api",
		Environment: "test",
		Level:       "info",
		Format:      "json",
		Output:      &output,
	})
	if err != nil {
		t.Fatalf("NewLogger() returned error: %v", err)
	}

	logger.Debug("debug message")

	if output.Len() != 0 {
		t.Errorf(
			"debug log was written at info level: %q",
			output.String(),
		)
	}
}

func TestNewLoggerAllowsDebugMessages(t *testing.T) {
	var output bytes.Buffer

	logger, err := NewLogger(LoggerConfig{
		ServiceName: "test-api",
		Environment: "test",
		Level:       "debug",
		Format:      "text",
		Output:      &output,
	})
	if err != nil {
		t.Fatalf("NewLogger() returned error: %v", err)
	}

	logger.Debug("debug message")

	if !strings.Contains(output.String(), "debug message") {
		t.Errorf(
			"log output = %q, want debug message",
			output.String(),
		)
	}
}

func TestNewLoggerRejectsInvalidLevel(t *testing.T) {
	_, err := NewLogger(LoggerConfig{
		ServiceName: "test-api",
		Environment: "test",
		Level:       "verbose",
		Format:      "json",
	})

	if err == nil {
		t.Fatal("NewLogger() returned nil error")
	}
}

func TestNewLoggerRejectsInvalidFormat(t *testing.T) {
	_, err := NewLogger(LoggerConfig{
		ServiceName: "test-api",
		Environment: "test",
		Level:       "info",
		Format:      "xml",
	})

	if err == nil {
		t.Fatal("NewLogger() returned nil error")
	}
}
