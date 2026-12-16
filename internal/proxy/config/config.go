package config

import (
	"fmt"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	App           `yaml:"app"`
	HTTP          `yaml:"http"`
	Log           `yaml:"logger"`
	ProductClient ProductClient `yaml:"product_client"`
	CounterClient CounterClient `yaml:"counter_client"`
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

type ProductClient struct {
	URL string `env-required:"true" yaml:"url" env:"PRODUCT_CLIENT_URL"`
}

type CounterClient struct {
	URL string `env-required:"true" yaml:"url" env:"COUNTER_CLIENT_URL"`
}

func NewConfig() (*Config, error) {
	cfg := &Config{}

	// Reads env variables and overrides values from the config file.
	err := cleanenv.ReadConfig("./internal/proxy/config/config.yml", cfg)
	if err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}

	return cfg, nil
}
