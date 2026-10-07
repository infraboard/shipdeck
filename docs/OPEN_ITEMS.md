# 未完成项统一设计（合并本会话全部遗留）

> 目的：把散落在 `docs/PHASE_REVIEW.md`（240 小节）里的待办**合并成一套设计**，
> 而不是继续按"撞到哪个修哪个"补 ✗。核心结论：
> **绝大多数遗留其实是同一件事的实例 —— 平台认知与现实的漂移，缺一套统一对账基础设施。**

---

## 一、统一设计：对账（Reconcile）框架 —— 一个能力，四种实例，N 个遗留

### 设计
每种资源声明三件事，由**一个周期性循环**驱动（**不挂事件路径** ✗ —— 本会话两次踩到"挂在走不到的路径上" ✗）：

| 组成部分 | 含义 | 反例（本会话真实教训） |
|---|---|---|
| **期望态** | 声明式目标（发布槽应为网关可达 / 密钥应有数据 / 组件应就绪） | — |
| **观测器** | 怎么从**现实**读回实际态（k8s / 网关 / 存储 / 组件） | 只读平台记录 ⇒ "记录对、现实不对" ✗ |
| **收敛器** | 差异怎么补，**必须幂等**（含收敛性回归用例 ✓） | 判据自相矛盾 ⇒ 反复修 ✗ |
| **缺口报告** | 统一的"缺什么/为什么/点哪里修"，可告警、可展示 | 原因散落四处 ⇒ 用户连问三次 ✗ |

### 本会话已用四种"各写一份"的实现证明了它必要 ✗
副本数回写 · 系统组件装后对账 · 密钥完整性巡检 · 槽暴露自愈 ⇒ **收敛为一个框架的四个实例** ✓。

---

## 二、遗留清单（全部映射到上面的设计）

### A. 对账框架的**直接实例**（P0，做了这些其余大半自动消失）
| # | 遗留 | 现状 | 归类 |
|---|---|---|---|
| A1 | **统一对账框架**（本设计第一节） | 四处各写一份 ✗ | 框架本体 |
| A2 | 发布槽**就绪度**（暴露可达 + `gateway_ref` + 灰度路由/上游 + 入口插件） | 记录层自愈已通 ✓，**集群/网关未纳入观测** ✗ | 实例① |
| A3 | 会话级**就绪度看板**（发版单/全局） | 单会话诊断有 ✓（`gray_link`），**无总览** ✗ ⇒ 用户问"其他 4 个会不会也这样"只能靠我临时普查 ✗ | 缺口报告 |
| A4 | **运维修复入口**（重新对账并修复） | 无 ✗ ⇒ 排障只能上 SQL ✗（我这次手改 14 个单元 ✗） | 收敛器入口 |
| A5 | 创建槽时**落库 `gateway_ref`**（禁命名前缀推断 ✗） | 平台没写 ✗，我手工补的 ✗ | 期望态 |
| A6 | ensure 的**触发路径**（周期 reconcile，不挂 ack/事件路径 ✗） | 挂在需"规则先 effective"的 ack 路径 ✗ | 驱动方式 |
| A7 | `gray_link` 的**观测层接线**（I8 的托管标签/路由需实际读 APISIX ✗） | 判定层 I1~I8 ✓，观测只到记录层 ✗ | 观测器 |
| A8 | **标准槽/blue-green 槽**的暴露是否也须 `node_port`（当前仍 `ingress` ✗） | 未定 ✗（api 能用 ⇒ 但理由未查清） | 期望态 |
| A14 | **`demo-shop-web-prod-gray` / `demo-shop-web-test` 台账与集群脱节**：k8s 里 **0/1 available**（Pod `Insufficient memory` 长期 Pending），平台台账却是 `phase=running` ✗ | **用户决策：先不动，只记录** ✓（2026-10-07）；已确认两单元 `service_deploy` 记录数为 **0** ⇒ 从未走过平台部署入口 | 观测器 + 缺口报告 |

| A18 | **系统组件 + 主机落点的两个既有缺口**（会话 2 只读发现 ✓，本轮**未改** ✗） | ① `AsEnv` 型配置（minio 的 `MINIO_ROOT_USER/PASSWORD`、mysql 的 `MYSQL_ROOT_PASSWORD`）在**主机落点**被当成**文件**写到 `config/env_<KEY>` 并挂到 `/env/<KEY>` ✗ ⇒ 容器拿不到环境变量 ✗（k8s 路径正确 ✓）；② `shipdeck-nats-127_0_0_1`（主机落点设施，`127.0.0.1:34230`）**一直连不通** ✗（本机没有该端口上的 NATS ✓，属上次主机安装的残留 ✓）。 | 组件目录 / 主机执行器 |

> **A14 细节（会话 1 发现，只读证据 ✓）**：根因与"单副本走 RollingUpdate 起 surge 副本"**同一类** ✓
> （`replicas=1` + `strategy=RollingUpdate` + 单节点内存 99% ✓）。会话 1 已把该规则收口到
> `kube.ResolveDeploymentStrategyType` ✓ —— 但**既有卡住的 Pod 不会自愈** ✗：
> 需要这两个单元各自**重新走一次平台部署**（之后单副本会落 `Recreate` ✓，控制器缩掉旧 RS 后 Pending 可调度 ✓）。
> 之所以没做：它们是**用户正在看的演示对象** ✓（纪律第 2/3 条：不擅自折腾用户在用对象 ✗）。
> ⚠️ 这条同时暴露一个**独立缺陷** ✓：`phase=running` 与"0 个 ready 副本"能长期并存 ✗
> ⇒ 正是 A1~A4 要解决的"记录层自愈 ≠ 集群就绪" ✓，应把 **k8s 就绪度纳入观测** ✓。
> （ID 取 A14：A9~A13 已被阶段 14/16 的追加项占用 ✓，不改旧编号 ✓）

### B. 对账框架的**其它实例**（既有遗留，一并纳入）
| # | 遗留 | 现状 |
|---|---|---|
| B1 | 系统组件 **host 路径**：reconcile 分支、漂移检测、设施状态对账 | 安装链路已验证 ✓，对账未接 ✗ |
| B2 | 组件回滚语义（k8s 回滚版本 vs host 卸载）+ host 回滚须停用设施记录 | **用户决策待定** ✗ |
| B3 | 组件对账周期**固定 2 分钟**（未做成配置项；组件多需错峰 ✗） | 未做 ✗ |
| B4 | **受管 kubectl port-forward**（P2-D1，本机首选方案 ✗） | ✅ **已实现**（2026-10-07 复核 ✓，本条此前记为"未实现"✗ 是**文档漂移** ✗）：`system_component/impl/portforward.go` ✓ —— 进程内隧道表 ✓（`Ensure` 幂等 ✓ / `samePlan` 比对计划 ✓ / `targetPodAlive` 防"隧道活着但目标 Pod 已换" ✓ / `Reconcile` 启动与周期重建 ✓ / `verifyLocalAddressAvailable` 全局查重 ✓ 真实踩过撞车 ✓）；计划 `PlanPortForwards(rec)` ✓ 按 `exposure_mode=port_forward` + `local_*_port` ✓；**已有活隧道** ✓（dev 网关 `127.0.0.1:29180` ⇒ 401 ✓）。⇒ **别再"实现第二份"** ✗（A25 的建议 ② 作废 ✓） |
| B5 | 密钥完整性巡检：**事件是否落库**待核对（日志告警已生效 ✓） | 小项 ✗ |
| B6 | 镜像仓库 kind（NATS/registry 已做，image-registry 未做 ✗） | 未做 ✗ |

