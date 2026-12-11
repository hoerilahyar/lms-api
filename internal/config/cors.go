package config

type CORSConfig struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	AllowCredentials bool
}

func loadCORSConfig() CORSConfig {
	return CORSConfig{
		AllowedOrigins: getEnvSlice("CORS_ALLOWED_ORIGINS", []string{
			"http://localhost:3000",
		}),
		AllowedMethods: getEnvSlice("CORS_ALLOWED_METHODS", []string{
			"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS",
		}),
		AllowedHeaders: getEnvSlice("CORS_ALLOWED_HEADERS", []string{
			"Authorization", "Content-Type", "X-Request-ID", "Idempotency-Key",
		}),
		AllowCredentials: getEnvBool("CORS_ALLOW_CREDENTIALS", true),
	}
}
