-include .envrc

MIGRATIONS_PATH := ./migrations

.PHONY: infra-up infra-down infra-logs infra-status \
        run build clean fmt fmt-check vet lint \
        test race coverage check migrate-create \
		 migrate-up migrate-down migrate-version \
		 migrate-force audit coverage

# Infrastructure
infra-up:
	@docker compose up -d --wait

infra-down:
	@docker compose down

infra-logs:
	@docker compose logs -f

infra-status:
	@docker compose ps

# Application
run:
	@go run ./cmd/api

build:
	@mkdir -p bin
	@go build -o bin/api ./cmd/api

clean:
	@rm -rf bin coverage.out coverage.html

# Code quality
fmt:
	@go fmt ./...

fmt-check:
	@files="$$(gofmt -l .)"; \
	if [ -n "$$files" ]; then \
		echo "Unformatted files:"; \
		echo "$$files"; \
		exit 1; \
	fi

vet:
	@go vet ./...

lint:
	@staticcheck ./...

# Testing
test:
	@go test -v -count=1 ./...

race:
	@go test -v -race -count=1 ./...

coverage:
	@go test -race -count=1 -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out

# Continuous integration
check: fmt-check vet lint race build

# Migration 
migrate-create:
	@migrate create -seq -ext sql -dir $(MIGRATIONS_PATH) $(filter-out $@,$(MAKECMDGOALS))

migrate-up:
	@migrate -path=$(MIGRATIONS_PATH) -database="$(DATABASE_URL)" up $(filter-out $@,$(MAKECMDGOALS))

migrate-down:
	@migrate -path=$(MIGRATIONS_PATH) -database="$(DATABASE_URL)" down $(or $(filter-out $@,$(MAKECMDGOALS)),1)

migrate-version:
	@migrate -path=$(MIGRATIONS_PATH) -database="$(DATABASE_URL)" version

migrate-force:
	@migrate -path=$(MIGRATIONS_PATH) -database="$(DATABASE_URL)" force $(version)

audit:
	@echo "Formatting code..."
	go fmt ./...

	@echo "Tidying dependencies..."
	go mod tidy
	go mod verify

	@echo "Vetting code..."
	go vet ./...

	@echo "Running static analysis..."
	staticcheck ./...

	@echo "Building application..."
	go build ./...

	@echo "Running tests..."
	go test -race ./...

	@echo "Checking vulnerabilities..."
	govulncheck ./...

	@echo "All checks passed!"

coverage:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out
	go tool cover -html=coverage.out