### C. 设计/产品未完（非对账类，需产品决策）
| # | 遗留 | 现状 |
|---|---|---|
| C1 | **发版单级共享白名单**（用户明确要求："同一发版单默认用相同 Uid，便于全链路联调"） | 部分 ✓：已做"**建议值复用**"（同网关同 key ✓）；**未做**发版单级单一事实源 + 会话覆盖 ✗ |
| C2 | **异步服务（worker）的灰度路径**：它没有 serving 路由 ✗（只有 `-pre-lane` ✗） | 灰度对 worker 是否适用/怎么走，**未定** ✗ |
| C3 | 灰度标记的 **HMAC 签名**（S5-B：`tag_verify=hmac` + `verify_tag` 目前恒 false ✗） | 未做 ✗ |
| C4 | **生产可信 CIDR** 配置（`SHIPDECK_INTERNAL_CIDRS` / pod·service CIDR ✗；dev 用 172.23.0.1 ✓） | 未做 ✗ |
| C5 | 组件"**点一下安装**"入口（P2-E1，无 API/UI ✗） | 未做 ✗ |
| C6 | P5-5 **控制台打磨** ✗ | 未做 ✗ |

### D. 工程卫生（清理/门禁，不设计）
| # | 遗留 |
|---|---|
| D1 | 残留资源：`demo-shop-api-prod--gray` 上游（无害，待删 ✗） |
| D2 | 我插错位置的**死代码**（`admit_rule.go` 里早期注入 ✗）待清 |
| D3 | **7 条密钥的值**（`kube_config`/`registry`×2/`tencent_*`/`devops_api_token`×2）**需用户提供** ✗ |
| D4 | 平台既有测试失败（非本会话引入 ✗）：`TestValidateScaleOnlySkipsArtifact`、`gateway.admit.test.js` 收集失败、`server/client`、`server/flow/task/impl`（会话 1 结束再次全量复跑 ✓：失败集合与上表**完全一致** ✓，无新增 ✗）<br>⚠️ **会话 3 复跑补充（2026-10-07 11:29）**：`server/mdeploy/system_component/...` 当时**正在被另一个并行会话改** ✗（同工作树 ✓；`impl/config.go` mtime 11:27:39 → 11:30:49 持续变动 ✓；`impl/config_test.go` 调 `componentConfigBlockName(a,b)` 而定义已是 3 参 ⇒ 半成品重构 ✗），因此该包 3 个失败（`catalog_invariants_test.go`、`version_test.go`、`impl` 测试构建失败 ✗）+ `service_deploy` 的 `TestValidateScaleOnlySkipsArtifact` ✗ **不是会话 3 引入** ✓；会话 3 只动了 `service_instance` 与 `pkg/kube`（两包 `go test` 全绿 ✓，11:31 复核 ✓）<br>✅ **会话 2 收尾（2026-10-07 12:1x ✓）**：那个「并行会话」就是会话 2 自己 ✓；`server/mdeploy/system_component/...`（含 `impl`）**现已全部通过** ✓（`go test ./server/mdeploy/... ./server/flow/secret/...` ✓，仅剩本行第 1 条的 `TestValidateScaleOnlySkipsArtifact` ✗，与 `gateway.admit.test.js` / `server/client` / `server/flow/task/impl` 同属既有失败 ✓）。另：会话 2 顺带修掉一个**真实缺陷** ✓ —— `fileFormatFor` 把 `.conf` 猜成 nginx ✗，redis.conf / nats-server.conf 一旦触发块更新就会被 nginx 校验拒掉 ✗（详见 `HANDOVER.md` 会话 2 ✓）<br>✅✅ **会话 6 前置收尾（2026-10-07 14:1x ✓）**：上面 4 项 red **全部转绿** ✓，且逐项查清了**成因** ✓（都不只是"让它绿"✗）：<br>&nbsp;&nbsp;① `TestValidateScaleOnlySkipsArtifact` ✗ → **两处**：单测没初始化 ioc 的 `validator`（⇒ 一律 `validator not init` ✗）**且**没给 `Namespace`（`validate:"required"` ✓，生产由 API 从 Token 注入 ✓）。修法：新增 `server/mdeploy/service_deploy/main_test.go`（`validator.Get().Init()` ✓）+ 补齐 `Namespace` ✓；**变异验证** ✓（去掉 `!IsScaleOnly()` 豁免 ⇒ 用例红 ✓）。<br>&nbsp;&nbsp;② `server/flow/task/impl` ✗ → **会话 1–5 的真实回归** ✓：`agent.Service` 方法集增长（`CachePrune`/`WorkspaceGC` ✓）而 `p1AgentStub` 逐个人肉实现 ✗ ⇒ `interface conversion` **panic 把整包用例带走** ✗（不是单个用例红 ⇒ 该包的测试信号一直是废的 ✗）。修法：桩**嵌入 `agent.Service`** ✓（只覆盖用到的两个方法 ✓；未覆盖的方法**被调用时**才 nil panic ✓ ⇒ 失败依旧响亮 ✓，且**以后再也不会**因接口加方法而炸 ✗）。<br>&nbsp;&nbsp;③ `server/client` ✗ → 三个用例都要求**活平台**（`127.0.0.1:8080` ✓）且依赖**已存在**的任务 Id ✓，却没有跳过条件 ✗。修法：沿用仓库既有做法 ✓（`server/flow/agent/impl/impl_test.go` ✓）—— `TestMain` 里没有 `SHIPDECK_TEST_BASE_URL` 就整体跳过 ✓。<br>&nbsp;&nbsp;④ `gateway.admit.test.js` / D7 `type-check` ✗ → **前端**两项，尚未处理 ✗（见 D7 ✓）。<br>&nbsp;&nbsp;**结果** ✓：`GOWORK=off go test -short -count=1 ./server/...` **零 FAIL** ✓（2026-10-07 14:2x ✓）⇒ 从此"测试红"能当作**真信号**用 ✓（这正是 DoD/D5 要的前提 ✓）。 |
| D5 | **DoD 门禁**：完成声明必须附端到端证据（本会话因此错了至少三次 ✗） |
| D6 | 手工修复必须**立刻回写成代码/巡检**（否则必然复发 ✗） |
| D7 | 前端 `npm run type-check` 在 HEAD 就失败 ✗（非会话 3 引入 ✓）：`src/main.ts(6,23) TS7016` —— `@/directives/perm` 是 `.js` 且无声明文件 ✗ ⇒ 给 `perm.js` 补 `.d.ts` 或调 `allowJs`/`checkJs` ✓（`vite build` ✓ 与 `oxlint` ✓ 都能过 ⇒ 这条卡的是门禁本身 ✗） |

---

## 三、执行顺序（合并后）

1. **P0-A1/A2/A5/A6/A7**：抽出对账框架 + 第一个实例"发布槽就绪度"（含观测层与周期驱动、`gateway_ref` 落库）——
   它直接消除"其余服务会不会踩坑"这类问题 ✓；
2. **P0-A3/A4**：就绪度看板 + 一键修复入口（把本轮手工 SQL 全部产品化 ✓）；
3. **P1-B1/B2/B3**：把系统组件纳入同一框架（含 host 对账与回滚语义，需你拍板 B2 ✓）；
4. **P1-C1/C2**：发版单级共享白名单 + 异步服务灰度策略（产品决策 ✓）；
5. **P2**：C3/C4/C5/C6 + D1/D2/D4/D5/D6（含门禁与卫生 ✓）；
6. **D3** 需你提供密钥值（我无法推算 ✓）。

