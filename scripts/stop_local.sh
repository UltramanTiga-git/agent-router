#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PID_DIR="${ROOT_DIR}/.local-run/pids"

if [ ! -d "${PID_DIR}" ]; then
  echo "No local pid directory found."
  exit 0
fi

stop_one() {
  local name="$1"
  local pid_file="${PID_DIR}/${name}.pid"
  if [ ! -f "${pid_file}" ]; then
    return 0
  fi
  local pid
  pid="$(cat "${pid_file}")"
  if [ -n "${pid}" ] && kill -0 "${pid}" >/dev/null 2>&1; then
    echo "Stopping ${name} (pid=${pid})..."
    kill "${pid}" >/dev/null 2>&1 || true
  else
    echo "${name} already stopped."
  fi
  rm -f "${pid_file}"
}

stop_one "router"
stop_one "decomposer"
stop_one "http_model_scorer"

echo "Local services stopped."
