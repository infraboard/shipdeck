#!/usr/bin/env bash
# Docker Desktop 上 NodePort 常打不到本机 127.0.0.1；用 port-forward 桥到
# backend_ref 的 host.docker.internal:30xxx，并每 5s 巡检掉线自动拉起。
# 用法：./server/scripts/demo-backend-pf.sh
#   nohup ./server/scripts/demo-backend-pf.sh >/tmp/demo-backend-pf.log 2>&1 &
set -euo pipefail
export PATH="/usr/bin:/bin:/usr/sbin:/sbin:/opt/homebrew/bin:/usr/local/bin:${PATH:-}"
NS="${K8S_NAMESPACE:-default}"

MAP=(
  "demo-shop-web-test:30080:80"
  "demo-shop-api-slot-a:30081:8080"
  "demo-shop-api-slot-b:30082:8080"
  "demo-order-blue:30083:8080"
  "demo-order-green:30084:8080"
  "demo-payment-slot-a:30085:8080"
  "demo-payment-slot-b:30087:8080"
  "demo-inventory-slot-a:30088:8080"
  "demo-inventory-slot-b:30090:8080"
  "demo-gateway-slot-a:30091:8080"
  "demo-gateway-slot-b:30092:8080"
)

if ! kubectl get ns "$NS" >/dev/null 2>&1; then
  echo "ERROR: kubectl 连不上集群"
  exit 1
fi

ensure_one() {
  local svc=$1 lport=$2 rport=$3
  kubectl get svc -n "$NS" "$svc" >/dev/null 2>&1 || return 0
  if nc -z -w1 127.0.0.1 "$lport" 2>/dev/null; then
    return 0
  fi
  lsof -ti tcp:"$lport" 2>/dev/null | xargs kill 2>/dev/null || true
  kubectl port-forward --address 0.0.0.0 -n "$NS" "svc/$svc" "${lport}:${rport}" \
    >>/tmp/pf-np-"${lport}".log 2>&1 &
  echo "$(date '+%H:%M:%S') up $svc :$lport (pid $!)"
}

echo "demo-backend-pf watchdog (Ctrl+C 退出)"
while true; do
  for row in "${MAP[@]}"; do
    IFS=: read -r svc lport rport <<<"$row"
    ensure_one "$svc" "$lport" "$rport" || true
  done
  sleep 5
done
