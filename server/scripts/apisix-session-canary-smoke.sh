#!/usr/bin/env bash
# 发布会话金丝雀 × Gateway × APISIX：multi_slot → canary session → promote 20% → promote 0% → observe → complete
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
LANE="canary-smoke-${TS}"

SLOT_A="" SLOT_B="" SESS_ID=""

cleanup() {
  local code=$?
  set +e
  if [[ -n "${SESS_ID:-}" ]]; then
    curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/cancel" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' >/dev/null || true
  fi
  if [[ -n "${SLOT_A:-}" ]]; then
    curl -sf -X DELETE "${BASE}/api/devops-server/v1/deploy_unit/${SLOT_A}" -H "$AUTH" >/dev/null || true
  fi
  if [[ -n "${SLOT_B:-}" ]]; then
    curl -sf -X DELETE "${BASE}/api/devops-server/v1/deploy_unit/${SLOT_B}" -H "$AUTH" >/dev/null || true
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
      \"release_shape\":\"multi_slot\",
      \"slot_role\":\"${role}\",
      \"lane_id\":\"${LANE}\",
      \"exposure\":{\"enabled\":true,\"type\":\"http\",\"path_prefix\":\"/${LANE}/*\",\"hosts\":[\"canary-smoke.local\"],\"ports\":[{\"name\":\"http\",\"port\":80,\"target_port\":8080,\"protocol\":\"TCP\"}]},
      \"traffic_binding\":{\"provider\":\"apisix\",\"gateway_facility_ref\":\"${GW_ID}\",\"backend_ref\":\"${backend}\",\"is_active\":${active}},
      \"target\":{\"facility_pool\":\"default\"},
      \"workload_spec\":{\"replicas\":1}
    }" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])'
}

echo "== create slot_a / slot_b =="
SLOT_A=$(create_du "canary-smoke-a-${TS}" slot_a "127.0.0.1:18081" true)
SLOT_B=$(create_du "canary-smoke-b-${TS}" slot_b "127.0.0.1:18082" false)
echo "  slot_a=${SLOT_A} slot_b=${SLOT_B} lane=${LANE}"

echo "== create canary release session =="
SESS_JSON=$(curl -s -w "\n%{http_code}" -X POST "${BASE}/api/devops-server/v1/release_session" -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"namespace\":\"default\",\"service_id\":\"${SVC_ID}\",\"environment_id\":\"${ENV_ID}\",\"session_type\":\"canary\",\"lane_id\":\"${LANE}\",\"remark\":\"canary smoke\"}")
SESS_CODE=$(printf '%s' "$SESS_JSON" | tail -n1)
SESS_BODY=$(printf '%s' "$SESS_JSON" | sed '$d')
[[ "$SESS_CODE" == "200" ]] || { echo "create session failed HTTP ${SESS_CODE}: ${SESS_BODY}" >&2; exit 1; }
SESS_ID=$(printf '%s' "$SESS_BODY" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
echo "  session=${SESS_ID}"

echo "== promote_weight 20% =="
curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/action" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"action":"promote_weight","weight_percent":20}' \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); top=d.get("traffic_op") or {}; print("  executed", top.get("executed"), "weight", top.get("weight_percent")); assert top.get("executed") is True and top.get("weight_percent")==20, d'

echo "== observe 20% =="
curl -sf "${BASE}/api/devops-server/v1/traffic/observe?service_id=${SVC_ID}&environment_id=${ENV_ID}&lane_id=${LANE}" -H "$AUTH" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); w=d.get("weights") or {}; print("  weights", w); assert w.get("slot_b")==20 and w.get("slot_a")==80, w'

echo "== promote_weight 0% (rollback) =="
curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/action" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"action":"promote_weight","weight_percent":0}' \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); top=d.get("traffic_op") or {}; print("  executed", top.get("executed"), "weight", top.get("weight_percent")); assert top.get("executed") is True and top.get("weight_percent")==0, d'

echo "== observe 0% =="
curl -sf "${BASE}/api/devops-server/v1/traffic/observe?service_id=${SVC_ID}&environment_id=${ENV_ID}&lane_id=${LANE}" -H "$AUTH" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); w=d.get("weights") or {}; print("  weights", w, "gw", d.get("gateway_facility_ref")); assert w.get("slot_b",-1)==0 and w.get("slot_a")==100, w'

echo "== complete =="
curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/complete" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); assert d.get("status")=="completed", d; print("  status", d.get("status"))'
SESS_ID=""

echo "== gateway serving route managed =="
curl -sf "${BASE}/api/devops-server/v1/gateway/${GW_ID}/routes" -H "$AUTH" \
  | python3 -c "import sys,json; items=(json.load(sys.stdin).get('items') or []); hit=[r for r in items if r.get('id')=='${LANE}']; print('  managed', bool(hit and hit[0].get('managed'))); assert hit and hit[0].get('managed'), items"

echo "SMOKE PASS canary session lane=${LANE} gateway=${GW_ID}"
