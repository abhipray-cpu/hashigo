## Summary

<!-- What does this PR change and why? Link to the relevant ticket (e.g. Closes #123 / HASH-XXX). -->

## Type of change

- [ ] Bug fix (non-breaking)
- [ ] New feature (non-breaking)
- [ ] Breaking change (existing behaviour changes)
- [ ] Refactor / chore
- [ ] Documentation only

## Checklist

### Code
- [ ] `go build ./...` passes with no errors
- [ ] `go vet ./...` produces no warnings
- [ ] `golangci-lint run ./...` produces no warnings
- [ ] New code is covered by unit tests
- [ ] `go test -race ./...` passes

### Coverage
- [ ] Overall coverage is ≥ 80% (`go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out | grep total`)

### Documentation
- [ ] Public functions and types have godoc comments
- [ ] `README.md` updated if user-facing behaviour changed
- [ ] `CHANGELOG.md` updated under `[Unreleased]`
- [ ] New examples added / existing examples updated if applicable

### Provider additions (if applicable)
- [ ] Adapter placed under `internal/adapters/providers/<channel>/<name>/`
- [ ] `Support(channel)` returns `true` only for the correct channel constant
- [ ] `HealthCheck` implemented
- [ ] Provider listed in `README.md` channel matrix
- [ ] Integration test added or existing test extended

## Testing instructions

<!-- Steps to manually verify the change, if relevant. -->

## Screenshots / output (optional)
