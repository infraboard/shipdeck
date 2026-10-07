#!/usr/bin/env bash
# ShipDeck 本地开发环境就绪体检（只读，不改任何环境）。
#
# 为什么需要它：本会话踩过的坑都不是「进程没起」这么直白 ——
#   * APISIX 上游节点指向已死的端口（181xx / 301xx 与 k8s 实际 NodePort 不一致）→ 数据面 502
#   * 白名单同步缺 MDEPLOY_ADMIT_CALLBACK_BASE/TOKEN → 插件根本挂不上
#   * 插件每个 worker 的 watched 表靠真实请求填充 → 没流量就全部掉线、名单回到未生效
# 所以除「端口通不通」外，这里专门逐条查：上游节点存活、shipdeck-admit 是否挂上、worker 心跳是否新鲜。
#
# 用法:
#   ./server/scripts/dev-env-check.sh
#   make check-env
#
# 退出码: 0 = 无 FAIL（可以有 WARN）; 1 = 有 FAIL
#
# 注意：macOS 自带 bash 3.2 对多字节字符不友好，$VAR 后面紧跟全角字符会被当成变量名的一部分，
#      因此本文件里变量引用一律写成 ${VAR}。
set -uo pipefail
export PATH="/usr/bin:/bin:/usr/sbin:/sbin:/opt/homebrew/bin:/usr/local/bin:${PATH:-}"

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
SERVER_URL="${SHIPDECK_SERVER_URL:-http://127.0.0.1:8080}"
WEB_URL="${SHIPDECK_WEB_URL:-http://localhost:5173}"
AGENT_PORT="${SHIPDECK_AGENT_PORT:-8848}"
MYSQL_CONTAINER="${SHIPDECK_MYSQL_CONTAINER:-mysql}"
MYSQL_DB="${SHIPDECK_DB:-go20}"
MYSQL_ROOT_PW="${SHIPDECK_MYSQL_ROOT_PASSWORD:-123456}"
DEPS_PROJECT="${SHIPDECK_DEPS_PROJECT:-shipdeck-deps}"
ADMIT_FRESH_SEC="${SHIPDECK_ADMIT_FRESH_SEC:-120}"
# 网关 -> 「显示名|admin端口|数据面端口|容器名」
GATEWAYS=(
  "local-apisix-e2e|9180|9080|mdeploy-apisix"
  "local-apisix-prod|19180|19080|mdeploy-apisix-prod"
)

PASS=0; FAIL=0; WARN=0
if [ -t 1 ]; then CL_G=$'\033[32m'; CL_R=$'\033[31m'; CL_Y=$'\033[33m'; CL_B=$'\033[1m'; CL_N=$'\033[0m'
else CL_G=; CL_R=; CL_Y=; CL_B=; CL_N=; fi
ok()   { PASS=$((PASS+1)); printf '  %s✓%s %s\n' "${CL_G}" "${CL_N}" "$1"; }
bad()  { FAIL=$((FAIL+1)); printf '  %s✗%s %s\n' "${CL_R}" "${CL_N}" "$1"; [ -n "${2:-}" ] && printf '      %s\n' "$2"; return 0; }
warn() { WARN=$((WARN+1)); printf '  %s!%s %s\n' "${CL_Y}" "${CL_N}" "$1"; [ -n "${2:-}" ] && printf '      %s\n' "$2"; return 0; }
section(){ printf '\n%s== %s ==%s\n' "${CL_B}" "$1" "${CL_N}"; }
has(){ command -v "$1" >/dev/null 2>&1; }

http_code(){ curl -s -o /dev/null -w '%{http_code}' --max-time "${2:-5}" "$1" 2>/dev/null || echo 000; }

# 宿主机文件 md5（macOS 用 md5 -q，Linux 用 md5sum）
file_md5(){ if has md5; then md5 -q "$1" 2>/dev/null; else md5sum "$1" 2>/dev/null | awk '{print $1}'; fi; }

tcp_open(){
  python3 - "$1" "$2" <<'PY' 2>/dev/null
import socket,sys
try:
    s=socket.create_connection((sys.argv[1],int(sys.argv[2])),timeout=1.5); s.close(); print("open")
except Exception:
    print("closed")
PY
}

