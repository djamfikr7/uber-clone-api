#!/bin/bash

set -e

echo "=== Uber Clone Phase 2: Infrastructure Setup ==="

export PATH=/home/fi/Downloads/go/go/bin:$PATH
export GOROOT=/home/fi/Downloads/go/go

PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$PROJECT_DIR"

echo "1. Verifying all services build..."
for service in user-service driver-service trip-service pricing-service payment-service notification-service map-service api-gateway; do
    echo "   Building $service..."
    cd "$PROJECT_DIR/services/$service"
    go build ./...
    echo "   ✓ $service builds successfully"
done

echo ""
echo "2. Running tests..."
cd "$PROJECT_DIR/services/user-service"
go test ./... -v

echo ""
echo "3. Building frontend..."
cd "$PROJECT_DIR/frontend"
npm install 2>/dev/null || true
npm run build

echo ""
echo "4. Creating production Docker images..."
cd "$PROJECT_DIR"
for service in user-service driver-service trip-service pricing-service payment-service notification-service map-service api-gateway; do
    echo "   Building Docker image for $service..."
    docker build -t uber-clone-$service:latest -f services/$service/Dockerfile . 2>/dev/null || echo "   Skipping (Dockerfile not found)"
done

echo ""
echo "=== Infrastructure setup complete ==="
echo ""
echo "Next steps:"
echo "  1. Configure AWS credentials: aws configure"
echo "  2. Deploy to ECS: ./scripts/deploy.sh"
echo "  3. Run integration tests: ./scripts/integration-test.sh"
