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
		Addr              string        `yaml:"addr"`
		MaxHeaderKiB      int           `yaml:"maxHeaderKiB"`
		ReadHeaderTimeout time.Duration `yaml:"readHeaderTimeout"`
		ReadTimeout       time.Duration `yaml:"readTimeout"`
		WriteTimeout      time.Duration `yaml:"writeTimeout"`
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
