#!/usr/bin/env bash
# Gateway × Traffic × 本地 APISIX 整体冒烟：登记网关 → 建蓝绿泳道 → switch/promote/observe → 网关路由可见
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
LANE="traffic-smoke-${TS}"
# APISIX id 字符集：字母数字 ._-
ROUTE_ID="${LANE}"

cleanup() {
  local code=$?
  set +e
  if [[ -n "${BLUE_ID:-}" ]]; then
    curl -sf -X DELETE "${BASE}/api/devops-server/v1/deploy_unit/${BLUE_ID}" -H "$AUTH" >/dev/null || true
  fi
  if [[ -n "${GREEN_ID:-}" ]]; then
    curl -sf -X DELETE "${BASE}/api/devops-server/v1/deploy_unit/${GREEN_ID}" -H "$AUTH" >/dev/null || true
  fi
  curl -sf -X DELETE "${ADMIN_URL}/apisix/admin/routes/${ROUTE_ID}" -H "X-API-KEY: ${ADMIN_KEY}" >/dev/null || true
  curl -sf -X DELETE "${ADMIN_URL}/apisix/admin/upstreams/${ROUTE_ID}" -H "X-API-KEY: ${ADMIN_KEY}" >/dev/null || true
  curl -sf -X DELETE "${ADMIN_URL}/apisix/admin/routes/${ROUTE_ID}--gray" -H "X-API-KEY: ${ADMIN_KEY}" >/dev/null || true
  curl -sf -X DELETE "${ADMIN_URL}/apisix/admin/upstreams/${ROUTE_ID}--gray" -H "X-API-KEY: ${ADMIN_KEY}" >/dev/null || true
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
      \"exposure\":{\"enabled\":true,\"type\":\"http\",\"path_prefix\":\"/${LANE}/*\",\"hosts\":[\"traffic-smoke.local\"],\"ports\":[{\"name\":\"http\",\"port\":80,\"target_port\":8080,\"protocol\":\"TCP\"}]},
      \"traffic_binding\":{\"provider\":\"apisix\",\"gateway_facility_ref\":\"${GW_ID}\",\"backend_ref\":\"${backend}\",\"is_active\":${active}},
      \"target\":{\"facility_pool\":\"default\"},
      \"workload_spec\":{\"replicas\":1}
    }" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])'
}

echo "== create blue/green deploy units =="
BLUE_ID=$(create_du "traffic-smoke-blue-${TS}" blue "127.0.0.1:18081" true)
GREEN_ID=$(create_du "traffic-smoke-green-${TS}" green "127.0.0.1:18082" false)
echo "  blue=${BLUE_ID} green=${GREEN_ID} lane=${LANE}"

echo "== traffic switch -> green =="
SWITCH_JSON=$(curl -s -w "\n%{http_code}" -X POST "${BASE}/api/devops-server/v1/traffic/switch" -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"service_id\":\"${SVC_ID}\",\"environment_id\":\"${ENV_ID}\",\"lane_id\":\"${LANE}\",\"to_slot_role\":\"green\"}")
SWITCH_CODE=$(printf '%s' "$SWITCH_JSON" | tail -n1)
SWITCH_BODY=$(printf '%s' "$SWITCH_JSON" | sed '$d')
[[ "$SWITCH_CODE" == "200" ]] || { echo "switch failed HTTP ${SWITCH_CODE}: ${SWITCH_BODY}" >&2; exit 1; }
printf '%s' "$SWITCH_BODY" | python3 -c 'import sys,json; d=json.load(sys.stdin); assert "switch" in str(d.get("kind","")), d; print("  executed", d.get("executed"), "msg", d.get("message")); assert d.get("to_slot_role")=="green", d; assert d.get("executed") is True, d'

echo "== traffic observe =="
curl -sf "${BASE}/api/devops-server/v1/traffic/observe?service_id=${SVC_ID}&environment_id=${ENV_ID}&lane_id=${LANE}" -H "$AUTH" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); w=d.get("weights") or {}; print("  executed", d.get("executed"), "route", d.get("route_id"), "gw", d.get("gateway_facility_ref"), "weights", w); assert d.get("executed") is True, d; assert w.get("green",0)>0 and w.get("blue",0)==0, w'

echo "== traffic promote 20% (canary-style on blue_green inactive) =="
curl -sf -X POST "${BASE}/api/devops-server/v1/traffic/promote" -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"service_id\":\"${SVC_ID}\",\"environment_id\":\"${ENV_ID}\",\"lane_id\":\"${LANE}\",\"weight_percent\":20}" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); print("  executed", d.get("executed"), "weight", d.get("weight_percent")); assert d.get("executed") is True, d'

echo "== gateway routes show managed lane =="
curl -sf "${BASE}/api/devops-server/v1/gateway/${GW_ID}/routes" -H "$AUTH" \
  | python3 -c "import sys,json; d=json.load(sys.stdin); items=d.get('items') or []; hit=[r for r in items if r.get('id')=='${ROUTE_ID}']; print('  hit', hit[0].get('id') if hit else None, 'managed', hit[0].get('managed') if hit else None); assert hit and hit[0].get('managed'), items"

echo "== admin upstream nodes =="
curl -sf -H "X-API-KEY: ${ADMIN_KEY}" "${ADMIN_URL}/apisix/admin/upstreams/${ROUTE_ID}" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); nodes=((d.get("value") or d).get("nodes")) or {}; print("  nodes", nodes); assert nodes, d'

echo "SMOKE PASS traffic lane=${LANE} gateway=${GW_ID}"
