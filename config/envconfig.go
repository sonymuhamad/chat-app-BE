package config

import (
	"github.com/kelseyhightower/envconfig"
	"github.com/subosito/gotenv"
)

type EnvConfig struct {
	APIPort     int    `envconfig:"API_PORT"`
	DatabaseURL string `envconfig:"DATABASE_URL"`
}

var Config EnvConfig

func LoadEnvConfig() EnvConfig {
	_ = gotenv.Load()

	var cfg EnvConfig

	err := envconfig.Process("", &cfg)
	if err != nil {
		panic(err)
	}

	Config = cfg

	return cfg
}
