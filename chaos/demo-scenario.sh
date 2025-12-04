#!/bin/bash
# Full demo scenario: gradually degrade the service
# Usage: ./demo-scenario.sh

API_URL=${API_URL:-http://localhost:8100}

echo "=========================================="
echo "  SRE Demo: Service Degradation Scenario"
echo "=========================================="
echo ""
echo "This script will gradually degrade the service to demonstrate"
echo "how SLOs and error budgets work in practice."
echo ""
echo "Open Grafana at http://localhost:3000 (admin/admin)"
echo "and watch the 'SRE Demo Dashboard' as we proceed."
echo ""
read -p "Press Enter to start the demo..."

echo ""
echo "Step 1: Normal operation (10 seconds)"
echo "--------------------------------------"
curl -s -X POST "${API_URL}/chaos/reset" > /dev/null
echo "Service is healthy. Watch the green metrics..."
sleep 10

echo ""
echo "Step 2: Injecting 200ms latency"
echo "--------------------------------"
curl -s -X POST "${API_URL}/chaos?latency_ms=200" > /dev/null
echo "Latency increased. P95 should approach SLO threshold (300ms)..."
sleep 15

echo ""
echo "Step 3: Increasing latency to 400ms (SLO violation!)"
echo "-----------------------------------------------------"
curl -s -X POST "${API_URL}/chaos?latency_ms=400" > /dev/null
echo "SLO violated! P95 latency now exceeds 300ms threshold."
echo "Watch the latency panel turn red..."
sleep 15

echo ""
echo "Step 4: Adding 10% error rate"
echo "------------------------------"
curl -s -X POST "${API_URL}/chaos?error_rate=10" > /dev/null
echo "Errors injected. Availability dropping, error budget consuming..."
sleep 15

echo ""
echo "Step 5: Increasing to 20% error rate (severe incident!)"
echo "--------------------------------------------------------"
curl -s -X POST "${API_URL}/chaos?error_rate=20" > /dev/null
echo "Severe incident! Error budget rapidly depleting..."
sleep 15

echo ""
echo "Step 6: Incident response - fixing errors first"
echo "-------------------------------------------------"
curl -s -X POST "${API_URL}/chaos?error_rate=0" > /dev/null
echo "Errors fixed. Availability recovering..."
sleep 10

echo ""
echo "Step 7: Fixing latency"
echo "----------------------"
curl -s -X POST "${API_URL}/chaos?latency_ms=0" > /dev/null
echo "Latency fixed. Service fully recovered."
sleep 5

echo ""
echo "=========================================="
echo "  Demo Complete!"
echo "=========================================="
echo ""
echo "Key observations from this demo:"
echo "  1. SLOs give early warning before users complain"
echo "  2. Error budget shows 'how much runway' remains"
echo "  3. Dashboards enable quick diagnosis"
echo "  4. Prioritize fixes by impact (errors > latency)"
echo ""
echo "Final state:"
curl -s "${API_URL}/chaos"
