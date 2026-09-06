#!/usr/bin/env bash
# Agent 调度面 HTTP 冒烟：catalog / Echo / Explain / Runtime / Repair /
# debug_task(docker_runner) 成功跑、占槽排队、PauseEnv、取消、Drain、Kick、
# Gateway board / rebalance dry_run。
# 需要：devops-server + agent 已启动；本机构建 debug_task:latest。
set -euo pipefail

BASE="${DEVOPS_BASE_URL:-http://127.0.0.1:8080}"
USER="${DEVOPS_USER:-admin}"
PASS="${DEVOPS_PASS:-123456}"
AGENT_ID="${DEVOPS_AGENT_ID:-795a4087-13b9-4903-8e94-e6af58417904}"
IMAGE="${DEBUG_TASK_IMAGE:-debug_task:latest}"
API="${BASE}/api/devops-server/v1"

export BASE USER PASS AGENT_ID IMAGE API

python3 - <<'PY'
import json, os, sys, time, urllib.error, urllib.request
from datetime import datetime, timedelta, timezone

API = os.environ["API"]
USER = os.environ["USER"]
PASS = os.environ["PASS"]
AGENT_ID = os.environ["AGENT_ID"]
IMAGE = os.environ["IMAGE"]
AUTH = ""
FAILED = []
JOB_ID = ""
TS = str(int(time.time()))
NS = "default"
ENV = ""
ORIG_MAX = 1

def log(msg):
    print(msg, flush=True)

def fail(name, detail):
    FAILED.append(f"{name}: {detail}")
    log(f"FAIL  {name}: {detail}")

def ok(name, extra=""):
    log(f"PASS  {name}" + (f"  {extra}" if extra else ""))

