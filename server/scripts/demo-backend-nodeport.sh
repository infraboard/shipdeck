#!/usr/bin/env bash
# 本地演示：把 demo 槽 backend_ref 从 kubectl port-forward 迁到 NodePort。
# APISIX 在 Docker（host.docker.internal），业务在 Docker Desktop k8s → 不能用集群 DNS，
# 用 NodePort 让 kube-proxy 常驻监听，避免 pf 随缩容断开。
#
# 用法：
#   ./server/scripts/demo-backend-nodeport.sh           # patch svc + 更新 shipdeck 单元
#   ./server/scripts/demo-backend-nodeport.sh --dry-run
#   ./server/scripts/demo-backend-nodeport.sh --units-only
#   ./server/scripts/demo-backend-nodeport.sh --svc-only
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
API="${SHIPDECK_API:-http://127.0.0.1:8080/api/devops-server/v1}"
NS="${K8S_NAMESPACE:-default}"
USER="${SHIPDECK_USER:-admin}"
PASS="${SHIPDECK_PASS:-123456}"
DRY=0
UNITS_ONLY=0
SVC_ONLY=0
for a in "$@"; do
  case "$a" in
    --dry-run) DRY=1 ;;
    --units-only) UNITS_ONLY=1 ;;
    --svc-only) SVC_ONLY=1 ;;
    -h|--help) sed -n '1,20p' "$0"; exit 0 ;;
  esac
done

# unit_name|k8s_svc|containerPort|nodePort
# nodePort 与历史 pf 端口一一对应到 30xxx，便于记忆。
MAP=(
  "demo-shop-web-test|demo-shop-web-test|80|30080"
  "demo-shop-api-test-slot-a|demo-shop-api-slot-a|8080|30081"
  "demo-shop-api-test-slot-b|demo-shop-api-slot-b|8080|30082"
  "demo-order-test-blue|demo-order-blue|8080|30083"
  "demo-order-test-green|demo-order-green|8080|30084"
  "demo-payment-test-slot-a|demo-payment-slot-a|8080|30085"
  "demo-payment-test-slot-b|demo-payment-slot-b|8080|30087"
  "demo-inventory-test-slot-a|demo-inventory-slot-a|8080|30088"
  "demo-inventory-test-slot-b|demo-inventory-slot-b|8080|30090"
  "demo-gateway-test-slot-a|demo-gateway-slot-a|8080|30091"
  "demo-gateway-test-slot-b|demo-gateway-slot-b|8080|30092"
  "demo-shop-web-prod|demo-shop-web-prod|80|30100"
  "demo-shop-api-prod-slot-a|demo-shop-api-prod-slot-a|8080|30101"
  "demo-shop-api-prod-slot-b|demo-shop-api-prod-slot-b|8080|30102"
  "demo-order-prod-blue|demo-order-prod-blue|8080|30103"
  "demo-order-prod-green|demo-order-prod-green|8080|30104"
  "demo-payment-prod-slot-a|demo-payment-prod-slot-a|8080|30105"
  "demo-payment-prod-slot-b|demo-payment-prod-slot-b|8080|30107"
  "demo-inventory-prod-slot-a|demo-inventory-prod-slot-a|8080|30108"
  "demo-inventory-prod-slot-b|demo-inventory-prod-slot-b|8080|30110"
  "demo-gateway-prod-slot-a|demo-gateway-prod-slot-a|8080|30109"
  "demo-gateway-prod-slot-b|demo-gateway-prod-slot-b|8080|30111"
)

patch_svc() {
  local svc="$1" cport="$2" nport="$3"
  # 允许别名：单元名与 svc 名不完全一致时再试去掉 -test / 常见简写
  local candidates=("$svc")
  if [[ "$svc" == *"-test-"* ]]; then
    candidates+=("${svc/-test-/-}")
  fi
  if [[ "$svc" == demo-shop-api-slot-* ]]; then
    : # already short form
  fi
  local found=""
  for c in "${candidates[@]}"; do
    if kubectl get svc -n "$NS" "$c" >/dev/null 2>&1; then
      found="$c"
      break
    fi
  done
  if [[ -z "$found" ]]; then
    echo "WARN skip missing svc (tried: ${candidates[*]})"
    return 0
  fi
  echo "svc/$found -> NodePort :$nport (target $cport)"
  if [[ "$DRY" == "1" ]]; then return 0; fi
  local port_name
  port_name="$(kubectl get svc -n "$NS" "$found" -o jsonpath='{.spec.ports[0].name}' 2>/dev/null || true)"
  [[ -z "$port_name" ]] && port_name=http
  kubectl patch svc -n "$NS" "$found" --type=merge -p \
    "{\"spec\":{\"type\":\"NodePort\",\"ports\":[{\"port\":${cport},\"targetPort\":${cport},\"nodePort\":${nport},\"name\":\"${port_name}\",\"protocol\":\"TCP\"}]}}" \
    >/dev/null
}

