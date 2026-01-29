#!/bin/bash

echo "🚀 SSH Terminal Backend - Dependency Installation"
echo "=================================================="
echo ""

cd "$(dirname "$0")"

echo "📦 Installing Go dependencies..."
echo ""

# go.mod ve go.sum temizle ve yeniden oluştur
if [ -f "go.sum" ]; then
    echo "🗑️  Removing old go.sum..."
    rm go.sum
fi

echo "📥 Downloading dependencies..."
go mod download

echo "🔧 Tidying up go.mod..."
go mod tidy

echo ""
echo "✅ Dependencies installed successfully!"
echo ""
echo "📋 Installed packages:"
go list -m all
echo ""
echo "🎉 Ready to run! Use 'make run' or 'go run cmd/server/main.go'"