## 四、判断
- 遗留项**共 31 项**；其中 **A1~A8 + A14 + B1~B3（12 项）本质是同一个框架的实例** ✓
  ⇒ 先做统一对账，能一次消掉三分之一以上，且**防住本轮这类"延迟、难关联、逐个踩"的故障** ✗；
- 剩余 19 项分三类：**产品决策（6）**、**工程卫生（6）**、**需你提供输入（1）**、**既有失败（4）**、**框架外功能（2）**。

### 追加（阶段 14 发现）
| # | 项 | 说明 |
|---|---|---|
| A9 | **"显式 namespace 优先"应统一铺开** | 已在会话接口 ✓ 与部署单元接口（14 处 ✓）修好；其余模块（apprelease / gateway / deploy_config … ✗）大概率同样只取 token 空间 ✗ ⇒ 脚本/运维调用一律 404 ✗。应作为**统一规范**一次改完 ✓ |
| A10 | 灰度槽暴露的**存量清理** | 7 个 prod 灰度槽里 **6 个**的 hosts 是从预发克隆来的 `pre.` 域名 ✗（入口显示已修 ✓，但**数据**仍是错的 ✗）⇒ 创建路径不应再克隆预发暴露 ✗ + 存量需清理 ✓ |

### ⭐ 追加最高优先（阶段 16，用户指出的设计错误 ✓）
| # | 项 | 说明 |
|---|---|---|
| **A11** | **暴露方式必须由「网关所在位置」决定** ✗→✓ | 网关在集群内（生产 ✓）⇒ 槽用 **ClusterIP + Service DNS** ✓；集群外（仅本机开发 ✗）⇒ 才用 NodePort ✓。当前代码**无条件要求外部可达** ✗ ⇒ 把 dev 权宜之计写成了平台规则 ✗ |
| **A12** | `backend_ref` 生产形态应为 **Service DNS** ✓ | `host.docker.internal:<NodePort>` ✗ 只是 dev 产物；NodePort **会被重分配** ✗ ⇒ 端口过期 ⇒ **本轮所有 502 的根因** ✓。改用 `<svc>.<ns>:<port>` ✓ 后该类故障**整体消失** ✓ |
| **A13** | 对账判据随之修正 | 实例①不能判"是否 node_port" ✗，应判"**从网关所在网络位置能否到达**" ✓ |

### 网关迁移清单（阶段 17，用户指令 ✓）
| # | 项 | 状态 |
|---|---|---|
| M1 | 集群内网关暴露（仅网关对外 ✓） | ✅ 完成（NodePort 32332/31508 ✓） |
| M2 | 平台设施指向新网关 + 凭证更新 | ✅ 完成（已验证平台往新网关写路由 ✓） |
| M3 | **backend_ref → Service DNS** ✓（根治端口漂移 ✗） | ⏳ 待做（最高优先 ✓） |
| M4 | 槽 Service: NodePort → ClusterIP ✓ | ⏳ 待做 |
| M5 | 集群内 DNS 可达性验证（探测 Pod，需干净重跑 ✓） | ⏳ 待做 |
| M6 | **删除旧网关**（mdeploy-apisix / -prod / etcd ×2 ✓）+ 清理设施引用 | ⏳ 最后做（M3~M5 通过后 ✓） |

### 迁移顺序更正（阶段 18 ✓，替换此前"必须先改 DNS"的说法 ✗）
```
① 新网关暴露 + 平台指向（✅ 已完成）
② 逐服务「快速部署」⇒ 在新网关建路由（沿用 NodePort 地址即可 ✓ 集群内可达 ✓）⇒ 端到端验证
③ 全部通过后再内部化：backend_ref → Service DNS + 槽 → ClusterIP
④ 最后删旧网关（mdeploy-apisix / -prod / etcd ×2）+ 清理设施引用
```

### 追加（会话 3：实例时间列，2026-10-07 ✓ —— 顺手发现，均**只读证据** ✓）
| # | 项 | 说明 |
|---|---|---|
| **A15** | 实例**「运行时长」对已退出实例算不准** ✗ | 已采集 `started_at`（含 terminated / lastState ✓）但**没有 `finished_at`** ✗ ⇒ 前端对非运行中的实例只能显示 `—` ✓。修法：模型加 `finished_at` + 采 `state.terminated.finishedAt` ✓ ⇒ 已退出实例可显示"运行了 1 天 13 时" ✓（同一处 `kube` 映射 + `times.go` 合并规则 ✓） |
| **A16** 部分修复 | **白名单插件的回调用 token 是哈希占位**（2026-10-07 修复代码侧 ✓，保留以记录运维侧遗留 ✓） | 只读 `GET /apisix/admin/routes` ✓ 见 5 条 serving 路由的 `shipdeck-admit` 插件里 `token = "hashed:ee68939c52d8a5c4"` ✗（`hashed:` 是平台上 PAT 的**落库占位**前缀 ✓，见 `mcenter/token/hash.go` ✓）⇒ 数据面拿它做 Bearer **必然鉴权失败** ✗ ⇒ 名单永远停在未生效 ✗。**未查清的来源** ✗：`hashed:` 可能是当初把 DB 里的占位当成 env 值传进 `MDEPLOY_ADMIT_CALLBACK_TOKEN` ✗（`admitPluginConf` 是原样写进 APISIX 的 ✓）。修法：env 只放**真 PAT** ✓ + 启动时校验"非 `hashed:` 前缀" ✗（fail fast ✗），并把快照/ack 的鉴权失败**报进就绪度看板** ✓（并入 A2/A3 ✓）。<br>✅ **代码侧已修（2026-10-07 ✓）**：`Config.Init` **fail-fast** 拒绝 `hashed:` ✓（`traffic/config.go` ✓）+ 挂载**前**拒绝 ✓（`gateway/impl/admit_plugin.go` ✓，不再静默挂一个坏 token ✗）+ 单测 4 个 ✓（`config_test.go` ✓，`go test ./server/mdeploy/traffic/...` 绿 ✓）。<br>✅ **运维侧已做（2026-10-07 ✓）**：用明文 PAT 调平台 API `POST /gateway/aaf32467…/admit/sync` 重挂 5 条 serving 路由 ✓；**只读** etcd 核对（`etcdctl get --prefix /apisix/routes` ✓）：5 条 `shipdeck-admit` 的 `token` 已**全部**由 `hashed:ee68939…` 变为真 PAT `qOWYF9…` ✓；数据面 `GET /gateway/…/admit/snapshot`、`POST …/admit/ack` 均 **200** ✓（修复前快照拉取会鉴权失败 ✗）。<br>⚠️ **发现新阻塞** ✗（见 **A25** ✓ —— **不要**误引 A24 ✗，A24 是 `generation` 语义问题 ✓）：平台连网关 admin 的地址是**失效的 `127.0.0.1:32332`** ⇒ 本次是**临时 `kubectl port-forward svc/apisix 32332:9180`** 才挂上 ✗。就绪度看板（A2/A3）未接 ✓。 |
| **A17** | 实例台账**只在同步/部署后刷新** ✗ | 打开实例页**不会**自动同步 ✓（有意 ✗：`SyncServiceInstances` 会顺带把 Desired 推回集群 ✓ ⇒ 挂到"打开页面"上有**改集群**的风险 ✗）。后果：用户看到的启动时间/状态可能停在上次同步 ✗（会话 3 实测：agent 单元台账 `pending` 而 Pod 早已 1/1 Running ✗）。修法：① 概览显示"最近同步于 …" ✓；② 把**只读采集**（不改副本）与**收敛**拆开 ✓ ⇒ 前者可安全自动跑 ✓（并入 A1/A2 ✓） |

