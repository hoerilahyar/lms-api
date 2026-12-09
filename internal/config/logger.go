package config

type LoggerConfig struct {
	Dir          string
	FilePrefix   string
	Level        string
	RotationHour int
	MaxAgeDays   int
	Timezone     string
}

func loadLoggerConfig() LoggerConfig {
	return LoggerConfig{
		Dir:          getEnv("LOG_DIR", "logs"),
		FilePrefix:   getEnv("LOG_FILE_PREFIX", "app"),
		Level:        getEnv("LOG_LEVEL", "debug"),
		RotationHour: getEnvInt("LOG_ROTATION_HOURS", 24),
		MaxAgeDays:   getEnvInt("LOG_MAX_AGE_DAYS", 30),
		Timezone:     getEnv("LOG_TIMEZONE", "Asia/Jakarta"),
	}
}
