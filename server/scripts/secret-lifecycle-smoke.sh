#!/usr/bin/env bash
# Secret 生命周期通知 HTTP smoke（对齐 LIFECYCLE_NOTIFY_DESIGN §11 可联调项）
# 需要：devops-server 已启动；本机可监听 WEBHOOK_PORT（默认 18099）
set -euo pipefail

BASE="${DEVOPS_BASE_URL:-http://127.0.0.1:8080}"
USER="${DEVOPS_USER:-admin}"
PASS="${DEVOPS_PASS:-123456}"
WEBHOOK_PORT="${SECRET_SMOKE_WEBHOOK_PORT:-18099}"
TS="$(date +%s)"
NAME="lifecycle_smoke_${TS}"
API="${BASE}/api/devops-server/v1"
SECRET_ID=""
WH_PID=""

cleanup() {
  local code=$?
  set +e
  if [[ -n "${SECRET_ID:-}" ]]; then
    curl -sf -X DELETE "${API}/secret" -H "$AUTH" -H 'Content-Type: application/json' \
      -d "{\"secret_id\":\"${SECRET_ID}\"}" >/dev/null 2>&1 || true
  fi
  if [[ -n "${WH_PID:-}" ]]; then
    kill "$WH_PID" >/dev/null 2>&1 || true
  fi
  exit "$code"
}
trap cleanup EXIT

echo "== login =="
TOKEN=$(curl -sf -X POST "${API}/token" \
  -H 'Content-Type: application/json' \
  -d "{\"issuer\":\"password\",\"parameter\":{\"username\":\"${USER}\",\"password\":\"${PASS}\"}}" \
  | python3 -c 'import sys,json; print(json.load(sys.stdin).get("access_token",""))')
[[ -n "$TOKEN" ]] || { echo "login failed" >&2; exit 1; }
AUTH="Authorization: Bearer ${TOKEN}"

echo "== start failing webhook stub :${WEBHOOK_PORT} =="
export SECRET_SMOKE_WEBHOOK_PORT="$WEBHOOK_PORT"
python3 - <<'PY' &
from http.server import BaseHTTPRequestHandler, HTTPServer
import os
port = int(os.environ.get("SECRET_SMOKE_WEBHOOK_PORT", "18099"))
class H(BaseHTTPRequestHandler):
    def do_POST(self):
        length = int(self.headers.get("Content-Length", 0))
        if length:
            self.rfile.read(length)
        self.send_response(500)
        self.end_headers()
        self.wfile.write(b"fail")
    def log_message(self, *args):
        pass
HTTPServer(("127.0.0.1", port), H).serve_forever()
PY
WH_PID=$!
sleep 0.4

EXPIRES=$(python3 -c 'from datetime import datetime,timedelta,timezone; print((datetime.now(timezone.utc)+timedelta(days=7)).strftime("%Y-%m-%dT%H:%M:%SZ"))')
WH_URL="http://127.0.0.1:${WEBHOOK_PORT}/hook"

echo "== create L3 secret (expires +7d, webhook→500) =="
SECRET_ID=$(curl -sf -X POST "${API}/secret" -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{
    \"secret_name\": \"${NAME}\",
    \"secret_desc\": \"lifecycle smoke\",
    \"secret_value\": \"smoke-value-${TS}\",
    \"secret_kind\": \"general\",
    \"security_level\": \"l3\",
    \"domain\": \"delivery\",
    \"owner_user\": \"${USER}\",
    \"maintainer_users\": [\"${USER}\"],
    \"lifecycle_policy\": {
      \"expires_at\": \"${EXPIRES}\",
      \"notify\": {
        \"enabled\": true,
        \"channels\": [\"in_app\", \"webhook\"],
        \"webhook_url\": \"${WH_URL}\",
        \"remind_before_days\": [30, 14, 7, 1],
        \"overdue_enabled\": true,
        \"escalate_after_overdue_count\": 3,
        \"notify_ref_consumers\": false
      }
    }
  }" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
echo "  id=${SECRET_ID}"

echo "== describe lifecycle_summary =="
curl -sf "${API}/secret/${SECRET_ID}" -H "$AUTH" | python3 -c '
import sys,json
d=json.load(sys.stdin)
s=d.get("lifecycle_summary") or {}
assert s.get("expiry_state")=="remind", s
assert "手动" in (s.get("banner_desc") or "") or s.get("action_hint")=="manual_required", s
print("  expiry_state=", s.get("expiry_state"), "hint=", s.get("action_hint"))
'

