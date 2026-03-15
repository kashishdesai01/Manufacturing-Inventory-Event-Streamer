.PHONY: help up down restart logs test lint clean

# Colors for terminal output
COLOR_RESET = \033[0m
COLOR_CYAN = \033[36m
COLOR_GREEN = \033[32m

help: ## Show this help
	@echo "$(COLOR_CYAN)Manufacturing Inventory Event Streamer - Commands$(COLOR_RESET)"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

up: ## Start the entire stack (API, Consumer, Frontend, Kafka, Postgres, Redis) in the background
	@echo "$(COLOR_GREEN)Starting up services via docker-compose...$(COLOR_RESET)"
	docker-compose up -d

down: ## Stop and remove all containers, networks, and volumes
	@echo "$(COLOR_GREEN)Tearing down services...$(COLOR_RESET)"
	docker-compose down -v

restart: down up ## Restart the entire stack

logs: ## Tail the logs for all services
	docker-compose logs -f

logs-api: ## Tail the logs for the API service
	docker-compose logs -f api

logs-consumer: ## Tail the logs for the Consumer service
	docker-compose logs -f consumer

logs-frontend: ## Tail the logs for the Frontend service
	docker-compose logs -f frontend

test: ## Run Go unit and integration tests
	@echo "$(COLOR_GREEN)Running Go tests...$(COLOR_RESET)"
	go test -v -race ./...

test-frontend: ## Run frontend test suite
	@echo "$(COLOR_GREEN)Running Frontend tests...$(COLOR_RESET)"
	cd frontend && npm install && npm test -- --passWithNoTests

lint: ## Run Go linter
	@echo "$(COLOR_GREEN)Running linting...$(COLOR_RESET)"
	golangci-lint run ./...

clean: ## Clean go module cache and test cache
	@echo "$(COLOR_GREEN)Cleaning project dependencies...$(COLOR_RESET)"
	go clean -modcache -testcache
