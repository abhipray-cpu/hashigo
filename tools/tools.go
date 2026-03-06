//go:build tools
// +build tools

package tools

import (
	_ "github.com/golang/mock/mockgen/model"
)

// Note: Development tools should be installed separately
// mockgen: go install github.com/golang/mock/mockgen@latest
// golangci-lint: brew install golangci-lint (macOS) or go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