### 追加（会话 4：设施凭证改引用，2026-10-07 ✓ —— 顺带发现，均有真实证据 ✓）
| # | 项 | 说明 |
|---|---|---|
| **A19** | **平台不建对象存储桶** ✗ ⇒ 预签名有效但 PUT 报 `NoSuchBucket` | 会话 4 实测 ✓：`POST /artifact/evidence/upload-url` 返回的 URL **签名有效** ✓（改坏签名才回 `SignatureDoesNotMatch` ✓），但 `PUT` 回 **`NoSuchBucket`（shipdeck-reports）** ✗ —— 说明"设施可用"与"桶就绪"是两件事 ✗。`grep` 全仓**没有**任何 EnsureBucket / `mc mb` ✓（只有 `dev/minio-compose.yml` 的 compose 初始化 ✓）⇒ 走**平台安装的 MinIO**（本环境 ✓）时桶永远是缺的 ✗，制品/证据上传**第一步就失败** ✗。修法：把"桶初始化"做成组件的**幂等初始化步骤** ✓（与 Vault unseal 同构 ✓，走平台 API ✗ 不要手工 `mc` ✗），并把"桶是否就绪"纳入 A1/A2 的**期望态** ✓ |
| **A20** | **历史遗留的"设施自持密钥"副本未清** ✗ | `default` 空间仍有 6 个旧物化密钥 ✓（`shipdeck_minio_shipdeck_minio_admin_key` ✓ / `shipdeck_redis_…` ✓ / `shipdeck_mysql_…` ✓ / `shipdeck_nats_…` ✓ / `shipdeck_nats__admin_key` ✓ / `shipdeck_apisix_gateway_shipdeck_gateway_admin_key` ×2 ✓）。会话 4 后**登记不再产生新副本** ✓，重装某组件时它的旧副本才**变成孤儿** ✓（实测：minio 重装后 `0ac9b5fb-…` 已无人引用 ✓）。修法：① 逐组件重装把设施切到固定组件密钥 ✓（redis/mysql/nats 仍是旧副本 ✗）；② 用密钥接口的 **`/{id}/usage`** 确认无引用后删除 ✓（**不要**按名字猜着删 ✗） |
| **A21** | 设施列表页原先**自带一份类型枚举** ✗（已修 ✓） | `FacilityListPage.vue` 原来硬编码 `KIND_LABELS` ✓ ⇒ 与 skill `backend-catalog` 冲突 ✗（后端加了 `agent`、前端不跟就会显示英文 kind ✗）。会话 4 已改为从 `GET /facility/catalog` 取 ✓（`utils/facility.js` ✓），并顺带让分组 Tab **按 catalog 顺序**排 ✓（推荐 → 可选 → 平台托管 → 其他 ✓）。**同类页面（`FacilityFormPage.vue` 之外）若还有自带枚举的，按同一处改** ✓ |

### 追加（会话 5：Arco 2.58 `percent` 语义变更，2026-10-07 ✓ —— 页面实测 ✓）
| # | 项 | 说明 |
|---|---|---|
| **A22** | **`a-progress` 的 `percent` 现在是 0~1 比例** ✗（已修 ✓），写 0~100 会放大 100 倍 ✗ | 环境详情「公共设施」Tab 的**建设完整度**显示成 **4400%** ✗（截图实测 ✓）。根因：`@arco-design/web-vue@2.58.0` 的 `progress/line.js` 是 `width = percent * 100%` ✓、`text = NP.times(percent, 100)` ✓、`status = percent >= 1 ? success` ✓ ⇒ **入参是分数** ✓；而 `EnvFacilityPanel.vue` 传的是 `ratio * 100` ✗（0.4444 → 44 → 4400% ✗），`EnvDeploySpecPanel.vue` 的导入进度条同样会显示 **10000%** ✗。已修：两处直接传 0~1 ✓，并用 `#text` 插槽取整（否则 4/9 会渲染成 `44.44444444444444%` ✗）。**全仓只有这两处 `<a-progress>`** ✓（已 `rg` 核对 ✓）；**后续新增进度条一律传分数** ✓，别再按 2.x 旧文档写 0~100 ✗ |

### 追加（会话 5：注入 env 顺序不确定 ⇒ 无谓滚动，2026-10-07 ✓ —— 真实踩到 ✓）
| # | 项 | 说明 |
|---|---|---|
| **A23** ✅已修复 | **`mergeContainerEnv` 按 Go map 顺序追加 `ExtraEnv`**（2026-10-07 13:18 修复 ✓，保留本条以记录根因）⇒ 部署注入的 env 顺序随机 ⇒ **Pod 模板 hash 变化 ⇒ 每次部署都无谓滚动** ✗ | 位置：`server/pkg/kube/env_merge.go` 的 `for k, v := range extra` ✗（`extra` 是 `map[string]string` ✓）。会话 5 装 dev/test agent 时**各把单副本 Pod 重建一次** ✓（`Recreate` ✓，`generation 18→19` ✓）。证据：`shipdeck.io/config-digest` **始终** `3f334594…` ✓（四个 RS 的该注解**完全一致** ✓）、两份 Pod 模板**只差 env 顺序** ✓（`MDEPLOY_RELEASE_TAG` 末位 ⇄ 第三位 ✓）。修法：追加前对 key **排序** ✓（保持纯函数 ✓）+ 单测断言"同一 map 多次合并结果确定" ✓；顺带 `rg` 排查其它 `range map` 是否也影响**下发顺序** ✗。**✅ 已修复（2026-10-07 13:16–13:18）**：`mergeContainerEnv` 追加前对 key `sort.Strings` ✓（保持纯函数 ✓），新增 `server/pkg/kube/env_merge_test.go` 的 `TestMergeContainerEnvDeterministic`（同一 map 合并 300 次结果完全一致 ✓）+ 覆盖/边界用例 ✓；`go test -count=1 ./server/pkg/kube/...` ✓。⚠️ 生效后会再触发一次全平台工作负载滚动 ✓（**实测确认** ✓：只滚**一次**就归一 ✓，之后不再滚 ✓）。 |

