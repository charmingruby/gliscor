package config

import "github.com/charmingruby/erebor/env"

type Config struct {
	Port     string `env:"PORT"               envDefault:"4000"`
	WriteURL string `env:"DATABASE_WRITE_URL" envDefault:"postgres://postgres:postgres@:55432/ledger?sslmode=disable"`
}

func Load() (*Config, error) {
	return env.Load[Config]()
}
