package config

import "github.com/charmingruby/erebor/env"

type ProjectorConfig struct {
	MongoDBURI string `env:"MONGODB_URI" envDefault:"mongodb://localhost:27017/query"`
}

func LoadProjector() (*ProjectorConfig, error) {
	return env.Load[ProjectorConfig]()
}
