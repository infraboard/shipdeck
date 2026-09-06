#!/usr/bin/env bash
# 启动本地 Vault（dev）并初始化 devops-mflow 策略 / Token / AppRole
set -euo pipefail

NAME="${VAULT_CONTAINER_NAME:-devops-vault}"
ROOT_TOKEN="${VAULT_DEV_ROOT_TOKEN_ID:-devops-root}"
ADDR_HOST="${VAULT_HOST:-127.0.0.1}"
ADDR_PORT="${VAULT_PORT:-8200}"
export VAULT_ADDR="http://${ADDR_HOST}:${ADDR_PORT}"

if ! docker image inspect hashicorp/vault:latest >/dev/null 2>&1; then
  docker pull hashicorp/vault:latest
fi

if docker ps -a --format '{{.Names}}' | grep -qx "$NAME"; then
  docker rm -f "$NAME" >/dev/null
fi

docker run -d --name "$NAME" \
  -p "${ADDR_PORT}:8200" \
  -e "VAULT_DEV_ROOT_TOKEN_ID=${ROOT_TOKEN}" \
  -e 'VAULT_DEV_LISTEN_ADDRESS=0.0.0.0:8200' \
  hashicorp/vault:latest >/dev/null

echo "waiting for vault..."
for _ in $(seq 1 40); do
  if curl -sf "${VAULT_ADDR}/v1/sys/health?standbyok=true" >/dev/null; then
    break
  fi
  sleep 0.25
done
curl -sf "${VAULT_ADDR}/v1/sys/health?standbyok=true" >/dev/null

export VAULT_TOKEN="$ROOT_TOKEN"

curl -sf -X POST -H "X-Vault-Token: ${VAULT_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"options":{"version":"2"}}' \
  "${VAULT_ADDR}/v1/sys/mounts/secret/tune" >/dev/null || true

POLICY_FILE="$(mktemp)"
trap 'rm -f "$POLICY_FILE"' EXIT
cat >"$POLICY_FILE" <<'EOF'
path "secret/data/devops/mflow/*" {
  capabilities = ["create", "update", "read"]
}
path "secret/metadata/devops/mflow/*" {
  capabilities = ["read", "delete", "list", "update"]
}
path "secret/destroy/devops/mflow/*" {
  capabilities = ["update"]
}
EOF
python3 - "$POLICY_FILE" <<'PY' | curl -sf -X PUT -H "X-Vault-Token: ${VAULT_TOKEN}" \
  -H "Content-Type: application/json" \
  --data-binary @- \
  "${VAULT_ADDR}/v1/sys/policies/acl/devops-mflow" >/dev/null
import json, sys
print(json.dumps({"policy": open(sys.argv[1]).read()}))
PY

curl -sf -X POST -H "X-Vault-Token: ${VAULT_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"type":"approle"}' \
  "${VAULT_ADDR}/v1/sys/auth/approle" >/dev/null 2>&1 || true

curl -sf -X POST -H "X-Vault-Token: ${VAULT_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"token_policies":["devops-mflow"],"token_ttl":"1h","token_max_ttl":"4h","secret_id_ttl":"24h"}' \
  "${VAULT_ADDR}/v1/auth/approle/role/devops-secret" >/dev/null

LIMITED=$(curl -sf -X POST -H "X-Vault-Token: ${VAULT_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"policies":["devops-mflow"],"ttl":"24h","renewable":true}' \
  "${VAULT_ADDR}/v1/auth/token/create" | python3 -c 'import sys,json; print(json.load(sys.stdin)["auth"]["client_token"])')

ROLE_ID=$(curl -sf -H "X-Vault-Token: ${VAULT_TOKEN}" \
  "${VAULT_ADDR}/v1/auth/approle/role/devops-secret/role-id" | python3 -c 'import sys,json; print(json.load(sys.stdin)["data"]["role_id"])')
SECRET_ID=$(curl -sf -X POST -H "X-Vault-Token: ${VAULT_TOKEN}" \
  "${VAULT_ADDR}/v1/auth/approle/role/devops-secret/secret-id" | python3 -c 'import sys,json; print(json.load(sys.stdin)["data"]["secret_id"])')

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
ENV_FILE="${ROOT_DIR}/etc/vault.dev.env"
cat >"$ENV_FILE" <<EOF
# 由 scripts/vault-dev-up.sh 生成 — 仅本地联调，勿提交生产凭证
export VAULT_ADDR=${VAULT_ADDR}
export SECRET_VAULT_ENABLED=true
export SECRET_STORAGE_DEFAULT_ENGINE=vault
export SECRET_VAULT_KV_MOUNT=secret
export SECRET_VAULT_PATH_PREFIX=devops/mflow
export VAULT_TOKEN=${LIMITED}
# AppRole（测 AppRole 时: unset VAULT_TOKEN）
export VAULT_ROLE_ID=${ROLE_ID}
export VAULT_SECRET_ID=${SECRET_ID}
export SECRET_VAULT_LIVE=1
EOF

echo "Vault ready: ${VAULT_ADDR}"
echo "Wrote ${ENV_FILE}"
echo "Root token: ${ROOT_TOKEN}"
echo "Limited token: ${LIMITED}"
echo "AppRole role_id: ${ROLE_ID}"
echo
echo "Next:"
echo "  source server/etc/vault.dev.env"
echo "  go test ./server/flow/secret/storage -run Live -count=1 -v"
