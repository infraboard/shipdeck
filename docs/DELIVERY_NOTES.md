# 本轮交付与验收说明（统一对账框架 + 灰度链路加固）

> 面向验收与交接：**每个能力都能自己验一遍** ✓。所有结论都附实测证据；
> 未验证的一律标注"未验证" ✗（本会话最贵的教训就是"看起来成功" ✗）。

---

## 一、本轮新增能力

| # | 能力 | 入口 | 交付物 |
|---|---|---|---|
| 1 | **统一对账框架**（期望态 / 观测器 / 幂等收敛器 / 缺口报告） | — | `server/mdeploy/reconcile/{reconcile,driver,store,readiness,selfcheck}.go` |
| 2 | **实例①发布槽就绪度**（真拨 TCP 观测现实） | 周期任务 | `server/mdeploy/reconcile/slot_readiness.go` |
| 3 | **就绪度看板接口** | `GET /api/devops-server/v1/reconcile/readiness` | `server/mdeploy/reconcile/api/api.go` |
| 4 | **一键修复**（含框架**强制复核** ✓） | `POST /api/devops-server/v1/reconcile/converge` | 同上 |
| 5 | **启动自检**（关键 API 未注册 ⇒ 启动即报 ✗→✓） | 周期任务首轮 | `server/mdeploy/reconcile/selfcheck.go` |
| 6 | 前端：会话页**平台就绪度横幅** + 缺口**下钻** + 一键修复按钮 | 会话详情页 | `web/src/pages/ops/ReleaseSessionDetailPage.vue` |
| 7 | 前端：**模板符号检查器**（补"静态全绿、运行才炸" ✗） | `node web/scripts/check-template-symbols.mjs` | `web/scripts/check-template-symbols.mjs` |
| 8 | 灰度链路**自愈**（暴露 + `gateway_ref`，并**应用到集群** ✓） | 同步路径周期触发 | `release_session/impl/gray_ensure.go` 等 |
| 9 | S1 自检 **I1~I8**（含托管标签 / `gateway_ref`） | 单测 + 诊断接口 | `release_session/gray_link*.go` |
| 10 | 密钥完整性巡检（周期 + 告警，**区分缺口与未能确认** ✓） | 周期任务 | `flow/secret/{integrity,impl/integrity_check}.go` |

## 二、怎么自己验（验收清单）

```bash
# ① 就绪度看板（含启动自检、致命/疑似/未能确认分开 ✓）
TOKEN=$(cat /tmp/shipdeck-admin-token)
curl -s "http://127.0.0.1:8080/api/devops-server/v1/reconcile/readiness" -H "Authorization: Bearer $TOKEN"
#  期望：ready/known/self_check_ok/fatal_count/suspected_count/unconfirmed_count + results[].findings[].session_id/next_action

# ② 一键修复（**看 verified 与 fatal_before→fatal_after**，不要只看 HTTP 200 ✓）
curl -s -X POST "http://127.0.0.1:8080/api/devops-server/v1/reconcile/converge" \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{}'
#  期望：outcomes[].verified=true 且 fatal_after < fatal_before 才算修好 ✓；
#        verified=false 时会带 note 与「未修复」原因（**这是正常的诚实失败** ✓）

# ③ 单会话灰度链路诊断（判据与「确认验证」一致 ✓）
curl -s "http://127.0.0.1:8080/api/devops-server/v1/release_session/<会话ID>/gray_link?namespace=default" \
  -H "Authorization: Bearer $TOKEN"
#  期望：ready / dataplane_effective / platform_applied / blockers / hints

# ④ 后端单测
GOWORK=off go test -short ./server/mdeploy/reconcile/... ./server/mdeploy/deploy_unit/... ./server/flow/secret/...

# ⑤ 前端单测 + 模板符号检查
cd web && npx vitest run && node scripts/check-template-symbols.mjs
```

