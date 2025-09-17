package config

import (
	"strings"

	"github.com/natserract/mini-evv-logger/pkg/config"
	"github.com/natserract/mini-evv-logger/pkg/environment"
)

type Config struct {
	ServiceName                     string     `env:"SERVICE_NAME"`
	ServiceHost                     string     `env:"SERVICE_HOST"`
	ServicePort                     int        `env:"SERVICE_PORT"`
	DBUsername                      string     `env:"POSTGRES_USER"`
	DBPassword                      string     `env:"POSTGRES_PASSWORD"`
	DBHost                          string     `env:"POSTGRES_HOST"`
	DBPort                          int        `env:"POSTGRES_PORT"`
	DBName                          string     `env:"POSTGRES_DB"`
	AppOptions                      AppOptions `mapstructure:"appOptions"`
	SentryDsn                       string     `env:"SENTRY_DSN"`
	JWTSecret                       string     `env:"JWT_SECRET"`
	ChannexAPIBaseURL               string     `env:"CHANNEX_API_BASE_URL"`
	ChannexAPIKey                   string     `env:"CHANNEX_API_KEY"`
	ResendAPIKey                    string     `env:"RESEND_API_KEY"`
	MidtransServerKey               string     `env:"MIDTRANS_SERVER_KEY"`
	MidtransClientKey               string     `env:"MIDTRANS_CLIENT_KEY"`
	MidtransMode                    string     `env:"MIDTRANS_MODE"`
	RedisURL                        string     `env:"REDIS_URL"`
	MinIOAccessKey                  string     `env:"MINIO_ACCESS_KEY"`
	MinIOSecretKey                  string     `env:"MINIO_SECRET_KEY"`
	MinIOBucket                     string     `env:"MINIO_BUCKET"`
	MinIOEnableSSL                  bool       `env:"MINIO_ENABLE_SSL"`
	MinIOEndpoint                   string     `env:"MINIO_ENDPOINT"`
	XenditSecretKey                 string     `env:"XENDIT_SECRET_API_KEY"`
	XenditCallbackVerificationToken string     `env:"XENDIT_CALLBACK_VERIFICATION_TOKEN"`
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
