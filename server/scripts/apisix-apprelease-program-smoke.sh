#!/usr/bin/env bash
# 发版单 → open-execution(full_link) → Program 入口染色 → complete → C4 stage=verified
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
LANE_A="ar-smoke-a-${TS}"
LANE_B="ar-smoke-b-${TS}"

UNIT_A1="" UNIT_A2="" UNIT_B1="" UNIT_B2="" PROG_ID="" REL_ID="" ART_B=""

cleanup() {
  local code=$?
  set +e
  if [[ -n "${PROG_ID:-}" ]]; then
    curl -sf -X POST "${BASE}/api/devops-server/v1/release_program/${PROG_ID}/cancel" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' >/dev/null || true
  fi
  for id in "${UNIT_A1:-}" "${UNIT_A2:-}" "${UNIT_B1:-}" "${UNIT_B2:-}"; do
    [[ -n "$id" ]] && curl -sf -X DELETE "${BASE}/api/devops-server/v1/deploy_unit/${id}" -H "$AUTH" >/dev/null || true
  done
  [[ -n "${ART_B:-}" ]] && curl -sf -X DELETE "${BASE}/api/devops-server/v1/artifact/${ART_B}" -H "$AUTH" >/dev/null || true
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
[[ -n "$TOKEN" ]] || { echo "login failed" >&2; exit 1; }
AUTH="Authorization: Bearer ${TOKEN}"

echo "== resolve gateway / app / services =="
read -r GW_ID ENV_ID <<<"$(curl -sf "${BASE}/api/devops-server/v1/gateway?page_size=50" -H "$AUTH" \
  | python3 -c 'import sys,json; items=json.load(sys.stdin).get("items") or [];
g=next((x for x in items if x.get("name")=="local-apisix-e2e"), items[0] if items else None)
assert g, "run apisix-gateway-smoke first"
print(g["facility_id"], g["environment_id"])')"

APP_ID=$(curl -sf "${BASE}/api/devops-server/v1/application?page_size=10" -H "$AUTH" \
  | python3 -c 'import sys,json; items=json.load(sys.stdin).get("items") or []; assert items; print(items[0]["id"])')
read -r SVC_A SVC_B <<<"$(curl -sf "${BASE}/api/devops-server/v1/application/${APP_ID}/services?page_size=50" -H "$AUTH" \
  | python3 -c 'import sys,json; items=json.load(sys.stdin).get("items") or []; assert len(items)>=2; print(items[0]["id"], items[1]["id"])')"
echo "  gw=${GW_ID} env=${ENV_ID} app=${APP_ID}"
echo "  svc_a=${SVC_A} svc_b=${SVC_B}"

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

echo "== ensure artifacts for both services =="
ART_A=$(curl -sf "${BASE}/api/devops-server/v1/artifact?page_size=50&service_id=${SVC_A}&environment_id=${ENV_ID}" -H "$AUTH" \
  | python3 -c 'import sys,json; items=json.load(sys.stdin).get("items") or [];
hit=next((x for x in items if x.get("status")=="available"), None)
assert hit, "need available artifact for svc_a"
print(hit["id"])')
ART_B_ID=$(curl -sf "${BASE}/api/devops-server/v1/artifact?page_size=50&service_id=${SVC_B}&environment_id=${ENV_ID}" -H "$AUTH" \
  | python3 -c 'import sys,json; items=json.load(sys.stdin).get("items") or [];
hit=next((x for x in items if x.get("status")=="available"), None)
print(hit["id"] if hit else "")')
if [[ -z "$ART_B_ID" ]]; then
  DIGEST="sha256:$(printf '%s' "ar-smoke-${TS}" | shasum -a 256 | awk '{print $1}')"
  ART_B=$(curl -sf -X POST "${BASE}/api/devops-server/v1/artifact" -H "$AUTH" -H 'Content-Type: application/json' -d "{
    \"namespace\":\"default\",\"application_id\":\"${APP_ID}\",\"service_id\":\"${SVC_B}\",\"environment_id\":\"${ENV_ID}\",\"env_name\":\"dev\",
    \"type\":\"image\",\"name\":\"ar-smoke-agent-${TS}\",\"tag\":\"smoke-${TS}\",
    \"digest\":\"${DIGEST}\",
    \"uri\":\"registry.example.local/devops-agent:smoke-${TS}\",\"status\":\"available\",\"deployable\":true
  }" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
  ART_B_ID="$ART_B"
  echo "  created artifact_b=${ART_B_ID}"
else
  echo "  reuse artifact_b=${ART_B_ID}"
fi
echo "  artifact_a=${ART_A}"

echo "== create lanes =="
read -r UNIT_A1 UNIT_A2 <<<"$(create_pair "$SVC_A" "$LANE_A" "ar-a")"
read -r UNIT_B1 UNIT_B2 <<<"$(create_pair "$SVC_B" "$LANE_B" "ar-b")"
echo "  lane_a ${UNIT_A1}/${UNIT_A2}"
echo "  lane_b ${UNIT_B1}/${UNIT_B2}"

echo "== create application_release =="
REL_JSON=$(curl -s -w "\n%{http_code}" -X POST "${BASE}/api/devops-server/v1/application_release" -H "$AUTH" -H 'Content-Type: application/json' -d "{
  \"namespace\":\"default\",
  \"application_id\":\"${APP_ID}\",
  \"name\":\"ar-smoke-${TS}\",
  \"change_kind\":\"code\",
  \"path_profile\":\"standard\",
  \"members\":[
    {\"service_id\":\"${SVC_A}\",\"application_id\":\"${APP_ID}\",\"role\":\"entry\"},
    {\"service_id\":\"${SVC_B}\",\"application_id\":\"${APP_ID}\",\"role\":\"normal\"}
  ],
  \"target_path\":[{\"environment_id\":\"${ENV_ID}\",\"order\":0}]
}")
REL_CODE=$(printf '%s' "$REL_JSON" | tail -n1)
REL_BODY=$(printf '%s' "$REL_JSON" | sed '$d')
[[ "$REL_CODE" == "200" ]] || { echo "create release failed HTTP ${REL_CODE}: ${REL_BODY}" >&2; exit 1; }
REL_ID=$(printf '%s' "$REL_BODY" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
STAGE_KEY=$(printf '%s' "$REL_BODY" | python3 -c 'import sys,json; d=json.load(sys.stdin); print((d.get("stages") or [{}])[0].get("stage_key") or d.get("current_stage_key") or "")')
[[ -n "$STAGE_KEY" ]] || STAGE_KEY="$ENV_ID"
echo "  release=${REL_ID} stage=${STAGE_KEY}"

echo "== start =="
curl -sf -X POST "${BASE}/api/devops-server/v1/application_release/${REL_ID}/start" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); assert d.get("status")=="in_progress", d; print("  status", d.get("status"))'

echo "== bind artifacts =="
curl -sf -X POST "${BASE}/api/devops-server/v1/application_release/${REL_ID}/stages/${STAGE_KEY}/bind-artifacts" \
  -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"bindings\":[
    {\"service_id\":\"${SVC_A}\",\"artifact_id\":\"${ART_A}\"},
    {\"service_id\":\"${SVC_B}\",\"artifact_id\":\"${ART_B_ID}\"}
  ]}" >/dev/null
echo "  bound"

echo "== open-execution full_link =="
OPEN_JSON=$(curl -s -w "\n%{http_code}" -X POST \
  "${BASE}/api/devops-server/v1/application_release/${REL_ID}/stages/${STAGE_KEY}/open-execution" \
  -H "$AUTH" -H 'Content-Type: application/json' -d "{
    \"execution_mode\":\"full_link\",
    \"session_type\":\"canary\",
    \"entry_service_id\":\"${SVC_A}\",
    \"entry_lane_id\":\"${LANE_A}\",
    \"members\":[
      {\"service_id\":\"${SVC_A}\",\"lane_id\":\"${LANE_A}\",\"order\":0,\"phase\":\"edge\"},
      {\"service_id\":\"${SVC_B}\",\"lane_id\":\"${LANE_B}\",\"order\":0,\"phase\":\"core\"}
    ]
  }")
OPEN_CODE=$(printf '%s' "$OPEN_JSON" | tail -n1)
OPEN_BODY=$(printf '%s' "$OPEN_JSON" | sed '$d')
[[ "$OPEN_CODE" == "200" ]] || { echo "open-execution failed HTTP ${OPEN_CODE}: ${OPEN_BODY}" >&2; exit 1; }

read -r PROG_ID STAGE_STATUS <<<"$(printf '%s' "$OPEN_BODY" | python3 -c "
import sys,json
d=json.load(sys.stdin)
stages=d.get('stages') or []
st=next((s for s in stages if s.get('stage_key')=='${STAGE_KEY}'), stages[0] if stages else {})
ref=(st.get('execution_ref') or {})
pid=ref.get('release_program_id') or ''
assert pid, ('missing release_program_id', st)
print(pid, st.get('status') or '')
")"
read -r PROG_ID RELEASE_TAG SESS_A SESS_B <<<"$(curl -sf "${BASE}/api/devops-server/v1/release_program/${PROG_ID}" -H "$AUTH" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); ms=d.get("members") or []; assert len(ms)>=2 and d.get("release_tag");
print(d["id"], d["release_tag"], ms[0]["session_id"], ms[1]["session_id"])')"
echo "  program=${PROG_ID} tag=${RELEASE_TAG} stage_status=${STAGE_STATUS:-releasing}"
echo "  sessions ${SESS_A} / ${SESS_B}"

echo "== promote entry + sync_entry_gateway =="
curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${SESS_A}/action" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"action":"promote_weight","weight_percent":10}' \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); assert (d.get("traffic_op") or {}).get("executed") is True, d; print("  promote ok")'
for sid in "$SESS_A" "$SESS_B"; do
  curl -sf -X POST "${BASE}/api/devops-server/v1/release_session/${sid}/action" -H "$AUTH" -H 'Content-Type: application/json' \
    -d '{"action":"ack_verify"}' >/dev/null
done
curl -sf -X POST "${BASE}/api/devops-server/v1/release_program/${PROG_ID}/sync_entry_gateway" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); assert (d.get("summary") or {}).get("entry_gateway_synced") is True, d; print("  entry synced")'

echo "== admin has x-release-tag =="
curl -sf -H "X-API-KEY: ${ADMIN_KEY}" "${ADMIN_URL}/apisix/admin/routes/${LANE_A}" \
  | python3 -c "import sys,json; d=json.load(sys.stdin); v=d.get('value') or d; plugins=(v.get('plugins') or {}); pr=plugins.get('proxy-rewrite') or {}; headers=((pr.get('headers') or {}).get('set') or pr.get('headers') or {});
tag=headers.get('x-release-tag') or ''
print('  tag', tag); assert tag=='${RELEASE_TAG}', headers"

echo "== program complete =="
curl -sf -X POST "${BASE}/api/devops-server/v1/release_program/${PROG_ID}/complete" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); assert d.get("status")=="completed", d; print("  program", d.get("status"))'
PROG_ID=""

echo "== C4: application_release stage verified =="
curl -sf "${BASE}/api/devops-server/v1/application_release/${REL_ID}" -H "$AUTH" \
  | python3 -c "import sys,json; d=json.load(sys.stdin); stages=d.get('stages') or [];
st=next((s for s in stages if s.get('stage_key')=='${STAGE_KEY}'), stages[0] if stages else {})
print('  stage', st.get('status')); assert st.get('status')=='verified', st"

echo "== entry tag cleared =="
curl -sf -H "X-API-KEY: ${ADMIN_KEY}" "${ADMIN_URL}/apisix/admin/routes/${LANE_A}" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); v=d.get("value") or d; plugins=(v.get("plugins") or {}); pr=plugins.get("proxy-rewrite") or {}; headers=((pr.get("headers") or {}).get("set") or pr.get("headers") or {});
tag=headers.get("x-release-tag") or ""
print("  tag", repr(tag)); assert not tag, headers'

echo "SMOKE PASS apprelease → program → gateway → C4 verified"
