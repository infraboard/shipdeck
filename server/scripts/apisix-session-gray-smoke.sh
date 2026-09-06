#!/usr/bin/env bash
# 发布会话灰度 × Gateway × APISIX：multi_slot 泳道 → gray session → whitelist → switch → complete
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
LANE="gray-smoke-${TS}"

BLUE_ID="" GREEN_ID="" SESS_ID="" EPHEMERAL_ID=""

cleanup() {
  local code=$?
  set +e
  if [[ -n "${SESS_ID:-}" ]]; then
    curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/cancel" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' >/dev/null || true
  fi
  if [[ -n "${EPHEMERAL_ID:-}" ]]; then
    curl -sf -X DELETE "${BASE}/api/devops-server/v1/deploy_unit/${EPHEMERAL_ID}" -H "$AUTH" >/dev/null || true
  fi
  if [[ -n "${BLUE_ID:-}" ]]; then
    curl -sf -X DELETE "${BASE}/api/devops-server/v1/deploy_unit/${BLUE_ID}" -H "$AUTH" >/dev/null || true
  fi
  if [[ -n "${GREEN_ID:-}" ]]; then
    curl -sf -X DELETE "${BASE}/api/devops-server/v1/deploy_unit/${GREEN_ID}" -H "$AUTH" >/dev/null || true
  fi
  curl -sf -X DELETE "${ADMIN_URL}/apisix/admin/routes/${LANE}" -H "X-API-KEY: ${ADMIN_KEY}" >/dev/null || true
  curl -sf -X DELETE "${ADMIN_URL}/apisix/admin/upstreams/${LANE}" -H "X-API-KEY: ${ADMIN_KEY}" >/dev/null || true
  curl -sf -X DELETE "${ADMIN_URL}/apisix/admin/routes/${LANE}--gray" -H "X-API-KEY: ${ADMIN_KEY}" >/dev/null || true
  curl -sf -X DELETE "${ADMIN_URL}/apisix/admin/upstreams/${LANE}--gray" -H "X-API-KEY: ${ADMIN_KEY}" >/dev/null || true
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
      \"exposure\":{\"enabled\":true,\"type\":\"http\",\"path_prefix\":\"/${LANE}/*\",\"hosts\":[\"gray-smoke.local\"],\"ports\":[{\"name\":\"http\",\"port\":80,\"target_port\":8080,\"protocol\":\"TCP\"}]},
      \"traffic_binding\":{\"provider\":\"apisix\",\"gateway_facility_ref\":\"${GW_ID}\",\"backend_ref\":\"${backend}\",\"is_active\":${active}},
      \"target\":{\"facility_pool\":\"default\"},
      \"workload_spec\":{\"replicas\":1}
    }" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])'
}

echo "== create slot_a / slot_b =="
BLUE_ID=$(create_du "gray-smoke-a-${TS}" slot_a "127.0.0.1:18081" true)
GREEN_ID=$(create_du "gray-smoke-b-${TS}" slot_b "127.0.0.1:18082" false)
echo "  slot_a=${BLUE_ID} slot_b=${GREEN_ID} lane=${LANE}"

echo "== create gray release session =="
SESS_JSON=$(curl -s -w "\n%{http_code}" -X POST "${BASE}/api/devops-server/v1/release_session" -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"namespace\":\"default\",\"service_id\":\"${SVC_ID}\",\"environment_id\":\"${ENV_ID}\",\"session_type\":\"gray\",\"lane_id\":\"${LANE}\",\"remark\":\"gray smoke\"}")
SESS_CODE=$(printf '%s' "$SESS_JSON" | tail -n1)
SESS_BODY=$(printf '%s' "$SESS_JSON" | sed '$d')
[[ "$SESS_CODE" == "200" ]] || { echo "create session failed HTTP ${SESS_CODE}: ${SESS_BODY}" >&2; exit 1; }
read -r SESS_ID EPHEMERAL_ID <<<"$(printf '%s' "$SESS_BODY" | python3 -c 'import sys,json; d=json.load(sys.stdin); print(d["id"], (d.get("progress") or {}).get("ephemeral_gray_unit_id",""))')"
[[ -n "$SESS_ID" && -n "$EPHEMERAL_ID" ]] || { echo "missing session/ephemeral: ${SESS_BODY}" >&2; exit 1; }
echo "  session=${SESS_ID} ephemeral=${EPHEMERAL_ID}"