# 与 seen_at 同为「本地时间字符串」，避开 MySQL NOW() 返回 UTC 的坑
local_minus(){
  date -v-"$1"S '+%Y-%m-%d %H:%M:%S' 2>/dev/null || date -d "$1 seconds ago" '+%Y-%m-%d %H:%M:%S'
}
# 注意：必须带上库名，否则 "No database selected" 会让查询静默返回空
mysql_q(){ docker exec -e MYSQL_PWD="${MYSQL_ROOT_PW}" "${MYSQL_CONTAINER}" mysql --default-character-set=utf8mb4 -h 127.0.0.1 -uroot -N "${MYSQL_DB}" -e "$1" 2>/dev/null; }

echo "${CL_B}ShipDeck 开发环境体检${CL_N}  $(date '+%Y-%m-%d %H:%M:%S')"
echo "  仓库: ${ROOT}"

# ---------------------------------------------------------------- 1. 工具链
section "1. 工具链"
for c in docker go node npm python3 curl; do
  if has "$c"; then ok "$c $("$c" --version 2>/dev/null | head -1 | cut -c1-40)"; else bad "缺少命令: $c"; fi
done
has kubectl && ok "kubectl 可用" || warn "没有 kubectl" "demo 后端 / NodePort 相关检查会跳过"
docker compose version >/dev/null 2>&1 && ok "docker compose 插件可用" || bad "docker compose 插件不可用"
if ! has docker; then
  printf '\n%s无法继续：没有 docker%s\n' "${CL_R}" "${CL_N}"; exit 1
fi

# ---------------------------------------------------------------- 2. Docker
section "2. Docker 守护进程"
if docker info >/dev/null 2>&1; then
  ok "docker daemon 运行中 $(docker info --format '{{.ServerVersion}}' 2>/dev/null)"
else
  bad "docker daemon 不可用" "启动 Docker Desktop 后重试"; printf '\n%s后续检查跳过%s\n' "${CL_R}" "${CL_N}"; exit 1
fi

# ---------------------------------------------------------------- 3. 依赖容器
section "3. 依赖容器 compose=${DEPS_PROJECT}"
for svc in mysql redis nats vault minio registry; do
  cname=""
  case "$svc" in
    mysql) cname=mysql ;; redis) cname=redis ;; nats) cname=devops-nats ;;
    vault) cname=devops-vault ;; minio) cname=dev-minio-1 ;; registry) cname=local-registry ;;
  esac
  if ! docker inspect "${cname}" >/dev/null 2>&1; then
    bad "${svc} 容器 ${cname} 不存在" "跑 make deps-up"; continue
  fi
  running="$(docker inspect -f '{{.State.Running}}' "${cname}" 2>/dev/null)"
  health="$(docker inspect -f '{{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}}' "${cname}" 2>/dev/null)"
  if [ "${running}" != "true" ]; then
    bad "${svc} 容器 ${cname} 未运行"
  elif [ "${health}" = "healthy" ] || [ "${health}" = "none" ]; then
    ok "${svc} 容器 ${cname} ${health}"
  else
    bad "${svc} 容器 ${cname} 健康检查=${health}" "docker compose -p ${DEPS_PROJECT} -f docs/docker-compose.yml logs ${svc}"
  fi
done

# ---------------------------------------------------------------- 4. 依赖端口
section "4. 依赖端口探测"
probe(){
  local c; c="$(http_code "$2")"
  if [ "$c" = "$3" ] || { [ "$3" = "any" ] && [ "$c" != "000" ]; }; then ok "$1 $2 -> $c"; else bad "$1 $2 -> $c 期望 $3"; fi
}
probe nats     "http://127.0.0.1:8222/healthz" 200
probe vault    "http://127.0.0.1:8200/v1/sys/health?standbyok=true" 200
probe minio    "http://127.0.0.1:9000/minio/health/live" 200
probe registry "http://127.0.0.1:5001/v2/" 200
if mysql_q "SELECT 1" | grep -q 1; then ok "mysql 127.0.0.1:3306 可登录"; else bad "mysql 无法登录" "检查容器 ${MYSQL_CONTAINER} 与 root 口令"; fi
if docker exec redis redis-cli ping >/dev/null 2>&1; then ok "redis 127.0.0.1:6379 PONG"; else bad "redis 不可用"; fi
tables="$(mysql_q "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='${MYSQL_DB}';")"
if [ "${tables:-0}" -gt 0 ] 2>/dev/null; then ok "数据库 ${MYSQL_DB} 已初始化 ${tables} 张表"; else bad "数据库 ${MYSQL_DB} 不存在或没有表" "make init，或确认 application.toml 的 database"; fi

