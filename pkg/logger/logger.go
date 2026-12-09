package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
)

var Log = slog.Default()

var logWriter *rotatelogs.RotateLogs

type Config struct {
	Dir          string
	FilePrefix   string
	Level        string
	RotationHour int
	MaxAgeDays   int
	Timezone     string
}

func InitLogger(env string) error {
	cfg := Config{
		Dir:          getEnv("LOG_DIR", "logs"),
		FilePrefix:   getEnv("LOG_FILE_PREFIX", "app"),
		Level:        getEnv("LOG_LEVEL", ""),
		RotationHour: getEnvInt("LOG_ROTATION_HOURS", 24),
		MaxAgeDays:   getEnvInt("LOG_MAX_AGE_DAYS", 30),
		Timezone:     getEnv("LOG_TIMEZONE", "Asia/Jakarta"),
	}

	// Set default log level based on environment
	if cfg.Level == "" {
		if strings.EqualFold(env, "production") {
			cfg.Level = "info"
		} else {
			cfg.Level = "debug"
		}
	}

	return InitLoggerWithConfig(cfg)
}

func InitLoggerWithConfig(cfg Config) error {
	// Validate configuration
	if cfg.Dir == "" {
		return fmt.Errorf("LOG_DIR cannot be empty")
	}

	if cfg.FilePrefix == "" {
		return fmt.Errorf("LOG_FILE_PREFIX cannot be empty")
	}

	if cfg.RotationHour <= 0 {
		return fmt.Errorf("LOG_ROTATION_HOURS must be greater than 0")
	}

	if cfg.MaxAgeDays <= 0 {
		return fmt.Errorf("LOG_MAX_AGE_DAYS must be greater than 0")
	}

	// Parse timezone
	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		return fmt.Errorf("invalid timezone: %w", err)
	}

	// Create log directory
	if err := os.MkdirAll(cfg.Dir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory: %w", err)
	}

	// Configure log level
	level := parseLogLevel(cfg.Level)

	// Configure file rotation
	pattern := filepath.Join(
		cfg.Dir,
		cfg.FilePrefix+"-%Y-%m-%d.log",
	)

	fileWriter, err := rotatelogs.New(
		pattern,
		rotatelogs.WithRotationTime(
			time.Duration(cfg.RotationHour)*time.Hour,
		),
		rotatelogs.WithMaxAge(
			time.Duration(cfg.MaxAgeDays)*24*time.Hour,
		),
		rotatelogs.WithLocation(loc),
	)
	if err != nil {
		return fmt.Errorf("failed to initialize log rotation: %w", err)
	}

	// Output to stdout and file
	multiWriter := io.MultiWriter(
		os.Stdout,
		fileWriter,
	)

	// Configure JSON handler
	handler := slog.NewJSONHandler(multiWriter, &slog.HandlerOptions{
		Level:     level,
		AddSource: true,
	})

	Log = slog.New(handler)

	// Set default logger
	slog.SetDefault(Log)

	logWriter = fileWriter

	return nil
}

func parseLogLevel(value string) slog.Level {
	switch strings.ToLower(value) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	return value
}

func getEnvInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	result, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return result
}

// CloseLogger closes the current log writer.
func CloseLogger() error {
	if logWriter == nil {
		return nil
	}

	err := logWriter.Close()
	logWriter = nil

	return err
}