echo "== reject switch to gray =="
REJ=$(curl -s -w "\n%{http_code}" -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/action" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"action":"switch_traffic","to_slot_role":"gray"}')
REJ_CODE=$(printf '%s' "$REJ" | tail -n1)
REJ_BODY=$(printf '%s' "$REJ" | sed '$d')
[[ "$REJ_CODE" != "200" ]] || { echo "switch to gray should fail: ${REJ_BODY}" >&2; exit 1; }
printf '%s' "$REJ_BODY" | python3 -c 'import sys,json; d=json.load(sys.stdin); msg=str(d.get("message") or ""); assert "gray" in msg.lower() or "不能" in msg, d; print("  rejected ok")'

echo "== apply_whitelist =="
curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/action" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"action":"apply_whitelist","whitelist":{"uids":["smoke-uid-1"],"headers":{"X-Gray-Flag":"1"}}}' \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); top=(d.get("traffic_op") or d); print("  executed", top.get("executed"), "kind", top.get("kind")); assert top.get("executed") is True, d'

echo "== admin gray route exists =="
curl -sf -H "X-API-KEY: ${ADMIN_KEY}" "${ADMIN_URL}/apisix/admin/routes/${LANE}--gray" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); v=d.get("value") or d; assert v.get("id") or v.get("uri") or v.get("priority") is not None, d; print("  gray route ok priority", v.get("priority"))'

echo "== switch_traffic -> slot_b =="
curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/action" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"action":"switch_traffic","to_slot_role":"slot_b"}' \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); top=d.get("traffic_op") or {}; print("  executed", top.get("executed"), "to", top.get("to_slot_role")); assert top.get("executed") is True and top.get("to_slot_role")=="slot_b", d'

echo "== observe =="
curl -sf "${BASE}/api/devops-server/v1/traffic/observe?service_id=${SVC_ID}&environment_id=${ENV_ID}&lane_id=${LANE}" -H "$AUTH" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); w=d.get("weights") or {}; print("  weights", w, "gw", d.get("gateway_facility_ref")); assert w.get("slot_b",0)>0 and w.get("slot_a",0)==0, w'

echo "== ack_verify + complete =="
curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/action" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"action":"ack_verify"}' >/dev/null
curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/complete" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); assert d.get("status")=="completed", d; assert not (d.get("progress") or {}).get("ephemeral_gray_unit_id"), d; print("  completed, ephemeral cleared")'
SESS_ID=""  # completed; skip cancel in cleanup
EPHEMERAL_ID=""

echo "== gray route deleted =="
CODE=$(curl -s -o /tmp/gray-route.json -w "%{http_code}" -H "X-API-KEY: ${ADMIN_KEY}" "${ADMIN_URL}/apisix/admin/routes/${LANE}--gray" || true)
if [[ "$CODE" == "404" ]]; then
  echo "  gone (HTTP 404)"
else
  python3 - <<'PY'
import json
d=json.load(open("/tmp/gray-route.json"))
# some APISIX builds return error object with message
msg=str(d.get("error_msg") or d.get("message") or d)
if "404" in msg or "not found" in msg.lower():
    print("  gone via error body")
else:
    raise SystemExit(f"gray route still present HTTP body={d}")
PY
fi

echo "== gateway routes managed serving =="
curl -sf "${BASE}/api/devops-server/v1/gateway/${GW_ID}/routes" -H "$AUTH" \
  | python3 -c "import sys,json; items=(json.load(sys.stdin).get('items') or []); hit=[r for r in items if r.get('id')=='${LANE}']; print('  serving managed', bool(hit and hit[0].get('managed'))); assert hit and hit[0].get('managed'), items"

echo "SMOKE PASS gray session lane=${LANE} gateway=${GW_ID}"
