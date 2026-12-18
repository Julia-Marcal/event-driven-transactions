package config

import (
	"os"
)

type AppConfig struct {
	Port        string
	RabbitMQURL string
}

func Load() AppConfig {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	url := os.Getenv("RABBITMQ_URL")
	if url == "" {
		url = "amqp://guest:guest@localhost:5672/"
	}
	return AppConfig{
		Port:        port,
		RabbitMQURL: url,
	}
}
