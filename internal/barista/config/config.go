package config

import (
	"fmt"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	App      `yaml:"app"`
	Log      `yaml:"logger"`
	RabbitMQ `yaml:"rabbit_mq"`
}

type App struct {
	Name    string `env-required:"true" yaml:"name"    env:"APP_NAME"`
	Version string `env-required:"true" yaml:"version" env:"APP_VERSION"`
}

type Log struct {
	Level string `env-required:"true" yaml:"log_level" env:"LOG_LEVEL"`
}

type RabbitMQ struct {
	URL string `env-required:"true" yaml:"url" env:"RABBITMQ_URL"`
}

func NewConfig() (*Config, error) {
	cfg := &Config{}

	// This also reads env variables and overrides the values in the config file.
	err := cleanenv.ReadConfig("./internal/barista/config/config.yml", cfg)
	if err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}

	return cfg, nil
}
