package config

import (
	"fmt"
	"os"
	"time"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	Database DatabaseConfig `yaml:"database"`
	GRPC     GRPCConfig     `yaml:"grpc"`
	Services ServicesConfig `yaml:"services"`
	Kafka    KafkaConfig    `yaml:"kafka"`
	Outbox   OutboxConfig   `yaml:"outbox"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	DBName   string `yaml:"name"`
	SSLMode  string `yaml:"ssl_mode"`
}

type OutboxConfig struct {
	Interval  time.Duration `yaml:"interval"`
	BatchSize uint64        `yaml:"batch_size"`
}

type KafkaConfig struct {
	Host          string `yaml:"host"`
	Port          int    `yaml:"port"`
	OrderTopic    string `yaml:"order_topic"`
	DeliveryTopic string `yaml:"delivery_topic"`
}
type GRPCConfig struct {
	Address string `yaml:"address"`
}

type ServicesConfig struct {
	Darkstore GRPCClientConfig `yaml:"darkstore"`
}

type GRPCClientConfig struct {
	Address string `yaml:"address"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal YAML: %w", err)
	}

	if config.Outbox.Interval <= 0 || config.Outbox.BatchSize == 0 {
		return nil, fmt.Errorf("некорректные настройки outbox")
	}

	return &config, nil
}
