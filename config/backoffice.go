package config

import "github.com/charmingruby/erebor/env"

type BackofficeConfig struct {
	BindAddress string `env:"BIND_ADDRESS" envDefault:"127.0.0.1"`
	Port        string `env:"PORT"         envDefault:"4002"`
	DatabaseURL string `env:"DATABASE_URL" envDefault:"postgres://postgres:postgres@localhost:55433/ledger?sslmode=disable&target_session_attrs=standby&default_transaction_read_only=on"`
}

func LoadBackoffice() (*BackofficeConfig, error) {
	return env.Load[BackofficeConfig]()
}