**已实测通过**（本轮）：① 200 ✓、② 200 且诚实失败 ✓、③ 200 ✓、④ 全绿 ✓、⑤ 56 用例 + 276 文件符号检查 ✓。

⚠️ **字段存在 ≠ 一定会出现**（验收快照纠正了我自己的文档 ✗）：`missing_apis` / `smoke_failed` / `hints`
等字段带 `omitempty` ✓ ⇒ **空值时不会出现在 JSON 里** ✗。判断"字段是否可用"请看
**非空场景**（例如真出现缺口时），不要拿"键不存在"当成"功能没实现" ✗。
（这一条是"文档与实现不一致"的实例 ✓ —— 已按实测修正 ✓。）

## 三、关键设计取舍（请重点看，这些是刻意的 ✓）

| 取舍 | 理由 |
|---|---|
| **不编造白名单建议值** ✗ | 白名单的值会**真的把请求路由到灰度版本** —— 凭空造值等于凭空放行一个人 ✗。没历史值时只给引导 ✓ |
| **探测类缺口只报"疑似"（非致命）** ✗ | 数据源 `traffic_binding.backend_ref` **会过期** ✗（实测 order：记录 30104 ✗ / 实际 30938 ✓）⇒ 当致命会**假阳性** ✗，而对账一旦误报就失去信任 ✗ |
| **"未能确认"与"缺口"分开计数** ✓ | 基础设施抖动不得被读成"资源坏了" ✗（否则真问题被噪声淹没 ✗） |
| **修复成功由框架复核（`verified`）** ✓ | 本会话同类错误 6 次 ✗（只改记录 / 挂错路径 / 过期数据源 / 修复未复核 / 全局状态污染判定 / 补丁半应用）；**"调用没报错" ≠ "修好了"** ✓ |
| **`Known=false` 时 `ready` 必为 false** ✓ | 结果为空/过期时返回 `ready=true` 是**假就绪** ✗，比不报更危险 ✗ |
| **模板符号检查器暂不阻断** ✓ | 现有 122 个文件待分类 ⇒ 直接阻断会让 CI 常红 ✗、被团队忽略 ✗ |

## 四、未完成清单（详见 `docs/OPEN_ITEMS.md`，此处只列"下一步该动谁"）

**需要你决策（阻塞类）**
1. **C2**：异步服务（worker）是否参与灰度？它现在无 serving 路由 ✗ ⇒ 是"设计外"还是"真缺口" ✓；
2. **B2**：组件回滚语义 —— host 侧是"回滚到上一版本"还是"明确只支持卸载" ✓。

**需你提供输入**
3. **7 条密钥的值** ✗（`docker_desktop_k8s_kube_config` / `registry`×2 / `tencent_secret_key` / `tencent_sk` / `devops_api_token`×2）
   —— 注意 `kube_config` 影响 **k8s 设施解析** ✗，影响面最大 ✓。

**⑤ 冒烟自检（设计已探明，实现未开始 —— 如实说明 ✗）**

要解决的问题：阶段 4 的自检只验证"**API 对象已注册**" ✓，不覆盖"**注册了但不可用**" ✗
（例如被中间件/鉴权整段挡住 ✓，或 `Init()` 提前返回导致**没有任何路由** ✗）。

**已探明的做法** ✓（可直接实现）：
```
① 对每个关键路由发一次**无凭据**请求；
② 返回 401/403 ⇒ 路由存在且鉴权在生效 ✓
   返回 404    ⇒ 路由缺失 ✗（这才是要报的问题 ✓）
③ 关键构件已找到：httpconf.Get().ApiObjectPathPrefix(obj)（取 API 对象的路由前缀 ✓）
   （见 server/docs/apidoc/bundle.go:41 的用法 ✓）
④ 仍需确认：mcube 中"自身监听地址"的读取方式（本次未查到 ✗ ⇒ 未动工 ✓）
```
**为什么我没硬做** ✗：需要新引入 HTTP 自调用 + 地址来源两处不确定 ✗ ——
按本会话的教训（**赶工 ⇒ 半应用** ✗），宁可留着清楚地写明，也不交付半成品 ✓。

