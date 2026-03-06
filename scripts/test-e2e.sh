#!/bin/bash
set -e

echo "🚀 Running E2E tests..."

# Check if test accounts file exists
if [ ! -f "test/e2e/config/test_accounts.yaml" ]; then
    echo "❌ test_accounts.yaml not found!"
    echo "   Run 'make setup-test-accounts' to create the configuration file."
    echo "   See docs/TEST_ACCOUNTS_SETUP.md for setup instructions."
    exit 1
fi

# Check if we should skip expensive providers
SKIP_EXPENSIVE=""
if [ "$1" = "--quick" ] || [ "$1" = "-q" ]; then
    echo "⚡ Running E2E tests (free providers only)..."
    export SKIP_EXPENSIVE_PROVIDERS=true
    SKIP_EXPENSIVE=" (quick mode)"
else
    echo "🧪 Running full E2E tests (all providers)..."
fi

# Create coverage directory
mkdir -p coverage

# Run E2E tests with coverage
go test -v -tags=e2e -race -coverprofile=coverage/e2e-coverage.out -covermode=atomic ./test/e2e/...

# Generate HTML report
go tool cover -html=coverage/e2e-coverage.out -o coverage/e2e-coverage.html

# Display coverage summary
echo ""
echo "📊 E2E Coverage Summary:"
go tool cover -func=coverage/e2e-coverage.out | grep total

echo ""
echo "✅ E2E tests completed${SKIP_EXPENSIVE}!"
echo "   Coverage report: coverage/e2e-coverage.html"