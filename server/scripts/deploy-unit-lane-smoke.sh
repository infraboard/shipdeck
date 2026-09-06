#!/usr/bin/env bash
# 部署单元主流场景：single / 半泳道 lane_integrity / 蓝绿成对 / multi_slot
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BASE="${DEVOPS_BASE_URL:-http://127.0.0.1:8080}"
USER="${DEVOPS_USER:-admin}"
PASS="${DEVOPS_PASS:-123456}"
TS="$(date +%s)"
LANE_BG="du-bg-${TS}"
LANE_MS="du-ms-${TS}"

BLUE_ID="" GREEN_ID="" SINGLE_ID="" SLOT_A="" SLOT_B=""

cleanup() {
  local code=$?
  set +e
  for id in "${SINGLE_ID:-}" "${BLUE_ID:-}" "${GREEN_ID:-}" "${SLOT_A:-}" "${SLOT_B:-}"; do
    [[ -n "$id" ]] || continue
    curl -sf -X DELETE "${BASE}/api/devops-server/v1/deploy_unit/${id}" -H "$AUTH" >/dev/null || true
  done
  exit "$code"
}
trap cleanup EXIT

echo "== login =="
TOKEN=$(curl -sf -X POST "${BASE}/api/devops-server/v1/token" \
  -H 'Content-Type: application/json' \
  -d "{\"issuer\":\"password\",\"parameter\":{\"username\":\"${USER}\",\"password\":\"${PASS}\"}}" \
  | python3 -c 'import sys,json; print(json.load(sys.stdin).get("access_token",""))')
[[ -n "$TOKEN" ]] || { echo "login failed" >&2; exit 1; }
AUTH="Authorization: Bearer ${TOKEN}"

echo "== resolve gateway (for apisix backend) =="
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
echo "  app=${APP_ID} service=${SVC_ID}"

create_du() {
  local name="$1" shape="$2" role="$3" lane="$4" active="${5:-false}" backend="${6:-127.0.0.1:18081}"
  local lane_json="\"lane_id\":\"${lane}\","
  if [[ -z "$lane" ]]; then
    lane_json=""
  fi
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
      \"release_shape\":\"${shape}\",
      \"slot_role\":\"${role}\",
      ${lane_json}
      \"traffic_binding\":{\"provider\":\"apisix\",\"gateway_facility_ref\":\"${GW_ID}\",\"backend_ref\":\"${backend}\",\"is_active\":${active}},
      \"target\":{\"facility_pool\":\"default\"},
      \"workload_spec\":{\"replicas\":1}
    }" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])'
}

describe_integrity() {
  local id="$1"
  curl -sf "${BASE}/api/devops-server/v1/deploy_unit/${id}" -H "$AUTH"
}

echo "== 1) single / direct unit =="
SINGLE_ID=$(create_du "du-single-${TS}" "single" "stable" "" true "127.0.0.1:18090")
DESC=$(describe_integrity "$SINGLE_ID")
echo "$DESC" | python3 -c 'import sys,json; d=json.load(sys.stdin);
assert d.get("release_shape") in ("single",""), d
assert not d.get("lane_integrity"), "single should omit lane_integrity"
print("  ok single id=", d["id"], "phase=", d.get("phase"))'

echo "== 2) blue_green incomplete → lane_integrity.complete=false =="
BLUE_ID=$(create_du "du-bg-blue-${TS}" "blue_green" "blue" "$LANE_BG" true "127.0.0.1:18091")
DESC=$(describe_integrity "$BLUE_ID")
echo "$DESC" | python3 -c 'import sys,json; d=json.load(sys.stdin); li=d.get("lane_integrity") or {};
assert li.get("complete") is False, li
assert "green" in (li.get("missing") or []), li
print("  ok incomplete:", li.get("message","")[:60])'

echo "== 3) blue_green complete → lane_integrity.complete=true =="
GREEN_ID=$(create_du "du-bg-green-${TS}" "blue_green" "green" "$LANE_BG" false "127.0.0.1:18092")
DESC=$(describe_integrity "$BLUE_ID")
echo "$DESC" | python3 -c 'import sys,json; d=json.load(sys.stdin); li=d.get("lane_integrity") or {};
assert li.get("complete") is True, li
assert li.get("unit_count") == 2, li
print("  ok complete siblings=", li.get("sibling_ids"))'

echo "== 4) multi_slot incomplete then complete =="
SLOT_A=$(create_du "du-ms-a-${TS}" "multi_slot" "slot_a" "$LANE_MS" false "127.0.0.1:18093")
DESC=$(describe_integrity "$SLOT_A")
echo "$DESC" | python3 -c 'import sys,json; d=json.load(sys.stdin); li=d.get("lane_integrity") or {};
assert li.get("complete") is False, li
print("  ok multi incomplete")'
SLOT_B=$(create_du "du-ms-b-${TS}" "multi_slot" "slot_b" "$LANE_MS" false "127.0.0.1:18094")
DESC=$(describe_integrity "$SLOT_A")
echo "$DESC" | python3 -c 'import sys,json; d=json.load(sys.stdin); li=d.get("lane_integrity") or {};
assert li.get("complete") is True, li
print("  ok multi complete unit_count=", li.get("unit_count"))'

echo "== 5) catalog release_tooltip (no stale P1) =="
curl -sf "${BASE}/api/devops-server/v1/deploy_unit/catalog" -H "$AUTH" \
  | python3 -c 'import sys,json; c=json.load(sys.stdin); t=c.get("release_tooltip") or "";
assert "P1" not in t, t
assert "lane_integrity" in t or "发布会话" in t, t
print("  ok tooltip=", t[:80])'

echo "== 6) Query list returns lane_integrity for incomplete =="
curl -sf "${BASE}/api/devops-server/v1/deploy_unit?lane_id=${LANE_BG}&page_size=10" -H "$AUTH" \
  | python3 -c 'import sys,json; items=json.load(sys.stdin).get("items") or [];
assert items, "expected lane units"
li=next((x.get("lane_integrity") for x in items if x.get("lane_integrity")), None)
assert li and li.get("complete") is True, li
print("  ok list integrity complete unit_count=", li.get("unit_count"))'

echo "OK deploy_unit lane / mainstream unit scenarios"
