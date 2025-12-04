#!/bin/bash
# Inject CPU burn into the API (each request burns CPU for 100ms)
# Usage: ./cpu.sh [0|1]
#   Default: 1 (enabled)

CPU_BURN=${1:-1}
API_URL=${API_URL:-http://localhost:8100}

echo "=== Setting CPU burn to ${CPU_BURN} ==="
curl -s -X POST "${API_URL}/chaos?cpu_burn=${CPU_BURN}"
echo ""
if [ "$CPU_BURN" = "1" ]; then
    echo "CPU burn activated. Each request now burns CPU for ~100ms."
    echo "Check the Grafana dashboard to see latency increase."
else
    echo "CPU burn deactivated."
fi
echo ""
echo "To reset: ./reset.sh"
