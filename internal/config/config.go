package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	// Server
	Port string `mapstructure:"API_PORT"`

	// Postgres
	PostgresDSN string `mapstructure:"POSTGRES_DSN"`

	// Kafka
	KafkaBrokers string `mapstructure:"KAFKA_BROKERS"`
	KafkaTopic   string `mapstructure:"KAFKA_TOPIC"`
	KafkaGroupID string `mapstructure:"KAFKA_GROUP_ID"`

	// Redis
	RedisAddr     string `mapstructure:"REDIS_ADDR"`
	RedisCacheTTL int    `mapstructure:"REDIS_CACHE_TTL_SECONDS"`

	// Auth
	APIKey string `mapstructure:"API_KEY"`
}

func LoadConfig() (*Config, error) {
	viper.SetDefault("API_PORT", "8080")
	viper.SetDefault("KAFKA_TOPIC", "inventory.events")
	viper.SetDefault("KAFKA_GROUP_ID", "inventory-read-model-updater")
	viper.SetDefault("REDIS_CACHE_TTL_SECONDS", 300)

	viper.AutomaticEnv()

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Printf("unable to decode into struct, %v", err)
		return nil, err
	}

	return &cfg, nil
}
