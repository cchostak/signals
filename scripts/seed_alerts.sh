#!/usr/bin/env bash
# seed_alerts.sh — Send fake Prometheus-style alerts to the API webhook endpoint
# for local development and testing of the Flink correlator pipeline.
#
# Usage: bash scripts/seed_alerts.sh [API_URL]
#
set -euo pipefail

API_URL="${1:-http://localhost:8088}"
WEBHOOK_URL="$API_URL/webhooks/prometheus"

# Colour helpers
GREEN='\033[0;32m'
CYAN='\033[0;36m'
YELLOW='\033[0;33m'
RESET='\033[0m'

echo -e "${CYAN}▶ SignalRoom seed — sending fake alerts to $WEBHOOK_URL${RESET}"
echo ""

send_alert() {
  local service="$1"
  local alertname="$2"
  local severity="$3"
  local summary="$4"

  local payload=$(cat <<EOF
{
  "version": "4",
  "alerts": [
    {
      "status": "firing",
      "labels": {
        "alertname": "$alertname",
        "service":   "$service",
        "severity":  "$severity",
        "env":       "production"
      },
      "annotations": {
        "summary":     "$summary",
        "description": "Automated test alert from seed script"
      },
      "startsAt": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    }
  ]
}
EOF
)

  status=$(curl -s -o /dev/null -w "%{http_code}" \
    -X POST "$WEBHOOK_URL" \
    -H "Content-Type: application/json" \
    -d "$payload")

  if [ "$status" = "200" ]; then
    echo -e "  ${GREEN}✓${RESET} [$severity] $service / $alertname"
  else
    echo -e "  ${YELLOW}✗${RESET} [$severity] $service / $alertname (HTTP $status)"
  fi
}

# ── Burst: 3x same alert on checkout-api → Flink should create one incident ──
echo "Sending alert storm on checkout-api (triggers Flink correlation)..."
for i in 1 2 3; do
  send_alert "checkout-api" "5xx_rate_high" "critical" "5xx error rate exceeded 10% on checkout-api"
  sleep 1
done
echo ""

# ── Single critical alert on auth-service ────────────────────────────────────
echo "Sending single critical alert on auth-service..."
send_alert "auth-service" "latency_p99_high" "high" "p99 latency exceeded 2s on auth-service"
echo ""

# ── Deploy detection via GitHub-style event ───────────────────────────────────
echo "Sending GitHub deploy event..."
status=$(curl -s -o /dev/null -w "%{http_code}" \
  -X POST "$API_URL/webhooks/github" \
  -H "Content-Type: application/json" \
  -d '{
    "action": "created",
    "deployment": { "environment": "production", "ref": "main", "task": "deploy" },
    "repository": { "name": "checkout-api" }
  }')
if [ "$status" = "200" ]; then
  echo -e "  ${GREEN}✓${RESET} GitHub deploy event sent"
else
  echo -e "  ${YELLOW}✗${RESET} GitHub deploy event failed (HTTP $status)"
fi
echo ""

# ── Sentry issue ─────────────────────────────────────────────────────────────
echo "Sending Sentry issue event..."
status=$(curl -s -o /dev/null -w "%{http_code}" \
  -X POST "$API_URL/webhooks/sentry" \
  -H "Content-Type: application/json" \
  -d '{
    "action": "created",
    "data": {
      "issue": {
        "title": "NullPointerException in PaymentController",
        "level": "error",
        "project": { "name": "checkout-api" }
      }
    }
  }')
if [ "$status" = "200" ]; then
  echo -e "  ${GREEN}✓${RESET} Sentry issue event sent"
else
  echo -e "  ${YELLOW}✗${RESET} Sentry issue event failed (HTTP $status)"
fi
echo ""

echo -e "${CYAN}Done! Check Kafka UI → http://localhost:8080 to see events.${RESET}"
echo -e "       Flink UI  → http://localhost:8081"
echo ""