### 追加（会话 5：A23 修复的**线上验证** + 顺带查清 `generation` 每次 +1，2026-10-07 13:2x ✓ —— 全部实测 ✓）
| # | 项 | 说明 |
|---|---|---|
| **A23-验证** | A23 修复的**线上证据** ✓（不是只看单测 ✓） | dev 环境 `POST /system_component/shipdeck-agent/install` **连续 3 次** ✓（kubectl 只读核对 ✓，单元 `8a5d99bf…` **复用未删建** ✓）：<br>① 第 1 次把注入 env 从随机序**归一到有序** ✓（`MDEPLOY_LANE_ID → MDEPLOY_REGISTRY_METADATA_RELEASE_TAG → MDEPLOY_RELEASE_TAG → MDEPLOY_SERVICE_ID → MDEPLOY_SLOT_ROLE` ✓；`shipdeck.io/config-digest` 仍 `3f334594…` ✓）⇒ 只滚**这一次** ✓（`generation 19→20` ✓）；<br>② 第 2、3 次 **Pod 完全没动** ✓（`pod shipdeck-agent-cd84d4cdd-fd96c` ✓ / `uid 3423f4bd` ✓ / `RS cd84d4cdd` 保持 `1` ✓ 全程不变 ✓，`deploy_ms 282→173→195` ✓）—— 这就是"**再也不会无谓重建**"的直接证据 ✓。<br>agent 未退化 ✓：`/healthz` = `{"status":"SERVING"}` ✓、`prod-cluster-agent` `status=ONLINE` ✓（`registry_at` 随滚动刷新 ✓）。 |
| **A24** | **每次 apply 都抬 `Deployment.metadata.generation`（但 Pod 模板不变、不滚）** ✗ ⇒ 台账/UI 看着像"改了"，用 `generation` 判"是否变更"的逻辑会失真 ✗ | 实测 ✓：上面连续三次安装 `generation 20→21→22` ✓，而 `spec`（含 Pod 模板 env 顺序 ✓、`config-digest` ✓）**逐字段相同** ✓、RS/Pod **都没换** ✓。<br>**成因**（读代码确认 ✓，非猜测 ✓）：`pkg/kube/manifest_apply.go` 的 `applyDeploymentYAML` 把 YAML 解析成**全新** `*appsv1.Deployment` ✓，只回填 `ResourceVersion` ✓ 就 `Update` ✓ ⇒ 送上去的 raw spec **不含 k8s 默认字段**（`progressDeadlineSeconds` / `revisionHistoryLimit` / 容器 `terminationMessagePath`·`imagePullPolicy`·`restartPolicy` 等 ✓），而集群里存的**已带默认值** ✓ ⇒ `Deployment.PrepareForUpdate` 的 **raw spec DeepEqual 失败** ⇒ 抬 generation ✓（落库后再读回，两者又相同 ✓）。<br>**危害**：**不会重建 Pod** ✓（A23 已解 ✓）；但 ① UI/巡检若拿 `generation`/`observedGeneration` 判"是否变更"会误报 ✗ ② 整对象 Update 意味着**清单未声明的字段会被重置** ✓（与"k8s 只读、期望态自平台"一致 ✓，但要**知情** ✓）。<br>**修法（择一，单独一轮 ✓，勿与其它改动混）**：① 回写前先 `Get` 现有对象，只对**期望字段**做 `Patch`/`MergePatch` ✓（`kubectl apply` 的 server-side apply 没这个问题 ✓）；② 或把 `applyDeploymentYAML` 改成"**读回现有对象 → 就地打补丁**" ✓（与 `deployment.go` 的 `ApplyDeploymentRollout` 同构 ✓）。 |

