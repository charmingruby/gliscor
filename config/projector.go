package config

import "github.com/charmingruby/erebor/env"

type ProjectorConfig struct {
	Port       string `env:"PORT"        envDefault:"4001"`
	MongoDBURI string `env:"MONGODB_URI" envDefault:"mongodb://localhost:27017/query"`
}

func LoadProjector() (*ProjectorConfig, error) {
	return env.Load[ProjectorConfig]()
}
