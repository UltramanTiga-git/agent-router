#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

RUN_DIR="${ROOT_DIR}/.local-run"
LOG_DIR="${RUN_DIR}/logs"
PID_DIR="${RUN_DIR}/pids"
mkdir -p "${LOG_DIR}" "${PID_DIR}"

TIMEOUT_SECONDS="${TIMEOUT_SECONDS:-120}"
ROUTER_URL="${ROUTER_URL:-http://localhost:8080}"
DECOMPOSER_URL="${DECOMPOSER_URL:-http://localhost:8081}"
SCORER_URL="${RANK_MODEL_URL:-http://localhost:8090/score}"

require_cmd() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "Error: missing required command: $1"
    exit 1
  fi
}

wait_http_ok() {
  local url="$1"
  local name="$2"
  local start_ts now_ts elapsed
  start_ts="$(date +%s)"
  until curl -fsS "${url}" >/dev/null 2>&1; do
    now_ts="$(date +%s)"
    elapsed="$((now_ts - start_ts))"
    if [ "${elapsed}" -ge "${TIMEOUT_SECONDS}" ]; then
      echo "Error: ${name} not ready within ${TIMEOUT_SECONDS}s (${url})"
      return 1
    fi
    sleep 2
  done
}

wait_decomposer_ok() {
  local url="$1"
  local start_ts now_ts elapsed
  start_ts="$(date +%s)"
  until curl -fsS -X POST "${url}/decompose" -H "Content-Type: application/json" -d '{"task":"health check"}' >/dev/null 2>&1; do
    now_ts="$(date +%s)"
    elapsed="$((now_ts - start_ts))"
    if [ "${elapsed}" -ge "${TIMEOUT_SECONDS}" ]; then
      echo "Error: decomposer not ready within ${TIMEOUT_SECONDS}s (${url})"
      return 1
    fi
    sleep 2
  done
}

is_pid_running() {
  local pid="$1"
  kill -0 "${pid}" >/dev/null 2>&1
}

start_if_needed() {
  local name="$1"
  local cmd="$2"
  local pid_file="${PID_DIR}/${name}.pid"
  local log_file="${LOG_DIR}/${name}.log"

  if [ -f "${pid_file}" ]; then
    local old_pid
    old_pid="$(cat "${pid_file}")"
    if [ -n "${old_pid}" ] && is_pid_running "${old_pid}"; then
      echo "${name} already running (pid=${old_pid})"
      return 0
    fi
  fi

  echo "Starting ${name}..."
  nohup bash -lc "${cmd}" >"${log_file}" 2>&1 &
  local new_pid="$!"
  echo "${new_pid}" > "${pid_file}"
  echo "${name} started (pid=${new_pid}, log=${log_file})"
}

require_cmd go
require_cmd python3
require_cmd curl

echo "[1/5] Checking Python dependencies..."
python3 - <<'PY'
import importlib.util
missing = []
for mod in ("flask",):
    if importlib.util.find_spec(mod) is None:
        missing.append(mod)
if missing:
    raise SystemExit("Missing Python modules: " + ", ".join(missing))
print("Python deps OK")
PY

echo "[2/5] Starting local services..."
start_if_needed "decomposer" "cd \"${ROOT_DIR}\" && python3 planner/task_decomposer.py"
start_if_needed "http_model_scorer" "cd \"${ROOT_DIR}\" && python3 examples/http_model_scorer/app.py"
start_if_needed "router" "cd \"${ROOT_DIR}\" && STORE=\"${STORE:-memory}\" PLUGIN_DIR=\"${PLUGIN_DIR:-./plugins}\" DECOMPOSER_URL=\"${DECOMPOSER_URL}\" VECTOR_URL=\"${VECTOR_URL:-http://localhost:8082}\" RETRIEVAL_OPTIONAL=\"${RETRIEVAL_OPTIONAL:-true}\" RANK_STRATEGY=\"${RANK_STRATEGY:-http_model}\" RANK_MODEL_URL=\"${SCORER_URL}\" ADDR=\"${ADDR:-:8080}\" go run ./cmd"

echo "[3/5] Waiting for health endpoints..."
wait_decomposer_ok "${DECOMPOSER_URL}"
wait_http_ok "${SCORER_URL}" "http_model_scorer"
wait_http_ok "${ROUTER_URL}/health" "router"

echo "[4/5] Running PlanTask demo..."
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

echo "[5/5] Demo response:"
echo "${PLAN_RESPONSE}"
echo
echo "Local mode is ready."
echo "Logs: ${LOG_DIR}"
echo "Stop all local services with:"
echo "  ./scripts/stop_local.sh"
