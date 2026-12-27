package core_postgres_pgx_pool

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Host     string        `envconfig:"POSTGRES_HOST"     required:"true"`
	Port     string        `envconfig:"POSTGRES_PORT"     required:"true"`
	User     string        `envconfig:"POSTGRES_USER"     required:"true"`
	Password string        `envconfig:"POSTGRES_PASSWORD" required:"true"`
	Database string        `envconfig:"POSTGRES_DB"       required:"true"`
	Timeout  time.Duration `envconfig:"POSTGRES_TIMEOUT"  required:"true"`
}

func NewConfig() (Config, error) {
	var config Config

	if err := envconfig.Process("", &config); err != nil {
		return Config{}, fmt.Errorf("process env config Postgres: %w", err)
	}

	return config, nil
}

func MustNewConfig() Config {
	cfg, err := NewConfig()

	if err != nil {
		panic(fmt.Errorf("get new Postgres connection pool config: %w", err))
	}

	return cfg
}
