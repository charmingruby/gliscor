package config

import "github.com/charmingruby/erebor/env"

type LedgerConfig struct {
	Port        string `env:"PORT"         envDefault:"4000"`
	DatabaseURL string `env:"DATABASE_URL" envDefault:"postgres://postgres:postgres@:55432/ledger?sslmode=disable"`
}

func LoadLedger() (*LedgerConfig, error) {
	return env.Load[LedgerConfig]()
}
