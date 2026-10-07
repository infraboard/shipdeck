#!/usr/bin/env bash
# 集群内网关（APISIX + etcd）的起停，以及宿主机到网关自身的 port-forward 看护。
#
# 为什么要有它：本地现在把 APISIX 跑在 Docker 里（集群外），所以必须给**每个业务**开一个
# NodePort 才能让网关够到 ClusterIP。把网关搬进集群后，上游直接写
# `<svc>.<ns>.svc:<port>` / ClusterIP，业务**零 NodePort**；宿主机只剩网关自身两个口的转发
# （那是"前门"，生产里本来也是 LB/Ingress，与给每个业务开洞不是一回事）。
#
# 用法：
#   ./server/scripts/apisix-k8s-up.sh up   [prod|e2e]   # 建 ConfigMap + apply + 等就绪 + 后台起 pf
#   ./server/scripts/apisix-k8s-up.sh pf   [prod|e2e]   # 只跑 pf 看护（前台，up 内部用它）
#   ./server/scripts/apisix-k8s-up.sh down [prod|e2e]   # 停 pf + 删除集群内资源
#
# 宿主机端口默认与 docker-compose 那套一致（prod: 19180/19080，e2e: 9180/9080），
# 这样切换时平台的网关设施配置不用改。想与现有 Docker 网关**并行验证**，换一组端口：
#   ./server/scripts/apisix-k8s-up.sh up prod --admin-port 29180 --data-port 29080
set -uo pipefail
export PATH="/usr/bin:/bin:/usr/sbin:/sbin:/opt/homebrew/bin:/usr/local/bin:${PATH:-}"

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
MANIFEST="${ROOT}/server/pkg/apisix/testdata/k8s/apisix.yaml"
CONF="${ROOT}/server/pkg/apisix/testdata/config.yaml"
PLUGIN_DIR="${ROOT}/server/pkg/apisix/plugins"
ADMIN_KEY="edd1c9f034335f136f87ad84b625c8f1"

ACTION="${1:-up}"
INSTANCE="${2:-prod}"
ADMIN_PORT=""; DATA_PORT=""
shift 2 2>/dev/null || shift $# 2>/dev/null || true
while [ $# -gt 0 ]; do
  case "$1" in
    --admin-port) ADMIN_PORT="${2:-}"; shift 2 ;;
    --data-port)  DATA_PORT="${2:-}";  shift 2 ;;
    *) echo "unknown arg: $1" >&2; exit 2 ;;
  esac
done

case "${INSTANCE}" in
  prod) NS="apisix-prod"; DEF_ADMIN=19180; DEF_DATA=19080 ;;
  e2e)  NS="apisix-e2e";  DEF_ADMIN=9180;  DEF_DATA=9080 ;;
  *) echo "instance 只能是 prod 或 e2e（收到 ${INSTANCE}）" >&2; exit 2 ;;
esac
ADMIN_PORT="${ADMIN_PORT:-${DEF_ADMIN}}"
DATA_PORT="${DATA_PORT:-${DEF_DATA}}"
PIDFILE="/tmp/shipdeck-apisix-k8s-${INSTANCE}-pf.pid"
LOGFILE="/tmp/shipdeck-apisix-k8s-${INSTANCE}-pf.log"

need(){ command -v "$1" >/dev/null 2>&1 || { echo "缺少命令: $1" >&2; exit 1; }; }
port_busy(){ lsof -nP -iTCP:"$1" -sTCP:LISTEN >/dev/null 2>&1; }

# ---------------------------------------------------------------- pf 看护
run_pf(){
  echo "port-forward 看护启动 (namespace=${NS} admin=${ADMIN_PORT}->9180 data=${DATA_PORT}->9080)"
  while true; do
    if ! port_busy "${ADMIN_PORT}"; then
      lsof -ti tcp:"${ADMIN_PORT}" 2>/dev/null | xargs kill 2>/dev/null || true
      kubectl port-forward -n "${NS}" svc/apisix "${ADMIN_PORT}:9180" >>/tmp/pf-apisix-${INSTANCE}-admin.log 2>&1 &
      echo "$(date '+%H:%M:%S') up admin ${ADMIN_PORT}"
    fi
    if ! port_busy "${DATA_PORT}"; then
      lsof -ti tcp:"${DATA_PORT}" 2>/dev/null | xargs kill 2>/dev/null || true
      kubectl port-forward -n "${NS}" svc/apisix "${DATA_PORT}:9080" >>/tmp/pf-apisix-${INSTANCE}-data.log 2>&1 &
      echo "$(date '+%H:%M:%S') up dataplane ${DATA_PORT}"
    fi
    sleep 5
  done
}

# ---------------------------------------------------------------- down
if [ "${ACTION}" = "down" ]; then
  if [ -f "${PIDFILE}" ]; then
    kill "$(cat "${PIDFILE}")" 2>/dev/null || true
    rm -f "${PIDFILE}"
    echo "已停 pf 看护（pid 文件 ${PIDFILE}）"
  fi
  lsof -ti tcp:"${ADMIN_PORT}" 2>/dev/null | xargs kill 2>/dev/null || true
  lsof -ti tcp:"${DATA_PORT}" 2>/dev/null | xargs kill 2>/dev/null || true
  kubectl delete -n "${NS}" -f "${MANIFEST}" --ignore-not-found >/dev/null 2>&1 || true
  kubectl delete configmap -n "${NS}" apisix-config apisix-plugin-admit apisix-plugin-dye --ignore-not-found >/dev/null 2>&1 || true
  echo "已删除命名空间 ${NS} 内的网关资源（namespace 本身保留）"
  exit 0
