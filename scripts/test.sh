#!/bin/bash
set -e

echo "🧪 Running all test with coverage..."

# Create coverage directory
mkdir -p coverage

# Run tests with coverage
go test -v -race -coverprofile=coverage/coverage.out -covermode=atomic ./...

# Genrate HTML report
go tool cover -html=coverage/coverage.out -o coverage/coverage.html

# Display coverage summary
echo ""
echo "📊 Coverage Summary:"
go tool cover -func=coverage/coverage.out | grep total

echo ""
echo "✅ Tests completed! Coverage report: coverage/coverage.html"