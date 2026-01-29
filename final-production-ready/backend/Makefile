.PHONY: help init run build test clean install

help: ## Bu yardım mesajını gösterir
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

init: ## Projeyi ilk kez kurar (go mod download + tidy)
	@echo "🚀 Initializing project..."
	@if [ ! -f ".env" ]; then \
		echo "📝 Creating .env file from .env.example..."; \
		cp .env.example .env; \
	fi
	@echo "📦 Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "✅ Project initialized successfully!"
	@echo "💡 You can now run: make run"

install: init ## Alias for init (backward compatibility)

run: ## Uygulamayı çalıştırır
	@if [ ! -f ".env" ]; then \
		echo "❌ .env file not found!"; \
		echo "💡 Run 'make init' first"; \
		exit 1; \
	fi
	go run cmd/server/main.go

build: ## Binary oluşturur
	go build -o bin/server cmd/server/main.go

test: ## Testleri çalıştırır
	go test -v ./...

clean: ## Geçici dosyaları temizler
	rm -rf bin/
	rm -rf data/
	go clean

dev: ## Development ortamında çalıştırır (hot reload için air kullanılabilir)
	@echo "Starting development server..."
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "Air not found. Installing..."; \
		go install github.com/cosmtrek/air@latest; \
		air; \
	fi
