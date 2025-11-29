package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Database       DatabaseConfig
	Cache          CacheConfig
	JWT            JWTConfig
	App            AppConfig
	WebSocket      WebSocketConfig
	ContextTimeout time.Duration
}

type DatabaseConfig struct {
	URL string
}

type CacheConfig struct {
	URL string
}

type JWTConfig struct {
	SecretKey string
}

type AppConfig struct {
	Port        string
	LoggerLevel string
}

type WebSocketConfig struct {
	ReadBufferSize  int
	WriteBufferSize int
	MaxMessageSize  int64
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using environment variables")
	}

	contextTimeout, err := strconv.Atoi(getEnv("CONTEXT_TIMEOUT", "10"))
	if err != nil {
		contextTimeout = 10
	}

	wsReadBuffer, _ := strconv.Atoi(getEnv("WS_READ_BUFFER_SIZE", "1024"))
	wsWriteBuffer, _ := strconv.Atoi(getEnv("WS_WRITE_BUFFER_SIZE", "1024"))
	wsMaxMessage, _ := strconv.ParseInt(getEnv("WS_MAX_MESSAGE_SIZE", "4096"), 10, 64)

	return &Config{
		Database: DatabaseConfig{
			URL: getEnv("DATABASE_URL", ""),
		},
		Cache: CacheConfig{
			URL: getEnv("CACHE_URL", ""),
		},
		JWT: JWTConfig{
			SecretKey: getEnv("JWT_SECRET_KEY", ""),
		},
		App: AppConfig{
			Port:        getEnv("PORT", "8080"),
			LoggerLevel: getEnv("LOGGER_LEVEL", "info"),
		},
		WebSocket: WebSocketConfig{
			ReadBufferSize:  wsReadBuffer,
			WriteBufferSize: wsWriteBuffer,
			MaxMessageSize:  wsMaxMessage,
		},
		ContextTimeout: time.Duration(contextTimeout) * time.Second,
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
