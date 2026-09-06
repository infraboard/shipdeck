#!/usr/bin/env bash
# 全链路发布 × Gateway：双服务成员 → shared tag → sync_entry → ack_verify → complete 清 tag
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
TS="$(date +%s)"
LANE_A="rp-smoke-a-${TS}"
LANE_B="rp-smoke-b-${TS}"

UNIT_A1="" UNIT_A2="" UNIT_B1="" UNIT_B2="" PROG_ID=""

cleanup() {
  local code=$?
  set +e
  if [[ -n "${PROG_ID:-}" ]]; then
    curl -sf -X POST "${BASE}/api/devops-server/v1/release_program/${PROG_ID}/cancel" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' >/dev/null || true
  fi
  for id in "${UNIT_A1:-}" "${UNIT_A2:-}" "${UNIT_B1:-}" "${UNIT_B2:-}"; do
    [[ -n "$id" ]] && curl -sf -X DELETE "${BASE}/api/devops-server/v1/deploy_unit/${id}" -H "$AUTH" >/dev/null || true
  done
  for lane in "${LANE_A}" "${LANE_B}"; do
    curl -sf -X DELETE "${ADMIN_URL}/apisix/admin/routes/${lane}" -H "X-API-KEY: ${ADMIN_KEY}" >/dev/null || true
    curl -sf -X DELETE "${ADMIN_URL}/apisix/admin/upstreams/${lane}" -H "X-API-KEY: ${ADMIN_KEY}" >/dev/null || true
  done
  exit "$code"
}
trap cleanup EXIT

echo "== check APISIX =="
curl -sf -H "X-API-KEY: ${ADMIN_KEY}" "${ADMIN_URL}/apisix/admin/routes" >/dev/null
echo "  ok"

echo "== login =="
TOKEN=$(curl -sf -X POST "${BASE}/api/devops-server/v1/token" \
  -H 'Content-Type: application/json' \
  -d "{\"issuer\":\"password\",\"parameter\":{\"username\":\"${USER}\",\"password\":\"${PASS}\"}}" \
  | python3 -c 'import sys,json; print(json.load(sys.stdin).get("access_token",""))')
AUTH="Authorization: Bearer ${TOKEN}"

echo "== resolve gateway / services =="
read -r GW_ID ENV_ID <<<"$(curl -sf "${BASE}/api/devops-server/v1/gateway?page_size=50" -H "$AUTH" \
  | python3 -c 'import sys,json; items=json.load(sys.stdin).get("items") or [];
g=next((x for x in items if x.get("name")=="local-apisix-e2e"), items[0] if items else None)
assert g, "run apisix-gateway-smoke first"
print(g["facility_id"], g["environment_id"])')"

# 从应用下取 ≥2 个真实服务（DeployUnit 可能尚未覆盖第二个服务）
APP_ID=$(curl -sf "${BASE}/api/devops-server/v1/application?page_size=10" -H "$AUTH" \
  | python3 -c 'import sys,json; items=json.load(sys.stdin).get("items") or []; assert items, "need application"; print(items[0]["id"])')
read -r SVC_A SVC_B <<<"$(curl -sf "${BASE}/api/devops-server/v1/application/${APP_ID}/services?page_size=50" -H "$AUTH" \
  | python3 -c 'import sys,json; items=json.load(sys.stdin).get("items") or []; assert len(items)>=2, "need >=2 app services"; print(items[0]["id"], items[1]["id"])')"
echo "  gw=${GW_ID} env=${ENV_ID} app=${APP_ID} svc_a=${SVC_A} svc_b=${SVC_B}"