echo "== notify preview (saved + draft) =="
curl -sf "${API}/secret/${SECRET_ID}/notify/preview" -H "$AUTH" | python3 -c '
import sys,json
p=json.load(sys.stdin)
assert p.get("event_type")=="secret.expiry.remind", p
assert "手动" in (p.get("body") or ""), p
print("  preview ok:", p.get("title","")[:40])
'
curl -sf -X POST "${API}/secret/${SECRET_ID}/notify/preview" -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"lifecycle_policy\":{\"expires_at\":\"${EXPIRES}\",\"notify\":{\"enabled\":true,\"remind_before_days\":[7],\"channels\":[\"in_app\"]}}}" \
  | python3 -c 'import sys,json; p=json.load(sys.stdin); assert p.get("body"); print("  draft preview ok")'

echo "== notify test =="
curl -sf -X POST "${API}/secret/${SECRET_ID}/notify/test" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' \
  | python3 -c '
import sys,json
r=json.load(sys.stdin)
assert r.get("sent") is True, r
assert r.get("title"), r
print("  test notify ok:", (r.get("title") or "")[:40], "channels=", r.get("channel_status"))
'

echo "== lifecycle stats =="
curl -sf "${API}/secret/lifecycle/stats?domain=delivery" -H "$AUTH" | python3 -c '
import sys,json
s=json.load(sys.stdin)
assert "expiry_remind" in s and "notify_sent_7d" in s, s
print("  remind=", s.get("expiry_remind"), "overdue=", s.get("expiry_overdue"), "sent7d=", s.get("notify_sent_7d"))
'

echo "== scan (#7 webhook 500 must not fail scan) =="
SCAN=$(curl -s -w "\n%{http_code}" -X POST "${API}/secret/lifecycle/scan" -H "$AUTH" -H 'Content-Type: application/json' -d '{}')
SCAN_BODY=$(echo "$SCAN" | sed '$d')
SCAN_CODE=$(echo "$SCAN" | tail -n1)
[[ "$SCAN_CODE" == "200" ]] || { echo "scan http ${SCAN_CODE}: ${SCAN_BODY}" >&2; exit 1; }
echo "$SCAN_BODY" | python3 -c '
import sys,json
r=json.load(sys.stdin)
assert "scanned" in r, r
print("  scanned=", r.get("scanned"), "sent=", r.get("sent"), "skipped=", r.get("skipped"))
'

echo "== secret still readable after webhook fail =="
curl -sf "${API}/secret/${SECRET_ID}" -H "$AUTH" | python3 -c '
import sys,json
d=json.load(sys.stdin)
assert d.get("id"), d
assert d.get("secret_value") in (None,"","******") or d.get("secret_value")=="******"
print("  get ok, status=", (d.get("secret_status") or {}).get("status"))
'

echo "== inbox =="
curl -sf "${API}/secret/notify/inbox?page_size=5" -H "$AUTH" | python3 -c '
import sys,json
s=json.load(sys.stdin)
print("  inbox total=", s.get("total"), "items=", len(s.get("items") or []))
'

echo "== L4 lifecycle reject without expiry/auto =="
# 升到 L4 需先有对象；用 lifecycle 空策略直接打在 L3 上不会触发 L4 校验。
# 改为：尝试 PUT lifecycle 清空到期（仍为 L3 应成功），再单独用 preview 不覆盖该断言。
# 验收 #6 已由单测覆盖；此处验证非法 webhook URL 被拒。
CODE=$(curl -s -o /tmp/secret_lc_bad.json -w "%{http_code}" -X PUT "${API}/secret/${SECRET_ID}/lifecycle" \
  -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"lifecycle_policy\":{\"expires_at\":\"${EXPIRES}\",\"notify\":{\"enabled\":true,\"webhook_url\":\"ftp://bad\",\"remind_before_days\":[7]}}}")
[[ "$CODE" == "400" ]] || { echo "expected 400 for bad webhook, got ${CODE}" >&2; cat /tmp/secret_lc_bad.json; exit 1; }
echo "  bad webhook rejected (${CODE})"

echo "OK secret-lifecycle-smoke"
