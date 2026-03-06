# Contributing to Hashigo

Thank you for your interest in contributing! This document covers everything you need to get started.

---

## Dev Environment Setup

### Prerequisites

- Go 1.21+
- Docker + Docker Compose (for integration tests)
- `golangci-lint` — `go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest`

### Clone and build

```bash
git clone https://github.com/abhipray-cpu/hashigo.git
cd hashigo
go mod download
go build ./...
```

### Run unit tests

```bash
make test
# or
go test ./...
```

### Run integration tests (requires Docker)

```bash
make test-integration
# Spins up Redis, MailHog, and other containers via Docker Compose,
# runs all tests, then tears down containers.
```

---

## How to Add a New Provider

1. **Implement the `outbound.Provider` interface** in `internal/adapters/providers/<channel>/`:

```go
// internal/adapters/providers/email/myprovider.go
package email

import (
    "context"
    "github.com/abhipray-cpu/hashigo/pkg/domain"
)

type MyProvider struct {
    apiKey  string
    baseURL string
}

func NewMyProvider(apiKey string) *MyProvider {
    return &MyProvider{apiKey: apiKey, baseURL: "https://api.myprovider.com"}
}

func (p *MyProvider) Name() string { return "myprovider" }

func (p *MyProvider) Channels() []domain.Channel {
    return []domain.Channel{domain.ChannelEmail}
}

func (p *MyProvider) Send(ctx context.Context, n *domain.Notification) error {
    // implement delivery logic
    return nil
}
```

2. **Add a `With*` option** in `pkg/hashigo/options.go` so callers can register it:

```go
func WithMyProvider(apiKey string) Option {
    return func(c *Config) {
        c.Providers = append(c.Providers, email.NewMyProvider(apiKey))
    }
}
```

3. **Write tests** in `internal/adapters/providers/<channel>/myprovider_test.go`

4. **Add to the provider matrix** in `README.md`

---

## Code Style

- `gofmt` — run `gofmt -w .` before committing
- `go vet ./...` must pass with 0 warnings
- `golangci-lint run ./...` must pass with 0 warnings
- All exported symbols must have godoc comments
- No `internal/` types may appear in `pkg/` interfaces

---

## Pull Request Process

1. Fork the repo and create a branch from `main`:
   ```bash
   git checkout -b feat/my-feature
   ```

2. Make your changes and ensure all checks pass:
   ```bash
   make test
   go vet ./...
   golangci-lint run ./...
   ```

3. Open a PR against `main` with:
   - A clear title (see commit message format below)
   - A description of what changed and why
   - Reference any related issues with `Closes #123`

4. A maintainer will review and may request changes. Once approved and CI passes, it will be merged.

---

## Commit Message Format

Use [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <short summary>

[optional body]

[optional footer: Closes #123]
```

**Types**: `feat`, `fix`, `chore`, `docs`, `test`, `refactor`, `perf`, `ci`

**Examples**:
```
feat(providers): add Mailgun email provider
fix(worker): prevent double-enqueue on NotBefore re-schedule
docs(readme): add Redis-backed configuration example
test(integration): add Redis DLQ round-trip tests
```

---

## Reporting Bugs

Open an issue with:
- Go version (`go version`)
- Hashigo version
- Minimal reproduction case
- Expected vs actual behaviour

---

## License

By contributing, you agree that your contributions will be licensed under the Apache 2.0 License.
