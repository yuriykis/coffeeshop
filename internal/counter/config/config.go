package config

import (
	"fmt"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	App           `yaml:"app"`
	HTTP          `yaml:"http"`
	Log           `yaml:"logger"`
	RabbitMQ      RabbitMQ      `yaml:"rabbit_mq"`
	ProductClient ProductClient `yaml:"product_client"`
	Postgres      Postgres      `yaml:"postgres"`
}

type App struct {
	Name    string `env-required:"true" yaml:"name"    env:"APP_NAME"`
	Version string `env-required:"true" yaml:"version" env:"APP_VERSION"`
}

type HTTP struct {
	Host string `env-required:"true" yaml:"host" env:"HTTP_HOST"`
	Port string `env-required:"true" yaml:"port" env:"HTTP_PORT"`
}

type Log struct {
	Level string `env-required:"true" yaml:"log_level" env:"LOG_LEVEL"`
}

type RabbitMQ struct {
	URL string `env-required:"true" yaml:"url" env:"RABBITMQ_URL"`
}

type ProductClient struct {
	URL string `env-required:"true" yaml:"url" env:"PRODUCT_CLIENT_URL"`
}

type Postgres struct {
	URL string `env-required:"true" yaml:"url" env:"POSTGRES_URL"`
}

func NewConfig() (*Config, error) {
	cfg := &Config{}

	// Reads env variables and overrides values from the config file.
	err := cleanenv.ReadConfig("./internal/counter/config/config.yml", cfg)
	if err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}

	return cfg, nil
}
