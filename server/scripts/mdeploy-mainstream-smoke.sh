#!/usr/bin/env bash
# mdeploy 主流场景串联：gateway → traffic → unit lane → gray/canary/bluegreen → visibility(+deploy)
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$(cd "$(dirname "$0")/../.." && pwd)"

run() {
  echo ""
  echo "######## $* ########"
  "$@"
}

run ./server/scripts/apisix-gateway-smoke.sh
run ./server/scripts/apisix-traffic-smoke.sh
run ./server/scripts/deploy-unit-lane-smoke.sh
run ./server/scripts/apisix-session-gray-smoke.sh
run ./server/scripts/apisix-session-canary-smoke.sh
run ./server/scripts/apisix-session-bluegreen-smoke.sh
run ./server/scripts/apisix-session-visibility-smoke.sh
run ./server/scripts/apisix-session-visibility-deploy-smoke.sh
run ./server/scripts/apisix-release-program-smoke.sh
run ./server/scripts/apisix-apprelease-program-smoke.sh

echo ""
echo "OK smoke-mdeploy-mainstream: all scenarios passed"
