package main

import (
	"log"

	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/api"
	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/api/handler"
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

	// 1. Init Database
	db, err := gorm.Open(gormpg.Open(cfg.PostgresDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 2. Init Redis
	cache := redis.NewCache(cfg.RedisAddr, cfg.RedisCacheTTL)

	// 3. Init Kafka Producer
	producer := kafka.NewProducer(cfg.KafkaBrokers, cfg.KafkaTopic)
	defer producer.Close()

	// 4. Init Repos
	partRepo := pgRepo.NewPartRepository(db)
	bomRepo := pgRepo.NewBOMRepository(db)
	invRepo := pgRepo.NewInventoryRepository(db)

	// 5. Init Services
	invService := service.NewInventoryService(partRepo, producer)
	costService := service.NewCostService(partRepo, bomRepo, invRepo, cache)

	// 6. Init Handlers
	invHandler := handler.NewInventoryHandler(invService)
	costHandler := handler.NewCostHandler(costService)

	// 7. Setup Router & Start Server
	r := api.SetupRouter(cfg.APIKey, invHandler, costHandler)

	log.Printf("Starting API Server on %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
