package config

import (
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	DatabaseURL  string `yaml:"database_url"`
	HTTPAddr     string `yaml:"http_addr"`
	GRPCAddr     string `yaml:"grpc_addr"`
	KafkaAddr    string `yaml:"kafka_addr"`
	MenuGRPCAddr string `yaml:"menu_grpc_addr"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var cfg Config
	err = yaml.Unmarshal(data, &cfg)
	return &cfg, err
}
