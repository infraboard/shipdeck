#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""按「阶段 / 发布会话 / 部署单元」三轴概念纠正历史数据。

规则与背景见 `server/mdeploy/release_session/README.md` §「老数据（概念统一前）纠正规则」。
默认 **dry-run**（只打印将要改什么），加 `--apply` 才落库。

纠正 5 类漂移（都可在同一套语义下复述）：
  R1 终态会话被读路径的灰度槽提示覆盖：message/phase_hint 归一为结论文案（已办结/已取消/发布失败）。
  R2 灰度白名单验证会话已切流却办结，阶段仍停在 gray：落 formal、类型=正式方式、
     finished_phases 补 gray、phase_hint=验证已通过（= 代码里的 closeGrayAsFormal）。
  R3 金丝雀泳道（单元角色已语义化成 stable/canary）的会话标量还留着对等槽名：
     active_slot_role / baseline_primary_slot_role / candidate_slot_role 与 phase_hint 里的槽名
     slot_a→stable、slot_b→canary。**忠实于当时记录的那只单元**，不把 baseline 强改成 stable。
  R4 单元快照 slot_role 必须等于单元档案当前角色。
  R5 流量账本 from_slot_role / to_slot_role（金丝雀泳道同上；slot_rollout 泳道保持 slot_a/slot_b，
     那是对等双槽本来就该叫的名字）。message 是适配器当时的原始审计串，不改写。
  R6 已办结却阶段为空的老会话：补 `formal`（类型本就等于正式方式，见下面校验）。
     **不动 finished_phases**（老会话没记结束线，不臆造）；取消 / 失败保持空，不可证就不写。
  R7 会话正式类型与本泳道单元档案 `intended_session_type` 冲突时**以档案为准**（档案定型、会话跟随）；
     守卫是本泳道单元必须一致声明同一个非空类型。
  R8 **对等双槽（slot_rollout）语义被错标成金丝雀**：泳道的 serving 单元名字本来是
     `...-slot-a` / `...-slot-b`（A/B 对等、交替承载新版本），档案却被写成金丝雀语义
     （`stable` / `canary` + `intended_session_type=canary`）⇒ 按**名字**（唯一权威事实源）
     对齐回对等槽：
       - deploy_units：slot_role ← 名字后缀（slot-a ⇒ slot_a）；intended_session_type ⇒ slot_rollout；
       - release_sessions（本泳道**全部**会话）：progress.formal_session_type ⇒ slot_rollout；
         session_type 只在**正式阶段**改（pre/gray 的类型就是阶段本身，绝不改 ✗）；
         progress 标量（active/baseline/candidate_slot_role）与快照 slot_role 按别名映射；
       - traffic_ops：from_slot_role / to_slot_role 按别名映射（message 保持原始审计串，不改写）。
     该规则**必须显式指定泳道**（`--realign-rollout-lanes`）：谁是对等双槽只能由人判断，
     脚本不靠"长得像"去猜——猜错就把真金丝雀泳道改坏了 ✗。幂等：重复执行只报"已对齐"。
     为什么不能只改单元：`slot_rollout` + `stable/canary` 会被 `normalizeMultiSlotIntent` 拒绝 ✗；
     而 `UpdateDeployUnit` 的同泳道兄弟校验（`AssertLaneConsistentWithExisting`）也让"逐个改"
     必然死锁 ✗ ⇒ 只能整组纠正。

用法：
  MYSQL_PWD=*** python3 server/scripts/release_concept_backfill.py                # 全库 dry-run
  MYSQL_PWD=*** python3 server/scripts/release_concept_backfill.py --app <发版单 id>  # 只审这一单
  MYSQL_PWD=*** python3 server/scripts/release_concept_backfill.py --apply        # 落库
  # 对等双槽错标纠正（按泳道，逗号分隔；**只跑 R8**，不与 R1–R7 混跑）：
  MYSQL_PWD=*** python3 server/scripts/release_concept_backfill.py \
      --realign-rollout-lanes demo-payment-prod-serving,demo-gateway-prod-full-link --apply