# ---------------------------------------------------------------- 5. APISIX
section "5. APISIX 网关（容器 / Admin / 数据面 / 上游节点 / 白名单插件）"
# 账本里 phase≠running 的单元所期望的 backend_ref：上游指到这些地址说明「槽还没发布」，不是配置错。
UNDEPLOYED_REFS="$(mysql_q "SELECT DISTINCT traffic_binding->>'\$.backend_ref' FROM mdeploy_deploy_units WHERE phase <> 'running' AND traffic_binding->>'\$.backend_ref' IS NOT NULL;")"
apisix_gateway(){
  local disp="$1" admin="$2" data="$3" ctr="$4" lvl msg hint
  echo "  ${CL_B}— ${disp}${CL_N}"
  if ! docker inspect "${ctr}" >/dev/null 2>&1; then
    bad "${disp} 容器 ${ctr} 不存在" "按 docs/DEV_DEPS.md 起本地 APISIX"; return
  fi
  local running; running="$(docker inspect -f '{{.State.Running}}' "${ctr}" 2>/dev/null)"
  [ "${running}" = "true" ] && ok "${disp} 容器 ${ctr} 运行中" || bad "${disp} 容器 ${ctr} 未运行"
  local key; key="$(docker exec "${ctr}" sh -c "grep -A4 'admin_key:' /usr/local/apisix/conf/config.yaml 2>/dev/null | sed -n 's/.*key: *//p' | head -1" 2>/dev/null | tr -d '\r')"
  [ -n "${key}" ] || key="${APISIX_ADMIN_KEY:-edd1c9f034335f136f87ad84b625c8f1}"

  # 插件 lua 是否和仓库一致。这一项能直接抓到「容器里跑的是旧副本」这类事故：
  # 旧版 shipdeck-admit 没有 init 钩子，定时拉取只在有请求时发生，名单 2 分钟就掉线。
  local p repo_md5 ctr_md5
  for p in shipdeck-admit shipdeck-dye; do
    repo="${ROOT}/server/pkg/apisix/plugins/${p}.lua"
    [ -f "${repo}" ] || continue
    if ! docker exec "${ctr}" test -f "/usr/local/apisix/apisix/plugins/${p}.lua" >/dev/null 2>&1; then
      bad "${disp} 容器里没有 ${p}.lua" "compose 漏挂插件；用 make apisix-prod-up / make apisix-up 重建"
      continue
    fi
    repo_md5="$(file_md5 "${repo}")"
    ctr_md5="$(docker exec "${ctr}" sh -c "md5sum /usr/local/apisix/apisix/plugins/${p}.lua 2>/dev/null | awk '{print \$1}'" 2>/dev/null | tr -d '\r')"
    if [ -n "${repo_md5}" ] && [ "${repo_md5}" = "${ctr_md5}" ]; then
      ok "${disp} ${p}.lua 与仓库一致"
    else
      bad "${disp} ${p}.lua 与仓库不一致，容器里是旧副本" \
          "该网关的 compose 可能漏挂了插件；用 make apisix-prod-up / make apisix-up 重建后 reload"
    fi
  done

  while IFS='|' read -r lvl msg hint; do
    case "${lvl}" in
      OK)   ok   "${msg}" ;;
      WARN) warn "${msg}" "${hint}" ;;
      *)    bad  "${msg}" "${hint}" ;;
    esac
  done < <(python3 - "${disp}" "http://127.0.0.1:${admin}" "${key}" "${data}" "${UNDEPLOYED_REFS}" <<'PY'
import json,sys,socket,urllib.request,ipaddress
disp, admin, key, data = sys.argv[1:5]
# 账本里 phase≠running 的单元的 backend_ref：命中说明「这个槽还没发布」，不是配置错
UNDEPLOYED=set(x.strip() for x in (sys.argv[5] if len(sys.argv)>5 else "").splitlines() if x.strip())
def is_internal(h):
    try:
        return ipaddress.ip_address(h).is_private
    except Exception:
        return False
# host.docker.internal / 192.168.65.254 都是「容器看到的宿主机」，在宿主机上要探测 127.0.0.1
HOST_ALIASES=("host.docker.internal","localhost","127.0.0.1","192.168.65.254","")
def host_probe(h):
    return "127.0.0.1" if h in HOST_ALIASES else h
def out(l,m,h=""): print("%s|%s|%s" % (l,m,h), flush=True)
def get(p):
    r=urllib.request.Request(admin+p, headers={"X-API-KEY":key})
    with urllib.request.urlopen(r, timeout=5) as resp: return json.load(resp)
try:
    routes=get("/apisix/admin/routes")
except Exception as e:
    out("BAD", "%s Admin API 不可达 %s" % (disp, admin), str(e))
    out("BAD", "%s 数据面 :%s 无法确认" % (disp, data), "Admin 不可达")
    sys.exit(0)
out("OK", "%s Admin API 可达 %s" % (disp, admin))
ups={}
try:
    for it in get("/apisix/admin/upstreams").get("list",[]):
        v=it.get("value",{}) or {}; ups[v.get("id")]=v.get("nodes") or {}
except Exception: pass
admit=[]; used=set()
for it in routes.get("list",[]):
    v=it.get("value",{}) or {}
    up=v.get("upstream_id")
    if up: used.add(up)
    pl=v.get("plugins") or {}
    if "shipdeck-admit" in pl: admit.append((v.get("id"), pl.get("shipdeck-admit") or {}))
if admit:
    out("OK", "%s %d 条路由已挂 shipdeck-admit" % (disp, len(admit)))
    for rid, conf in admit[:3]:
        uri=conf.get("snapshot_uri") or ""
        host=uri.split("://",1)[-1].split("/")[0]
        h,_,p=host.partition(":")
        if p:
            try:
                s=socket.create_connection((host_probe(h),int(p)),timeout=1.5); s.close()
                out("OK", "%s %s 回调可达 %s:%s" % (disp, rid, h, p))
            except Exception:
                out("BAD", "%s %s 回调不可达 %s:%s" % (disp, rid, h, p), "插件拉不到快照也回写不了确认，名单永远未生效")
else:
    out("WARN", "%s 没有路由挂 shipdeck-admit" % disp, "确认起 server 时带了 MDEPLOY_ADMIT_CALLBACK_BASE / MDEPLOY_ADMIT_CALLBACK_TOKEN")
dead=[]; undeployed_hit=[]; internal=[]; checked=0
for uid in sorted(used):
    for addr,w in (ups.get(uid) or {}).items():
        try: w=int(w)
        except Exception: w=0
        if w<=0: continue
        h,_,port=addr.rpartition(":")
        checked+=1
        try:
            s=socket.create_connection((host_probe(h),int(port)),timeout=1.5); s.close()
        except Exception:
            # 三分类：账本说这个槽还没部署 / 集群内地址够不到 / 真·不可达（配置错）
            if addr in UNDEPLOYED:
                undeployed_hit.append("%s→%s" % (uid, addr))
            elif is_internal(h):
                internal.append("%s→%s" % (uid, addr))
            else:
                dead.append("%s→%s" % (uid, addr))
if checked:
    if dead:
        out("BAD", "%s 上游节点 %d/%d 不可达" % (disp, len(dead), checked), "; ".join(dead[:5]) + (" …" if len(dead)>5 else ""))
    if undeployed_hit:
        out("WARN", "%s %d 个上游指向尚未部署的槽" % (disp, len(undeployed_hit)),
            "; ".join(undeployed_hit[:4]) + (" …" if len(undeployed_hit)>4 else "") + "（账本里这些单元 phase≠running，属于「还没发布」，不是配置错）")
    if internal:
        out("WARN", "%s %d 个上游是集群内地址，容器里的 APISIX 够不到" % (disp, len(internal)),
            "; ".join(internal[:4]) + (" …" if len(internal)>4 else "") + "（这类要改成 NodePort 或换 host.docker.internal）")
    if not dead and not undeployed_hit and not internal:
        out("OK", "%s 上游节点 %d/%d 全部可达" % (disp, checked, checked))
PY
  )

  local dc; dc="$(http_code "http://127.0.0.1:${data}/")"
  if [ "${dc}" != "000" ]; then ok "${disp} 数据面 :${data} 有响应 HTTP ${dc}"; else bad "${disp} 数据面 :${data} 无响应"; fi
}
for row in "${GATEWAYS[@]}"; do IFS='|' read -r d a p c <<<"$row"; apisix_gateway "$d" "$a" "$p" "$c"; done

