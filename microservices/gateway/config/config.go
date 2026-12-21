package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	HTTP     HTTPConfig     `yaml:"http"`
	Services ServicesConfig `yaml:"services"`
	Swagger  SwaggerConfig  `yaml:"swagger"`
}

type SwaggerConfig struct {
	Paths []string `yaml:"paths"`
}

type HTTPConfig struct {
	Address string `yaml:"address"`
}

type ServicesConfig struct {
	Dispatch  GRPCClientConfig `yaml:"dispatch"`
	Darkstore GRPCClientConfig `yaml:"darkstore"`
	Order     GRPCClientConfig `yaml:"order"`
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

	return &config, nil
}
