#!/bin/bash

set -e

echo "=== Uber Clone Monitoring Setup ==="

PROMETHEUS_DIR="$(dirname "$0")/../infrastructure/prometheus"
GRAFANA_DIR="$(dirname "$0")/../infrastructure/grafana"

echo "1. Prometheus configuration..."
echo "   Config: $PROMETHEUS_DIR/prometheus.yml"
cat "$PROMETHEUS_DIR/prometheus.yml"

echo ""
echo "2. Checking service metrics endpoints..."
SERVICES=(
    "user-service:8001"
    "driver-service:8002"
    "trip-service:8003"
    "pricing-service:8004"
    "payment-service:8005"
    "notification-service:8006"
    "map-service:8007"
)

for svc in "${SERVICES[@]}"; do
    IFS=':' read -r name port <<< "$svc"
    echo "   Checking $name metrics..."
    curl -s "http://localhost:$port/metrics" | head -5 || echo "   $name not running"
done

echo ""
echo "3. Grafana dashboards..."
echo "   Dashboard: $GRAFANA_DIR/dashboards/uber-clone.json"

echo ""
echo "=== Monitoring setup complete ==="
echo ""
echo "Access Grafana at: http://localhost:3000"
echo "Access Prometheus at: http://localhost:9090"