# ---------------------------------------------------------------- 6. 应用层
section "6. 应用层 server / agent / web"
sc="$(http_code "${SERVER_URL}/api/devops-server/v1/gateway")"
if [ "${sc}" != "000" ]; then ok "server ${SERVER_URL} -> HTTP ${sc}（401/403 正常，说明鉴权生效）"; else bad "server ${SERVER_URL} 不可达" "make run-server"; fi
tc="$(tcp_open 127.0.0.1 "${AGENT_PORT}")"
[ "${tc}" = "open" ] && ok "agent 127.0.0.1:${AGENT_PORT} 在监听" || warn "agent 127.0.0.1:${AGENT_PORT} 未监听" "make run-agent（Job 调度才需要）"
wc="$(http_code "${WEB_URL}/")"
[ "${wc}" = "200" ] && ok "web ${WEB_URL} -> 200" || bad "web ${WEB_URL} -> ${wc}" "make run-web（默认 http://localhost:5173）"

# ---------------------------------------------------------------- 7. 白名单链路
section "7. 白名单链路（规则 / 插件挂载 / worker 心跳）"
if [ "$(mysql_q "SELECT 1" | head -1)" != "1" ]; then
  warn "跳过白名单心跳检查" "MySQL 不可用"
else
  gws="$(mysql_q "SELECT gateway_id FROM mdeploy_gateway_admit_configs;")"
  if [ -z "${gws}" ]; then
    warn "没有任何网关启用白名单模式" "到网关的「灰度名单」里先设置模式"
  else
    threshold="$(local_minus "${ADMIT_FRESH_SEC}")"
    while read -r gw; do
      [ -n "${gw}" ] || continue
      latest="$(mysql_q "SELECT IFNULL(DATE_FORMAT(MAX(seen_at),'%Y-%m-%d %H:%i:%s'),'') FROM mdeploy_gateway_admit_instances WHERE gateway_id='${gw}';")"
      fresh="$(mysql_q "SELECT COUNT(*) FROM mdeploy_gateway_admit_instances WHERE gateway_id='${gw}' AND seen_at >= '${threshold}';")"
      name="$(mysql_q "SELECT name FROM cmdb_facilities WHERE id='${gw}';")"
      label="${name:-gateway}(${gw:0:8})"
      rules="$(mysql_q "SELECT COUNT(*) FROM mdeploy_gateway_admit_rules WHERE gateway_id='${gw}' AND deleted_at IS NULL;")"
      if [ "${fresh:-0}" -gt 0 ] 2>/dev/null; then
        ok "网关 ${label} 在线数据面实例 ${fresh} 个，最近回报 ${latest}"
      elif [ "${rules:-0}" -gt 0 ] 2>/dev/null; then
        bad "网关 ${label} 有 ${rules} 条白名单规则，但没有在线数据面实例，最近回报 ${latest:-无}，阈值 ${ADMIT_FRESH_SEC}s" \
            "插件每个 worker 的 watched 表靠真实请求填充：给该网关数据面发一次请求即可唤醒；否则名单会回到未生效"
      else
        warn "网关 ${label} 启用了白名单模式但没有生效中的规则，无需节点确认，最近回报 ${latest:-无}"
      fi
    done <<< "${gws}"
  fi
fi

# ---------------------------------------------------------------- 汇总
section "汇总"
printf '  %s通过 %d%s   %s警告 %d%s   %s失败 %d%s\n' "${CL_G}" "${PASS}" "${CL_N}" "${CL_Y}" "${WARN}" "${CL_N}" "${CL_R}" "${FAIL}" "${CL_N}"
if [ "${FAIL}" -gt 0 ]; then
  echo "  结论: ${CL_R}开发环境未就绪${CL_N}（先修上面标 ✗ 的项）"
  exit 1
fi
if [ "${WARN}" -gt 0 ]; then
  echo "  结论: ${CL_Y}基本可用，但有警告${CL_N}"
  exit 0
fi
echo "  结论: ${CL_G}开发环境就绪${CL_N}"
