#!/usr/bin/env bash
# Platform Scope HTTP smoke（对齐 PLATFORM_SCOPE_DESIGN §5.9 / P1d / P2）
# 需要：make run-server 已启动（默认 :8080）
# 覆盖：货架 include_system、引用读、Fork、Sync dry_run、冻结改体拒绝、
#       开通平台 CI 守卫、platform_ci_status、Create 保留名拒绝
set -euo pipefail

BASE="${DEVOPS_BASE_URL:-http://127.0.0.1:8080}"
USER="${DEVOPS_USER:-admin}"
PASS="${DEVOPS_PASS:-123456}"
BIZ_NS="${DEVOPS_BIZ_NS:-default}"
API="${BASE}/api/devops-server/v1"
TS="$(date +%s)"
SMOKE_NAME="platform_scope_smoke_${TS}"
FORK_ID=""
SYS_TPL_ID=""
CREATED_SYS_TPL=0

PASS_N=0
FAIL_N=0
SKIP_N=0
FAILED=()

ok() { PASS_N=$((PASS_N + 1)); echo "  OK  $*"; }
fail() { FAIL_N=$((FAIL_N + 1)); FAILED+=("$*"); echo "  FAIL $*"; }
skip() { SKIP_N=$((SKIP_N + 1)); echo "  SKIP $*"; }

json_get() {
  python3 -c 'import sys,json; d=json.load(sys.stdin)
exec("""
'"$1"'
""")'
}

req() {
  # req METHOD PATH [json_body]
  local method="$1" path="$2" body="${3:-}"
  local tmp
  tmp="$(mktemp)"
  if [[ -n "$body" ]]; then
    code=$(curl -sS -o "$tmp" -w '%{http_code}' -X "$method" "${API}${path}" \
      -H "$AUTH" -H 'Content-Type: application/json' -d "$body" || echo 000)
  else
    code=$(curl -sS -o "$tmp" -w '%{http_code}' -X "$method" "${API}${path}" \
      -H "$AUTH" || echo 000)
  fi
  RESP_CODE="$code"
  RESP_BODY="$(cat "$tmp")"
  rm -f "$tmp"
}

cleanup() {
  set +e
  if [[ -n "${FORK_ID:-}" ]]; then
    curl -sf -X DELETE "${API}/pipeline_template/${FORK_ID}" -H "$AUTH" >/dev/null 2>&1 || true
  fi
  if [[ "${CREATED_SYS_TPL}" == "1" && -n "${SYS_TPL_ID:-}" ]]; then
    # switch system then delete
    curl -sf -X PUT "${API}/token/namespace" -H "$AUTH" -H 'Content-Type: application/json' \
      -d '{"namespace":"system"}' >/dev/null 2>&1 || true
    curl -sf -X DELETE "${API}/pipeline_template/${SYS_TPL_ID}" -H "$AUTH" >/dev/null 2>&1 || true
  fi
}
trap cleanup EXIT

echo "== login =="
TOKEN=$(curl -sf -X POST "${API}/token" \
  -H 'Content-Type: application/json' \
  -d "{\"issuer\":\"password\",\"parameter\":{\"username\":\"${USER}\",\"password\":\"${PASS}\"}}" \
  | python3 -c 'import sys,json; print(json.load(sys.stdin).get("access_token",""))')
[[ -n "$TOKEN" ]] || { echo "login failed" >&2; exit 1; }
AUTH="Authorization: Bearer ${TOKEN}"
ok "login"

echo "== switch business ns (${BIZ_NS}) =="
req PUT /token/namespace "{\"namespace\":\"${BIZ_NS}\"}"
if [[ "$RESP_CODE" == "200" ]]; then
  ok "switch ns=${BIZ_NS}"
else
  fail "switch ns status=${RESP_CODE} body=${RESP_BODY:0:200}"
fi

echo "== list templates include_system =="
req GET "/pipeline_template?page_size=50&page_number=1&include_system=true&enabled=true"
if [[ "$RESP_CODE" != "200" ]]; then
  fail "list include_system status=${RESP_CODE}"
