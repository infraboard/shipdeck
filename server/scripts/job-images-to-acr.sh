#!/usr/bin/env bash
# 将已导入 Job 的 runner_spec.image 批量改为阿里云 ACR：
#   registry.cn-hangzhou.aliyuncs.com/infraboard/plugin_<name>:latest
# 对已发布 Job：撤回 draft → 改镜像 → 再发布（沿用原 version，缺省用 v1）。
#
#   make run-server 后执行：
#     ./server/scripts/job-images-to-acr.sh
#   仅预览：
#     DRY_RUN=1 ./server/scripts/job-images-to-acr.sh
set -euo pipefail

BASE="${DEVOPS_BASE_URL:-http://127.0.0.1:8080}"
USER="${DEVOPS_USER:-admin}"
PASS="${DEVOPS_PASS:-123456}"
API="${BASE}/api/devops-server/v1"
REG="${PLUGIN_REGISTRY:-registry.cn-hangzhou.aliyuncs.com/infraboard}"
DRY_RUN="${DRY_RUN:-0}"
NAMESPACES="${NAMESPACES:-default system mobile_app}"

# 与 plugins/push-all.sh 对齐的插件名
KNOWN_PLUGINS=(
  register_artifact image_scan sbom signature
  go_unit_test go_coverage go_code_quality go_sast go_sca
  java_unit_test java_coverage java_code_quality java_sast java_sca
  node_unit_test node_coverage node_code_quality node_sast node_sca
  python_unit_test python_coverage python_code_quality python_sast python_sca
  debug_task stateful_demo git_clone image_build image_push
  release_session_open release_program_open service_deploy_roll
  tencent_lighthouse_sync
)

is_known() {
  local n="$1" p
  for p in "${KNOWN_PLUGINS[@]}"; do
    [[ "$p" == "$n" ]] && return 0
  done
  return 1
}

# 输入旧 image → 输出新 ACR image；无需改则 echo 原值并 return 1
rewrite_image() {
  local img="$1"
  local name tag bare
  img="$(echo "$img" | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')"
  [[ -z "$img" ]] && { echo ""; return 1; }

  # 已是目标 ACR
  if [[ "$img" == "${REG}/plugin_"* ]]; then
    echo "$img"
    return 1
  fi

  # plugin_xxx:tag（无 registry）
  if [[ "$img" =~ ^plugin_([A-Za-z0-9_]+):([^/]+)$ ]]; then
    name="${BASH_REMATCH[1]}"
    tag="${BASH_REMATCH[2]}"
    if is_known "$name"; then
      echo "${REG}/plugin_${name}:${tag}"
      return 0
    fi
  fi

  # xxx:tag 短名
  if [[ "$img" =~ ^([A-Za-z0-9_]+):([^/]+)$ ]]; then
    name="${BASH_REMATCH[1]}"
    tag="${BASH_REMATCH[2]}"
    # 去掉误加的 plugin_ 前缀再判
    bare="$name"
    [[ "$bare" == plugin_* ]] && bare="${bare#plugin_}"
    if is_known "$bare"; then
      echo "${REG}/plugin_${bare}:${tag}"
      return 0
    fi
  fi

  echo "$img"
  return 1
}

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
    curl -sf "${API}/job?page_size=100&page_number=${PAGE}" -H "$AUTH" -o /tmp/acr-jobs-page.json
    COUNT=$(python3 -c 'import json;d=json.load(open("/tmp/acr-jobs-page.json"));print(len(d.get("items")or[]))')
    [[ "$COUNT" == "0" ]] && break

    python3 - <<'PY' >/tmp/acr-jobs-ids.txt
import json
d=json.load(open("/tmp/acr-jobs-page.json"))
for j in d.get("items") or []:
    # 只改本空间归属的 Job（列表里可能混入公开 Job）
    print(j.get("id",""), j.get("namespace",""), j.get("name",""), sep="\t")
PY

    while IFS=$'\t' read -r jid jns jname; do
      [[ -z "$jid" ]] && continue
      # 公开别人的 Job 跳过
      if [[ -n "$jns" && "$jns" != "$ns" ]]; then
        continue
      fi

      curl -sf "${API}/job/${jid}" -H "$AUTH" -o /tmp/acr-job.json
      REG="$REG" python3 - <<'PY'
import json, os, re

job = json.load(open("/tmp/acr-job.json"))
reg = os.environ.get("REG", "registry.cn-hangzhou.aliyuncs.com/infraboard")
known = set("""register_artifact image_scan sbom signature
go_unit_test go_coverage go_code_quality go_sast go_sca
java_unit_test java_coverage java_code_quality java_sast java_sca
node_unit_test node_coverage node_code_quality node_sast node_sca
python_unit_test python_coverage python_code_quality python_sast python_sca
debug_task stateful_demo git_clone image_build image_push
release_session_open release_program_open service_deploy_roll
tencent_lighthouse_sync""".split())

def rewrite(img: str):
    img = (img or "").strip()
    if not img:
        return img, False
    if img.startswith(reg + "/plugin_"):
        return img, False
    m = re.match(r"^plugin_([A-Za-z0-9_]+):([^/]+)$", img)
    if m and m.group(1) in known:
        return f"{reg}/plugin_{m.group(1)}:{m.group(2)}", True
    m = re.match(r"^([A-Za-z0-9_]+):([^/]+)$", img)
    if m:
        name = m.group(1)
        if name.startswith("plugin_"):
            name = name[len("plugin_"):]
        if name in known:
            return f"{reg}/plugin_{name}:{m.group(2)}", True
    return img, False

