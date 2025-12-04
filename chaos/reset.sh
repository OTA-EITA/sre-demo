#!/bin/bash
# Reset all chaos settings
# Usage: ./reset.sh

API_URL=${API_URL:-http://localhost:8100}

echo "=== Resetting all chaos settings ==="
curl -s -X POST "${API_URL}/chaos/reset"
echo ""
echo "All chaos settings have been reset to normal."
echo "Current settings:"
curl -s "${API_URL}/chaos"