fi

# ---------------------------------------------------------------- pf-only
if [ "${ACTION}" = "pf" ]; then
  run_pf
  exit 0
fi

# ---------------------------------------------------------------- up
need kubectl
need docker
kubectl get ns "${NS}" >/dev/null 2>&1 || kubectl create namespace "${NS}"
kubectl get ns "${NS}" >/dev/null 2>&1 || { echo "无法创建/访问命名空间 ${NS}" >&2; exit 1; }

for p in "${ADMIN_PORT}" "${DATA_PORT}"; do
  if port_busy "${p}"; then
    echo "⚠️  宿主机端口 ${p} 已被占用（很可能是现有 Docker 网关）。" >&2
    echo "    并行验证请换端口：$0 up ${INSTANCE} --admin-port 29${ADMIN_PORT#1} --data-port 29${DATA_PORT#1}" >&2
    echo "    正式切换请先 make apisix-prod-down / make apisix-down 停掉 Docker 那套。" >&2
    exit 1
  fi
done

echo "== 1/4 从仓库文件生成 ConfigMap（避免清单与源码不同步）=="
kubectl create configmap apisix-config -n "${NS}" \
  --from-file=config.yaml="${CONF}" --dry-run=client -o yaml | kubectl apply -f - >/dev/null
kubectl create configmap apisix-plugin-admit -n "${NS}" \
  --from-file=shipdeck-admit.lua="${PLUGIN_DIR}/shipdeck-admit.lua" --dry-run=client -o yaml | kubectl apply -f - >/dev/null
kubectl create configmap apisix-plugin-dye -n "${NS}" \
  --from-file=shipdeck-dye.lua="${PLUGIN_DIR}/shipdeck-dye.lua" --dry-run=client -o yaml | kubectl apply -f - >/dev/null
echo "   apisix-config / apisix-plugin-admit / apisix-plugin-dye"

echo "== 2/4 应用清单 =="
kubectl apply -n "${NS}" -f "${MANIFEST}"

echo "== 3/4 等待就绪 =="
kubectl rollout status deploy/etcd   -n "${NS}" --timeout=120s
kubectl rollout status deploy/apisix -n "${NS}" --timeout=180s

echo "== 4/4 后台启动 port-forward 看护 =="
if [ -f "${PIDFILE}" ] && kill -0 "$(cat "${PIDFILE}")" 2>/dev/null; then
  echo "   已有看护在跑（pid $(cat "${PIDFILE}")），先 down 或 kill 再重来"
else
  nohup "$0" pf "${INSTANCE}" --admin-port "${ADMIN_PORT}" --data-port "${DATA_PORT}" \
    >"${LOGFILE}" 2>&1 &
  echo $! > "${PIDFILE}"
  echo "   pid $(cat "${PIDFILE}")  日志 ${LOGFILE}"
fi

echo
echo "== 自检 =="
for i in $(seq 1 20); do
  c="$(curl -s -o /dev/null -w '%{http_code}' --max-time 3 -H "X-API-KEY: ${ADMIN_KEY}" "http://127.0.0.1:${ADMIN_PORT}/apisix/admin/routes" 2>/dev/null)"
  [ "${c}" = "200" ] && { echo "   ✓ Admin http://127.0.0.1:${ADMIN_PORT} -> 200"; break; }
  sleep 2
done
[ "${c}" = "200" ] || { echo "   ✗ Admin 未就绪，看 ${LOGFILE} 与 /tmp/pf-apisix-${INSTANCE}-*.log" >&2; exit 1; }
d="$(curl -s -o /dev/null -w '%{http_code}' --max-time 3 "http://127.0.0.1:${DATA_PORT}/" 2>/dev/null)"
echo "   ✓ 数据面 http://127.0.0.1:${DATA_PORT} -> ${d}（404 也算通，说明网关在）"

cat <<EOF

集群内网关已就绪（namespace=${NS}）。
接下来要切平台与账本，见 docs/APISIX_K8S_MIGRATION.md。关键两步：

  1) 网关设施（facility）指向本机转发口（端口没变的话通常不用改）：
       address       = http://127.0.0.1:${ADMIN_PORT}
       dataplane_url = http://127.0.0.1:${DATA_PORT}
  2) 把「正式槽」单元的 backend_ref 从集群外地址改成集群内写法，例如：
       host.docker.internal:30100  ->  demo-shop-web-prod.default.svc:80
     backendHostLooksOffCluster 只认 127.0.0.1 / localhost / host.docker.internal / ::1 / 0.0.0.0，
     一旦不再是这些，平台就会自动改用 ClusterIP 生成 pre/gray 槽的 backend_ref（不再建 NodePort）。
EOF