token() {
  curl -fsS -X POST "$API/token" \
    -H 'Content-Type: application/json' \
    -d "{\"issuer\":\"password\",\"parameter\":{\"username\":\"$USER\",\"password\":\"$PASS\"}}" \
    | python3 -c 'import json,sys; print(json.load(sys.stdin)["access_token"])'
}

update_units() {
  local tok="$1"
  python3 - "$API" "$tok" "$DRY" <<'PY'
import json,sys,urllib.request
api, tok, dry = sys.argv[1], sys.argv[2], sys.argv[3] == "1"
H={"Authorization": f"Bearer {tok}", "Content-Type": "application/json"}

# same map as bash (unit -> nodePort)
MAP = {
  "demo-shop-web-test": 30080,
  "demo-shop-api-test-slot-a": 30081,
  "demo-shop-api-test-slot-b": 30082,
  "demo-order-test-blue": 30083,
  "demo-order-test-green": 30084,
  "demo-payment-test-slot-a": 30085,
  "demo-payment-test-slot-b": 30087,
  "demo-inventory-test-slot-a": 30088,
  "demo-inventory-test-slot-b": 30090,
  "demo-gateway-test-slot-a": 30091,
  "demo-gateway-test-slot-b": 30092,
  "demo-shop-web-prod": 30100,
  "demo-shop-api-prod-slot-a": 30101,
  "demo-shop-api-prod-slot-b": 30102,
  "demo-order-prod-blue": 30103,
  "demo-order-prod-green": 30104,
  "demo-payment-prod-slot-a": 30105,
  "demo-payment-prod-slot-b": 30107,
  "demo-inventory-prod-slot-a": 30108,
  "demo-inventory-prod-slot-b": 30110,
  "demo-gateway-prod-slot-a": 30109,
  "demo-gateway-prod-slot-b": 30111,
}

items=[]
page=1
while page<=20:
  req=urllib.request.Request(f"{api}/deploy_unit?page_size=50&page_number={page}", headers=H)
  with urllib.request.urlopen(req, timeout=30) as r:
    d=json.load(r)
  data=d.get("data") if isinstance(d.get("data"), dict) else d
  batch=data.get("items") or []
  if not batch: break
  items.extend(batch)
  if len(batch)<50: break
  page+=1
by={u["name"]: u for u in items}

for name, port in MAP.items():
  u=by.get(name)
  if not u:
    print(f"WARN missing unit {name}")
    continue
  tb=dict(u.get("traffic_binding") or {})
  new=f"host.docker.internal:{port}"
  old=(tb.get("backend_ref") or "").strip()
  if old == new:
    print(f"SKIP {name} {new}")
    continue
  print(f"unit {name}: {old!r} -> {new}")
  if dry:
    continue
  if not tb.get("provider"):
    tb["provider"]="apisix"
  tb["backend_ref"]=new
  body={"traffic_binding": tb}
  req=urllib.request.Request(
    f"{api}/deploy_unit/{u['id']}",
    data=json.dumps(body).encode(),
    headers=H,
    method="PUT",
  )
  with urllib.request.urlopen(req, timeout=30) as r:
    out=json.load(r)
  data=out.get("data") if isinstance(out.get("data"), dict) else out
  got=(data.get("traffic_binding") or {}).get("backend_ref")
  if got != new:
    raise SystemExit(f"update failed {name}: got {got}")
print("units done")
PY
}

echo "== demo backend NodePort =="
if [[ "$UNITS_ONLY" != "1" ]]; then
  if ! kubectl get ns "$NS" >/dev/null 2>&1; then
    echo "ERROR: kubectl 连不上集群（当前 context 需可用）。可先 --units-only 只改账本。"
    exit 1
  fi
  for row in "${MAP[@]}"; do
    IFS='|' read -r _unit svc cport nport <<<"$row"
    patch_svc "$svc" "$cport" "$nport"
  done
fi

if [[ "$SVC_ONLY" != "1" ]]; then
  TOK="$(token)"
  update_units "$TOK"
fi

echo "OK. 验证示例: curl -sS http://127.0.0.1:30083/ 或 nc -z 127.0.0.1 30083"
echo "APISIX 容器经 host.docker.internal:NodePort 访问；无需再 kubectl port-forward 业务槽。"