create_pair() {
  local svc="$1" lane="$2" prefix="$3"
  local a_raw b_raw a b
  a_raw=$(curl -s -w "\n%{http_code}" -X POST "${BASE}/api/devops-server/v1/deploy_unit" -H "$AUTH" -H 'Content-Type: application/json' -d "{
    \"namespace\":\"default\",\"app_id\":\"${APP_ID}\",\"service_id\":\"${svc}\",\"environment_id\":\"${ENV_ID}\",\"env_name\":\"dev\",
    \"name\":\"${prefix}-a-${TS}\",\"platform\":\"vm\",\"kind\":\"process\",\"instance_model\":\"hosts\",
    \"capacity_class\":\"standard\",\"release_shape\":\"multi_slot\",\"slot_role\":\"slot_a\",\"lane_id\":\"${lane}\",
    \"exposure\":{\"enabled\":true,\"type\":\"http\",\"path_prefix\":\"/${lane}/*\",\"hosts\":[\"${prefix}.local\"],\"ports\":[{\"name\":\"http\",\"port\":80,\"target_port\":8080,\"protocol\":\"TCP\"}]},
    \"traffic_binding\":{\"provider\":\"apisix\",\"gateway_facility_ref\":\"${GW_ID}\",\"backend_ref\":\"127.0.0.1:18081\",\"is_active\":true},
    \"target\":{\"facility_pool\":\"default\"},\"workload_spec\":{\"replicas\":1}
  }")
  [[ "$(printf '%s' "$a_raw" | tail -n1)" == "200" ]] || { echo "create slot_a failed: $(printf '%s' "$a_raw" | sed '$d')" >&2; exit 1; }
  a=$(printf '%s' "$a_raw" | sed '$d' | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
  b_raw=$(curl -s -w "\n%{http_code}" -X POST "${BASE}/api/devops-server/v1/deploy_unit" -H "$AUTH" -H 'Content-Type: application/json' -d "{
    \"namespace\":\"default\",\"app_id\":\"${APP_ID}\",\"service_id\":\"${svc}\",\"environment_id\":\"${ENV_ID}\",\"env_name\":\"dev\",
    \"name\":\"${prefix}-b-${TS}\",\"platform\":\"vm\",\"kind\":\"process\",\"instance_model\":\"hosts\",
    \"capacity_class\":\"standard\",\"release_shape\":\"multi_slot\",\"slot_role\":\"slot_b\",\"lane_id\":\"${lane}\",
    \"exposure\":{\"enabled\":true,\"type\":\"http\",\"path_prefix\":\"/${lane}/*\",\"hosts\":[\"${prefix}.local\"],\"ports\":[{\"name\":\"http\",\"port\":80,\"target_port\":8080,\"protocol\":\"TCP\"}]},
    \"traffic_binding\":{\"provider\":\"apisix\",\"gateway_facility_ref\":\"${GW_ID}\",\"backend_ref\":\"127.0.0.1:18082\",\"is_active\":false},
    \"target\":{\"facility_pool\":\"default\"},\"workload_spec\":{\"replicas\":1}
  }")
  [[ "$(printf '%s' "$b_raw" | tail -n1)" == "200" ]] || { echo "create slot_b failed: $(printf '%s' "$b_raw" | sed '$d')" >&2; exit 1; }
  b=$(printf '%s' "$b_raw" | sed '$d' | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
  echo "$a $b"
}

echo "== create lanes =="
read -r UNIT_A1 UNIT_A2 <<<"$(create_pair "$SVC_A" "$LANE_A" "rp-a")"
read -r UNIT_B1 UNIT_B2 <<<"$(create_pair "$SVC_B" "$LANE_B" "rp-b")"
echo "  lane_a units ${UNIT_A1}/${UNIT_A2}"
echo "  lane_b units ${UNIT_B1}/${UNIT_B2}"

echo "== create release_program =="
PROG_JSON=$(curl -s -w "\n%{http_code}" -X POST "${BASE}/api/devops-server/v1/release_program" -H "$AUTH" -H 'Content-Type: application/json' -d "{
  \"name\":\"rp-smoke-${TS}\",
  \"namespace\":\"default\",
  \"environment_id\":\"${ENV_ID}\",
  \"session_type\":\"canary\",
  \"entry_service_id\":\"${SVC_A}\",
  \"entry_lane_id\":\"${LANE_A}\",
  \"members\":[
    {\"service_id\":\"${SVC_A}\",\"lane_id\":\"${LANE_A}\",\"order\":0,\"phase\":\"edge\"},
    {\"service_id\":\"${SVC_B}\",\"lane_id\":\"${LANE_B}\",\"order\":0,\"phase\":\"core\"}
  ]
}")
PROG_CODE=$(printf '%s' "$PROG_JSON" | tail -n1)
PROG_BODY=$(printf '%s' "$PROG_JSON" | sed '$d')
[[ "$PROG_CODE" == "200" ]] || { echo "create program failed HTTP ${PROG_CODE}: ${PROG_BODY}" >&2; exit 1; }

read -r PROG_ID RELEASE_TAG SESS_A SESS_B <<<"$(printf '%s' "$PROG_BODY" | python3 -c '
import sys,json
d=json.load(sys.stdin)
ms=d.get("members") or []
assert len(ms)==2 and d.get("release_tag"), d
print(d["id"], d["release_tag"], ms[0]["session_id"], ms[1]["session_id"])
')"
echo "  program=${PROG_ID} tag=${RELEASE_TAG}"
echo "  sessions ${SESS_A} / ${SESS_B}"

echo "== complete blocked before verify =="
BLK=$(curl -s -w "\n%{http_code}" -X POST "${BASE}/api/devops-server/v1/release_program/${PROG_ID}/complete" -H "$AUTH" -H 'Content-Type: application/json' -d '{}')
BLK_CODE=$(printf '%s' "$BLK" | tail -n1)
[[ "$BLK_CODE" != "200" ]] || { echo "complete should block" >&2; exit 1; }
echo "  blocked ok HTTP ${BLK_CODE}"

echo "== promote entry lane (create APISIX serving route) =="
curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_A}/action" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"action":"promote_weight","weight_percent":10}' \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); top=d.get("traffic_op") or {}; assert top.get("executed") is True, d; print("  promote executed", top.get("weight_percent"))'

echo "== ack_verify both members =="
for sid in "$SESS_A" "$SESS_B"; do
  curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${sid}/action" -H "$AUTH" -H 'Content-Type: application/json' \
    -d '{"action":"ack_verify"}' >/dev/null
done
echo "  verified"

echo "== complete still blocked without entry sync =="
BLK2=$(curl -s -w "\n%{http_code}" -X POST "${BASE}/api/devops-server/v1/release_program/${PROG_ID}/complete" -H "$AUTH" -H 'Content-Type: application/json' -d '{}')
BLK2_CODE=$(printf '%s' "$BLK2" | tail -n1)
BLK2_BODY=$(printf '%s' "$BLK2" | sed '$d')
[[ "$BLK2_CODE" != "200" ]] || { echo "should require entry sync: ${BLK2_BODY}" >&2; exit 1; }
printf '%s' "$BLK2_BODY" | python3 -c 'import sys,json; d=json.load(sys.stdin); msg=str(d.get("message") or d); assert ("染色" in msg) or ("入口" in msg), d; print("  entry sync required ok")'

echo "== sync_entry_gateway =="
curl -sf -X POST "${BASE}/api/devops-server/v1/release_program/${PROG_ID}/sync_entry_gateway" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); assert (d.get("summary") or {}).get("entry_gateway_synced") is True, d; print("  entry synced", d.get("summary",{}).get("entry_gateway_synced"))'

echo "== admin route has x-release-tag =="
curl -sf -H "X-API-KEY: ${ADMIN_KEY}" "${ADMIN_URL}/apisix/admin/routes/${LANE_A}" \
  | python3 -c "import sys,json; d=json.load(sys.stdin); v=d.get('value') or d; plugins=(v.get('plugins') or {}); pr=plugins.get('proxy-rewrite') or {}; headers=((pr.get('headers') or {}).get('set') or pr.get('headers') or {});
tag=headers.get('x-release-tag') or headers.get('X-Release-Tag')
print('  tag', tag); assert tag=='${RELEASE_TAG}', headers"

echo "== complete =="
curl -sf -X POST "${BASE}/api/devops-server/v1/release_program/${PROG_ID}/complete" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); assert d.get("status")=="completed", d; print("  status", d.get("status"))'
PROG_ID=""

echo "== entry tag cleared =="
curl -sf -H "X-API-KEY: ${ADMIN_KEY}" "${ADMIN_URL}/apisix/admin/routes/${LANE_A}" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); v=d.get("value") or d; plugins=(v.get("plugins") or {}); pr=plugins.get("proxy-rewrite") or {}; headers=((pr.get("headers") or {}).get("set") or pr.get("headers") or {});
tag=headers.get("x-release-tag") or headers.get("X-Release-Tag") or ""
print("  tag after complete", repr(tag)); assert not tag, headers'

echo "SMOKE PASS release_program tag was set and cleared via gateway"
