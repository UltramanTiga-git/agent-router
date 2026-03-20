#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

COMPOSE_FILE="docker-compose.quickstart.yml"
ROUTER_URL="${ROUTER_URL:-http://localhost:8080}"
TIMEOUT_SECONDS="${TIMEOUT_SECONDS:-120}"

if ! command -v docker >/dev/null 2>&1; then
  echo "Error: docker is not installed or not in PATH."
  echo "Please install Docker Desktop first, then rerun:"
  echo "  ./scripts/deploy_and_demo.sh"
  exit 1
fi

echo "[1/4] Starting quickstart services..."
docker compose -f "${COMPOSE_FILE}" up -d --build

echo "[2/4] Waiting for router health..."
start_ts="$(date +%s)"
until curl -fsS "${ROUTER_URL}/health" >/dev/null 2>&1; do
  now_ts="$(date +%s)"
  elapsed="$((now_ts - start_ts))"
  if [ "${elapsed}" -ge "${TIMEOUT_SECONDS}" ]; then
    echo "Router did not become healthy within ${TIMEOUT_SECONDS}s."
    echo "Tip: inspect logs with:"
    echo "  docker compose -f ${COMPOSE_FILE} logs --tail=200"
    exit 1
  fi
  sleep 2
done

echo "[3/4] Router is healthy. Running PlanTask demo..."
PLAN_PAYLOAD='{
  "task":"Analyze AI startup market in Africa and create a report",
  "dry_run": true,
  "debug_scores": true,
  "force_assignments":{"report":"report_agent"},
  "preferred_agent_ids":["analysis-001","report-001"]
}'

PLAN_RESPONSE="$(curl -fsS -X POST "${ROUTER_URL}/plan" \
  -H "Content-Type: application/json" \
  -d "${PLAN_PAYLOAD}")"

echo "[4/4] Demo response:"
echo "${PLAN_RESPONSE}"
echo
echo "Done. Services are running."
echo "Stop with:"
echo "  docker compose -f ${COMPOSE_FILE} down -v"
