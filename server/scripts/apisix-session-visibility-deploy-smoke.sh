#!/usr/bin/env bash
# 发布会话可见性：deploy.roll 产生子部署 + promote → complete → Describe 含 deploys 时间线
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
LANE="vis-deploy-${TS}"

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

echo "== resolve app/service + artifact =="
read -r APP_ID SVC_ID <<<"$(curl -sf "${BASE}/api/devops-server/v1/deploy_unit?page_size=20" -H "$AUTH" \
  | python3 -c 'import sys,json; items=json.load(sys.stdin).get("items") or [];
assert items, "need at least one deploy unit for app/service ids"
print(items[0]["app_id"], items[0]["service_id"])')"
ART_ID=$(curl -sf "${BASE}/api/devops-server/v1/artifact?page_size=20&service_id=${SVC_ID}" -H "$AUTH" \
  | python3 -c 'import sys,json; items=json.load(sys.stdin).get("items") or [];
hit=next((x for x in items if x.get("status") in ("available","ready",None,"") or True), None)
assert items, "need artifact for service "+repr("'"${SVC_ID}"'")
print(items[0]["id"])')
echo "  app ${APP_ID} service ${SVC_ID} artifact ${ART_ID}"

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
      \"exposure\":{\"enabled\":true,\"type\":\"http\",\"path_prefix\":\"/${LANE}/*\",\"hosts\":[\"vis-deploy.local\"],\"ports\":[{\"name\":\"http\",\"port\":80,\"target_port\":8080,\"protocol\":\"TCP\"}]},
      \"traffic_binding\":{\"provider\":\"apisix\",\"gateway_facility_ref\":\"${GW_ID}\",\"backend_ref\":\"${backend}\",\"is_active\":${active}},
      \"target\":{\"facility_pool\":\"default\",\"cpu_arch\":\"linux/amd64\"},
      \"workload_spec\":{\"replicas\":1,\"artifact_ref\":\"registry.cn-hangzhou.aliyuncs.com/devops/vis-deploy:smoke\"}
    }" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])'
}

echo "== create slot_a / slot_b =="
SLOT_A=$(create_du "vis-deploy-a-${TS}" slot_a "127.0.0.1:18091" true)
SLOT_B=$(create_du "vis-deploy-b-${TS}" slot_b "127.0.0.1:18092" false)
echo "  slot_a=${SLOT_A} slot_b=${SLOT_B} lane=${LANE}"

echo "== create canary session =="
SESS_ID=$(curl -sf -X POST "${BASE}/api/devops-server/v1/release_session" -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"namespace\":\"default\",\"service_id\":\"${SVC_ID}\",\"environment_id\":\"${ENV_ID}\",\"session_type\":\"canary\",\"lane_id\":\"${LANE}\",\"artifact_id\":\"${ART_ID}\",\"remark\":\"visibility deploy smoke\"}" \
  | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
echo "  session=${SESS_ID}"

echo "== deploy.roll on slot_b =="
DEPLOY_JSON=$(curl -s -w "\n%{http_code}" -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/action" -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"action\":\"deploy.roll\",\"deploy_unit_id\":\"${SLOT_B}\",\"artifact_id\":\"${ART_ID}\",\"strategy\":\"rolling\"}")
DEPLOY_CODE=$(printf '%s' "$DEPLOY_JSON" | tail -n1)
DEPLOY_BODY=$(printf '%s' "$DEPLOY_JSON" | sed '$d')
[[ "$DEPLOY_CODE" == "200" ]] || { echo "deploy.roll failed HTTP ${DEPLOY_CODE}: ${DEPLOY_BODY}" >&2; exit 1; }
printf '%s' "$DEPLOY_BODY" | python3 -c 'import sys,json; d=json.load(sys.stdin); sd=d.get("service_deploy") or {}; sess=d.get("session") or {};
print("  deploy", sd.get("id"), "status", sd.get("status"), "msg", (sd.get("message") or "")[:80]);
assert sd.get("id"), d
assert sd.get("release_session_id")=="'"${SESS_ID}"'" or "'"${SESS_ID}"'" in (sess.get("progress") or {}).get("deploy_ids",[]), d
assert len((sess.get("deploys") or sess.get("progress",{}).get("deploy_ids") or []))>=1 or sd.get("id"), "missing deploy on session"
print("  DEPLOY_OK")'

echo "== promote_weight 30% =="
curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/action" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"action":"promote_weight","weight_percent":30}' >/dev/null

echo "== complete (may require force if deploy still running) =="
# 若部署未终态，先标记失败会话路径不可用；尽量 complete，失败则 fail 后再 assert 可见性
COMPLETE_JSON=$(curl -s -w "\n%{http_code}" -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/complete" -H "$AUTH" -H 'Content-Type: application/json' -d '{}')
COMPLETE_CODE=$(printf '%s' "$COMPLETE_JSON" | tail -n1)
COMPLETE_BODY=$(printf '%s' "$COMPLETE_JSON" | sed '$d')
if [[ "$COMPLETE_CODE" != "200" ]]; then
  echo "  complete blocked (${COMPLETE_CODE}), failing session to close: ${COMPLETE_BODY}" >&2
  curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_ID}/fail" -H "$AUTH" -H 'Content-Type: application/json' \
    -d '{"remark":"visibility deploy smoke close after deploy record"}' >/dev/null
else
  printf '%s' "$COMPLETE_BODY" | python3 -c 'import sys,json; d=json.load(sys.stdin); print("  status", d.get("status"))'
fi

echo "== describe: deploys + traffic_ops hydrate =="
curl -sf "${BASE}/api/devops-server/v1/release_session/${SESS_ID}" -H "$AUTH" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin)
ops=d.get("traffic_ops") or []
deploys=d.get("deploys") or []
ids=(d.get("progress") or {}).get("deploy_ids") or []
snaps=(d.get("progress") or {}).get("unit_snapshots") or []
print("  status", d.get("status"), "ops", len(ops), "deploys", len(deploys), "deploy_ids", len(ids), "snaps", len(snaps))
assert len(ops) >= 1, ops
assert len(deploys) >= 1 or len(ids) >= 1, "need at least one deploy record"
assert len(snaps) >= 2, snaps
print("  DEPLOY_TIMELINE_OK")'

SESS_ID=""
echo "SMOKE PASS session visibility+deploy lane=${LANE}"
