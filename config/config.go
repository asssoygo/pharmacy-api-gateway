package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort           string
	ProductServiceAddr string
	OrderServiceAddr   string
	PaymentServiceAddr string
	RedisAddr          string
}

func Load() *Config {
	_ = godotenv.Load()
	return &Config{
		HTTPPort:           getEnv("HTTP_PORT", "8080"),
		ProductServiceAddr: getEnv("PRODUCT_SERVICE_ADDR", "localhost:50051"),
		OrderServiceAddr:   getEnv("ORDER_SERVICE_ADDR", "localhost:50052"),
		PaymentServiceAddr: getEnv("PAYMENT_SERVICE_ADDR", "localhost:50053"),
		RedisAddr:          getEnv("REDIS_ADDR", "localhost:6379"),
	}
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
