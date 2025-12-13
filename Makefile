# Go project Makefile (tidy, build, run)
APP_NAME := go-url-shortener
GO := go

.PHONY: tidy build run

# Tidy up go.mod and go.sum
tidy:
	@echo "Tidying up Go modules..."
	@$(GO) mod tidy

# Run the Go project
run:
	@echo "Running $(APP_NAME)..."
	@$(GO) run cmd/api/main.go

# Build the Go project
build:
	@echo "Building $(APP_NAME)..."
	@CGO_ENABLED=0 $(GO) build -o url_shortener cmd/api/main.go

