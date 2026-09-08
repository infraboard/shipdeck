#!/usr/bin/env bash
# 为已导入的制品证据 Job 补全 input_params.environment_id（选桶用）。
# 对已发布 Job：撤回 draft → 改参数 → 再发布。
#
#   make run-server 后：
#     ./server/scripts/job-evidence-env-id.sh
#   仅预览：
#     DRY_RUN=1 ./server/scripts/job-evidence-env-id.sh
set -euo pipefail

BASE="${DEVOPS_BASE_URL:-http://127.0.0.1:8080}"
USER="${DEVOPS_USER:-admin}"
PASS="${DEVOPS_PASS:-123456}"
API="${BASE}/api/devops-server/v1"
DRY_RUN="${DRY_RUN:-0}"
NAMESPACES="${NAMESPACES:-default system mobile_app}"

EVIDENCE_JOBS=(
  image_scan sbom signature
  go_unit_test go_coverage go_code_quality go_sast go_sca
  java_unit_test java_coverage java_code_quality java_sast java_sca
  node_unit_test node_coverage node_code_quality node_sast node_sca
  python_unit_test python_coverage python_code_quality python_sast python_sca
)

is_evidence() {
  local n="$1" p
  for p in "${EVIDENCE_JOBS[@]}"; do
    [[ "$p" == "$n" ]] && return 0
  done
  return 1
}

ENV_PARAM_JSON='{
  "name": "environment_id",
  "name_desc": "制品环境 Id",
  "value_type": "text",
  "required": false,
  "is_hidden": false,
  "value": "",
  "example": "environment_id",
  "value_desc": "制品所属环境（upload-url 选桶）；≠ Agent env_name。有全文报告时必填"
}'

echo "== login =="
TOKEN=$(curl -sf -X POST "${API}/token" \
  -H 'Content-Type: application/json' \
  -d "{\"issuer\":\"password\",\"parameter\":{\"username\":\"${USER}\",\"password\":\"${PASS}\"}}" \
  | python3 -c 'import sys,json; print(json.load(sys.stdin).get("access_token",""))')
[[ -n "$TOKEN" ]] || { echo "login failed" >&2; exit 1; }
AUTH="Authorization: Bearer ${TOKEN}"

OK=0
SKIP=0
FAIL=0

for ns in ${NAMESPACES}; do
  echo ""
  echo "== namespace ${ns} =="
  curl -sf -X PUT "${API}/token/namespace" -H "$AUTH" -H 'Content-Type: application/json' \
    -d "{\"namespace\":\"${ns}\"}" >/dev/null

  PAGE=1
  while true; do
    curl -sf "${API}/job?page_size=100&page_number=${PAGE}" -H "$AUTH" -o /tmp/evid-jobs-page.json
    COUNT=$(python3 -c 'import json;d=json.load(open("/tmp/evid-jobs-page.json"));print(len(d.get("items")or[]))')
    [[ "$COUNT" == "0" ]] && break

    python3 - <<'PY' >/tmp/evid-jobs-ids.txt
import json
d=json.load(open("/tmp/evid-jobs-page.json"))
for j in d.get("items") or []:
    print(j.get("id",""), j.get("namespace",""), j.get("name",""), sep="\t")
PY

    while IFS=$'\t' read -r jid jns jname; do
      [[ -z "$jid" ]] && continue
      if [[ -n "$jns" && "$jns" != "$ns" ]]; then
        continue
      fi
      if ! is_evidence "$jname"; then
        continue
      fi

      curl -sf "${API}/job/${jid}" -H "$AUTH" -o /tmp/evid-job.json
      ENV_PARAM_JSON="$ENV_PARAM_JSON" python3 - <<'PY'
import json, os

job = json.load(open("/tmp/evid-job.json"))
env_param = json.loads(os.environ["ENV_PARAM_JSON"])
params = list(job.get("input_params") or [])
if any(isinstance(p, dict) and p.get("name") == "environment_id" for p in params):
    changed = False
else:
    idx = next((i for i, p in enumerate(params) if isinstance(p, dict) and p.get("name") == "namespace"), None)
    insert_at = idx + 1 if idx is not None else len(params)
    params.insert(insert_at, dict(env_param))
    for i, p in enumerate(params, start=1):
        if isinstance(p, dict):
            p["number"] = i
    changed = True

