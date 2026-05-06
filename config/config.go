package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

type (
	Config struct {
		App  app
		HTTP http
		LOG  log
		PG   pg
		JWT  jwt
	}

	app struct {
		Name    string `env:"APP_NAME, required"`
		Version string `env:"VERSION, required"`
	}

	http struct {
		Port           string `env:"HTTP_PORT,required"`
		UsePreforkMode bool   `env:"HTTP_USE_PREFORK_MODE" envDefault:"false"`
	}

	log struct {
		Level string `env:"LOG_LEVEL,required"`
	}

	pg struct {
		PoolMax int    `env:"PG_POOL_MAX,required"`
		URL     string `env:"PG_URL,required"`
	}

	jwt struct {
		Secret      string        `env:"JWT_SECRET,required"`
		TokenExpiry time.Duration `env:"JWT_TOKEN_EXPIRY" envDefault:"24h"`
	}
)

func NewConfig() (*Config, error) {
	// Init Config và địa chỉ của Config vừa mới dc Init vào biến cfg
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}

	return cfg, nil
}
