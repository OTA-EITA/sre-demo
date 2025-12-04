#!/bin/bash
# Show current chaos settings
# Usage: ./status.sh

API_URL=${API_URL:-http://localhost:8100}

echo "=== Current Chaos Settings ==="
curl -s "${API_URL}/chaos"
