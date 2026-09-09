#!/usr/bin/env bash
# A5：从 correlate / chatops 抽取 ticket_writeback，供工单回写验收。
# 环境变量：SHIPDECK_BASE_URL、SHIPDECK_API_KEY、SHIPDECK_NAMESPACE
# 可选：SERVICE_ID、ENVIRONMENT_ID、WINDOW_END（RFC3339）、USE_CHATOPS=1
set -euo pipefail

BASE="${SHIPDECK_BASE_URL:?SHIPDECK_BASE_URL required}"
KEY="${SHIPDECK_API_KEY:?SHIPDECK_API_KEY required}"
NS="${SHIPDECK_NAMESPACE:?SHIPDECK_NAMESPACE required}"
SERVICE_ID="${SERVICE_ID:-}"
ENVIRONMENT_ID="${ENVIRONMENT_ID:-}"
WINDOW_END="${WINDOW_END:-}"
USE_CHATOPS="${USE_CHATOPS:-0}"

if [[ -z "$SERVICE_ID" && -z "$ENVIRONMENT_ID" ]]; then
  echo "FAIL: set SERVICE_ID and/or ENVIRONMENT_ID" >&2
  exit 2
fi

API="$BASE"
case "$API" in
  */api/devops-server/v1) ;;
  *) API="${API%/}/api/devops-server/v1" ;;
esac

export NS SERVICE_ID ENVIRONMENT_ID WINDOW_END USE_CHATOPS

BODY="$(python3 -c "
import json, os
d = {
  'namespace': os.environ['NS'],
  'service_id': os.environ.get('SERVICE_ID', ''),
  'environment_id': os.environ.get('ENVIRONMENT_ID', ''),
}
we = os.environ.get('WINDOW_END', '')
if we:
  d['window_end'] = we
if os.environ.get('USE_CHATOPS') == '1':
  d['channel'] = 'webhook'
  d['text'] = 'service_id=%s environment_id=%s 最近2小时' % (
    d['service_id'], d['environment_id'])
print(json.dumps(d))
")"

PATH_SUFFIX="/assistant/correlate-changes"
if [[ "$USE_CHATOPS" == "1" ]]; then
  PATH_SUFFIX="/assistant/chatops"
fi

echo "==> POST $API$PATH_SUFFIX"
RESP="$(curl -sS -X POST "$API$PATH_SUFFIX" \
  -H "Authorization: Bearer $KEY" \
  -H "Content-Type: application/json" \
  -d "$BODY")"

printf '%s' "$RESP" | python3 -c '
import json, sys
raw = sys.stdin.read()
try:
    data = json.loads(raw)
except Exception as e:
    print("FAIL: invalid json", e)
    print(raw[:500])
    sys.exit(1)

payload = data["data"] if isinstance(data, dict) and isinstance(data.get("data"), dict) else data
tw = payload.get("ticket_writeback")
if tw is None and isinstance(payload.get("resources"), dict):
    tw = payload["resources"].get("ticket_writeback")

if not isinstance(tw, dict):
    print("FAIL: missing ticket_writeback")
    print(json.dumps(payload, ensure_ascii=False, indent=2)[:2000])
    sys.exit(1)

print(json.dumps(tw, ensure_ascii=False, indent=2))
empty = bool(tw.get("empty"))
path = (tw.get("suggested_change_path") or "").strip()
digest = (tw.get("digest") or "").strip()
a5 = bool(tw.get("a5_pass")) if "a5_pass" in tw else (bool(path or digest) and not empty)

if empty:
    print("SKIP: no candidates —", tw.get("reason") or "empty")
    sys.exit(0)

if not a5 and not (path or digest):
    print("FAIL: A5 contract — need suggested_change_path or digest")
    sys.exit(1)

print("OK: A5 writeback ready")
if tw.get("paste_text"):
    print("PASTE:", tw["paste_text"])
'
