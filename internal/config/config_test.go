package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadUsesDefaults(t *testing.T) {
	clearConfigurationEnvironment(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if cfg.Environment != defaultEnvironment {
		t.Errorf(
			"Environment = %q, want %q",
			cfg.Environment,
			defaultEnvironment,
		)
	}

	if cfg.Log.Level != defaultLogLevel {
		t.Errorf(
			"Log.Level = %q, want %q",
			cfg.Log.Level,
			defaultLogLevel,
		)
	}

	if cfg.Log.Format != defaultLogFormat {
		t.Errorf(
			"Log.Format = %q, want %q",
			cfg.Log.Format,
			defaultLogFormat,
		)
	}

	if cfg.Server.Port != defaultHTTPPort {
		t.Errorf(
			"Server.Port = %d, want %d",
			cfg.Server.Port,
			defaultHTTPPort,
		)
	}

	if cfg.Server.ShutdownTimeout != defaultShutdownTimeout {
		t.Errorf(
			"Server.ShutdownTimeout = %s, want %s",
			cfg.Server.ShutdownTimeout,
			defaultShutdownTimeout,
		)
	}

	if cfg.Temporal.Address != defaultTemporalAddress {
		t.Errorf(
			"Temporal.Address = %q, want %q",
			cfg.Temporal.Address,
			defaultTemporalAddress,
		)
	}
}

func TestLoadReadsEnvironmentVariables(t *testing.T) {
	clearConfigurationEnvironment(t)

	t.Setenv("APP_ENV", "test")
	t.Setenv("HTTP_PORT", "9090")
	t.Setenv("SHUTDOWN_TIMEOUT", "25s")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("DB_HOST", "postgres")
	t.Setenv("DB_PORT", "6432")
	t.Setenv("DB_NAME", "platform")
	t.Setenv("DB_USER", "platform-user")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("DB_SSL_MODE", "require")
	t.Setenv("TEMPORAL_ADDRESS", "temporal:7233")
	t.Setenv("TEMPORAL_NAMESPACE", "platform")
	t.Setenv("TEMPORAL_TASK_QUEUE", "platform-jobs")
	t.Setenv("SERVICE_NAME", "test-api")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("LOG_FORMAT", "text")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if cfg.ServiceName != "test-api" {
		t.Errorf(
			"ServiceName = %q, want %q",
			cfg.ServiceName,
			"test-api",
		)
	}

	if cfg.Environment != "test" {
		t.Errorf("Environment = %q, want %q", cfg.Environment, "test")
	}

	if cfg.Server.Port != 9090 {
		t.Errorf("Server.Port = %d, want %d", cfg.Server.Port, 9090)
	}

	if cfg.Server.ShutdownTimeout != 25*time.Second {
		t.Errorf(
			"Server.ShutdownTimeout = %s, want %s",
			cfg.Server.ShutdownTimeout,
			25*time.Second,
		)
	}

	if cfg.Log.Level != "debug" {
		t.Errorf("Log.Level = %q, want %q", cfg.Log.Level, "debug")
	}

	if cfg.Log.Format != "text" {
		t.Errorf(
			"Log.Format = %q, want %q",
			cfg.Log.Format,
			"text",
		)
	}

	if cfg.Database.Host != "postgres" {
		t.Errorf("Database.Host = %q, want %q", cfg.Database.Host, "postgres")
	}

	if cfg.Temporal.TaskQueue != "platform-jobs" {
		t.Errorf(
			"Temporal.TaskQueue = %q, want %q",
			cfg.Temporal.TaskQueue,
			"platform-jobs",
		)
	}
}

func TestValidateRejectsInvalidPort(t *testing.T) {
	cfg := validConfig()
	cfg.Server.Port = 70000

	err := cfg.Validate()
	if err == nil {
		t.Fatal("Validate() returned nil, want an error")
	}

	if !strings.Contains(err.Error(), "HTTP_PORT") {
		t.Errorf("error = %q, want HTTP_PORT validation error", err)
	}
}

func TestValidateRejectsInvalidLogLevel(t *testing.T) {
	cfg := validConfig()
	cfg.Log.Level = "verbose"

	err := cfg.Validate()
	if err == nil {
		t.Fatal("Validate() returned nil, want an error")
	}

	if !strings.Contains(err.Error(), "LOG_LEVEL") {
		t.Errorf("error = %q, want LOG_LEVEL validation error", err)
	}
}

func TestServerAddress(t *testing.T) {
	cfg := ServerConfig{Port: 8080}

	if got, want := cfg.Address(), ":8080"; got != want {
		t.Errorf("Address() = %q, want %q", got, want)
	}
}

func TestDatabaseDSN(t *testing.T) {
	cfg := DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		Name:     "aicloud",
		User:     "user",
		Password: "password",
		SSLMode:  "disable",
	}

	got := cfg.DSN()

	expectedParts := []string{
		"host=localhost",
		"port=5432",
		"dbname=aicloud",
		"user=user",
		"password=password",
		"sslmode=disable",
	}

	for _, expected := range expectedParts {
		if !strings.Contains(got, expected) {
			t.Errorf("DSN() = %q, missing %q", got, expected)
		}
	}
}

func TestValidateRejectsInvalidLogFormat(t *testing.T) {
	cfg := validConfig()
	cfg.Log.Format = "xml"

	err := cfg.Validate()
	if err == nil {
		t.Fatal("Validate() returned nil, want an error")
	}

	if !strings.Contains(err.Error(), "LOG_FORMAT") {
		t.Errorf(
			"error = %q, want LOG_FORMAT validation error",
			err,
		)
	}
}

func clearConfigurationEnvironment(t *testing.T) {
	t.Helper()

	keys := []string{
		"SERVICE_NAME",
		"APP_ENV",
		"HTTP_PORT",
		"SHUTDOWN_TIMEOUT",
		"LOG_LEVEL",
		"LOG_FORMAT",
		"DB_HOST",
		"DB_PORT",
		"DB_NAME",
		"DB_USER",
		"DB_PASSWORD",
		"DB_SSL_MODE",
		"TEMPORAL_ADDRESS",
		"TEMPORAL_NAMESPACE",
		"TEMPORAL_TASK_QUEUE",
	}

	for _, key := range keys {
		t.Setenv(key, "")
	}
}

func validConfig() Config {
	return Config{
		ServiceName: "test-service",
		Environment: "test",
		Server: ServerConfig{
			Port:            8080,
			ShutdownTimeout: 10 * time.Second,
		},
		Log: LogConfig{
			Level:  "info",
			Format: "json",
		},
		Database: DatabaseConfig{
			Host:    "localhost",
			Port:    5432,
			Name:    "aicloud",
			User:    "aicloud",
			SSLMode: "disable",
		},
		Temporal: TemporalConfig{
			Address:   "localhost:7233",
			Namespace: "default",
			TaskQueue: "ai-cloud-jobs",
		},
	}
}