status = (job.get("status") or "").strip() or "draft"
version = (job.get("version") or "").strip() or "v1"
json.dump({
    "changed": changed,
    "status": status,
    "version": version,
    "job": {**job, "input_params": params},
}, open("/tmp/evid-job-out.json", "w"), ensure_ascii=False)
PY
      CHANGED=$(python3 -c 'import json;print(1 if json.load(open("/tmp/evid-job-out.json"))["changed"] else 0)')
      STATUS=$(python3 -c 'import json;print(json.load(open("/tmp/evid-job-out.json"))["status"])')
      VERSION=$(python3 -c 'import json;print(json.load(open("/tmp/evid-job-out.json"))["version"])')

      if [[ "$CHANGED" != "1" ]]; then
        SKIP=$((SKIP + 1))
        continue
      fi

      echo "  ${jname} (${jid}): add environment_id"
      if [[ "$DRY_RUN" == "1" ]]; then
        OK=$((OK + 1))
        continue
      fi

      if [[ "$STATUS" == "published" ]]; then
        code=$(curl -sS -o /tmp/evid-status.json -w '%{http_code}' -X POST "${API}/job/${jid}/status" \
          -H "$AUTH" -H 'Content-Type: application/json' \
          -d "{\"id\":\"${jid}\",\"status\":\"draft\",\"change_describe\":\"add environment_id for object storage upload\"}")
        if [[ "$code" != "200" ]]; then
          echo "    FAIL withdraw code=${code} $(head -c 200 /tmp/evid-status.json)"
          FAIL=$((FAIL + 1))
          continue
        fi
      fi

      python3 - <<'PY'
import json
d=json.load(open("/tmp/evid-job-out.json"))
job=d["job"]
keys=["name","display_name","description","purpose","category","subcategory",
      "runner_type","icon","document_url","readme","is_public","labels","extension",
      "runner_spec","input_params","output_result","match_labels","match_expressions"]
body={"id": job["id"]}
for k in keys:
    if k in job:
        body[k]=job[k]
json.dump(body, open("/tmp/evid-update.json","w"), ensure_ascii=False)
PY

      code=$(curl -sS -o /tmp/evid-upd.json -w '%{http_code}' -X PUT "${API}/job/${jid}" \
        -H "$AUTH" -H 'Content-Type: application/json' \
        -d @/tmp/evid-update.json)
      if [[ "$code" != "200" ]]; then
        echo "    FAIL update code=${code} $(head -c 240 /tmp/evid-upd.json)"
        FAIL=$((FAIL + 1))
        if [[ "$STATUS" == "published" ]]; then
          curl -sf -X POST "${API}/job/${jid}/status" -H "$AUTH" -H 'Content-Type: application/json' \
            -d "{\"id\":\"${jid}\",\"status\":\"published\",\"version\":\"${VERSION}\",\"change_describe\":\"restore after failed env_id migrate\"}" >/dev/null || true
        fi
        continue
      fi

      if [[ "$STATUS" == "published" ]]; then
        code=$(curl -sS -o /tmp/evid-status.json -w '%{http_code}' -X POST "${API}/job/${jid}/status" \
          -H "$AUTH" -H 'Content-Type: application/json' \
          -d "{\"id\":\"${jid}\",\"status\":\"published\",\"version\":\"${VERSION}\",\"change_describe\":\"add environment_id for object storage upload\"}")
        if [[ "$code" != "200" ]]; then
          echo "    FAIL republish code=${code} $(head -c 200 /tmp/evid-status.json)"
          FAIL=$((FAIL + 1))
          continue
        fi
      fi
      echo "    OK"
      OK=$((OK + 1))
    done < /tmp/evid-jobs-ids.txt

    [[ "$COUNT" -lt 100 ]] && break
    PAGE=$((PAGE + 1))
  done
done

echo ""
echo "== done OK=${OK} SKIP=${SKIP} FAIL=${FAIL} DRY_RUN=${DRY_RUN} =="
[[ "$FAIL" -eq 0 ]]
