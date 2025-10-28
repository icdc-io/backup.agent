package config

import (
	"os"
	"time"
)

type Config struct {
	Ovirt    OvirtConfig
	RabbitMQ RabbitMQConfig
	Server   ServerConfig
}

type OvirtConfig struct {
	Endpoint string
	Username string
	Password string
	Timeout  time.Duration
}

type RabbitMQConfig struct {
	Host     string
	Port     string
	Username string
	Password string
}

type ServerConfig struct {
	Hostname string
}

func Load() (*Config, error) {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	return &Config{
		Ovirt: OvirtConfig{
			Endpoint: getEnv("OVIRT_ENDPOINT", ""),
			Username: getEnv("OVIRT_USERNAME", ""),
			Password: getEnv("OVIRT_PASSWORD", ""),
			Timeout:  getDurationEnv("OVIRT_TIMEOUT", 3*time.Minute),
		},
		RabbitMQ: RabbitMQConfig{
			Host:     getEnv("RABBITMQ_HOST", "localhost"),
			Port:     getEnv("RABBITMQ_PORT", "5672"),
			Username: getEnv("RABBITMQ_USERNAME", "guest"),
			Password: getEnv("RABBITMQ_PASSWORD", "guest"),
		},
		Server: ServerConfig{
			Hostname: hostname,
		},
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
