#!/usr/bin/env bash
# Repeatable local DevSecOps default-stack checks. No cluster mutations; read only.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"
export GOCACHE="${GOCACHE:-/tmp/shipdeck-go-cache}"
export GOWORK="${GOWORK:-off}"

echo "== go test ./... =="
go test ./... >/tmp/devsecops-go-test.log 2>&1 || { tail -40 /tmp/devsecops-go-test.log; exit 1; }
echo "PASS"

echo "== go vet ./... =="
go vet ./... >/tmp/devsecops-go-vet.log 2>&1 || { tail -40 /tmp/devsecops-go-vet.log; exit 1; }
echo "PASS"

echo "== plugin module tests =="
for d in sbom_components finding_normalizer plugin_sample iac_plan_normalizer iac_apply_guard provenance_verifier; do
  (cd "plugins/artifact_evidence/$d" && GOWORK=off GOCACHE="$GOCACHE" go test ./... >/dev/null)
  echo "PASS $d"
done

echo "== OPA Rego tests =="
docker run --rm -v "$ROOT/deploy/devsecops/opa:/policies:ro" openpolicyagent/opa:latest test /policies >/tmp/devsecops-opa-test.log 2>&1 || { tail -20 /tmp/devsecops-opa-test.log; exit 1; }
echo "PASS"

echo "== provenance Vault Transit smoke =="
python3 server/scripts/devsecops-provenance-vault-smoke.py

if [ -d web/node_modules ]; then
  echo "== web type-check / build-only =="
  npm --prefix web run type-check >/tmp/devsecops-web-typecheck.log 2>&1 || { tail -30 /tmp/devsecops-web-typecheck.log; exit 1; }
  npm --prefix web run build-only >/tmp/devsecops-web-build.log 2>&1 || { tail -30 /tmp/devsecops-web-build.log; exit 1; }
  echo "PASS"
fi
echo "devsecops local checks passed"