def req(method, path, body=None, timeout=30):
    headers = {"Authorization": AUTH} if AUTH else {}
    data = None
    if method in ("POST", "PUT", "PATCH"):
        headers["Content-Type"] = "application/json"
        data = json.dumps({} if body is None else body).encode()
    elif body is not None:
        data = json.dumps(body).encode()
        headers["Content-Type"] = "application/json"
    r = urllib.request.Request(API + path, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(r, timeout=timeout) as resp:
            raw = resp.read()
            if not raw:
                return resp.status, None
            try:
                return resp.status, json.loads(raw.decode())
            except Exception:
                return resp.status, {"raw": raw.decode(errors="replace")}
    except urllib.error.HTTPError as e:
        raw = e.read().decode(errors="replace")
        try:
            payload = json.loads(raw) if raw else {"raw": raw, "status": e.code}
        except Exception:
            payload = {"raw": raw, "status": e.code}
        return e.code, payload
    except Exception as e:
        return 0, {"error": str(e)}

def unwrap(st, payload):
    if st >= 400 or not isinstance(payload, dict):
        return payload
    data = payload.get("data")
    if data is not None and ("code" in payload or "http_code" in payload):
        return data
    return payload

def detail(st, body):
    if isinstance(body, dict):
        msg = body.get("message") or body.get("reason") or body.get("error") or body.get("raw")
        return f"status={st} code={body.get('code')} msg={msg}"
    return f"status={st} body={body}"

def expect(name, cond, extra=""):
    if cond:
        ok(name, extra)
        return True
    fail(name, extra)
    return False

def hops_text(t):
    extras = (t or {}).get("status_extras") or {}
    return str(extras.get("dispatch_trace") or "")

# --- login ---
log("== login ==")
st, body = req("POST", "/token", {"issuer": "password", "parameter": {"username": USER, "password": PASS}})
body = unwrap(st, body) or {}
token = ""
if isinstance(body, dict):
    token = body.get("access_token") or ""
if st != 200 or not token:
    fail("login", detail(st, body))
    print("\n".join(FAILED), file=sys.stderr)
    sys.exit(1)
AUTH = "Bearer " + token
ok("login")

# --- catalogs ---
st, cat = req("GET", "/agent/catalog")
cat = unwrap(st, cat)
expect("agent catalog", st == 200 and isinstance(cat, dict) and (
    "status" in cat or "codes" in cat or "items" in cat or len(cat) > 0
), f"status={st}")

st, tcat = req("GET", "/tasks/catalog")
tcat = unwrap(st, tcat)
expect("task catalog", st == 200 and isinstance(tcat, dict), f"status={st}")

st, gw = req("GET", "/agent/gateway/self")
gw = unwrap(st, gw) or {}
expect("gateway self", st == 200 and gw.get("draining") is False and int(gw.get("local_ws") or 0) >= 0,
       f"status={st} gw={gw}")

def describe_agent():
    st, body = req("GET", f"/agent/{AGENT_ID}")
    return st, unwrap(st, body) or {}

def wait_agent(timeout=60):
    last = {}
    for _ in range(timeout):
        st, ag = describe_agent()
        last = ag
        status = ag.get("status")
        online = status in (2, "ONLINE") or str(status) == "2"
        label = ag.get("label") or {}
        env = (label.get("env") or label.get("env_name") or "").strip()
        if st == 200 and online and env:
            return True, ag
        time.sleep(1)
    return False, last

# --- wait agent online ---
log("== wait agent online ==")
ready, agent = wait_agent()
if not ready:
    fail("agent online", f"agent={agent}")
    print("\n".join(FAILED), file=sys.stderr)
    sys.exit(1)
ENV = ((agent.get("label") or {}).get("env") or "").strip()
NS = (agent.get("namespace") or "default").strip() or "default"
ORIG_MAX = agent.get("max_running_tasks")
if ORIG_MAX is None:
    ORIG_MAX = 1
ok("agent online", f"id={AGENT_ID} ns={NS} env={ENV} name={agent.get('name')} max={ORIG_MAX}")

# 调度按 Token 当前空间匹配 Presence idx；本机 Agent 档案在 system，不是 default
log("== switch namespace ==")
st, switched = req("PUT", "/token/namespace", {"namespace": NS})
switched = unwrap(st, switched) or {}
ns_now = ""
if isinstance(switched, dict):
    ns_now = switched.get("current_namespace") or (switched.get("namespace") or "")
expect("switch namespace", st == 200, f"status={st} ns={ns_now or NS}")

# --- echo / explain / runtime / repair ---
st, echo = req("POST", f"/agent/{AGENT_ID}/echo")
echo = unwrap(st, echo) or {}
expect("echo", st == 200 and echo.get("outcome") == "acked", f"{detail(st, echo)} echo={echo}")

st, expl = req("POST", "/agent/explain", {"env": ENV, "namespace": NS})
expl = unwrap(st, expl) or {}
expect("explain", st == 200 and expl.get("candidate_count", 0) >= 1 and expl.get("selected"),
       f"status={st} code={expl.get('code')} selected={expl.get('selected')} n={expl.get('candidate_count')}")

st, rt = req("GET", f"/agent/{AGENT_ID}/runtime")
rt = unwrap(st, rt) or {}
expect("runtime", st == 200 and rt.get("online") is True and rt.get("local_hold") is True,
       f"status={st} running={rt.get('running')} occupying={rt.get('occupying')} env={((rt.get('session') or {}).get('env'))}")

st, envrt = req("GET", f"/agent/runtime?env={ENV}")
envrt = unwrap(st, envrt) or {}
expect("runtime by env", st == 200 and envrt.get("live_count", 0) >= 1,
       f"status={st} live={envrt.get('live_count')} ns={envrt.get('namespace')}")

st, repair = req("POST", f"/agent/{AGENT_ID}/repair_occupancy")
repair = unwrap(st, repair) or {}
expect("repair occupancy", st == 200 and repair.get("after") == repair.get("occupying"),
       f"status={st} before={repair.get('before')} after={repair.get('after')} occupying={repair.get('occupying')}")

# --- create job from debug_task plugin ---
log("== create debug_task job ==")
job_name = f"smoke_debug_task_{TS}"
job_body = {
    "name": job_name,
    "display_name": "Smoke Debug Task",
    "runner_type": "docker_runner",
    "purpose": "general",
    "category": "utility",
    "description": "agent dispatch smoke",
    "runner_spec": [
        {"number": 1, "name": "image", "name_desc": "镜像", "value_type": "text", "required": True, "value": IMAGE},
        {"number": 2, "name": "container_workdir", "name_desc": "workdir", "value_type": "text", "value": "/workspace"},
        {"number": 3, "name": "remove", "name_desc": "rm", "value_type": "boolean", "value": "true"},
    ],
    "input_params": [
        {"number": 1, "name": "sleep_time_second", "name_desc": "sleep", "value_type": "text", "value": "2"},
    ],
    "labels": {"plugin": "debug_task", "smoke": "1"},
}
st, job = req("POST", "/job", job_body)
job = unwrap(st, job) or {}
JOB_ID = job.get("id") or ""
expect("create job", st in (200, 201) and JOB_ID, f"{detail(st, job)} id={JOB_ID}")

if JOB_ID:
    st, pub = req("POST", f"/job/{JOB_ID}/status", {"status": "published", "version": "0.0.1-smoke"})
    pub = unwrap(st, pub) or {}
    expect("publish job", st == 200 and pub.get("status") == "published", f"status={st} {pub.get('status')}")

def run_task(sleep_sec, desc):
    spec = json.dumps({
        "image": IMAGE,
        "container_workdir": "/workspace",
        "remove": True,
    }, separators=(",", ":"))
    payload = {
        "name": "docker_runner",
        "ref_job_name": job_name,
        "description": desc,
        "agent_lable": {"env_name": ENV},
        "input_params": {"sleep_time_second": str(sleep_sec)},
        "runner_spec": {"docker_runner_spec": spec},
        "timeout_second": 180,
        "storage_priority": 1,
        "label": {"source": "agent_dispatch_smoke"},
    }
    st, body = req("POST", "/tasks", payload, timeout=60)
    data = unwrap(st, body)
    if not isinstance(data, dict):
        data = body if isinstance(body, dict) else {"raw": body}
    return st, data

def describe_task(tid):
    if not tid:
        return 0, {}
    st, body = req("GET", f"/tasks/{tid}")
    return st, unwrap(st, body) or {}

def wait_status(tid, want, timeout=90):
    if not tid:
        return False, {}
    if isinstance(want, str):
        want = {want}
    deadline = time.time() + timeout
    last = {}
    while time.time() < deadline:
        st, t = describe_task(tid)
        last = t
        if st == 200 and t.get("status") in want:
            return True, t
        time.sleep(1)
    return False, last

def err_or_task(st, t):
    if st >= 400:
        return detail(st, t)
    return f"status={st} task={t.get('status')} wait={t.get('wait_reason')} agent={t.get('scheduled_agent')}"

# --- success run ---
log("== debug_task success ==")
st, t1 = run_task(1, "smoke success")
tid1 = (t1 or {}).get("id") or ""
expect("run success accepted", st == 200 and tid1 and t1.get("status") in ("调度中", "已下发", "运行中", "成功"),
       err_or_task(st, t1))
ok_wait, t1 = wait_status(tid1, {"成功"}, 90)
hops = hops_text(t1)
expect("debug_task success", ok_wait and t1.get("status") == "成功",
       f"status={t1.get('status')} agent={t1.get('scheduled_agent')} hops={hops[:80]}")
expect("success has dispatch hop", "schedule" in hops and "dispatch" in hops, hops[:200])
expect("success has confirm hop", "confirm" in hops, hops[:200])

# --- occupancy: temporarily max_running=1 ---
log("== occupancy wait ==")
_, agent = describe_agent()
put_body = {
    "name": agent.get("name") or "local_system",
    "description": agent.get("description") or "smoke",
    "enabled": True if agent.get("enabled") is None else agent.get("enabled"),
    "label": agent.get("label") or {"env": ENV},
    "feature": agent.get("feature") or [],
    "metadata": agent.get("metadata") or {},
    "max_running_tasks": 1,
}
st, _ = req("PUT", f"/agent/{AGENT_ID}", put_body)
expect("set max_running=1", st == 200, f"status={st}")

try:
    st, longt = run_task(8, "smoke occupancy holder")
    lid = (longt or {}).get("id") or ""
    expect("occupancy holder accepted", st == 200 and lid, err_or_task(st, longt))
    occupying = False
    for _ in range(30):
        _, longt = describe_task(lid)
        if longt.get("status") in ("调度中", "已下发", "运行中"):
            occupying = True
            break
        time.sleep(0.3)
    expect("occupancy holder occupying", occupying, longt.get("status"))
    st, waitt = run_task(1, "smoke occupancy waiter")
    wid = (waitt or {}).get("id") or ""
    expect("occupancy waiter queued",
           st == 200 and waitt.get("status") == "排队中" and waitt.get("wait_reason") == "occupancy",
           err_or_task(st, waitt))
    ok_wait, longt = wait_status(lid, {"成功", "失败"}, 90)
    expect("occupancy holder finished", ok_wait and longt.get("status") == "成功", longt.get("status"))
    ok_wait, waitt = wait_status(wid, {"成功", "失败"}, 90)
    expect("occupancy waiter woke", ok_wait and waitt.get("status") == "成功",
           f"status={waitt.get('status')} wait_reason={waitt.get('wait_reason')}")
finally:
    put_body["max_running_tasks"] = ORIG_MAX
    st, _ = req("PUT", f"/agent/{AGENT_ID}", put_body)
    expect("restore max_running", st == 200, f"status={st} max={ORIG_MAX}")

# --- PauseEnv ---
log("== pause / resume env ==")
until = (datetime.now(timezone.utc) + timedelta(minutes=10)).strftime("%Y-%m-%dT%H:%M:%SZ")
st, _ = req("POST", "/agent/env/pause", {"env": ENV, "namespace": NS, "until": until})
expect("pause env", st == 200, f"status={st}")
st, paused = run_task(1, "smoke env paused")
pid = (paused or {}).get("id") or ""
expect("paused task queued",
       st == 200 and paused.get("status") == "排队中" and paused.get("wait_reason") == "env_paused",
       err_or_task(st, paused))
st, _ = req("POST", "/agent/env/resume", {"env": ENV, "namespace": NS})
expect("resume env", st == 200, f"status={st}")
ok_wait, paused = wait_status(pid, {"成功", "失败"}, 90)
expect("paused task ran after resume", ok_wait and paused.get("status") == "成功", paused.get("status"))

# --- cancel ---
log("== cancel ==")
st, ct = run_task(30, "smoke cancel")
cid = (ct or {}).get("id") or ""
expect("cancel target accepted", st == 200 and cid, err_or_task(st, ct))
for _ in range(40):
    _, ct = describe_task(cid)
    if ct.get("status") in ("已下发", "运行中"):
        break
    time.sleep(0.5)
st, cbody = req("POST", f"/tasks/{cid}/cancel", {"force": True, "reason": "smoke"}) if cid else (0, {})
cbody = unwrap(st, cbody) or {}
expect("cancel api", st == 200, detail(st, cbody))
ok_wait, ct = wait_status(cid, {"取消", "失败", "成功"}, 60)
expect("force cancel finished", ok_wait and ct.get("status") == "取消",
       f"status={ct.get('status')} cancel_mode={ct.get('cancel_mode')}")

# --- Agent Drain ---
log("== agent drain ==")
st, _ = req("POST", f"/agent/{AGENT_ID}/drain", {"on": True})
expect("agent drain on", st == 200, f"status={st}")
st, drained = run_task(1, "smoke while draining")
reason = ""
if isinstance(drained, dict):
    reason = str(drained.get("reason") or drained.get("error_code") or drained.get("message") or "")
expect("run rejected while draining",
       (st == 409 and "AGENT_DRAINING" in reason) or (st == 200 and drained.get("status") == "排队中"),
       err_or_task(st, drained) + f" reason={reason}")
st, _ = req("POST", f"/agent/{AGENT_ID}/drain", {"on": False})
expect("agent drain off", st == 200, f"status={st}")
if st == 200 and isinstance(drained, dict) and drained.get("id") and drained.get("status") == "排队中":
    req("POST", f"/tasks/{drained['id']}/cancel", {"force": True})

ready, agent = wait_agent(40)
expect("agent still online after drain", ready, f"status={agent.get('status')}")
st, t_after = run_task(1, "smoke after drain off")
tid_after = (t_after or {}).get("id") or ""
ok_wait, t_after = wait_status(tid_after, {"成功"}, 90) if tid_after else (False, t_after)
expect("run after drain off", ok_wait and t_after.get("status") == "成功", t_after.get("status"))

# --- Kick ---
log("== kick + reconnect ==")
st, _ = req("POST", f"/agent/{AGENT_ID}/kick")
expect("kick", st == 200, f"status={st}")
rejoined = False
for _ in range(40):
    st, echo = req("POST", f"/agent/{AGENT_ID}/echo")
    echo = unwrap(st, echo) or {}
    if st == 200 and echo.get("outcome") == "acked":
        rejoined = True
        break
    time.sleep(1)
expect("echo after kick reconnect", rejoined, "acked" if rejoined else "agent did not re-ack echo")

# --- gateway board + rebalance dry_run ---
log("== gateway board / rebalance ==")
st, board = req("GET", "/agent/gateway/board")
board = unwrap(st, board) or {}
expect("gateway board", st == 200 and board.get("self_node_id"), f"{st} {board.get('self_node_id')}")
st, preview = req("POST", "/agent/gateway/rebalance", {"dry_run": True})
preview = unwrap(st, preview) or {}
expect("rebalance dry_run", st == 200 and "selected" in preview, f"{st} keys={list(preview.keys())}")
# Kick 刚重连：多半 cooldown；有候选则真 Kick 一发并等重连
if preview.get("selected"):
    st, done = req("POST", "/agent/gateway/rebalance", {"dry_run": False, "batch_k": 1})
    done = unwrap(st, done) or {}
    expect("rebalance kick", st == 200 and len(done.get("kicked") or []) >= 1,
           f"{st} kicked={done.get('kicked')} err={done.get('errors')}")
    rejoined = False
    for _ in range(40):
        st, echo = req("POST", f"/agent/{AGENT_ID}/echo")
        echo = unwrap(st, echo) or {}
        if st == 200 and echo.get("outcome") == "acked":
            rejoined = True
            break
        time.sleep(1)
    expect("echo after rebalance", rejoined, "acked" if rejoined else "no echo")
else:
    reasons = {s.get("reason") for s in (preview.get("skipped") or []) if s.get("reason")}
    expect("rebalance dry_run skip reasons", bool(reasons), f"skipped={preview.get('skipped')}")

# --- gateway drain toggle ---
st, _ = req("POST", "/agent/gateway/drain", {"on": True})
st2, gw = req("GET", "/agent/gateway/self")
gw = unwrap(st2, gw) or {}
expect("gateway drain on", st == 200 and gw.get("draining") is True, f"{st}/{st2} {gw}")
st, _ = req("POST", "/agent/gateway/drain", {"on": False})
st2, gw = req("GET", "/agent/gateway/self")
gw = unwrap(st2, gw) or {}
expect("gateway drain off", st == 200 and gw.get("draining") is False, f"{st}/{st2} {gw}")

log("")
if FAILED:
    log(f"{len(FAILED)} failed:")
    for f in FAILED:
        log("  - " + f)
    sys.exit(1)
log("all smoke checks passed")
PY
