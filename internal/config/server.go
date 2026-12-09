package config

type ServerConfig struct {
	Host         string
	Port         string
	ReadTimeout  int
	WriteTimeout int
}

func loadServerConfig() ServerConfig {
	return ServerConfig{
		Host:         getEnv("APP_HOST", "0.0.0.0"),
		Port:         getEnv("APP_PORT", "8080"),
		ReadTimeout:  getEnvInt("SERVER_READ_TIMEOUT", 30),
		WriteTimeout: getEnvInt("SERVER_WRITE_TIMEOUT", 30),
	}
}
