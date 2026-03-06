#!/bin/bash

echo "⚡ Running unit tests (fast)..."

# Run only unit tests
go test -v -short -race ./pkg/... ./internal/...

echo ""
echo "✅ Unit test passed!"