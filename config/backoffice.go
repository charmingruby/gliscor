package config

import "github.com/charmingruby/erebor/env"

type BackofficeConfig struct {
	Port        string `env:"PORT"         envDefault:"4002"`
	DatabaseURL string `env:"DATABASE_URL" envDefault:"postgres://postgres:postgres@localhost:55433/ledger?sslmode=disable&target_session_attrs=standby"`
}

func LoadBackoffice() (*BackofficeConfig, error) {
	return env.Load[BackofficeConfig]()
}
