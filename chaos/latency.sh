#!/bin/bash
# Inject latency into the API
# Usage: ./latency.sh [latency_ms]
#   Default: 500ms

LATENCY_MS=${1:-500}
API_URL=${API_URL:-http://localhost:8100}

echo "=== Injecting ${LATENCY_MS}ms latency ==="
curl -s -X POST "${API_URL}/chaos?latency_ms=${LATENCY_MS}"
echo ""
echo "Latency injection activated. Check the Grafana dashboard to see P95 latency increase."
echo ""
echo "To reset: ./reset.sh"