changed = False
new_spec = []
old_img = ""
new_img = ""
for p in job.get("runner_spec") or []:
    p = dict(p)
    if p.get("name") == "image":
        old_img = p.get("value") or ""
        nv, ch = rewrite(old_img)
        new_img = nv
        if ch:
            p["value"] = nv
            if "example" in p and isinstance(p["example"], str) and p["example"].strip():
                ev, _ = rewrite(p["example"])
                p["example"] = ev
            changed = True
        else:
            new_img = old_img
    new_spec.append(p)

status = (job.get("status") or "").strip() or "draft"
version = (job.get("version") or "").strip() or "v1"
json.dump({
    "changed": changed,
    "status": status,
    "version": version,
    "old_img": old_img,
    "new_img": new_img,
    "job": {**job, "runner_spec": new_spec},
}, open("/tmp/acr-job-out.json", "w"), ensure_ascii=False)
PY
      CHANGED=$(python3 -c 'import json;print(1 if json.load(open("/tmp/acr-job-out.json"))["changed"] else 0)')
      STATUS=$(python3 -c 'import json;print(json.load(open("/tmp/acr-job-out.json"))["status"])')
      VERSION=$(python3 -c 'import json;print(json.load(open("/tmp/acr-job-out.json"))["version"])')
      OLD=$(python3 -c 'import json;print(json.load(open("/tmp/acr-job-out.json"))["old_img"])')
      NEW=$(python3 -c 'import json;print(json.load(open("/tmp/acr-job-out.json"))["new_img"])')

      if [[ "$CHANGED" != "1" ]]; then
        SKIP=$((SKIP + 1))
        continue
      fi

      echo "  ${jname} (${jid}): ${OLD} -> ${NEW}"
      if [[ "$DRY_RUN" == "1" ]]; then
        OK=$((OK + 1))
        continue
      fi

      # 撤回
      if [[ "$STATUS" == "published" ]]; then
        code=$(curl -sS -o /tmp/acr-status.json -w '%{http_code}' -X POST "${API}/job/${jid}/status" \
          -H "$AUTH" -H 'Content-Type: application/json' \
          -d "{\"id\":\"${jid}\",\"status\":\"draft\",\"change_describe\":\"migrate image to ACR\"}")
        if [[ "$code" != "200" ]]; then
          echo "    FAIL withdraw code=${code} $(head -c 200 /tmp/acr-status.json)"
          FAIL=$((FAIL + 1))
          continue
        fi
      fi

      # 组装 UpdateJobRequest：CreateJobSpec 字段 + id
      python3 - <<'PY'
import json
d=json.load(open("/tmp/acr-job-out.json"))
job=d["job"]
# UpdateJobRequest embeds CreateJobSpec
keys=["name","display_name","description","purpose","category","subcategory",
      "runner_type","icon","document_url","readme","is_public","labels","extension",
      "runner_spec","input_params","output_result","match_labels","match_expressions"]
body={"id": job["id"]}
for k in keys:
    if k in job:
        body[k]=job[k]
json.dump(body, open("/tmp/acr-update.json","w"), ensure_ascii=False)
PY

      code=$(curl -sS -o /tmp/acr-upd.json -w '%{http_code}' -X PUT "${API}/job/${jid}" \
        -H "$AUTH" -H 'Content-Type: application/json' \
        -d @/tmp/acr-update.json)
      if [[ "$code" != "200" ]]; then
        echo "    FAIL update code=${code} $(head -c 240 /tmp/acr-upd.json)"
        FAIL=$((FAIL + 1))
        # 尽量恢复发布
        if [[ "$STATUS" == "published" ]]; then
          curl -sf -X POST "${API}/job/${jid}/status" -H "$AUTH" -H 'Content-Type: application/json' \
            -d "{\"id\":\"${jid}\",\"status\":\"published\",\"version\":\"${VERSION}\",\"change_describe\":\"restore after failed ACR migrate\"}" >/dev/null || true
        fi
        continue
      fi

      if [[ "$STATUS" == "published" ]]; then
        code=$(curl -sS -o /tmp/acr-status.json -w '%{http_code}' -X POST "${API}/job/${jid}/status" \
          -H "$AUTH" -H 'Content-Type: application/json' \
          -d "{\"id\":\"${jid}\",\"status\":\"published\",\"version\":\"${VERSION}\",\"change_describe\":\"migrate image to ACR\"}")
        if [[ "$code" != "200" ]]; then
          echo "    FAIL republish code=${code} $(head -c 200 /tmp/acr-status.json)"
          FAIL=$((FAIL + 1))
          continue
        fi
      fi
      echo "    OK"
      OK=$((OK + 1))
    done < /tmp/acr-jobs-ids.txt

    [[ "$COUNT" -lt 100 ]] && break
    PAGE=$((PAGE + 1))
  done
done

echo ""
echo "==== SUMMARY DRY_RUN=${DRY_RUN} OK=${OK} SKIP=${SKIP} FAIL=${FAIL} ===="
[[ "$FAIL" -eq 0 ]]
