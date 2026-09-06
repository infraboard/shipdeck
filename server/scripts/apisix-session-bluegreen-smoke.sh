#!/usr/bin/env bash
# 发布会话蓝绿 × Gateway × APISIX：blue_green 泳道 → switch → observe → complete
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
LANE="bg-smoke-${TS}"

BLUE_ID="" GREEN_ID="" SESS_ID=""

cleanup() {
  local code=$?
  set +e
  if [[ -n "${SESS_ID:-}" ]]; then
    curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/cancel" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' >/dev/null || true
  fi
  if [[ -n "${BLUE_ID:-}" ]]; then
    curl -sf -X DELETE "${BASE}/api/devops-server/v1/deploy_unit/${BLUE_ID}" -H "$AUTH" >/dev/null || true
  fi
  if [[ -n "${GREEN_ID:-}" ]]; then
    curl -sf -X DELETE "${BASE}/api/devops-server/v1/deploy_unit/${GREEN_ID}" -H "$AUTH" >/dev/null || true
  fi
  curl -sf -X DELETE "${ADMIN_URL}/apisix/admin/routes/${LANE}" -H "X-API-KEY: ${ADMIN_KEY}" >/dev/null || true
  curl -sf -X DELETE "${ADMIN_URL}/apisix/admin/upstreams/${LANE}" -H "X-API-KEY: ${ADMIN_KEY}" >/dev/null || true
  exit "$code"
}
trap cleanup EXIT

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

echo "== resolve gateway =="
read -r GW_ID ENV_ID <<<"$(curl -sf "${BASE}/api/devops-server/v1/gateway?page_size=50" -H "$AUTH" \
  | python3 -c 'import sys,json; items=json.load(sys.stdin).get("items") or [];
g=next((x for x in items if x.get("name")=="local-apisix-e2e"), items[0] if items else None)
assert g, "no gateway; run apisix-gateway-smoke.sh first"
print(g["facility_id"], g["environment_id"])')"
echo "  gateway ${GW_ID} env ${ENV_ID}"

echo "== resolve app/service =="
read -r APP_ID SVC_ID <<<"$(curl -sf "${BASE}/api/devops-server/v1/deploy_unit?page_size=20" -H "$AUTH" \
  | python3 -c 'import sys,json; items=json.load(sys.stdin).get("items") or [];
assert items, "need at least one deploy unit for app/service ids"
print(items[0]["app_id"], items[0]["service_id"])')"
echo "  app ${APP_ID} service ${SVC_ID}"

create_du() {
  local name="$1" role="$2" backend="$3" active="$4"
  curl -sf -X POST "${BASE}/api/devops-server/v1/deploy_unit" -H "$AUTH" -H 'Content-Type: application/json' \
    -d "{
      \"namespace\":\"default\",
      \"app_id\":\"${APP_ID}\",
      \"service_id\":\"${SVC_ID}\",
      \"environment_id\":\"${ENV_ID}\",
      \"env_name\":\"dev\",
      \"name\":\"${name}\",
      \"platform\":\"vm\",
      \"kind\":\"process\",
      \"instance_model\":\"hosts\",
      \"capacity_class\":\"standard\",
      \"release_shape\":\"blue_green\",
      \"slot_role\":\"${role}\",
      \"lane_id\":\"${LANE}\",
      \"exposure\":{\"enabled\":true,\"type\":\"http\",\"path_prefix\":\"/${LANE}/*\",\"hosts\":[\"bg-smoke.local\"],\"ports\":[{\"name\":\"http\",\"port\":80,\"target_port\":8080,\"protocol\":\"TCP\"}]},
      \"traffic_binding\":{\"provider\":\"apisix\",\"gateway_facility_ref\":\"${GW_ID}\",\"backend_ref\":\"${backend}\",\"is_active\":${active}},
      \"target\":{\"facility_pool\":\"default\"},
      \"workload_spec\":{\"replicas\":1}
    }" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])'
}

echo "== create blue / green =="
BLUE_ID=$(create_du "bg-smoke-blue-${TS}" blue "127.0.0.1:18081" true)
GREEN_ID=$(create_du "bg-smoke-green-${TS}" green "127.0.0.1:18082" false)
echo "  blue=${BLUE_ID} green=${GREEN_ID} lane=${LANE}"

echo "== create blue_green release session =="
SESS_JSON=$(curl -s -w "\n%{http_code}" -X POST "${BASE}/api/devops-server/v1/release_session" -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"namespace\":\"default\",\"service_id\":\"${SVC_ID}\",\"environment_id\":\"${ENV_ID}\",\"session_type\":\"blue_green\",\"lane_id\":\"${LANE}\",\"remark\":\"bg smoke\"}")
SESS_CODE=$(printf '%s' "$SESS_JSON" | tail -n1)
SESS_BODY=$(printf '%s' "$SESS_JSON" | sed '$d')
[[ "$SESS_CODE" == "200" ]] || { echo "create session failed HTTP ${SESS_CODE}: ${SESS_BODY}" >&2; exit 1; }
SESS_ID=$(printf '%s' "$SESS_BODY" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
echo "  session=${SESS_ID}"

echo "== switch_traffic -> green =="
curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/action" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"action":"switch_traffic","to_slot_role":"green"}' \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); top=d.get("traffic_op") or {}; print("  executed", top.get("executed"), "to", top.get("to_slot_role")); assert top.get("executed") is True and top.get("to_slot_role")=="green", d'

echo "== observe =="
curl -sf "${BASE}/api/devops-server/v1/traffic/observe?service_id=${SVC_ID}&environment_id=${ENV_ID}&lane_id=${LANE}" -H "$AUTH" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); w=d.get("weights") or {}; print("  weights", w, "gw", d.get("gateway_facility_ref")); assert w.get("green",0)>0 and w.get("blue",0)==0, w'

echo "== ledger is_active =="
curl -sf "${BASE}/api/devops-server/v1/deploy_unit/${GREEN_ID}" -H "$AUTH" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); assert (d.get("traffic_binding") or {}).get("is_active") is True, d; print("  green is_active True")'
curl -sf "${BASE}/api/devops-server/v1/deploy_unit/${BLUE_ID}" -H "$AUTH" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); assert (d.get("traffic_binding") or {}).get("is_active") is False, d; print("  blue is_active False")'

echo "== complete =="
curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/complete" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); assert d.get("status")=="completed", d; print("  status", d.get("status"))'

echo "== describe visibility after complete =="
curl -sf "${BASE}/api/devops-server/v1/release_session/${SESS_ID}" -H "$AUTH" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin)
ops=d.get("traffic_ops") or []
snaps=(d.get("progress") or {}).get("unit_snapshots") or []
print("  traffic_ops", len(ops), "snapshots", len(snaps), "active_slot", (d.get("progress") or {}).get("active_slot_role"))
assert len(ops) >= 1 and any(o.get("kind")=="switch_traffic" for o in ops), ops
assert len(snaps) >= 2, snaps
assert (d.get("progress") or {}).get("active_slot_role")=="green", d.get("progress")'
SESS_ID=""

echo "== gateway serving managed =="
curl -sf "${BASE}/api/devops-server/v1/gateway/${GW_ID}/routes" -H "$AUTH" \
  | python3 -c "import sys,json; items=(json.load(sys.stdin).get('items') or []); hit=[r for r in items if r.get('id')=='${LANE}']; print('  managed', bool(hit and hit[0].get('managed'))); assert hit and hit[0].get('managed'), items"

echo "SMOKE PASS blue_green session lane=${LANE} gateway=${GW_ID}"
