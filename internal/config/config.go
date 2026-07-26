package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultServiceName     = "ai-cloud-platform"
	defaultEnvironment     = "local"
	defaultHTTPPort        = 8080
	defaultShutdownTimeout = 10 * time.Second

	defaultLogLevel  = "info"
	defaultLogFormat = "json"

	defaultDatabaseHost     = "localhost"
	defaultDatabasePort     = 5432
	defaultDatabaseName     = "aicloud"
	defaultDatabaseUser     = "aicloud"
	defaultDatabasePassword = "aicloud"
	defaultDatabaseSSLMode  = "disable"

	defaultTemporalAddress   = "localhost:7233"
	defaultTemporalNamespace = "default"
	defaultTemporalTaskQueue = "ai-cloud-jobs"
)

type Config struct {
	ServiceName string
	Environment string
	Server      ServerConfig
	Log         LogConfig
	Database    DatabaseConfig
	Temporal    TemporalConfig
}

type ServerConfig struct {
	Port            int
	ShutdownTimeout time.Duration
}

type LogConfig struct {
	Level  string
	Format string
}

type DatabaseConfig struct {
	Host     string
	Name     string
	Port     int
	User     string
	Password string
	SSLMode  string
}

type TemporalConfig struct {
	Address   string
	Namespace string
	TaskQueue string
}

func Load() (Config, error) {
	cfg := Config{
		ServiceName: getEnv("SERVICE_NAME", defaultServiceName),
		Environment: getEnv("APP_ENV", defaultEnvironment),
		Server: ServerConfig{
			Port:            getEnvInt("HTTP_PORT", defaultHTTPPort),
			ShutdownTimeout: getEnvDuration("SHUTDOWN_TIMEOUT", defaultShutdownTimeout),
		},
		Log: LogConfig{
			Level:  strings.ToLower(getEnv("LOG_LEVEL", defaultLogLevel)),
			Format: strings.ToLower(getEnv("LOG_FORMAT", defaultLogFormat)),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", defaultDatabaseHost),
			Port:     getEnvInt("DB_PORT", defaultDatabasePort),
			Name:     getEnv("DB_NAME", defaultDatabaseName),
			User:     getEnv("DB_USER", defaultDatabaseUser),
			Password: getEnv("DB_PASSWORD", defaultDatabasePassword),
			SSLMode:  getEnv("DB_SSL_MODE", defaultDatabaseSSLMode),
		},
		Temporal: TemporalConfig{
			Address:   getEnv("TEMPORAL_ADDRESS", defaultTemporalAddress),
			Namespace: getEnv("TEMPORAL_NAMESPACE", defaultTemporalNamespace),
			TaskQueue: getEnv("TEMPORAL_TASK_QUEUE", defaultTemporalTaskQueue),
		},
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) Validate() error {
	var validationErrors []error

	if strings.TrimSpace(c.ServiceName) == "" {
		validationErrors = append(validationErrors, errors.New("SERVICE_NAME cannot be empty"))
	}
	if strings.TrimSpace(c.Environment) == "" {
		validationErrors = append(validationErrors, errors.New("APP_ENV cannot be empty"))
	}

	if c.Server.Port < 1 || c.Server.Port > 65535 {
		validationErrors = append(
			validationErrors,
			fmt.Errorf("HTTP_PORT must be between 1 and 65535: %d", c.Server.Port),
		)
	}

	if c.Server.ShutdownTimeout <= 0 {
		validationErrors = append(
			validationErrors,
			errors.New("SHUTDOWN_TIMEOUT must be greater than zero"),
		)
	}

	validLogLevels := map[string]struct{}{
		"debug": {},
		"info":  {},
		"warn":  {},
		"error": {},
	}

	if _, ok := validLogLevels[c.Log.Level]; !ok {
		validationErrors = append(
			validationErrors,
			fmt.Errorf("unsupported LOG_LEVEL: %q", c.Log.Level),
		)
	}

	validLogFormats := map[string]struct{}{
		"text": {},
		"json": {},
	}

	if _, ok := validLogFormats[c.Log.Format]; !ok {
		validationErrors = append(validationErrors, fmt.Errorf("unsupported LOG_FORMAT: %q", c.Log.Format))
	}

	if strings.TrimSpace(c.Database.Host) == "" {
		validationErrors = append(validationErrors, errors.New("DB_HOST cannot be empty"))
	}

	if c.Database.Port < 1 || c.Database.Port > 65535 {
		validationErrors = append(
			validationErrors,
			fmt.Errorf("DB_PORT must be between 1 and 65535: %d", c.Database.Port),
		)
	}

	if strings.TrimSpace(c.Database.Name) == "" {
		validationErrors = append(validationErrors, errors.New("DB_NAME cannot be empty"))
	}

	if strings.TrimSpace(c.Database.User) == "" {
		validationErrors = append(validationErrors, errors.New("DB_USER cannot be empty"))
	}

	if strings.TrimSpace(c.Temporal.Address) == "" {
		validationErrors = append(
			validationErrors,
			errors.New("TEMPORAL_ADDRESS cannot be empty"),
		)
	}

	if strings.TrimSpace(c.Temporal.Namespace) == "" {
		validationErrors = append(
			validationErrors,
			errors.New("TEMPORAL_NAMESPACE cannot be empty"),
		)
	}

	if strings.TrimSpace(c.Temporal.TaskQueue) == "" {
		validationErrors = append(
			validationErrors,
			errors.New("TEMPORAL_TASK_QUEUE cannot be empty"),
		)
	}

	return errors.Join(validationErrors...)
}

func (c ServerConfig) Address() string {
	return fmt.Sprintf(":%d", c.Port)
}

func (c DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d dbname=%s user=%s password=%s sslmode=%s",
		c.Host,
		c.Port,
		c.Name,
		c.User,
		c.Password,
		c.SSLMode,
	)
}

func getEnv(key, fallback string) string {
	value, exist := os.LookupEnv(key)
	if !exist {
		return fallback
	}
	return strings.TrimSpace(value)
}

func getEnvInt(key string, fallback int) int {
	value, exists := os.LookupEnv(key)
	if !exists || strings.TrimSpace(value) == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	value, exists := os.LookupEnv(key)
	if !exists || strings.TrimSpace(value) == "" {
		return fallback
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}

	return parsed
}
