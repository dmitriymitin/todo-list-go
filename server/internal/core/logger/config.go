package core_logger

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	MinLevel string `envconfig:"LOG_MIN_LEVEL" required:"true"`
	Folder   string `envconfig:"LOG_FOLDER" required:"true"`
}

func NewConfig() (Config, error) {
	var config Config

	if err := envconfig.Process("", &config); err != nil {
		return Config{}, fmt.Errorf("process env config logger: %w", err)
	}

	return config, nil
}

func MustNewConfig() Config {
	config, err := NewConfig()

	if err != nil {
		err = fmt.Errorf("get new logger config: %w", err)
		panic(err)
	}

	return config
}
