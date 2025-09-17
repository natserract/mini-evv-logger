package postgres

import (
	"github.com/natserract/mini-evv-logger/pkg/config"
	"github.com/natserract/mini-evv-logger/pkg/environment"
)

var optionName = "database"

type PostgresOptions struct {
	Host     string  `mapstructure:"host" env:"POSTGRES_HOST"`
	Port     int     `mapstructure:"port" env:"POSTGRES_PORT"`
	UserName string  `mapstructure:"user" env:"POSTGRES_USER"`
	Password string  `mapstructure:"password" env:"POSTGRES_PASSWORD"`
	Database string  `mapstructure:"dbName" env:"POSTGRES_DB"`
	SSLMode  *string `mapstructure:"sslMode" env:"POSTGRES_SSL_MODE"`
	// MaxOpenConnections is the maximum number of open connections to the database
	// `0` value means number of open connections is unlimited
	MaxOpenConnections int `mapstructure:"maxOpenConnections" env:"POSTGRES_MAX_OPEN_CONNECTIONS"`
	// MaxIdleConnections is the maximum number of connections in the idle connection pool
	// <0 value means no idle connections and 0 means default max idle connections
	MaxIdleConnections int `mapstructure:"maxIdleConnections" env:"POSTGRES_MAX_IDLE_CONNECTIONS"`
}

func provideConfig(environment environment.Environment) (*PostgresOptions, error) {
	return config.BindConfigKey[*PostgresOptions](optionName, environment)
}
