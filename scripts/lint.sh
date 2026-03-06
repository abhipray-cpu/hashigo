#!/bin/bash
set -e

echo "🔍 Running linters..."

# Check if golangci-lint is installed
if ! command -v golangci-lint &> /dev/null; then
    echo "❌ golangci-lint not found!"
    echo "Install with: make install-tools"
    echo "Or: brew install golangci-lint"
    exit 1
fi

# Run golangci-lint
golangci-lint run --timeout=5m ./...

echo ""
echo "✅ Linting passed! No issues found."