#!/usr/bin/env bash
# 发布会话办结后可见性：canary promote → complete → Describe 仍含 traffic_ops + unit_snapshots
# 不在断言前删除单元，断言后再 cleanup。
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
LANE="vis-smoke-${TS}"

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
      \"exposure\":{\"enabled\":true,\"type\":\"http\",\"path_prefix\":\"/${LANE}/*\",\"hosts\":[\"vis-smoke.local\"],\"ports\":[{\"name\":\"http\",\"port\":80,\"target_port\":8080,\"protocol\":\"TCP\"}]},
      \"traffic_binding\":{\"provider\":\"apisix\",\"gateway_facility_ref\":\"${GW_ID}\",\"backend_ref\":\"${backend}\",\"is_active\":${active}},
      \"target\":{\"facility_pool\":\"default\"},
      \"workload_spec\":{\"replicas\":1}
    }" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])'
}

echo "== create slot_a / slot_b =="
SLOT_A=$(create_du "vis-smoke-a-${TS}" slot_a "127.0.0.1:18081" true)
SLOT_B=$(create_du "vis-smoke-b-${TS}" slot_b "127.0.0.1:18082" false)
echo "  slot_a=${SLOT_A} slot_b=${SLOT_B} lane=${LANE}"

echo "== create canary release session =="
SESS_JSON=$(curl -s -w "\n%{http_code}" -X POST "${BASE}/api/devops-server/v1/release_session" -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"namespace\":\"default\",\"service_id\":\"${SVC_ID}\",\"environment_id\":\"${ENV_ID}\",\"session_type\":\"canary\",\"lane_id\":\"${LANE}\",\"remark\":\"visibility smoke\"}")
SESS_CODE=$(printf '%s' "$SESS_JSON" | tail -n1)
SESS_BODY=$(printf '%s' "$SESS_JSON" | sed '$d')
[[ "$SESS_CODE" == "200" ]] || { echo "create session failed HTTP ${SESS_CODE}: ${SESS_BODY}" >&2; exit 1; }
SESS_ID=$(printf '%s' "$SESS_BODY" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
echo "  session=${SESS_ID}"

echo "== promote_weight 20% =="
curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/action" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"action":"promote_weight","weight_percent":20}' \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); top=d.get("traffic_op") or {}; sess=d.get("session") or {};
print("  executed", top.get("executed"), "weight", top.get("weight_percent"), "ops", len(sess.get("traffic_ops") or []));
assert top.get("executed") is True and top.get("weight_percent")==20, d
assert len(sess.get("traffic_ops") or []) >= 1, "action response missing traffic_ops hydrate"
snaps=sess.get("progress",{}).get("unit_snapshots") or []
assert len(snaps) >= 2, f"expected unit snapshots after promote, got {snaps}"'

echo "== promote_weight 100% =="
curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/action" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"action":"promote_weight","weight_percent":100}' >/dev/null

echo "== complete =="
curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/complete" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); assert d.get("status")=="completed", d; print("  status", d.get("status"))'

echo "== describe after complete (visibility) =="
curl -sf "${BASE}/api/devops-server/v1/release_session/${SESS_ID}" -H "$AUTH" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin)
ops=d.get("traffic_ops") or []
snaps=(d.get("progress") or {}).get("unit_snapshots") or []
print("  traffic_ops", len(ops), "unit_snapshots", len(snaps), "canary_weight", (d.get("progress") or {}).get("canary_weight"))
assert d.get("status")=="completed"
assert len(ops) >= 2, f"need >=2 traffic ops, got {ops}"
kinds={o.get("kind") for o in ops}
assert "promote_weight" in kinds, kinds
assert any(o.get("weight_percent")==20 for o in ops), ops
assert any(o.get("weight_percent")==100 for o in ops), ops
assert len(snaps) >= 2, f"need unit snapshots after complete, got {snaps}"
roles={s.get("slot_role") for s in snaps}
assert "slot_a" in roles and "slot_b" in roles, roles
print("  VISIBILITY OK")'

echo "== delete units then describe still has snapshots =="
curl -sf -X DELETE "${BASE}/api/devops-server/v1/deploy_unit/${SLOT_A}" -H "$AUTH" >/dev/null || true
curl -sf -X DELETE "${BASE}/api/devops-server/v1/deploy_unit/${SLOT_B}" -H "$AUTH" >/dev/null || true
SLOT_A=""; SLOT_B=""
curl -sf "${BASE}/api/devops-server/v1/release_session/${SESS_ID}" -H "$AUTH" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin)
snaps=(d.get("progress") or {}).get("unit_snapshots") or []
ops=d.get("traffic_ops") or []
assert len(snaps) >= 2, snaps
assert len(ops) >= 2, ops
print("  after unit delete: snapshots", len(snaps), "ops", len(ops))'

SESS_ID=""
echo "SMOKE PASS session visibility lane=${LANE}"