else
  SYS_COUNT=$(echo "$RESP_BODY" | python3 -c 'import sys,json; d=json.load(sys.stdin); items=d.get("items") or []; print(sum(1 for x in items if (x or {}).get("namespace")=="system"))')
  if [[ "$SYS_COUNT" -gt 0 ]]; then
    ok "shelf has ${SYS_COUNT} system template(s)"
    SYS_TPL_ID=$(echo "$RESP_BODY" | python3 -c 'import sys,json; d=json.load(sys.stdin)
for x in d.get("items") or []:
  if (x or {}).get("namespace")=="system":
    print(x.get("id") or ""); break')
  else
    skip "no system templates in shelf — will seed one"
  fi
fi

if [[ -z "${SYS_TPL_ID}" ]]; then
  echo "== seed minimal system template =="
  req PUT /token/namespace '{"namespace":"system"}'
  [[ "$RESP_CODE" == "200" ]] || fail "switch system for seed status=${RESP_CODE}"
  req POST /pipeline_template "{
    \"name\": \"${SMOKE_NAME}\",
    \"description\": \"platform scope smoke seed\",
    \"enabled\": true,
    \"is_public\": true,
    \"namespace\": \"system\",
    \"tasks\": [{
      \"node_name\": \"echo\",
      \"name\": \"debug_task\",
      \"ref_job_name\": \"debug_task\",
      \"description\": \"smoke step\",
      \"agent_lable\": {\"env_name\": \"ci\"},
      \"input_params\": {}
    }]
  }"
  if [[ "$RESP_CODE" == "200" || "$RESP_CODE" == "201" ]]; then
    SYS_TPL_ID=$(echo "$RESP_BODY" | python3 -c 'import sys,json; print(json.load(sys.stdin).get("id",""))')
    CREATED_SYS_TPL=1
    ok "seeded system template id=${SYS_TPL_ID}"
  else
    fail "seed system template status=${RESP_CODE} body=${RESP_BODY:0:300}"
  fi
  req PUT /token/namespace "{\"namespace\":\"${BIZ_NS}\"}"
  echo "== re-list include_system after seed =="
  req GET "/pipeline_template?page_size=50&page_number=1&include_system=true"
  HIT=$(echo "$RESP_BODY" | TID="$SYS_TPL_ID" python3 -c 'import sys,json,os; tid=os.environ.get("TID",""); d=json.load(sys.stdin); print("1" if any((x or {}).get("id")==tid for x in (d.get("items") or [])) else "0")')
  if [[ "$HIT" == "1" ]]; then
    ok "seeded template visible via include_system"
  else
    fail "seeded system template not in include_system list status=${RESP_CODE}"
  fi
fi

if [[ -z "${SYS_TPL_ID}" ]]; then
  fail "no system template available; abort remaining shelf cases"
  echo; echo "PASS=${PASS_N} FAIL=${FAIL_N} SKIP=${SKIP_N}"
  printf '%s\n' "${FAILED[@]}"
  exit 1
fi

echo "== describe platform template (source_namespace=system) =="
req GET "/pipeline_template/${SYS_TPL_ID}?source_namespace=system"
if [[ "$RESP_CODE" == "200" ]]; then
  NS=$(echo "$RESP_BODY" | python3 -c 'import sys,json; print(json.load(sys.stdin).get("namespace",""))')
  if [[ "$NS" == "system" ]]; then
    ok "describe platform ref ns=system"
  else
    fail "describe expected ns=system got=${NS}"
  fi
else
  fail "describe platform status=${RESP_CODE} body=${RESP_BODY:0:200}"
fi

