package config

import (
	"strings"

	"github.com/natserract/mini-evv-logger/pkg/config"
	"github.com/natserract/mini-evv-logger/pkg/environment"
)

type Config struct {
	ServiceName string     `env:"SERVICE_NAME"`
	ServiceHost string     `env:"SERVICE_HOST"`
	ServicePort int        `env:"SERVICE_PORT"`
	RedisURL    string     `env:"REDIS_URL"`
	AppOptions  AppOptions `mapstructure:"appOptions"`
	SentryDsn   string     `env:"SENTRY_DSN"`
}

func NewConfig(env environment.Environment) (*Config, error) {
	cfg, err := config.BindConfig[*Config](env)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

func MustNewConfig(env environment.Environment) *Config {
	cfg, err := NewConfig(env)
	if err != nil {
		panic(err)
	}

	return cfg
}

type AppOptions struct {
	ServiceName string `mapstructure:"serviceName" env:"SERVICE_NAME"`
}

func (cfg *AppOptions) GetMicroserviceNameUpper() string {
	return strings.ToUpper(cfg.ServiceName)
}

func (cfg *AppOptions) GetMicroserviceName() string {
	return cfg.ServiceName
}