### 追加（会话 5/6 前置：网关 admin 地址失效，2026-10-07 ✓ —— 真实踩到 ✓）
| # | 项 | 说明 |
|---|---|---|
| **A25** | **平台连 APISIX Admin API 的地址是失效的 `127.0.0.1:32332`** ✗ ⇒ 任何"写网关"的动作（挂/卸 `shipdeck-admit`、`shipdeck-dye` 插件、灰度路由）都会**连接被拒** ✗，除非有人手工 `kubectl port-forward` ✓ | **证据** ✓（会话 5 修 A16 时实测 ✓）：平台 `POST /gateway/aaf32467…/admit/sync` 直连 `127.0.0.1:32332` ⇒ **connection refused** ✗；临时 `kubectl port-forward -n shipdeck-gateway svc/apisix 32332:9180` ✓ 后才成功重挂 5 条路由 ✓ ⇒ **平台自身无法独立完成网关写入** ✗。<br>**成因** ✓：`adminBaseURL`（`gateway/impl/gateway.go` ✓）**原样**用网关设施的 `address` ✓（含 `host:port` ✓）⇒ 该地址仍停在**上一个 NodePort 32332** ✓（M1 迁移后端口已重分配 ✗）。<br>**危害** ✗：① 会话 6 的端到端验收（带白名单头 ⇒ 命中灰度槽 ✓）要求 admit 快照**可拉** ✓，而重挂/排障都要 admin 通道 ✗ ⇒ 没有它，**每次都靠临时转发** ✗（不可复现、不可交接 ✓）；② 与 **A12/A13** 同源 ✓（"把 dev 权宜之计写成了平台规则" ✗）—— 平台把**开发期的 NodePort** 当成了稳定地址 ✗。<br>**修法（择一 ✓）**：① 网关设施 `address` 改指**稳定地址** ✓（集群内 `http://apisix.shipdeck-gateway.svc:9180` ✓ —— 与 A12"网关在集群内 ⇒ 用 Service DNS"一致 ✓）；② 或把"受管 `kubectl port-forward`"做成平台能力 ✓（= **B4** ✓，同一件事 ⇒ **应收口为一条** ✓，勿两处并行 ✗）。<br>**判定**：属**会话 6 的前置阻塞** ✓ —— 不修则第 3 条真实验收（`backend_ref=<svc>.<ns>:80` ⇒ 命中灰度槽）**过不了** ✗。**✅ 已解除** ✓（见本行末"已修复" ✓）。 |<br>**✅ 实测复核（2026-10-07 14:4x ✓，全部只读 / 平台 API ✓）**：<br>① ~~建议 ②（受管 port-forward）**其实早已实现**~~ ✗ ⇒ **B4 要改记为已完成** ✓：`system_component/impl/portforward.go` 的 `portForwards` manager ✓（`Ensure`/`Reconcile`/`Stop` ✓，启动对账 `impl/impl.go:73` ✓、安装收尾 `install.go:243` ✓、`inspect.go:69` ✓），计划来自 `PlanPortForwards(rec)` ✓（`exposure_mode=port_forward` + `local_admin_port` ✓），且**已有一条活隧道** ✓：dev 环境受管网关 `shipdeck-apisix-gateway-shipdeck-gateway`（`de261751-…` ✓）地址 `http://127.0.0.1:29180` ✓ ⇒ 实探 **401**（通 ✓，只是缺 admin key ✓）。<br>② ~~建议 ①（改指集群内 `http://apisix.shipdeck-gateway.svc:9180`）~~ ✗ **在本部署形态下不可行** ✓：平台进程跑在**宿主机**上 ✓（`/tmp/shipdeck-server` ✓），宿主机**解析不了** `.svc` ✓（实测 `curl http://apisix.shipdeck-gateway.svc:9180` ⇒ exit 6 **无法解析** ✗）；且该 Service 现在是 **ClusterIP** ✓（无 NodePort ✓）。`exposure_mode=cluster_ip` 只在**平台与网关同集群**时才成立 ✓ ⇒ 这正对应组件目录自己的四种方式 ✓（`cluster_ip`（同集群）/ `port_forward`（集群外 ✓）/ `node_port` / `load_balancer` ✓ —— **本环境属"集群外"** ✓ ⇒ 正确方式是 `port_forward` ✓）。<br>③ **真实根因** ✓：prod 环境的网关设施 `local-apisix-prod`（`aaf32467-…` ✓，`labels={}` ✗）是**手工登记**的 ✓，指向**旧网关的自动分配 NodePort** `http://127.0.0.1:32332` ✓（实探 **`code=000` 连不上** ✗）；而新网关被平台按 `port_forward` 重装后 ✓，那条 Service 已变 **ClusterIP** ✓ ⇒ NodePort 被回收 ✗ ⇒ 该地址永久失效 ✗。这就是 **A12**"自动分配 NodePort 会漂移"的**同类实例** ✓（**控制面地址绝不能依赖自动分配端口** ✗）。<br>**⇒ 修法（已定 ✓）**：把 prod 环境网关设施的**控制面/数据面地址指向平台受管隧道** ✓（`http://127.0.0.1:<local_admin_port>` ✓、数据面 `:29080` ✓、metrics `:29091` ✓）—— 走平台 API 更新设施 ✓（不碰集群 ✗、不改用户 URL ✗、可回退 ✓），并**同时**解决"设施地址来自隧道的单一来源"✗（见 **A29** 的一并说明 ✓）。<br>**✅ 已修复（2026-10-07 14:4x ✓，全程平台 API ✓，前后实测 ✓）**：<br>&nbsp;&nbsp;① **快照留底** ✓：`GET /facility/aaf32467…` ⇒ 存 `/tmp/fac_prod_gateway_before.json` ✓（回退只需回灌同一 body ✓）。<br>&nbsp;&nbsp;② **平台 API 改设施** ✓：`PUT /facility/aaf32467…`（`namespace=system` ✓）—— `address` `http://127.0.0.1:32332` ✗ → `http://127.0.0.1:29180` ✓、`port` `19180` ✗ → `29180` ✓、`dataplane_url` → `http://127.0.0.1:29080` ✓、`metrics_url` → `http://127.0.0.1:29091/apisix/prometheus/metrics` ✓。⚠️ **整行 Save 语义** ✓（`impl/facility.go`：`ins.UpdateFacilitySpec = in.UpdateFacilitySpec` + `Save` ✓）⇒ **按 GET 结果全量回填** ✓（否则会清掉 `credential_secret_id` ✗）；改完核对 `credential_secret_id=8b1ed14f…` ✓ `status=active` ✓ `share_mode=shared` ✓ **原样保留** ✓。<br>&nbsp;&nbsp;③ **实测（关键 ✓）**：`POST /gateway/aaf32467…/probe` ⇒ 修复前 `{"connected":false,"message":"…127.0.0.1:32332: connect: connection refused"}` ✗ ⇒ 修复后 `{"connected":true,"message":"Admin API 连通正常（3.18.0）","version":"3.18.0"}` ✓✓（宿主机直连 `127.0.0.1:29180` **401** ✓ = 通但缺 key ✓，与 dev 受管网关一致 ✓）。<br>&nbsp;&nbsp;④ **顺带只读发现（记录 ✓，未动 ✗）**：dev/test 各有一条 `local-apisix-e2e`（addr `127.0.0.1:9180` ✗ —— 宿主机无该端口 ✓，属 e2e 时代残留 ✓）；dev 另有**平台受管**的 `shipdeck-apisix-gateway-shipdeck-gateway`（`127.0.0.1:29180` ✓，与 prod 现在一致 ✓）。是否清理 `local-apisix-e2e` 属数据卫生 ✓（先确认无单元引用 ✓，勿按名字猜着删 ✗）。<br>**⚠️ 修复后立刻暴露的新问题（已一并修复 ✓，这是 A25 真正的"最后一公里" ✓）**：改完地址**重启平台**后，受管隧道**再也建不起来** ✗ —— 日志 `skip port-forward: local address conflict`：`本机地址 http://127.0.0.1:29180 已被设施 local-apisix-prod（环境 bc37fdfb… / 空间 system）占用` ✗（`system_component/impl/portforward.go` 的 `verifyLocalAddressAvailable` ✓）。<br>&nbsp;&nbsp;**性质** ✓：这不是"又撞车了" ✗，而是**查重把"同一套网关在多个环境的重复登记"误判成撞车** ✗ —— 平台把设施绑在**环境**上 ✓（dev/test/prod 无法共用同一条设施 ✓），而一套物理网关只有一条隧道 ✓ ⇒ 多个环境指向同一本机地址是**结构性必然** ✓（正是 **A29** "同一物理端点 ⇒ 同一身份"的同一枚硬币 ✓）。后果比原故障更严重 ✗：隧道建不起来 ⇒ **连 dev 的网关通道也一起挂掉** ✗（越修越坏 ✓，正是查重想防的反面 ✗）。<br>&nbsp;&nbsp;**修法（已做 ✓，刻意**窄** ✓）**：`samePhysicalGatewayFacility(f, host, dataLocal, metricsLocal) ✓` —— 只有当同址设施的**数据面**与**指标**地址**都**指向本隧道的本机端口时 ✓，才认定"同一套物理网关" ✓ 并放行 ✓；任一端口对不上（或信息不全 ✓）仍按撞车拦下 ✓ ⇒ **原安全属性不变** ✓。纯函数 ✓（`sameLocalHostPort` 用 `net/url` 比较 host:port ✓，路径不参与 ✓，兼容 `localhost`/`127.0.0.1` ✓）。单测：`TestSamePhysicalGatewayFacility` ✓（含 prod 真实登记值 ✓ + 另一套网关仍拦 ✓ + 缺指标保守拦 ✓）+ `TestSameLocalHostPort` 7 例 ✓；**变异验证** ✓（忽略指标端口 ⇒ 用例红 ✓）。<br>&nbsp;&nbsp;**实测复核** ✓（2026-10-07 15:06 ✓）：重启平台 ⇒ 日志 `managed port-forward established … key:…|shipdeck-gateway|apisix` ✓、`127.0.0.1:29180/29080/29091` 全部 LISTEN ✓、`local address conflict` 计数 **0** ✓；再探 `POST /gateway/aaf32467…/probe` ⇒ `connected=true`「3.18.0」✓✓ ⇒ **A25 的修复能跨重启存活** ✓（隧道由平台对账重建 ✓，不再依赖任何手工 `kubectl port-forward` ✓）。 |

