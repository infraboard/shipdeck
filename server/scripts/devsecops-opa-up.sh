#!/usr/bin/env bash
# Local OPA for the devsecops stage gate monitor. Docker image is already pulled locally.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
NAME="${SHIPDECK_OPA_CONTAINER:-shipdeck-opa}"
PORT="${SHIPDECK_OPA_PORT:-18181}"
docker rm -f "$NAME" >/dev/null 2>&1 || true
docker run -d --rm --name "$NAME" -p "${PORT}:8181" \
  -v "${ROOT}/deploy/devsecops/opa:/policies:ro" \
  openpolicyagent/opa:latest run --server --addr=0.0.0.0:8181 --log-level=error /policies
for i in $(seq 1 30); do
  if curl -sf "http://127.0.0.1:${PORT}/health" >/dev/null; then
    echo "OPA ready: http://127.0.0.1:${PORT} (container ${NAME})"
    exit 0
  fi
  sleep 0.5
done
echo "OPA did not become healthy; docker logs ${NAME}" >&2
exit 1
