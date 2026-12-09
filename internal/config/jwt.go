package config

type JWTConfig struct {
	Secret             string
	AccessTokenExpire  int
	RefreshTokenExpire int
}

func loadJWTConfig() JWTConfig {
	return JWTConfig{
		Secret:             getEnv("JWT_SECRET", ""),
		AccessTokenExpire:  getEnvInt("JWT_ACCESS_TOKEN_EXPIRE", 60),
		RefreshTokenExpire: getEnvInt("JWT_REFRESH_TOKEN_EXPIRE", 10080),
	}
}
