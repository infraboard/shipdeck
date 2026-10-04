#!/usr/bin/env bash
# 本地 Vault -dev 重建后，把 demo 依赖的 KV 写回（kubeconfig / APISIX admin / MinIO）。
# Vault -dev 是内存：容器重建后路径 404 →「vault 路径不存在: {"errors":[]}」。
# 见 docs/DEV_DEPS.md。
set -euo pipefail
export PATH="/usr/bin:/bin:/usr/sbin:/sbin:/opt/homebrew/bin:/usr/local/bin:${PATH:-}"

VAULT_ADDR="${VAULT_ADDR:-http://127.0.0.1:8200}"
VAULT_TOKEN="${VAULT_TOKEN:-devops-root}"
KUBECONFIG_FILE="${KUBECONFIG:-$HOME/.kube/config}"
APISIX_ADMIN_KEY="${APISIX_ADMIN_KEY:-edd1c9f034335f136f87ad84b625c8f1}"

if ! curl -sf "${VAULT_ADDR}/v1/sys/health?standbyok=true" >/dev/null; then
  echo "ERROR: Vault 不可达 ${VAULT_ADDR}（先 ./docs/dev-up.sh 或 docker start devops-vault）"
  exit 1
fi
if [[ ! -f "$KUBECONFIG_FILE" ]]; then
  echo "ERROR: 缺少 kubeconfig: $KUBECONFIG_FILE"
  exit 1
fi

python3 - "$VAULT_ADDR" "$VAULT_TOKEN" "$KUBECONFIG_FILE" "$APISIX_ADMIN_KEY" <<'PY'
import json, sys, urllib.request
addr, token, kube_path, apisix_key = sys.argv[1:5]
kube = open(kube_path).read()
puts = {
    # e2e_docker_desktop_kubeconfig — test/prod k8s 设施
    "devops/mflow/default/afe53b6f-05a3-4271-8a79-d92f5c954099": kube,
    # apisix_admin_key — local-apisix-e2e / prod
    "devops/mflow/default/8b1ed14f-a717-470d-9a13-f748ef7b7f8d": apisix_key,
    # e2e_minio
    "devops/mflow/default/fde9e10d-efd1-4095-805c-8762bed86bbd": json.dumps({
        "access_key": "minioadmin",
        "secret_key": "minioadmin",
        "endpoint": "http://127.0.0.1:9000",
    }),
}
for path, value in puts.items():
    body = json.dumps({"data": {"value": value, "meta": {"reseed": "vault-reseed-demo"}}}).encode()
    req = urllib.request.Request(
        f"{addr}/v1/secret/data/{path}",
        data=body,
        headers={"X-Vault-Token": token, "Content-Type": "application/json"},
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=15) as r:
        d = json.load(r)
    print(f"OK {path} v{d.get('data', {}).get('version')}")
print("done — 可再试部署/回滚；勿把脱敏 ****** 写回密钥表单")
print("NOTE: 生产环境 docker-desktop 设施用的是库内加密 Secret 4faec33e，不在上面这条 Vault 路径。")
PY

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
if command -v go >/dev/null 2>&1; then
  echo "rewriting application-encrypted prod kubeconfig (4faec33e)…"
  (cd "$ROOT" && go run ./server/scripts/reseedkube)
fi
