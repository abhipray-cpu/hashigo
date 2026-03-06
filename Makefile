.PHONY: help test test-unit test-integration test-containers-up test-containers-down test-e2e coverage lint fmt build clean install-tools generate vet

# Default target
.DEFAULT_GOAL := help

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt
GOVET=$(GOCMD) vet

# Binary names
BINARY_NAME=hashigo
EXAMPLES_DIR=./examples

# Coverage
COVERAGE_DIR=coverage
COVERAGE_FILE=$(COVERAGE_DIR)/coverage.out
COVERAGE_HTML=$(COVERAGE_DIR)/coverage.html

# Colors for output
COLOR_RESET=\033[0m
COLOR_BOLD=\033[1m
COLOR_GREEN=\033[32m
COLOR_YELLOW=\033[33m
COLOR_BLUE=\033[34m

## help: Display this help message
help:
	@echo "$(COLOR_BOLD)Hashigo - Go Notification Library$(COLOR_RESET)"
	@echo ""
	@echo "$(COLOR_GREEN)Available targets:$(COLOR_RESET)"
	@echo ""
	@grep -E '^## .*:' $(MAKEFILE_LIST) | sed 's/^## //' | awk -F: '{printf "  $(COLOR_BLUE)%-20s$(COLOR_RESET) %s\n", $$1, $$2}'
	@echo ""

## test: Run all tests with race detector
test:
	@echo "$(COLOR_GREEN)Running all tests...$(COLOR_RESET)"
	@mkdir -p $(COVERAGE_DIR)
	@$(GOTEST) -v -race -coverprofile=$(COVERAGE_FILE) -covermode=atomic ./...
	@echo "$(COLOR_GREEN)✓ All tests passed$(COLOR_RESET)"

## test-unit: Run only unit tests (fast)
test-unit:
	@echo "$(COLOR_GREEN)Running unit tests...$(COLOR_RESET)"
	@$(GOTEST) -v -short ./pkg/... ./internal/...
	@echo "$(COLOR_GREEN)✓ Unit tests passed$(COLOR_RESET)"

## test-containers-up: Start test containers (Redis, MailHog, WireMock, webhook-receiver)
test-containers-up:
        @echo "$(COLOR_GREEN)Starting test containers...$(COLOR_RESET)"
        @docker compose -f docker-compose.test.yml up -d --wait
        @echo "$(COLOR_GREEN)✓ Test containers ready$(COLOR_RESET)"

## test-containers-down: Stop and remove test containers
test-containers-down:
        @echo "$(COLOR_GREEN)Stopping test containers...$(COLOR_RESET)"
        @docker compose -f docker-compose.test.yml down -v
        @echo "$(COLOR_GREEN)✓ Test containers stopped$(COLOR_RESET)"

## test-integration: Run integration tests (requires containers)
test-integration: test-containers-up
        @echo "$(COLOR_GREEN)Running integration tests...$(COLOR_RESET)"
        @$(GOTEST) -v -count=1 ./test/integration/...
        @$(GOTEST) -v -count=1 -run Integration ./internal/...
        @echo "$(COLOR_GREEN)✓ Integration tests passed$(COLOR_RESET)"## test-e2e: Run end-to-end tests
test-e2e:
	@echo "$(COLOR_GREEN)Running E2E tests...$(COLOR_RESET)"
	@if [ -f "test/e2e/config/test_accounts.yaml" ]; then \
		$(GOTEST) -v -tags=e2e ./test/e2e/...; \
		echo "$(COLOR_GREEN)✓ E2E tests passed$(COLOR_RESET)"; \
	else \
		echo "$(COLOR_YELLOW)⚠ test_accounts.yaml not found. Run 'make setup-test-accounts' first$(COLOR_RESET)"; \
		exit 1; \
	fi

## test-e2e-quick: Run E2E tests with free providers only
test-e2e-quick:
	@echo "$(COLOR_GREEN)Running E2E tests (free providers only)...$(COLOR_RESET)"
	@if [ -f "test/e2e/config/test_accounts.yaml" ]; then \
		SKIP_EXPENSIVE_PROVIDERS=true $(GOTEST) -v -tags=e2e ./test/e2e/...; \
		echo "$(COLOR_GREEN)✓ E2E quick tests passed$(COLOR_RESET)"; \
	else \
		echo "$(COLOR_YELLOW)⚠ test_accounts.yaml not found. Run 'make setup-test-accounts' first$(COLOR_RESET)"; \
		exit 1; \
	fi

## test-fuzz: Run fuzz tests
test-fuzz:
	@echo "$(COLOR_GREEN)Running fuzz tests...$(COLOR_RESET)"
	@$(GOTEST) -v -fuzz=Fuzz -fuzztime=30s ./...
	@echo "$(COLOR_GREEN)✓ Fuzz tests completed$(COLOR_RESET)"

## test-chaos: Run chaos tests (requires chaos-mesh or similar)
test-chaos:
	@echo "$(COLOR_GREEN)Running chaos tests...$(COLOR_RESET)"
	@if command -v chaos-mesh > /dev/null; then \
		chaos-mesh run ./test/chaos/...; \
		echo "$(COLOR_GREEN)✓ Chaos tests completed$(COLOR_RESET)"; \
	else \
		echo "$(COLOR_YELLOW)⚠ Chaos testing tools not installed$(COLOR_RESET)"; \
	fi

## test-load: Run load tests with amplifier
test-load:
	@echo "$(COLOR_GREEN)Running load tests...$(COLOR_RESET)"
	@if command -v k6 > /dev/null; then \
		k6 run test/load/load_test.js; \
		echo "$(COLOR_GREEN)✓ Load tests completed$(COLOR_RESET)"; \
	else \
		echo "$(COLOR_YELLOW)⚠ k6 not installed. Install with: brew install k6$(COLOR_RESET)"; \
	fi

## setup-test-accounts: Setup test accounts configuration
setup-test-accounts:
	@echo "$(COLOR_GREEN)Setting up test accounts...$(COLOR_RESET)"
	@if [ ! -f "test/e2e/config/test_accounts.yaml" ]; then \
		cp test/e2e/config/test_accounts.example.yaml test/e2e/config/test_accounts.yaml; \
		echo "$(COLOR_YELLOW)✓ Created test_accounts.yaml. Please fill in your credentials.$(COLOR_RESET)"; \
		echo "$(COLOR_YELLOW)  See docs/TEST_ACCOUNTS_SETUP.md for setup instructions.$(COLOR_RESET)"; \
	else \
		echo "$(COLOR_GREEN)✓ test_accounts.yaml already exists$(COLOR_RESET)"; \
	fi

## validate-test-accounts: Validate test account configuration
validate-test-accounts:
	@echo "$(COLOR_GREEN)Validating test accounts...$(COLOR_RESET)"
	@if [ -f "test/e2e/config/test_accounts.yaml" ]; then \
		$(GOTEST) -v -tags=e2e -run TestValidateAccounts ./test/e2e/...; \
		echo "$(COLOR_GREEN)✓ Test accounts validated$(COLOR_RESET)"; \
	else \
		echo "$(COLOR_YELLOW)⚠ test_accounts.yaml not found. Run 'make setup-test-accounts' first$(COLOR_RESET)"; \
		exit 1; \
	fi

## coverage: Generate test coverage report
coverage: test
	@echo "$(COLOR_GREEN)Generating coverage report...$(COLOR_RESET)"
	@$(GOCMD) tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML)
	@echo "$(COLOR_GREEN)✓ Coverage report generated: $(COVERAGE_HTML)$(COLOR_RESET)"
	@$(GOCMD) tool cover -func=$(COVERAGE_FILE) | grep total | awk '{print "Total coverage: " $$3}'

## lint: Run linters (golangci-lint)
lint:
	@echo "$(COLOR_GREEN)Running linters...$(COLOR_RESET)"
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run ./...; \
		echo "$(COLOR_GREEN)✓ Linting passed$(COLOR_RESET)"; \
	else \
		echo "$(COLOR_YELLOW)⚠ golangci-lint not installed. Run 'make install-tools'$(COLOR_RESET)"; \
	fi

## fmt: Format code
fmt:
	@echo "$(COLOR_GREEN)Formatting code...$(COLOR_RESET)"
	@$(GOFMT) ./...
	@echo "$(COLOR_GREEN)✓ Code formatted$(COLOR_RESET)"

## vet: Run go vet
vet:
	@echo "$(COLOR_GREEN)Running go vet...$(COLOR_RESET)"
	@$(GOVET) ./...
	@echo "$(COLOR_GREEN)✓ Vet passed$(COLOR_RESET)"

## build: Build all examples
build:
	@echo "$(COLOR_GREEN)Building examples...$(COLOR_RESET)"
	@for dir in $(EXAMPLES_DIR)/*/; do \
		if [ -f "$$dir/main.go" ]; then \
			echo "Building $$dir..."; \
			cd $$dir && $(GOBUILD) -o bin/$$(basename $$dir) . && cd -; \
		fi \
	done
	@echo "$(COLOR_GREEN)✓ All examples built$(COLOR_RESET)"

## clean: Clean build artifacts and test cache
clean:
	@echo "$(COLOR_GREEN)Cleaning...$(COLOR_RESET)"
	@$(GOCLEAN)
	@rm -rf $(COVERAGE_DIR)
	@rm -rf $(EXAMPLES_DIR)/*/bin
	@rm -rf bin/
	@rm -rf dist/
	@echo "$(COLOR_GREEN)✓ Cleaned$(COLOR_RESET)"

## install-tools: Install development tools
install-tools:
	@echo "$(COLOR_GREEN)Installing development tools...$(COLOR_RESET)"
	@$(GOCMD) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@$(GOCMD) install github.com/golang/mock/mockgen@latest
	@echo "$(COLOR_GREEN)✓ Tools installed$(COLOR_RESET)"

## generate: Generate code (mocks, etc.)
generate:
	@echo "$(COLOR_GREEN)Generating code...$(COLOR_RESET)"
	@$(GOCMD) generate ./...
	@echo "$(COLOR_GREEN)✓ Code generated$(COLOR_RESET)"

## tidy: Tidy go.mod
tidy:
	@echo "$(COLOR_GREEN)Tidying go.mod...$(COLOR_RESET)"
	@$(GOMOD) tidy
	@echo "$(COLOR_GREEN)✓ go.mod tidied$(COLOR_RESET)"

## download: Download dependencies
download:
	@echo "$(COLOR_GREEN)Downloading dependencies...$(COLOR_RESET)"
	@$(GOMOD) download
	@echo "$(COLOR_GREEN)✓ Dependencies downloaded$(COLOR_RESET)"

## verify: Verify dependencies
verify:
	@echo "$(COLOR_GREEN)Verifying dependencies...$(COLOR_RESET)"
	@$(GOMOD) verify
	@echo "$(COLOR_GREEN)✓ Dependencies verified$(COLOR_RESET)"

## check: Run all checks (fmt, vet, lint, test)
check: fmt vet lint test
	@echo "$(COLOR_GREEN)✓ All checks passed$(COLOR_RESET)"

## ci: Run CI pipeline (used in GitHub Actions)
ci: tidy fmt vet lint test coverage
	@echo "$(COLOR_GREEN)✓ CI pipeline completed$(COLOR_RESET)"

## watch: Watch for changes and run tests (requires entr)
watch:
	@if command -v find > /dev/null && command -v entr > /dev/null; then \
		find . -name "*.go" | entr -c make test-unit; \
	else \
		echo "$(COLOR_YELLOW)⚠ 'entr' not installed. Install with: brew install entr$(COLOR_RESET)"; \
	fi
