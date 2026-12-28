package core_http_server

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Addr            string        `envconfig:"HTTP_ADDR" required:"true"`
	ShutdownTimeout time.Duration `envconfig:"HTTP_SHUTDOWN_TIMEOUT" required:"true"`
}

func NewConfig() (Config, error) {
	var config Config

	if err := envconfig.Process("", &config); err != nil {
		return Config{}, fmt.Errorf("process env config HTTP server: %w", err)
	}

	return config, nil
}

func MustNewConfig() Config {
	config, err := NewConfig()

	if err != nil {
		err = fmt.Errorf("get new HTTP server config: %w", err)
		panic(err)
	}

	return config
}
