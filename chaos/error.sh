#!/bin/bash
# Inject errors into the API
# Usage: ./error.sh [error_rate_percent]
#   Default: 30%

ERROR_RATE=${1:-30}
API_URL=${API_URL:-http://localhost:8100}

echo "=== Injecting ${ERROR_RATE}% error rate ==="
curl -s -X POST "${API_URL}/chaos?error_rate=${ERROR_RATE}"
echo ""
echo "Error injection activated. Check the Grafana dashboard to see:"
echo "  - Availability dropping"
echo "  - Error rate increasing"
echo "  - Error budget being consumed"
echo ""
echo "To reset: ./reset.sh"
