#!/bin/bash
set -e

echo "🔧 Generating mocks for interfaces..."

# Check if mockgen is installed
if ! command -v mockgen &> /dev/null; then
    echo "❌ mockgen not found!"
    echo "Install with: make install-tools"
    exit 1
fi

# Create mocks directory
mkdir -p internal/util/testutil/mocks

# Generate mocks for outbound ports
echo "Generating mocks for outbound ports..."
mockgen -source=pkg/ports/outbound/provider.go -destination=internal/util/testutil/mocks/mock_provider.go -package=mocks
mockgen -source=pkg/ports/outbound/queue.go -destination=internal/util/testutil/mocks/mock_queue.go -package=mocks
mockgen -source=pkg/ports/outbound/dlq.go -destination=internal/util/testutil/mocks/mock_dlq.go -package=mocks
mockgen -source=pkg/ports/outbound/circuit_breaker.go -destination=internal/util/testutil/mocks/mock_circuit_breaker.go -package=mocks
mockgen -source=pkg/ports/outbound/rate_limiter.go -destination=internal/util/testutil/mocks/mock_rate_limiter.go -package=mocks
mockgen -source=pkg/ports/outbound/metrics.go -destination=internal/util/testutil/mocks/mock_metrics.go -package=mocks
mockgen -source=pkg/ports/outbound/logger.go -destination=internal/util/testutil/mocks/mock_logger.go -package=mocks

# Generate mocks for inbound ports
echo "Generating mocks for inbound ports..."
mockgen -source=pkg/ports/inbound/notification_service.go -destination=internal/util/testutil/mocks/mock_notification_service.go -package=mocks
mockgen -source=pkg/ports/inbound/batch_processor.go -destination=internal/util/testutil/mocks/mock_batch_processor.go -package=mocks
mockgen -source=pkg/ports/inbound/dlq_manager.go -destination=internal/util/testutil/mocks/mock_dlq_manager.go -package=mocks

echo ""
echo "✅ All mocks generated successfully!"
echo "📁 Location: internal/util/testutil/mocks/"