package config

type AppConfig struct {
	Name    string
	Env     string
	Version string
}

func loadAppConfig() AppConfig {
	return AppConfig{
		Name:    getEnv("APP_NAME", "lms-api"),
		Env:     getEnv("APP_ENV", "development"),
		Version: getEnv("APP_VERSION", "1.0.0"),
	}
}
