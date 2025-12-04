#!/bin/bash
# Kill the API container to simulate a crash
# Usage: ./kill.sh

echo "=== Killing API container ==="
docker kill sre-demo-api

echo ""
echo "API container killed. The service is now unavailable."
echo "Check the Grafana dashboard - availability should drop to 0%."
echo ""
echo "To restart: docker-compose up -d api"
