-include .envrc

.PHONY: infra-up infra-down infra-logs infra-status \
        run build clean fmt fmt-check vet lint \
        test race coverage check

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
