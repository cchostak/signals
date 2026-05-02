#!/usr/bin/env bash
# postmortem_export.sh — Export the most recent resolved incident as a markdown postmortem.
# Usage: bash scripts/postmortem_export.sh [API_URL] [output file]

set -euo pipefail

API_URL="${1:-http://localhost:8088}"
OUTPUT="${2:-postmortem.md}"

echo "Fetching most recent resolved incident..."
INCIDENT_ID=$(curl -sf "$API_URL/api/v1/incidents?status=resolved&limit=1" | \
  python3 -c "import sys,json; data=json.load(sys.stdin); print(data['incidents'][0]['id'] if data['incidents'] else '')")

if [ -z "$INCIDENT_ID" ]; then
  echo "No resolved incidents found."
  exit 0
fi

echo "Exporting postmortem for incident $INCIDENT_ID..."
curl -sf -X POST "$API_URL/api/v1/incidents/$INCIDENT_ID/postmortem" -o "$OUTPUT"
echo "Postmortem written to $OUTPUT"
