package config

import (
	"errors"
	"os"
	"time"

	"go.yaml.in/yaml/v3"
)

type (
	Config struct {
		HTTP     HTTP
		Auth     Auth
		Database Database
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
	Database struct {
		DSN string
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
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		return nil, errors.New("DB_DSN is required")
	}
	cfg.Database.DSN = dsn
	return &cfg, nil
}