**机械收尾（我可以直接做）**
4. 模板符号检查器：补 `defineProps` 泛型写法 ✗、`$emit`/`typeof` 白名单 ✗，分类 122 个文件 ⇒ 设为 CI 阻断 ✓；
5. 就绪度看板移到**发布单详情页** ✓（现在在会话页 ✓，语境不理想 ✗）；
6. 冒烟自检（"注册了但被鉴权挡住" ✗）、自检结果进看板 ✓（已完成 ✓）。

## 五、运行环境（当前实测）

```
:8080 控制面 ✓   :8848 agent ✓   :5173 web ✓
网关 mdeploy-apisix-prod（data :19080 / admin :19180）✓
对账周期 RECONCILE_INTERVAL（默认 2m）；密钥巡检 SECRET_INTEGRITY_INTERVAL（默认 30m）
重启控制面：lsof -ti :8080 -sTCP:LISTEN | xargs kill；重建后 nohup /tmp/shipdeck-server start \
  -f server/etc/application.toml（需带 MDEPLOY_ADMIT_CALLBACK_BASE / _TOKEN 两个环境变量 ✓）
```

## 六、诚实声明

- 上述"已实测通过"均为本轮真实执行结果 ✓；
- **未做端到端验证的**：前端就绪度横幅在浏览器中的实际渲染 ✗（只验到 lint/编译/单测 ✓）、
  模板符号检查器对 122 个文件的**逐项分类** ✗、`RECONCILE_INTERVAL` 长时间运行表现 ✗；
- 本会话我犯过 6 次"看起来成功" ✗，其中 2 次是**我自己的复盘结论有误**并被后续证据推翻 ✗✓ ——
  这些都已如实记入 `docs/PHASE_REVIEW.md`（249 小节），未做粉饰 ✓。

## 七、验收快照（自动采集，逐条比对文档承诺 ✓）

```
=== 验收快照（自动采集 2026-10-06 23:47:19）===

① 就绪度接口（文档承诺：ready/known/self_check_ok/smoke_ok/fatal/suspected/unconfirmed + results[].findings[].session_id/next_action）
  字段齐全: ✗ 缺 ['missing_apis', 'smoke_failed']
  ready=False known=True self_check_ok=True smoke_ok=True
  fatal=2 suspected=4 unconfirmed=0
  带下钻字段的缺口数: 2 (文档承诺 findings 含 session_id/next_action)

② 一键修复（文档承诺：outcomes[].verified 与 fatal_before/fatal_after）
  outcomes 数量: 1
  [slot] verified=False 致命 2→2
       note: **修复未生效**：致命缺口仍为 2（收敛前 2）—— 见 actions 里的「未修复」说明

③ 单会话诊断（文档承诺：ready/dataplane_effective/platform_applied/blockers/hints）
  字段齐全: ✗ 缺 ['hints']
  ready=True 数据面=True 平台侧=True blockers=[]

④ 后端单测（reconcile / deploy_unit / secret-integrity）
  ok  	github.com/infraboard/shipdeck/server/mdeploy/reconcile	1.083s
  ok  	github.com/infraboard/shipdeck/server/mdeploy/deploy_unit	0.436s
  ok  	github.com/infraboard/shipdeck/server/flow/secret/integrity	1.469s

⑤ 前端单测 + 模板符号检查
        Tests  56 passed (56)
  
  ✓ 模板符号检查通过（276 个 .vue 文件）

⑥ 三服务端口
  :8080 UP
  :8848 UP
  :5173 UP
```

> 本节由命令实际输出生成 ✓（不是手写 ✓）。若与上文承诺不一致，以本节为准 ✓。
