package config_test

import (
	"os"
	"testing"

	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/config"
	"github.com/spf13/viper"
)

func TestLoadConfig(t *testing.T) {
	// Clear any env variables that might interfere
	os.Clearenv()

	// Reset viper to clear defaults set by previous tests
	viper.Reset()

	// Set a few environment variables to test overriding defaults
	os.Setenv("API_PORT", "9090")
	os.Setenv("KAFKA_TOPIC", "test.topic")

	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.Port != "9090" {
		t.Errorf("expected port '9090', got '%s'", cfg.Port)
	}
	if cfg.KafkaTopic != "test.topic" {
		t.Errorf("expected KafkaTopic 'test.topic', got '%s'", cfg.KafkaTopic)
	}

	// Test default fallbacks
	if cfg.RedisCacheTTL != 300 {
		t.Errorf("expected default TTL '300', got '%d'", cfg.RedisCacheTTL)
	}
}
