#!/usr/bin/env bash
# Gateway × 本地 APISIX 冒烟：依赖已启动的 devops-server 与 apisix-dev-up.sh
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BASE="${DEVOPS_BASE_URL:-http://127.0.0.1:8080}"
ENV_FILE="${ROOT}/etc/apisix.dev.env"

if [[ -f "$ENV_FILE" ]]; then
  # shellcheck disable=SC1090
  source "$ENV_FILE"
fi

ADMIN_URL="${APISIX_ADMIN_URL:-http://127.0.0.1:9180}"
ADMIN_KEY="${APISIX_ADMIN_KEY:-edd1c9f034335f136f87ad84b625c8f1}"
USER="${DEVOPS_USER:-admin}"
PASS="${DEVOPS_PASS:-123456}"

echo "== check APISIX Admin =="
curl -sf -H "X-API-KEY: ${ADMIN_KEY}" "${ADMIN_URL}/apisix/admin/routes" >/dev/null
echo "  ok ${ADMIN_URL}"

echo "== login =="
TOKEN=$(curl -sf -X POST "${BASE}/api/devops-server/v1/token" \
  -H 'Content-Type: application/json' \
  -d "{\"issuer\":\"password\",\"parameter\":{\"username\":\"${USER}\",\"password\":\"${PASS}\"}}" \
  | python3 -c 'import sys,json; print(json.load(sys.stdin).get("access_token",""))')
[[ -n "$TOKEN" ]] || { echo "login failed" >&2; exit 1; }
AUTH="Authorization: Bearer ${TOKEN}"

echo "== find or create gateway =="
GW_ID=$(curl -sf "${BASE}/api/devops-server/v1/gateway?page_size=50" -H "$AUTH" \
  | python3 -c 'import sys,json; items=json.load(sys.stdin).get("items") or [];
print(next((g["facility_id"] for g in items if g.get("name")=="local-apisix-e2e"), ""))')

if [[ -z "$GW_ID" ]]; then
  ENV_ID=$(curl -sf "${BASE}/api/devops-server/v1/environment?page_size=20" -H "$AUTH" \
    | python3 -c 'import sys,json; items=json.load(sys.stdin).get("items") or [];
print(next((e["id"] for e in items if e.get("name")=="dev"), items[0]["id"] if items else ""))')
  [[ -n "$ENV_ID" ]] || { echo "no environment" >&2; exit 1; }

  NAME="apisix_admin_key_$(date +%s)"
  SID=$(curl -sf -X POST "${BASE}/api/devops-server/v1/secret" -H "$AUTH" -H 'Content-Type: application/json' \
    -d "{\"secret_name\":\"${NAME}\",\"secret_desc\":\"APISIX Admin Key smoke\",\"secret_kind\":\"token\",\"domain\":\"ops\",\"secret_value\":\"${ADMIN_KEY}\"}" \
    | python3 -c 'import sys,json; print(json.load(sys.stdin).get("id",""))')
  [[ -n "$SID" ]] || { echo "create secret failed" >&2; exit 1; }

  GW_ID=$(curl -sf -X POST "${BASE}/api/devops-server/v1/gateway" -H "$AUTH" -H 'Content-Type: application/json' \
    -d "{\"environment_id\":\"${ENV_ID}\",\"name\":\"local-apisix-e2e\",\"engine\":\"apisix\",\"share_mode\":\"shared\",\"protocol\":\"http\",\"port\":9180,\"address\":\"${ADMIN_URL}\",\"dataplane_url\":\"${APISIX_DATAPLANE_URL:-http://127.0.0.1:9080}\",\"metrics_url\":\"${APISIX_METRICS_URL:-http://127.0.0.1:9091/apisix/prometheus/metrics}\",\"auth_type\":\"token\",\"credential_secret_id\":\"${SID}\",\"enabled\":true,\"status\":\"active\"}" \
    | python3 -c 'import sys,json; print(json.load(sys.stdin).get("facility_id",""))')
fi
[[ -n "$GW_ID" ]] || { echo "gateway missing" >&2; exit 1; }
echo "  gateway ${GW_ID}"

echo "== probe =="
curl -sf -X POST "${BASE}/api/devops-server/v1/gateway/${GW_ID}/probe" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' \
  | python3 -c 'import sys,json; p=json.load(sys.stdin); assert p.get("connected") and p.get("written") is True, p; print("  connected", p.get("connected"), "version", p.get("version"), "written", p.get("written"))'

echo "== routes / orphan =="
curl -sf "${BASE}/api/devops-server/v1/gateway/${GW_ID}/routes" -H "$AUTH" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); items=d.get("items") or []; assert (d.get("probe") or {}).get("connected"), d.get("probe"); orph=[r for r in items if r.get("orphan")]; managed=[r for r in items if r.get("managed")]; print(f"  routes={len(items)} managed={len(managed)} orphan={len(orph)}"); assert any(r.get("id")=="devops-orphan-lane" and r.get("orphan") for r in items), items'

echo "== upstreams =="
curl -sf "${BASE}/api/devops-server/v1/gateway/${GW_ID}/upstreams" -H "$AUTH" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); assert (d.get("probe") or {}).get("connected"), d.get("probe"); items=d.get("items") or []; print(f"  upstreams={len(items)}"); assert len(items)>=1, items'

echo "== metrics =="
curl -sf "${BASE}/api/devops-server/v1/gateway/${GW_ID}/metrics" -H "$AUTH" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); print("  available", d.get("available"), "source", d.get("source"), "msg", d.get("message"))'

echo "SMOKE PASS gateway=${GW_ID}"
