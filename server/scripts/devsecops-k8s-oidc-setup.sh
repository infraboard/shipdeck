#!/usr/bin/env bash
# Local/development bootstrap: trust the docker-desktop Kubernetes ServiceAccount OIDC issuer in Vault JWT auth.
# Idempotent enough for local dev; does NOT mint credentials for cloud STS.
set -euo pipefail
VAULT_ADDR="${VAULT_ADDR:-http://127.0.0.1:8200}"
VAULT_TOKEN="${VAULT_TOKEN:-devops-root}"
K8S_NAMESPACE="${SHIPDECK_RUNNER_NAMESPACE:-shipdeck-system}"
K8S_SA="${SHIPDECK_RUNNER_SA:-shipdeck-agent}"
AUDIENCE="${SHIPDECK_OIDC_AUDIENCE:-shipdeck}"
ROLE="${SHIPDECK_OIDC_VAULT_ROLE:-shipdeck-agent}"
POLICY="${SHIPDECK_OIDC_VAULT_POLICY:-shipdeck-devsecops-runner}"
VAULT_POLICY_PATH="${SHIPDECK_OIDC_VAULT_POLICY_PATH:-secret/data/devops/mflow/*}"

tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT
kubectl get --raw /openid/v1/jwks > "${tmp}/jwks.json"
cat > "${tmp}/jwk2pem.go" <<'GO'
package main
import("crypto/rsa";"crypto/x509";"encoding/base64";"encoding/json";"encoding/pem";"math/big";"os")
type key struct { N string `json:"n"`; E string `json:"e"` }
type jwks struct { Keys []key `json:"keys"` }
func main(){ b,_:=os.ReadFile(os.Args[1]); var j jwks; if json.Unmarshal(b,&j)!=nil||len(j.Keys)==0{panic("bad jwks")}; kb,_:=base64.RawURLEncoding.DecodeString(j.Keys[0].N); eb,_:=base64.RawURLEncoding.DecodeString(j.Keys[0].E); pub:=&rsa.PublicKey{N:new(big.Int).SetBytes(kb),E:int(new(big.Int).SetBytes(eb).Int64())}; der,_:=x509.MarshalPKIXPublicKey(pub); pem.Encode(os.Stdout,&pem.Block{Type:"PUBLIC KEY",Bytes:der}) }
GO
go run "${tmp}/jwk2pem.go" "${tmp}/jwks.json" > "${tmp}/oidc.pem"

python3 - "$VAULT_ADDR" "$VAULT_TOKEN" "${tmp}/oidc.pem" "$K8S_NAMESPACE" "$K8S_SA" "$AUDIENCE" "$ROLE" "$POLICY" "$VAULT_POLICY_PATH" <<'PY'
import json, sys, urllib.request, urllib.error
vaddr, token, pem_path, ns, sa, audience, role, policy, secret_path = sys.argv[1:]
def call(method, path, body=None):
    data = None if body is None else json.dumps(body).encode()
    h = {"X-Vault-Token": token}
    if data is not None: h["Content-Type"] = "application/json"
    req = urllib.request.Request(vaddr + path, data=data, method=method, headers=h)
    try:
        with urllib.request.urlopen(req) as r: return r.status, json.loads(r.read() or b"{}")
    except urllib.error.HTTPError as e: return e.code, json.loads(e.read() or b"{}")
pem = open(pem_path).read()
status, _ = call("POST", "/v1/sys/auth/jwt", {"type": "jwt", "description": "DevSecOps Kubernetes workload identity (local dev)"})
if status not in (200, 204, 400):
    raise SystemExit("enable jwt auth failed: %s" % status)
status, out = call("POST", "/v1/auth/jwt/config", {
    "jwt_issuer": "https://kubernetes.default.svc.cluster.local",
    "bound_issuer": "https://kubernetes.default.svc.cluster.local",
    "jwt_validation_pubkeys": [pem],
    "jwt_supported_algs": ["RS256"],
})
if status not in (200, 204): raise SystemExit("jwt config failed: %s %s" % (status, out))
hcl = 'path "%s" {\n  capabilities = ["read"]\n}\n' % secret_path
status, out = call("PUT", "/v1/sys/policies/acl/" + policy, {"policy": hcl})
if status not in (200, 204): raise SystemExit("policy write failed: %s %s" % (status, out))
status, out = call("POST", "/v1/auth/jwt/role/" + role, {
    "role_type": "jwt",
    "bound_audiences": [audience],
    "bound_claims": {"sub": "system:serviceaccount:%s:%s" % (ns, sa)},
    "user_claim": "sub",
    "policies": [policy],
    "ttl": "15m",
    "max_ttl": "30m",
    "token_type": "service",
})
if status not in (200, 204): raise SystemExit("role write failed: %s %s" % (status, out))
print("Vault JWT auth configured: issuer=https://kubernetes.default.svc.cluster.local audience=%s subject=system:serviceaccount:%s:%s" % (audience, ns, sa))
PY