echo "== fork from platform template =="
req POST /pipeline_template/fork "{
  \"source_template_id\": \"${SYS_TPL_ID}\",
  \"source_namespace\": \"system\",
  \"name\": \"${SMOKE_NAME}_fork\"
}"
if [[ "$RESP_CODE" == "200" || "$RESP_CODE" == "201" ]]; then
  FORK_ID=$(echo "$RESP_BODY" | python3 -c 'import sys,json; print(json.load(sys.stdin).get("id",""))')
  HAS_META=$(echo "$RESP_BODY" | python3 -c 'import sys,json; d=json.load(sys.stdin); print("1" if d.get("fork_meta") else "0")')
  FROZEN=$(echo "$RESP_BODY" | python3 -c 'import sys,json; d=json.load(sys.stdin); fm=d.get("fork_meta") or {}; print(len(fm.get("frozen_steps") or []))')
  ENV_CI=$(echo "$RESP_BODY" | python3 -c 'import sys,json; d=json.load(sys.stdin); tasks=d.get("tasks") or [];
print("1" if tasks and ((tasks[0].get("agent_lable") or {}).get("env_name")=="ci") else "0")')
  if [[ -n "$FORK_ID" && "$HAS_META" == "1" && "$FROZEN" -gt 0 ]]; then
    ok "fork id=${FORK_ID} frozen=${FROZEN} env_ci=${ENV_CI}"
  else
    fail "fork missing meta/frozen id=${FORK_ID} meta=${HAS_META} frozen=${FROZEN}"
  fi
else
  fail "fork status=${RESP_CODE} body=${RESP_BODY:0:400}"
fi

if [[ -n "${FORK_ID}" ]]; then
  echo "== sync_fork dry_run =="
  req POST "/pipeline_template/${FORK_ID}/sync_fork" '{"dry_run":true}'
  if [[ "$RESP_CODE" == "200" ]]; then
    HAS_VER=$(echo "$RESP_BODY" | python3 -c 'import sys,json; d=json.load(sys.stdin); print("1" if ("old_source_version" in d or "new_source_version" in d) else "0")')
    APPLIED=$(echo "$RESP_BODY" | python3 -c 'import sys,json; print(json.load(sys.stdin).get("applied", False))')
    if [[ "$HAS_VER" == "1" && "$APPLIED" == "False" ]]; then
      ok "sync dry_run preview applied=false"
    else
      fail "sync dry_run unexpected body=${RESP_BODY:0:300}"
    fi
  else
    fail "sync dry_run status=${RESP_CODE} body=${RESP_BODY:0:300}"
  fi

  echo "== reject mutate frozen fingerprint field (env_name) =="
  # description 不进指纹；改 agent_lable.env_name 应 400
  req GET "/pipeline_template/${FORK_ID}"
  if [[ "$RESP_CODE" == "200" ]]; then
    MUT=$(echo "$RESP_BODY" | python3 -c '
import sys,json
d=json.load(sys.stdin)
tasks=d.get("tasks") or []
if tasks:
  al=dict(tasks[0].get("agent_lable") or {})
  al["env_name"]="prod"
  tasks[0]["agent_lable"]=al
payload={
  "name": d.get("name"),
  "description": d.get("description") or "",
  "enabled": d.get("enabled", True),
  "is_public": bool(d.get("is_public")),
  "catalog": d.get("catalog") or "",
  "tasks": tasks,
  "params": d.get("params") or [],
  "labels": d.get("labels") or {},
  "extras": d.get("extras") or {},
}
print(json.dumps(payload, ensure_ascii=False))
')
    req PUT "/pipeline_template/${FORK_ID}" "$MUT"
    if [[ "$RESP_CODE" == "400" || "$RESP_CODE" == "403" ]]; then
      ok "frozen env mutate rejected ${RESP_CODE}"
    else
      fail "frozen env mutate expected 400 got ${RESP_CODE} body=${RESP_BODY:0:300}"
    fi
  else
    fail "reload fork for mutate status=${RESP_CODE}"
  fi
fi

echo "== platform_ci_status =="
req GET /secret/platform_ci_status
if [[ "$RESP_CODE" == "200" ]]; then
  ok "platform_ci_status"
else
  fail "platform_ci_status status=${RESP_CODE} body=${RESP_BODY:0:200}"
fi

echo "== reject CreateSecret reserved name devops_api_token =="
req POST /secret "{
  \"secret_name\": \"devops_api_token\",
  \"secret_desc\": \"smoke should fail\",
  \"secret_value\": \"should-not-create\",
  \"secret_kind\": \"general\",
  \"security_level\": \"l2\",
  \"domain\": \"delivery\",
  \"owner_user\": \"${USER}\"
}"
if [[ "$RESP_CODE" == "400" ]]; then
  ok "reserved name create rejected"
else
  fail "reserved name expected 400 got ${RESP_CODE} body=${RESP_BODY:0:300}"
fi

echo "== provision_platform_ci =="
req POST /secret/provision_platform_ci '{}'
if [[ "$RESP_CODE" == "200" ]]; then
  ok "provision_platform_ci"
elif [[ "$RESP_CODE" == "400" || "$RESP_CODE" == "404" ]]; then
  # 系统侧未 Share 约定 Secret 时允许软失败
  skip "provision unmet deps status=${RESP_CODE} msg=$(echo "$RESP_BODY" | python3 -c 'import sys,json; d=json.load(sys.stdin); print(d.get("message") or d.get("reason") or "")' 2>/dev/null | head -c 160)"
else
  fail "provision status=${RESP_CODE} body=${RESP_BODY:0:300}"
fi

echo
echo "==== SUMMARY ===="
echo "PASS=${PASS_N} FAIL=${FAIL_N} SKIP=${SKIP_N}"
if [[ "$FAIL_N" -gt 0 ]]; then
  printf '  - %s\n' "${FAILED[@]}"
  exit 1
fi
echo "all critical checks passed"
