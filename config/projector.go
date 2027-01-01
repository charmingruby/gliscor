package config

import "github.com/charmingruby/erebor/env"

type ProjectorConfig struct {
	KafkaBrokers string `env:"KAFKA_BROKERS"  envDefault:"localhost:9092"`
	KafkaGroupID string `env:"KAFKA_GROUP_ID" envDefault:"gliscor-projector"`
	MongoDBURI   string `env:"MONGODB_URI"    envDefault:"mongodb://localhost:27017/query?directConnection=true&replicaSet=rs0"`
}

func LoadProjector() (*ProjectorConfig, error) {
	return env.Load[ProjectorConfig]()
}
