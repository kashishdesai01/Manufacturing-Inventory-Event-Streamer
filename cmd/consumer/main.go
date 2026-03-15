package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/config"
	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/kafka"
	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/repository/postgres"
	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/repository/redis"
	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/service"
	gormpg "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 1. Init DB
	db, err := gorm.Open(gormpg.Open(cfg.PostgresDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to db: %v", err)
	}

	// 2. Init Redis
	cache := redis.NewCache(cfg.RedisAddr, cfg.RedisCacheTTL)

	// 3. Init Repo & Processor
	invRepo := pgRepo.NewInventoryRepository(db)
	processor := service.NewEventProcessor(invRepo, cache)

	// 4. Init Consumer
	consumer := kafka.NewConsumer(cfg.KafkaBrokers, cfg.KafkaTopic, cfg.KafkaGroupID, processor)

	// 5. Handle Graceful Shutdown
	ctx, cancel := context.WithCancel(context.Background())
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Received shutdown signal. Closing consumer...")
		cancel()
		consumer.Close()
	}()

	// 6. Start Processing
	consumer.Start(ctx)
	log.Println("Consumer stopped gracefully.")
}
