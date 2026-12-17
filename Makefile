include .envrc

.PHONY: infra-up infra-down infra-logs infra-status

infra-up:
	@docker compose up -d --wait

infra-down:
	@docker compose down

infra-logs:
	@docker compose logs -f

infra-status:
	@docker compose ps

run:
	@go run ./cmd/api

build:
	@go build -o bin/api ./cmd/api

test:
	@go test -v -race ./...

%:
	@:
