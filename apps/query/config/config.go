package config

import "github.com/charmingruby/erebor/env"

type Config struct {
	Port       string `env:"PORT"        envDefault:"4001"`
	MongoDBURI string `env:"MONGODB_URI" envDefault:"mongodb://localhost:27017/query"`
}

func Load() (*Config, error) {
	return env.Load[Config]()
}