### 追加（会话 6 前置实现：Executor 接缝落地后新暴露，2026-10-07 ✓ —— 均有代码证据 ✓）
| # | 项 | 说明 |
|---|---|---|
| **A26** ✅已修复 | **`label.cluster_ref` 没有任何地方写入** ✗ ⇒ 集群内地址一律判"无法判定" ✓（安全侧正确 ✓，但灰度切流会被拒 ✗） | **✅ 已修复（会话 6 前置，2026-10-07 ✓）**：按**建议 ①** 落地 ✓ —— 新增 `server/pkg/clusterproxy/bind.go` 的 **`BindAgentToCluster(ctx, environmentID, agentID)`** ✓（**归属**：`cluster_ref` 的键名 ✓与"环境→集群"解析 ✓本来就在 `clusterproxy` ✓ ⇒ 只此一处实现 ✓）；`RegisterAgentFacility` 登记成功后调用 ✓（**与 `Probe` 同一个 `ResolveClusterID`** ✓，不各算一遍 ✗）。<br>**身份同源** ✓：`agentID` 取自 `shipdeck_agent_key` 的 `metadata.agent_id` ✓ —— 与渲染进 agent `application.toml` 的取值**同一处** ✓ ⇒ 不可能绑到别的 agent ✓。<br>**幂等** ✓：已是目标值**不写库** ✓；只**合并一个键** ✓（agent 既有 `env`/`gateway` 等标签保留 ✓，标签列不是整列覆盖 ✓）。<br>**失败不静默也不推翻登记** ✓：绑定失败写进 `RegisterResult.Message` ✓（安装流程原样透出 ✓），设施登记结果（`FacilityId`）**保留** ✓。<br>**验证** ✓：`go test ./server/pkg/clusterproxy/` ✓（新增 `bind_test.go`：计划函数纯函数用例 ✓ + 首次绑定/幂等/解析失败/记录不存在/写库失败 ✓ + "与 Probe 同一解析" ✓）；**两处变异验证** ✓（去掉幂等判断 ⇒ 用例红 ✓；不合并既有标签 ⇒ 用例红 ✓）；`go test ./server/mdeploy/system_component/...` ✓（`register_agent_bind_test.go` ✓）。⏳ **仍待端到端**：装上 agent 后 `probe` 真跑通 ✓（跟 **A25** 一起验收 ✓）。<br>**背景** ✓：接缝已按 §9 落地 ✓ —— `resolveAgentForCluster` 按 `label.cluster_ref = <k8s 设施 Id>` 找在线 agent ✓（`clusterproxy/agent_executor.go` ✓）。<br>**问题** ✓：`grep -rn "cluster_ref" server --include=*.go` 里**没有**任何"给 agent 打这个标签"的代码 ✗。agent 记录只由 `POST /agent`（`flow/agent/api/agent.go` ✓）创建/更新 ✓；`system_component` 安装路径**只**登记设施 ✓（`RegisterAgentFacility` ✓），**不建/不改** `devops_agents` ✗ ⇒ 新装的集群 agent 天然**没有**该标签 ✗。<br>**后果** ✗：`resolveAgentForCluster` 返回"没有绑定 agent" ✓ ⇒ `Probe` 回 `ErrUnverifiable` ✓ ⇒ `backend_probe` 判"平台无权下结论" ✓ ⇒ **拒绝切流** ✓（不会误杀 ✓，但也**到不了灰度** ✗）。<br>**修法（择一 ✓）**：① 组件安装（`shipdeck-agent` ✓）时**幂等**把 `label.cluster_ref` 写进该环境的 agent 记录 ✓（集群身份 = `ResolveClusterID(环境)` ✓，与 `Probe` **同一个**解析 ✓，勿各算一遍 ✗）；② 或做成 agent **创建/编辑 API** 的显式字段 ✓（产品化：登记集群代理时选"哪套 k8s" ✓）。**建议 ①** ✓（与"安装即登记 ✓"的既有做法一致 ✓）。 |
| **A27** | **`reconcile/slot_readiness.go` 自带第二份 `ProbeBackendTCP`** ✗ ⇒ "集群内可达性"存在**两个入口** ✗（违反一职责一入口 ✓） | **证据** ✓：`server/mdeploy/reconcile/slot_readiness.go:127` 定义 `ProbeBackendTCP` ✓ 且注释自认"与平台既有探测同语义" ✗；`slot_readiness.go:124-127` 与 `reconcile/driver.go:66` 直接拨 TCP ✗ —— **完全是** `traffic/backend_probe.go` 的重复 ✓（后者已收敛到 `clusterproxy.Get()` ✓）。<br>**后果** ✗：它就**没有**"集群内地址必须由集群内视角判定"这层 ✓ ⇒ 一旦后台 reconcile 跑到 ✓，会用**平台网卡**判集群内地址 ✗ ⇒ 重演本轮 502 的老病（误判不可达 ✗）。<br>**修法** ✓：把 reconcile 的探测也走 `clusterproxy.Get().Probe` ✓（`ctx`/`environmentID` reconcile 侧已有 ✓ ⇒ `ResolveClusterID` 可直接用 ✓），`slot_readiness.ProbeBackendTCP` **删除** ✓。属 **S6**（"集群内动作只经 Executor" ✓）范围 ✓，**别**再新增第三份 ✗。 |
| **A28** | 集群 agent 记录**没有 `env` 标签** ✓（不是缺陷 ✗，但**要知情** ✓）；顺带记下"按空间查 agent 会被 token 空间自动过滤" ✓ | **只读证据** ✓（2026-10-07 14:3x ✓，平台 API ✓，**已把 token 空间切回 `default`** ✓）：`PUT /token/namespace {"namespace":"system"}` ✓ ⇒ `GET /agent` 返回 `da1a24bc-… \| prod-cluster-agent \| ns=system \| ONLINE \| label={}` ✓（切回 `default` 后同一接口只返回 `e2e-local`/`local-agent` ✓ ⇒ **查询按 token 当前空间过滤** ✓，属 **A9** 的同一现象 ✓）。<br>**为什么 `env` 为空不算缺陷** ✓：集群 agent 服务的是**一整个集群** ✓，而 dev/test/prod **共用一个集群** ✓（会话 5 已核实 ✓）⇒ 它**没有**唯一的环境归属 ✓ ⇒ 由 A26 的绑定顺手写 `env` 反而会**写错** ✗（勿"顺手修"✗）。<br>**已核实不影响探测链路** ✓：`buildProbeTask` 恒带 `ScheduleAgent` ✓ ⇒ 走 `occupySpecified` ✓（空间一致 ✓、`enabled` ✓、`tryOccupy` 有在线会话 ✓）；`env_name` 为空时 `EnvPausedUntil(ns,"")` 直接 `nil,nil` ✓（`presence/env.go:43` ✓）⇒ **不阻塞** ✓（`TaskSpec.Validate` 只要求标签 map 非空 ✓）。<br>**仍要知情的边界** ✗：该 agent **只能**被"钉 agent"的任务调度到 ✓；按环境选人的路径（`presence.Candidates(ns, env)` ✓）**选不到**它 ✓ —— 与"集群 agent 只由 `clusterproxy` 钉着用" ✓一致 ✓，但将来若想让普通任务也跑在它上面，得先定"集群 agent 的 `env` 语义" ✗（产品决策 ✓，不急 ✗）。 |
| **A29** | **`ResolveClusterID` 按"环境的那一条 k8s 设施记录"算集群身份** ✗ ⇒ **同一物理集群的多环境会在同一个 agent 上互相覆盖 `cluster_ref`** ✗ ⇒ 只有"最后安装的那个环境"能探测 ✓，其余环境仍判"没有绑定 agent" ✗ | **只读证据** ✓（2026-10-07 14:4x ✓）：dev/test/prod 各有一条 `kind=kubernetes` 设施 ✓，**地址完全相同** `https://127.0.0.1:6443` ✓（`8ce71986…`（dev ✓）/ `8560b78a…`（test ✓）/ `7997d360…`（prod ✓）），而**集群里只有一个 agent** ✓（`prod-cluster-agent` ✓ —— RBAC 是集群级固定名 ✓，多套 agent 会互相抢占 ✗，会话 5 已核实 ✓）。<br>**后果** ✗：A26 写入的 `cluster_ref` 只能取**一个**值 ✓ ⇒ 装 dev 时绑 `8ce71986` ✓、再装 prod 就改成 `7997d360` ✗ ⇒ dev 环境立刻变回"没有绑定 agent" ✓（`resolveAgentForCluster` 查不到 ✗）。会话 6 的端到端验收用的是 **prod** 环境 ✓ ⇒ 若最后一个装的是别的环境，验收仍**过不了** ✗。<br>**修法（择一 ✓，建议 ①）**：① **集群身份按物理集群归一** ✓ —— `resolveClusterIDViaFacility` 里对同一 `address`（规范化 ✓）的多条设施取**同一条**（如最早创建的那条 ✓）的 Id ✓ ⇒ 三个环境解析出**同一个** clusterID ✓ ⇒ 一个 agent 的标签对所有共用该集群的环境都成立 ✓✓（与 §9.4"每集群一个 agent"的拍板一致 ✓）；② 或在设施上引入显式 `cluster_uid` ✓（人工/登记时声明 ✓，最干净但要改登记流程 ✓）；③ 每环境各装一个 agent ✗（与"每集群一个"矛盾 ✗ + RBAC 抢占 ✗，不推荐 ✗）。<br>**🔧 实施修正（2026-10-07 ✓ —— 上面的"取最早创建的那条"实际**不可行** ✗，勿照旧文做 ✗）**：那条方案要在**租户上下文的服务调用里跨环境扫描设施** ✗（设施查询 API **必须**带 `environment_id` ✓；且 dev/test 的设施在 `default` ✓、prod 的在 `system` ✓ ⇒ 跨空间 × 跨环境 ✗）⇒ 会把"集群身份"绑到一次全平台扫描上 ✗（慢、越权、且不确定 ✗）。<br>**✅ 已按用户拍板方案 A 修复（= 归一为"按物理集群派生的身份" ✓）**：新增 `server/pkg/clusterproxy/identity.go` 的 **`ClusterIdentity(fac)`** ✓ —— 值 = `k8s:<规范化 host:port>` ✓（如 `k8s:127.0.0.1:6443` ✓），端点复用既有 `facility.EffectiveAPIEndpoint` ✓（优先 `address` ✓，否则 `host:port` ✓ ⇒ **同一集群的两种落库形态不会分裂身份** ✓）。归一规则（纯函数 `NormalizeClusterEndpoint` ✓，可单测 ✓）：去 `scheme://` ✓（`https://h:6443` ≡ `h:6443` ✓）、去 userinfo ✓（**别把地址里的凭证写进标签值** ✓）、去 path/query/fragment ✓、大小写与首尾空白归一 ✓。<br>**为什么这样归一是对的** ✓：同一物理集群在不同环境**必然指向同一接入地址** ✓（否则平台根本无从知道它们是同一集群 ✗）⇒ "地址相同 ⇒ 同一 clusterID" ✓ 与 §9.4 的原则一致 ✓，且**零登记改动** ✓（存量三环境无需补数据 ✓）、**纯函数可测** ✓（`identity_test.go` ✓ 表驱动 11 例 + 跨环境等价用例 ✓ + **变异验证** ✓：去掉 scheme 归一 ⇒ 用例红 ✓）。<br>**⚠️ 知情边界** ✗→✓：身份与**接入地址**绑定 ⇒ 设施地址变更后需**重绑** ✓（`BindAgentToCluster` 幂等覆盖 ✓，重装一次集群 agent 即生效 ✓）；在此之前探测回 `ErrUnverifiable` ✓ ⇒ 上层**保持现状** ✓（不误杀可用路由 ✓）。**更稳健的"地址无关身份" = 方案 ②（设施上显式 `cluster_uid` ✓）保留为后续硬化项** ✓ —— 当前身份与 `clusterID` 语义均已写入 `CLUSTER_AGENT_ARCHITECTURE.md` §9.2/§9.4 ✓（**已同步修订** ✗→✓）。<br>**顺带暴露的数据问题** ✗（未动 ✗）：同一物理集群仍有**三份**设施记录 ✓ ⇒ 是否收敛为一份（多环境共用 ✓）属**产品决策** ✓，与 A29 分开处置 ✓（身份已无须依赖它 ✓）。 |
| **A30** | **`deploy_unit` 的"预发槽探活"（`POST /deploy_unit/{id}/slot_probe`）仍走平台直连集群** ✗ ⇒ 与 S6 的目标（集群内动作只经 `clusterproxy` ✓）冲突 ✗ | **证据** ✓（2026-10-07 只读 ✓）：`server/mdeploy/deploy_unit/impl/slot_probe.go` ✓ 里 `k8sops.ResolveClient` ✓ + `ListPodsByDeployment` ✓ + Pod 代理探测 ✗ —— **完全没有**经过 `clusterproxy.Get()` ✓，也没有"集群内视角"这层 ✓ ⇒ 与 **A27**（`reconcile/slot_readiness.go` 自带第二份 `ProbeBackendTCP` ✗）**同类** ✓（都是"集群内动作的第二/第三个入口" ✗）。<br>**后果** ✗：它在平台侧**直连集群**执行 ✗ ⇒ 一旦平台与集群网络不通 / 平台凭据回收（S6 目标之一 ✓）就整体失效 ✗；且判定结论**不是**"集群内视角" ✓（与 A2/A13"谁在观测"的建模不一致 ✗）。<br>**修法** ✓：与 A27 一起并入 **S6** 收口 ✓ —— 改为 `clusterproxy.Get().Probe(...)` ✓（`slot_probe` 的语义是"控制面经集群打工作负载探测路径" ✓ ⇒ 正好是 `Target{Address,Protocol,Path}` ✓ 能表达的 ✓）；`k8sops.ResolveClient` 在这里的用法（读 Pod 名 ✗）应改为 `Observe` ✓（S6 的能力之一 ✓）。<br>**先记不做** ✓（本轮只在 S5 范围内收口 ✓；S6 一起做 ✓，**别**再新增第四处 ✗）。 |
| **A26-存量** | 已装好的集群 agent **不会自动获得** `cluster_ref` ✗（A26 的写入发生在**安装时** ✓） | **证据** ✓：上面只读查询里 `prod-cluster-agent` 的 `label={}` ✓（dev/test/prod 三套 agent 都是会话 5 装的 ✓，早于 A26 ✓）。<br>**生效办法（择一 ✓）**：① **重装一次**（`POST /system_component/shipdeck-agent/install` ✓，`namespace=system` ✓ + `environment_id=<该环境>` ✓ + 同参数 ✓）⇒ 登记阶段自动幂等写入 ✓（A23 已修 ⇒ **Pod 不会再无谓滚动** ✓，重装是安全的 ✓）；② 或做一次**一次性补标签** ✓（平台 API 改 agent 标签 ✓）。<br>**建议 ①** ✓（走平台既有路径 ✓，也是"安装即登记"的延续 ✓）。会话 6 端到端验收**前**先做这一步 ✓，否则仍会判"没有绑定 agent" ✓。<br>**✅ 已完成（2026-10-07 15:07 ✓，平台 API ✓，只读核对 ✓）**：<br>&nbsp;&nbsp;① **平台先重建再重启** ✓（存量二进制早于 A26/A29 ✗ ⇒ 直接用旧进程安装**不会**写标签 ✗；重建 `go build ./server` ✓ + 按 `HANDOVER.md` 的 `setsid` 守护方式重启 ✓ —— `ppid=1` ✓）。<br>&nbsp;&nbsp;② `POST /system_component/shipdeck-agent/install` ✓（`namespace=system` ✓ + `environment_id=bc37fdfb…(prod)` ✓ + 与上次完全相同的 params ✓）⇒ `registered=true` ✓、`register_message="设施已存在且由本组件管理：已同步地址与凭证；**已绑定集群 k8s:127.0.0.1:6443（label.cluster_ref ✓）**"` ✓✓（A26 的写入路径生效 ✓，且取的是 **A29 的派生身份** ✓）。<br>&nbsp;&nbsp;③ **只读核对** ✓：`GET /agent`（ns=system ✓）⇒ `prod-cluster-agent`（`da1a24bc…` ✓）`status=ONLINE` ✓ `label={"cluster_ref":"k8s:127.0.0.1:6443"}` ✓✓（此前 `label={}` ✓）。<br>&nbsp;&nbsp;④ **顺带验证 A23 的承诺** ✓：Pod 仍是 `shipdeck-agent-cd84d4cdd-fd96c`（created `05:25:18Z` ✓，即 13:25 那次 ✓）**未被重建** ✓、`deployment.generation=23 observed=23` ✓、`config-digest` 仍 `3f334594…` ✓、`exec … /healthz` = `{"status":"SERVING"}` ✓ ⇒ **"重装不再无谓滚动"实测成立** ✓（`deploy_ms=207` ✓ `ready_ms=19` ✓ `total_ms=353` ✓）。 |
