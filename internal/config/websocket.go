package config

type WebSocketConfig struct {
	Enabled         bool
	ReadBufferSize  int
	WriteBufferSize int
	PingInterval    int
	PongTimeout     int
	WriteTimeout    int
	MaxMessageSize  int64
}

func loadWebSocketConfig() WebSocketConfig {
	return WebSocketConfig{
		Enabled:         getEnvBool("WS_ENABLED", false),
		ReadBufferSize:  getEnvInt("WS_READ_BUFFER_SIZE", 1024),
		WriteBufferSize: getEnvInt("WS_WRITE_BUFFER_SIZE", 1024),
		PingInterval:    getEnvInt("WS_PING_INTERVAL", 30),
		PongTimeout:     getEnvInt("WS_PONG_TIMEOUT", 60),
		WriteTimeout:    getEnvInt("WS_WRITE_TIMEOUT", 10),
		MaxMessageSize:  int64(getEnvInt("WS_MAX_MESSAGE_SIZE", 1048576)),
	}
}
