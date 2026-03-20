#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
PROTO_DIR="${ROOT_DIR}/api/grpc"

protoc \
  --go_out="${ROOT_DIR}" \
  --go-grpc_out="${ROOT_DIR}" \
  --proto_path="${PROTO_DIR}" \
  "${PROTO_DIR}/router.proto"

echo "Generated Go gRPC stubs from router.proto"
