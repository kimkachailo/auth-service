package config

import (
	"os"
	"time"

	"go.yaml.in/yaml/v3"
)

type (
	Config struct {
		HTTP HTTP
		Auth Auth
	}
	HTTP struct {
		Addr string `yaml:"addr"`
	}
	Auth struct {
		TTL time.Duration `yaml:"ttl"`
	}
)

func Init() (*Config, error) {
	data, err := os.ReadFile("configs/main.yml")
	if err != nil {
		return nil, err
	}
	var cfg Config
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}