连接参数另可用 --host/--port/--user/--database 覆盖（默认 127.0.0.1:3306 root go20）。
"""
import argparse
import json
import os
import re
import sys

import pymysql

# 对等槽名 → 金丝雀语义角色。只用于**金丝雀泳道**（slot_rollout 泳道保持 slot_a/slot_b）。
TOKEN_MAP = {"slot_a": "stable", "slot_b": "canary"}
SCALARS = ("active_slot_role", "baseline_primary_slot_role", "candidate_slot_role")
TERMINAL_MESSAGE = {"completed": "已办结", "cancelled": "已取消", "failed": "发布失败"}
TRANSIENT_HINT = "灰度规则已删除"  # 运行期灰度槽提示，不该出现在终态会话上
PHASE_HINT_VERIFIED = "验证已通过"


def parse_args():
    ap = argparse.ArgumentParser()
    ap.add_argument("--app", default="", help="只处理这张发版单的会话（默认全库）")
    ap.add_argument("--apply", action="store_true", help="落库，否则只 dry-run")
    ap.add_argument(
        "--realign-rollout-lanes",
        default="",
        help="R8：把**显式点名**的泳道按对等双槽（slot_rollout）对齐，逗号分隔。不指定则不执行。",
    )
    ap.add_argument("--host", default=os.environ.get("MYSQL_HOST", "127.0.0.1"))
    ap.add_argument("--port", type=int, default=int(os.environ.get("MYSQL_PORT", "3306")))
    ap.add_argument("--user", default=os.environ.get("MYSQL_USER", "root"))
    ap.add_argument("--database", default=os.environ.get("MYSQL_DATABASE", "go20"))
    return ap.parse_args()


def slot_role_from_name(name):
    """按单元**名字**推导槽位角色：`demo-x-prod-slot-a` ⇒ `slot_a`。名字是唯一权威事实源。"""
    m = re.search(r"-(slot-[a-z0-9]+)$", (name or "").strip().lower())
    if not m:
        return ""
    return m.group(1).replace("-", "_")


def main():
    args = parse_args()
    password = os.environ.get("MYSQL_PWD", "")
    conn = pymysql.connect(
        host=args.host, port=args.port, user=args.user, password=password,
        database=args.database, autocommit=True, charset="utf8mb4",
        cursorclass=pymysql.cursors.DictCursor,
    )

    changes = []  # (table, row_id, {column: value})

    # 指定 --realign-rollout-lanes 时**只跑 R8**：R1–R7 是全库概念漂移扫，
    # 混跑会顺手改到本次没点名的泳道 ✗（"对齐"必须显式点名、可复核）。
    realign_only = bool((args.realign_rollout_lanes or "").strip())

    def patch(table, row_id, cols):
        changes.append((table, row_id, cols))

    with conn.cursor() as cur:
        # ---- 单元档案：按泳道判断"金丝雀泳道"（角色已语义化成 stable/canary 的泳道）----
        cur.execute(
            "select id,name,lane_id,slot_role,intended_session_type,capacity_class,release_shape "
            "from mdeploy_deploy_units where lane_id<>''"
        )
        units = cur.fetchall()
        by_unit = {u["id"]: u for u in units}
        lane_roles = {}
        for u in units:
            lane_roles.setdefault(u["lane_id"], set()).add((u["slot_role"] or "").strip())
        canary_lanes = {lane for lane, roles in lane_roles.items() if roles & {"stable", "canary"}}

        # ---- 会话 ----
        q = ("select id,application_release_id,service_id,lane_id,release_phase,session_type,"
             "status,message,progress from mdeploy_release_sessions")
        if args.app:
            q += " where application_release_id=%s"
            cur.execute(q, (args.app,))
        else:
            cur.execute(q)
        sessions = cur.fetchall()
        for s in ([] if realign_only else sessions):
            prog = json.loads(s["progress"] or "{}")
            status = (s["status"] or "").strip().lower()
            phase = (s["release_phase"] or "").strip().lower()
            patch_cols, notes = {}, []

            # R1 终态文案
            msg, hint = s["message"] or "", prog.get("phase_hint") or ""
            if status in TERMINAL_MESSAGE and (TRANSIENT_HINT in msg or TRANSIENT_HINT in hint):
                canonical = TERMINAL_MESSAGE[status]
                prog["phase_hint"] = canonical
                prog["admit_status"] = "deleted"
                patch_cols["message"] = canonical
                notes.append("终态文案被灰度槽提示覆盖 ⇒ %r" % canonical)

            # R2 灰度会话已切流却办结
            if status == "completed" and phase == "gray":
                formal = (prog.get("formal_session_type") or "").strip()
                finished = list(prog.get("finished_phases") or [])
                if "gray" not in finished:
                    finished.append("gray")
                prog["finished_phases"] = finished
                prog["verified"] = True
                prog["phase_hint"] = PHASE_HINT_VERIFIED
                patch_cols["release_phase"] = "formal"
                if formal:
                    patch_cols["session_type"] = formal
                patch_cols.setdefault("message", msg or "已办结")
                notes.append("已办结却停在 gray ⇒ formal（类型=%s）" % (formal or "不变"))

            # R3 金丝雀泳道标量 / 提示里的槽名
            if (s["lane_id"] or "") in canary_lanes:
                for key in SCALARS:
                    old = (prog.get(key) or "").strip()
                    if old in TOKEN_MAP:
                        prog[key] = TOKEN_MAP[old]
                        notes.append("%s %s→%s" % (key, old, prog[key]))
                cur_hint = prog.get("phase_hint") or ""
                new_hint = cur_hint
                for tok, new in TOKEN_MAP.items():
                    new_hint = new_hint.replace("槽 " + tok, "槽 " + new).replace(" " + tok, " " + new)
                if new_hint != cur_hint:
                    prog["phase_hint"] = new_hint
                    notes.append("phase_hint %r→%r" % (cur_hint, new_hint))

            # R4 快照角色 = 单元档案角色
            snaps = prog.get("unit_snapshots") or []
            snap_touched = []
            for snap in snaps:
                live = by_unit.get(snap.get("deploy_unit_id"))
                if not live:
                    continue
                if (snap.get("slot_role") or "") != (live["slot_role"] or ""):
                    snap_touched.append("%s: %s→%s" % (live["name"], snap.get("slot_role"), live["slot_role"]))
                    snap["slot_role"] = live["slot_role"]
            if snap_touched:
                prog["unit_snapshots"] = snaps
                notes.append("快照角色 %d 条（%s）" % (len(snap_touched), "; ".join(snap_touched[:3])))

            # R6 已办结却阶段为空：补 formal（**不动 finished_phases**——老会话没记结束线，
            # 不臆造；取消/失败保持空，不可证就不写）。
            if status == "completed" and not phase:
                patch_cols["release_phase"] = "formal"
                notes.append("已办结但阶段为空 ⇒ formal")

            # R7 正式类型与**本泳道单元档案**冲突时以档案为准（档案定型、会话跟随）。
            # 守卫：只对**正式阶段**会话生效（pre/gray 的类型就是阶段本身，不能改成正式方式）；
            # 且本泳道单元必须一致声明同一个非空 intended_session_type，并与会话类型不同。
            if phase == "formal":
                lane_units = [u for u in units if (u["lane_id"] or "") == (s["lane_id"] or "")]
                declared = {(u["intended_session_type"] or "").strip() for u in lane_units}
                declared.discard("")
                if len(declared) == 1:
                    want = declared.pop()
                    if (s["session_type"] or "").strip() != want:
                        patch_cols["session_type"] = want
                        prog["formal_session_type"] = want
                        notes.append("正式类型 %s ⇒ %s（本泳道单元档案声明）" % (s["session_type"], want))

            if notes:
                patch_cols["progress"] = json.dumps(prog, ensure_ascii=False)
                patch("mdeploy_release_sessions", s["id"], patch_cols)
                print("SESS %s %s/%s %s: %s" % (
                    s["id"][:8], (s["service_id"] or "")[:8], phase or "-", status or "-", "; ".join(notes)))

        # ---- R5 流量账本 ----
        q = "select id,lane_id,from_slot_role,to_slot_role from mdeploy_traffic_ops"
        cur.execute(q)
        for op in ([] if realign_only else cur.fetchall()):
            if (op["lane_id"] or "") not in canary_lanes:
                continue
            new_from = TOKEN_MAP.get((op["from_slot_role"] or "").strip(), op["from_slot_role"])
            new_to = TOKEN_MAP.get((op["to_slot_role"] or "").strip(), op["to_slot_role"])
            if (new_from, new_to) == (op["from_slot_role"], op["to_slot_role"]):
                continue
            patch("mdeploy_traffic_ops", op["id"], {"from_slot_role": new_from, "to_slot_role": new_to})
            print("OP   %s lane=%s %s->%s ⇒ %s->%s" % (
                op["id"][:8], op["lane_id"], op["from_slot_role"], op["to_slot_role"], new_from, new_to))

        # ---- R8 对等双槽错标纠正（**显式点名**泳道；最后执行，覆盖前面规则对这些泳道的推断）----
        for lane in [x.strip() for x in (args.realign_rollout_lanes or "").split(",") if x.strip()]:
            lane_units = [u for u in units if (u["lane_id"] or "") == lane]
            if not lane_units:
                print("SKIP lane=%s：没有部署单元" % lane)
                continue
            alias, blocked = {}, ""
            for u in lane_units:
                if (u["capacity_class"] or "") != "standard":
                    continue
                target = slot_role_from_name(u["name"])
                if not target:
                    blocked = "serving 单元 %s 名字不含 -slot-<label> 后缀，无法按名字定型" % u["name"]
                    break
                if (u["release_shape"] or "") != "multi_slot":
                    blocked = "serving 单元 %s release_shape=%s ≠ multi_slot" % (u["name"], u["release_shape"])
                    break
                if cur_role := (u["slot_role"] or "").strip():
                    alias[cur_role] = target
            if blocked:
                print("SKIP lane=%s：%s" % (lane, blocked))
                continue

            # ① 单元档案：角色按名字定型、正式方式声明 slot_rollout（整组改，避免同泳道兄弟校验死锁）
            for u in lane_units:
                if (u["capacity_class"] or "") != "standard":
                    continue
                target = slot_role_from_name(u["name"])
                cols = {}
                if (u["slot_role"] or "") != target:
                    cols["slot_role"] = target
                if (u["intended_session_type"] or "") != "slot_rollout":
                    cols["intended_session_type"] = "slot_rollout"
                if cols:
                    patch("mdeploy_deploy_units", u["id"], cols)
                    print("UNIT %s %s slot_role %s⇒%s intended⇒slot_rollout" % (
                        u["id"][:8], u["name"], u["slot_role"], target))
                # 就地更新，供下面会话快照按新角色对齐
                u["slot_role"], u["intended_session_type"] = target, "slot_rollout"

            # ② 会话：正式方式 + 标量 + 快照角色（**本泳道全部会话**，含其它发版单的已办结会话）。
            # session_type 只在**正式阶段**改；pre/gray 的类型就是阶段本身（与 R7 守卫一致），
            # 强改成 slot_rollout 会把进行中的灰度白名单验证会话动作翻成正式切流 ✗。
            # formal_session_type / 槽位标量 / 快照角色则一律按档案对齐（预发/灰度也会带到正式）。
            FORMAL_MODES = {"slot_rollout", "canary", "blue_green", "direct", "sequential"}
            cur.execute(
                "select id,session_type,release_phase,progress from mdeploy_release_sessions where lane_id=%s",
                (lane,),
            )
            for s in cur.fetchall():
                prog = json.loads(s["progress"] or "{}")
                cols, notes = {}, []
                phase = (s.get("release_phase") or "").strip().lower()
                cur_type = (s["session_type"] or "").strip()
                if phase == "formal" and cur_type != "slot_rollout":
                    # 正式阶段：类型跟档案走。若当前还是 gray/pre 残留也纠正。
                    cols["session_type"] = "slot_rollout"
                    notes.append("类型 %s⇒slot_rollout" % (cur_type or "-"))
                elif phase not in ("pre", "gray") and cur_type in FORMAL_MODES and cur_type != "slot_rollout":
                    # 阶段为空的老会话：只动已经是正式方式的行，不动 gray/pre 残留。
                    cols["session_type"] = "slot_rollout"
                    notes.append("类型 %s⇒slot_rollout（阶段空）" % cur_type)
                if (prog.get("formal_session_type") or "").strip() != "slot_rollout":
                    prog["formal_session_type"] = "slot_rollout"
                    notes.append("formal_session_type⇒slot_rollout")
                for key in SCALARS:
                    old = (prog.get(key) or "").strip()
                    if old in alias and alias[old] != old:
                        prog[key] = alias[old]
                        notes.append("%s %s→%s" % (key, old, prog[key]))
                snap_touched = []
                for snap in prog.get("unit_snapshots") or []:
                    live = by_unit.get(snap.get("deploy_unit_id"))
                    if not live:
                        continue
                    if (snap.get("slot_role") or "") != (live["slot_role"] or ""):
                        snap_touched.append("%s: %s→%s" % (
                            live["name"], snap.get("slot_role"), live["slot_role"]))
                        snap["slot_role"] = live["slot_role"]
                if snap_touched:
                    notes.append("快照角色 %d 条（%s）" % (len(snap_touched), "; ".join(snap_touched[:3])))
                if notes:
                    cols["progress"] = json.dumps(prog, ensure_ascii=False)
                    patch("mdeploy_release_sessions", s["id"], cols)
                    print("SESS %s lane=%s: %s" % (s["id"][:8], lane, "; ".join(notes)))

            # ③ 流量账本：from/to 按别名映射（message 是适配器原始审计串，不改写）
            cur.execute(
                "select id,from_slot_role,to_slot_role from mdeploy_traffic_ops where lane_id=%s", (lane,)
            )
            for op in cur.fetchall():
                new_from = alias.get((op["from_slot_role"] or "").strip(), op["from_slot_role"])
                new_to = alias.get((op["to_slot_role"] or "").strip(), op["to_slot_role"])
                if (new_from, new_to) == (op["from_slot_role"], op["to_slot_role"]):
                    continue
                patch("mdeploy_traffic_ops", op["id"], {"from_slot_role": new_from, "to_slot_role": new_to})
                print("OP   %s lane=%s %s->%s ⇒ %s->%s" % (
                    op["id"][:8], lane, op["from_slot_role"], op["to_slot_role"], new_from, new_to))

    print("\n共 %d 行待改" % len(changes))
    if not args.apply:
        print("dry-run：加 --apply 落库")
        return 0
    # 同一行的多个补丁先合并再写：后写的整串 progress 会把前一次改好的字段盖回去 ✗
    merged = {}
    for table, row_id, cols in changes:
        merged.setdefault((table, row_id), {}).update(cols)
    with conn.cursor() as cur:
        for (table, row_id), cols in merged.items():
            assignments = ", ".join("%s=%%s" % k for k in cols)
            cur.execute("update %s set %s where id=%%s" % (table, assignments),
                        list(cols.values()) + [row_id])
    print("已落库 %d 行 ✓" % len(merged))
    return 0


if __name__ == "__main__":
    sys.exit(main())
