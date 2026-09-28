# 部署统计

> **状态：已落地（含 §6.2 原始记录清理与终态缓存失效）**；回滚切片的 intent / 状态族是前提。  
> **日期**：2026-09-15  
> **用户任务**：环境管理员评估「这个环境用得怎么样」；空间管理员评估「这个空间哪些应用在折腾部署」。  
> **用户模型**：不发明新对象。统计是环境 / 空间上的**观察面**，主语仍是环境、空间、应用、部署单元、部署记录。  
> **事实与公式权威**：[DEPLOY_UNIT_ROLLBACK.md](./DEPLOY_UNIT_ROLLBACK.md) §7（`deploy_intent` / 两族状态 / `replaced_*` 已落地）。  
> **交叉**：[DEPLOY_DAY2_CONCEPTS.md](./DEPLOY_DAY2_CONCEPTS.md)、[DEPLOY_UNIT_MAINTENANCE.md](./DEPLOY_UNIT_MAINTENANCE.md)、[mdeploy/DESIGN.md](../server/mdeploy/DESIGN.md)、空间策略 Hub [SPACE_DELIVERY_SETTINGS.md](../server/mdeploy/SPACE_DELIVERY_SETTINGS.md)。

---

## 0. 一句话

**部署统计** = 用已经落库的部署记录 + 单元库存，按日预聚合，给两个管理员各一张观察 Tab。  
**不是** 值班健康台，**不是** DORA 品牌页，**不是** 平台总仪表盘，**不是** 可观测 / SLO。

人说的永远是：

```text
环境管理员：这个环境忙不忙、稳不稳、哪个空间用得多 / 用得少
空间管理员：这个空间（项目）哪些应用在高频部署、哪些在回滚
```

窗口默认 **近 7 / 30 / 90 天**；图的粒度永远是 **天**。周 / 月只是读时把日表再加总，不另存一张表。

---

## 0.1 硬边界（先读）

| 人想做 | 走哪 | 不走哪 |
|--------|------|--------|
| 看本环境部署是否异常、谁占用这个环境 | 环境详情 `?tab=deploy-stats` | 基础信息里塞一张图；环境列表当仪表盘 |
| 按空间对比本环境用量（找空间管理员谈话） | **同一 Tab** 的空间排行 | 平台总榜；为排行再拆 `?tab=spaces` |
| 看本空间部署质量、应用排行 | 空间详情 `?tab=deploy-stats` | 交付配置 Hub（那是**策略**）；应用新 Tab |
| 看某一个单元的历史 | 单元 `?tab=deploys` | 统计 Tab 复制部署记录表 |
| 看入口 5xx / CPU | 网关指标 / 集群（深链） | 统计里嵌 TSDB |
| 只恢复切流算不算回滚 | **不算**（回滚文档已冻） | 用 TrafficOp 充次数 |

**主入口只有两个**，和两个管理员一一对应。禁止第三套「统计中心」菜单。

**导航取舍：要不要在「项目管理」侧栏再加「部署统计」？**

本产品里 **项目 = 空间**。空间详情 `?tab=deploy-stats` **已经是**项目维度的部署分析，不是缺一层数据。

| 设想 | 是否做 | 原因 |
|------|--------|------|
| 侧栏新菜单「部署统计」，打开当前空间同一套面板 | **不做** | 与详情 Tab **同主语、同 API、同任务**；只是第二扇门。侧栏还要绑「当前空间」，和进详情再点 Tab 等价，反而双入口漂移 |
| 侧栏「部署统计」= 跨空间 / 全站项目对比大盘 | **禁止** | 违反「主入口只有两个」；那是平台总仪表盘，属非目标 |
| 侧栏「项目分析」Hub，下面挂部署 / 质量 / … 各种报表 | **现在不做** | 目前空间观察面只有部署统计这一份；为一个报表造「分析中心」是空壳 Hub。等 ≥2 个**同层观察任务**再议 Hub，且仍应落在**某一空间上下文**，不是无空间选择器的报表站 |
| 空间列表 / 详情摘要芯片「近 7 天部署 N · 去统计」 | **允许** | 摘要 + 跳转到已有 Tab（交付卡上已定过同类做法），提高发现性，不复制面板 |

发现性不足时：**加深链与摘要**，不新开菜单复制入口。

**反问：「部署统计不也是多项目横向吗？为啥不能独立成页？」**

先拆开两张脸——产品里叫同一个 Tab 名，**对比主语完全不同**：

| 入口 | 对比的是谁 | 是不是「多项目横向」 | 为何挂在资源详情 Tab |
|------|------------|----------------------|----------------------|
| **环境** `?tab=deploy-stats` | 该环境下的**多个空间** | **是**（有环境边界的横向） | 主语是**这台共享环境忙不忙、谁占用**；找空间谈话。挂在**资产中心 → 环境详情**，不是项目管理 |
| **空间** `?tab=deploy-stats` | 该空间内的**多个应用** | **不是** | 主语是**本租户哪些应用在折腾**；看不到别的空间。挂在空间详情 |

所以：

1. **真·跨项目部署对比** —— 已经有主入口，在**环境详情**，没塞进「某一个项目里面」。这和预算不同：预算的「分配/多项目对比」没有「共享环境」这种天然锚点，才上浮到平台治理面。  
2. **项目管理里再独立一页「部署统计」** —— 若仍绑当前空间，= 空间 Tab 换皮；若做成无锚点的多项目部署榜，= 禁止的全站大盘（丢掉环境上下文，排行不可解释：生产忙和测试忙不是一句话）。  
3. **「独立页」≠「独立菜单」**：复杂表单才拆独立路由；部署统计是资源上的观察面，用 `?tab=` 锚定即可。不需要 `/stats/deploy` 第三套站点。

**拆 Tab 判定（过了才拆）**

| 入口 | 独立用户任务？ | 密度？ | 结论 |
|------|----------------|--------|------|
| 环境 `deploy-stats` | 是：评估环境使用，不是配设施 / 模版 / 制品 | Overview + 用量 + 空间排行 + 日趋势 | **拆**。现网 7 个 Tab 都是身份/库存/配置，塞进 `basic` 会把观察面压扁 |
| 空间 `deploy-stats` | 是：评估运行中的部署，不是配 CI/CD 策略 | Overview + 应用排行 + 日趋势 | **拆**。与 `delivery` 是第二套完全不同的任务（策略 vs 运行评估），符合空间交付 IA「此时才考虑拆 Tab」 |
| 应用 / 单元再拆统计 Tab | 否：空间排行已下钻到应用；单元已有部署记录 | 空壳 | **禁止** |

---

## 1. 归属（先 IA）

| 概念 | 层 | 谁看 | 谁只读 | 主入口 | 禁止 |
|------|----|------|--------|--------|------|
| 本环境活动 + 占用 + 空间对比 | **环境** | 环境管理员（`cmdb.env:manage`，典型 `platform_ops`） | `cmdb.env:read` 只看环境合计与自身空间行，**不看**其他空间排行明细 | 环境详情 `?tab=deploy-stats` | 把别的空间应用清单做成必须进该空间才能看的墙（排行就在环境页） |
| 本空间活动 + 应用对比 | **空间** | 空间管理员 / 有 `mdeploy.deploy:read` 的成员 | 只本空间；可用 `environment_id` 过滤「我在某环境的表现」 | 空间详情 `?tab=deploy-stats` | 塞进 `delivery`；看见其他空间的排行 |
| 指标公式 / 状态族 | **平台** | — | 全员同一套公式 | 回滚文档 §7 + 本页 catalog | 环境或空间自定义成功率算法 |
| 窗口 / 排序枚举 | **平台 catalog** | — | 前端不下拉写死 | `GET .../deploy_stats/catalog` | 前端 `WINDOWS = [7,30,90]` |
| 单次部署审计 / 回滚选版 | **部署单元** | 有 deploy 读/回滚权 | — | 单元部署记录 / 回滚页 | 统计 API 返回 `spec_snapshot` |

**权限（不新造权限码）**

| API | 权限 | 数据范围 |
|-----|------|----------|
| 环境合计、日趋势、占用 | `cmdb.env:read` | 该 `environment_id` |
| 环境内空间排行（含应用下钻） | `cmdb.env:manage` | 该环境全部空间，**不要求**是那些空间的成员 |
| 空间合计、日趋势、应用排行 | `mdeploy.deploy:read` | 调用者当前空间；可选再滤一个环境 |

环境管理员要「针对性找空间管理员」，排行必须在环境页自洽：点开一行能看到该空间在**本环境**的应用 Top，不必有该空间成员资格。链到空间详情只是锦上添花（有权才露出）。

空间成员打开环境详情：可以看到环境合计（共享生产忙不忙），看不到其他租户排行。

---

## 2. 两个视角（界面）

产品名就叫 **部署统计**。Tab key 一律 `deploy-stats`，`?tab=` 锚定。布局走 `detail-tab-overview`：OverviewShell → 指标格 → `detail-block`。禁止 Tab 内再套 `page-panel`。禁止 Modal 做筛选主路径（窗口是顶栏 Select）。

窗口 catalog：`1d`（当天，热路径） / `7d` / `30d` / `90d`。默认 `30d`。禁止开放「任意十年」无 grain 的查询。

### 2.1 环境管理员 · 环境详情

```
环境详情 ?tab=deploy-stats
├─ Overview：本期部署 / 成功率 / 回滚率 / 状态（含变更失败率与进行中）
├─ 环境占用（活库存，不是历史）
│    使用中的空间数 · 应用 · 服务 · 单元数 · 不健康单元 · 闲置单元（超过 N 天无成功部署）
├─ 空间排行（env:manage）
│    勾选列 | 空间 | 本期部署 | 成功率 | 回滚次数 | 回滚率 | 最近部署
│    展开：该空间在本环境的应用 Top（同一套指标）
└─ 日趋势（单独一行；排行勾选 ≤N → 下方叠部署次数）
```

**占用**回答「这个环境被谁占着、空不空」；**排行**回答「找谁谈话」；**点选叠线**回答「这几个空间谁在冲量」。  
闲置阈值 catalog 默认 14 天，只读展示，本切片不做环境级开关。  
窗口内 0 次部署的占用空间 / 应用仍进排行（次数为 0、带单元数与最近部署），避免「占着环境却看不见」。`env:read` 的「本空间在此环境」同样从占用补行，不依赖本期有活动。

排序默认「本期部署」降序；可切「回滚率 / 失败次数 / 单元数 / 最近最久未部署」。枚举走 catalog。

**对比趋势（加强，仍在同一 Tab）**

| 规则 | 定法 |
|------|------|
| 上限 | catalog `compare_trend_limit`，默认 **5**；第 6 个勾选 disabled + 原因「最多对比 5 条」 |
| 指标 | 只叠 **本期部署次数**（`forward_terminal`）；失败/回滚继续看默认合计图或排行数字 |
| 入口 | 排行表勾选；URL `?compare=key1,key2` 可恢复；清空勾选回到默认三线 |
| 同层 | 环境只比空间；空间只比应用；**禁止**同图混应用与服务（见 §2.2.1） |
| 禁止 | 默认给每个空间/应用各画一张图；再拆 `?tab=compare`；平台总对比大盘 |

### 2.2 空间管理员 · 空间详情

```
空间详情 ?tab=deploy-stats
├─ Overview：同口径四格（变更失败率在状态格；范围=本空间；可再滤一个环境）
├─ 应用排行
│    勾选列 | 应用 | 服务数 | 本期部署 | 失败 | 回滚 | 回滚率 | 最近部署
│    展开：服务行（禁止再拆应用统计 Tab）
└─ 日趋势（单独一行；勾选应用 ≤N → 下方叠部署次数）
```

过滤器：全部环境 / 某一个可见环境。这是空间管理员看「我在生产 vs 测试」的同一张表，不是第二个入口。

交付 Tab **保持**策略 Hub，统计 **不** 在交付卡上复制图表。最多一颗芯片「最近 7 天部署 N · 去统计」（摘要 + 跳转，落到 `?tab=deploy-stats&window=7d`）。

#### 2.2.1 空间里「对比」的主语：应用，不是服务

**问题**：行业里 CD 事实多在 **服务**（Harness 按 service×env 计次；Backstage DORA 插件也常挂在 service 实体上），但空间管理员打开 Tab 时的谈话单位是 **应用 / 业务线**。两边都有真实需求，不能糊成「应用和服务一起勾选叠线」。

| 需求 | 谁有 | 主语 | 本产品怎么答 |
|------|------|------|----------------|
| 这个空间哪些应用在折腾 | 空间管理员（本 Tab 主任务） | **应用** | 应用排行勾选 ≤N → 日趋势叠部署次数 |
| 某个应用里哪个服务在冲量 | 应用负责人 / 同一次排行下钻 | **服务** | **展开行**看服务数字；**不**进空间级对比勾选 |
| 跨应用把服务拉齐比 | 平台总盘 / 专项排查 | 服务 | **不做**（基数爆炸、权责不对齐、易变成第二仪表盘） |

**定法（冻结）**

1. **空间 `deploy-stats` 的对比主语 = 应用**。与文档开篇用户任务一致：「哪些应用在折腾部署」。
2. **服务是下钻，不是第二套对比轴**。展开行展示服务本期部署 / 失败 / 回滚等；禁止在展开行再加「对比勾选」叠进同一张日趋势（否则应用线与服务线混图，用户分不清层级）。
3. **一张图只叠同层 key**：环境 Tab 只叠空间；空间 Tab 只叠应用。禁止 `compare=` 里混 `space_id` / `app_id` / `service_id`。
4. **服务级趋势若将来要做**：只允许挂在「单一应用上下文」（例如以后应用详情观察面或排行展开后的**内嵌迷你趋势**），且与空间级勾选互斥、另开参数；**本切片不实现、不预留双模 Toggle**。
5. **为何不默认比服务**：部署原子虽是服务/单元，但空间管理员要找的是应用负责人；服务对比适合 SRE 深潜，不是空间首页。应用聚合会掩盖「一个服务拖垮整应用」——这正是展开行存在的理由，用数字而不是第二套勾选解决。

**非目标**：空间 Tab 上「应用 / 服务」对比粒度切换；跨应用服务 Top 榜；为服务对比再拆 `?tab=`。

### 2.3 异常（克制，规则不是模型）

状态列只做三档，避免值班台幻觉：

| 档 | 条件（窗口内） |
|----|----------------|
| 异常 | 失败次数 ≥ 3 且失败率 > max(10%, 2× 前一等长基线)；或回滚成功 ≥ 2 且回滚率 > 15% |
| 忙碌 | 部署次数明显高于基线但未达异常（只环境合计用，排行不标） |
| 平稳 | 其余 |

基线 = 窗口起点再往前一段、同长度的日表求和（90d 窗口的基线是再往前 90d）。算不出基线时只用绝对阈值。  
**禁止** 异常检测服务、时序预测、给单元打 SLO 红灯。

---

## 3. 指标（沿用回滚 §7，不另发明）

按 `finished_at` 计；进行中不进成功率分母。会话切流、发版单「只恢复切流」**不进**回滚次数。

| 指标 | 公式 | 产品上怎么说 |
|------|------|----------------|
| 部署次数 | 升级族终态 | 本期部署 |
| 成功率 | `success` / (`success`∪`failed`) | 成功率（取消不计分母） |
| 失败次数 / 失败率 | `failed` / 同上 | 失败 |
| 取消次数 | `cancelled` | 次要，Overview 不占主格 |
| 回滚次数 | 回滚族终态 | 回滚次数 |
| 回滚成功率 | `rollback_success` / (`rollback_success`∪`rollback_failed`) | 排行不默认展示 |
| 回滚率 | `rollback_success` / `success` | 回滚率 |
| 变更失败率 | 被 `rollback_success.replaced_*` 指向的**升级** `success` / 全部升级 `success` | Overview **状态格**附注（有分母才显示数字，否则 `-`）；**连滚两次不计入** |
| 进行中 | 升级族 `pending\|running\|paused` + 回滚族对应进行中 | 只当天热数据；历史日表不存 |

**前提**：回滚切片已把 `deploy_intent`、两族 status、`replaced_service_deploy_id` 写对。否则成功率掺假，本页不开工。

---

## 4. 数据：冷热分层（性能从这里来）

部署事件量远小于指标采样（一个中型平台一天几百～几千次部署，不是每秒百万点）。行业里 Prometheus 要降采样，是因为基数爆炸；GitLab / Harness / DORA 看板的部署频率几乎都是 **事件表或日聚合 + 7/30/90 窗口**，没有「再滚一张月表」的必要。

本产品只持久化 **日** 这一档预聚合。理由见 §6。

```text
写路径（每次部署终态，批量）
  ServiceDeploy 终态
    → 已补齐的维度列（禁止查询时 JOIN 单元）
    → 回写 DeployUnit.last_deploy_*（同事务或同批 UPDATE … CASE）
    → 不写日表（今天未封账）

读路径
  已结束的天  →  日事实表 SUM / GROUP BY     （冷，几乎不可变）
  今天        →  部署记录 GROUP BY            （热，有缓存）
  占用「现在」 →  单元表 COUNT GROUP BY         （热，表小，有缓存）
  占用趋势     →  日占用快照                     （冷，每天一次 COUNT）
```

### 4.1 补字段（查询不再回表）

现网 `ServiceDeploy` 只有 `namespace` + `deploy_unit_id`。按环境 / 应用聚合会被迫 JOIN `mdeploy_deploy_units` 或 N+1，这是 IO 爆炸的根。

**创建部署记录时从单元拷一份（只写一次）**：

| 列 | 来源 | 索引 |
|----|------|------|
| `environment_id` | 单元 | `(environment_id, finished_at)` |
| `app_id` / `service_id` | 单元 | `(namespace, app_id, finished_at)` |
| `env_name` | 单元 | 展示冗余，不必单独高基数索引 |
| `platform` / `kind` / `release_shape` | 单元 | 本切片 UI 不用，列先落下供以后筛 |
| `finished_at` | 已有 | 组合索引左前缀必须带它 |

回滚文档已点名的索引一并做：`(namespace, deploy_intent, status, finished_at)`、`replaced_service_deploy_id`、`(environment_id, finished_at)`。  
再加排行用：`(environment_id, namespace, finished_at)`。

**单元上补「最近一次终态」**（闲置 / 占用用，避免对每个单元找 max(finished_at)）：

| 列 | 何时写 |
|----|--------|
| `last_deploy_finished_at` | 任意终态 |
| `last_deploy_intent` / `last_deploy_status` | 同上 |
| `last_success_finished_at` | 仅 `success` \| `rollback_success`（闲置用成功口径） |

索引：`(environment_id, last_success_finished_at)`。

拷贝与回写纪律：**按 DeployUnitId IN (…) 一次查出单元，内存拼好再批量 INSERT/UPDATE**。禁止 `for unit { Find; Create }`。会话里一次多服务发布必须走这条。

历史行：启动时 `UPDATE … JOIN deploy_units` 按 Id 批次回填（**禁止**多表 `UPDATE … LIMIT`，MySQL 会直接报错导致回填空跑）；补齐后重封近窗日表。

### 4.2 日事实表（冷数据唯一真相）

表 `mdeploy_deploy_stat_daily`。

**粒度（一行）**：`(stat_date, environment_id, namespace, app_id, service_id)`。  
只在该天、该四元组**有终态部署**时插行（稀疏）。环境合计 / 空间排行 / 应用排行都是读时 `GROUP BY` 收一档，**不要**为每个视角各写一张表。

| 列 | 含义 |
|----|------|
| `stat_date` | 平台时区的日历日（见 §4.4），不是 UTC 随便截断 |
| `forward_terminal` / `success` / `failed` / `cancelled` | 升级族 |
| `rollback_terminal` / `rollback_success` / `rollback_failed` / `rollback_cancelled` | 回滚族 |
| `change_fail` | 当天 `rollback_success` 且 `replaced_*` 指向升级 `success` 的次数 |

主键即粒度四元组 + `stat_date`。  
索引：`(environment_id, stat_date)`、`(namespace, stat_date)`、`(namespace, environment_id, stat_date)`。

**日表不写今天。** 封账日 = 昨天及更早。避免半日行和热路径抢同一行。

占用另表 `mdeploy_env_occupancy_daily`：`(stat_date, environment_id, namespace)` → `unit_count, service_count, app_count, unhealthy_count, idle_count`。每天封账时对单元表一次 `GROUP BY`，不是扫部署记录。

### 4.3 封账任务

`mcron` + 分布式锁（与 crontab purge 同模式）。

| 节拍 | 做什么 |
|------|--------|
| 每天 00:25（统计时区） | 重算 **昨天** 全日（部署事实 + 占用快照） |
| 01:30、06:10 | 再算昨天（晚到的 `finished_at`） |
| 手动 / 启动 | 按日区间 `INSERT … SELECT … GROUP BY` 回填；一次一天或一小段日期，禁止把全表载入 Go |

封账 SQL 形态（示意，禁止在应用层按行累加）：

```sql
INSERT INTO mdeploy_deploy_stat_daily (…, success, failed, …)
SELECT DATE(CONVERT_TZ(finished_at, 'UTC', :tz)), environment_id, namespace, app_id, service_id,
       SUM(…), SUM(…)
FROM mdeploy_service_deploys
WHERE finished_at >= :day_start AND finished_at < :day_end
  AND status IN (终态集合)
GROUP BY 1,2,3,4,5
ON DUPLICATE KEY UPDATE success=VALUES(success), …;
```

变更失败率依赖 `replaced_service_deploy_id`：用 `JOIN` 一次把「被撤的那条是不是升级 success」算进 `change_fail`，不要先查出回滚列表再循环查被撤记录。

### 4.4 时区

配置项 `deploy_stats.timezone`，默认 `Asia/Shanghai`。`stat_date`、窗口「今天」都按此时区。  
catalog / 文档写死，禁止按用户浏览器时区各算各的（排行对不齐）。

### 4.5 读时合并

```text
window = [from, to]
cold = SUM(daily WHERE stat_date >= from AND stat_date <= min(to, yesterday))
hot  = 若 to ≥ 今天：对 service_deploys 当天区间 GROUP BY（只选维度列+status，禁止 SELECT *）
占用现在 = units GROUP BY namespace WHERE environment_id=…
返回 cold+hot；日趋势 = 冷日行 + 今天一个点（热）
```

环境排行、空间应用排行：**一条** GROUP BY 返回整页，服务端排序 + limit（默认 50，catalog 上限 100）。禁止先 List 空间再循环查。

---

## 5. 缓存（热数据不要每次打库）

| 键语义 | TTL | 为什么 |
|--------|-----|--------|
| 环境 / 空间「今天」合计与排行 | **3 分钟** | 当天实时性到分钟级足够；打开 Tab 的人会连点刷新 |
| 仅含已封账日的窗口（7/30/90d 且不含今天，或冷段） | **30 分钟** | 日表封账后不变 |
| 环境占用「现在」 | **3 分钟** | 与热合计同寿命 |
| 日趋势整段 | 冷段 30 分钟；含今天则 3 分钟 | 拆键，避免今天把历史也变成 3 分钟 |

实现：Redis JSON + **singleflight**（authz 已有同款）。Key 不含用户，只含 `env|ns + window + grain + 是否含排行`。  
`env:manage` 与 `env:read` 的 payload 不同（有无他空间行），key 要带 `view=admin|self`。

终态事件会删今天那把 key（部署记录进入终态时 `Invalidate`）；没有 Redis 则仍靠 3 分钟 TTL。  
**禁止** 每个打开的 Tab 对日表做无缓存 SUM。

---

## 6. 清理：只要天，不要周/月表

### 6.1 行业怎么处理「大量」——以及我们算不算大量

| 业态 | 为什么降采样 | 常见落点 |
|------|----------------|----------|
| 指标（Prometheus / CloudWatch） | 每秒×高基数，不降必爆 | 15d 原始 → 5m/1h → 更久只留 1d |
| 日志 / Trace | 体积极大 | 热 7–30d，冷对象存储 |
| CD 部署事件（GitLab Value Stream、Harness、DORA 报告） | 事件本身不多 | **7/30/90 天窗口直接算**；要更长趋势就 **按日立方** |
| 广告 / IoT 事实表 | 日行上亿 | 才会再物化周/月 |

部署记录的体积炸弹是 **`spec_snapshot` / `config_snapshot` JSON**，不是「次数」列。日事实表即使 10k 服务×50 环境全稀疏写入，一年也只是千万行量级的窄行，对 MySQL 统计查询是小菜。  
**周表、月表省下的存储可以忽略，却要处理周起始、跨月残周、公式变更回填。** 产品上「看这个月」仍然要日趋势图，读时 `GROUP BY year_week / month` 加总 30 行即可。

**拍板建议：不持久化周/月聚合。** API 若以后要 `grain=week|month`，对日表 GROUP，不新建表。

### 6.2 三套寿命（不要混成一个 TTL）

| 数据 | 默认保留 | 到期 |
|------|----------|------|
| 日事实 + 日占用 | **25 个月**（覆盖两个同比） | `DELETE WHERE stat_date < 截止`，按月分批 |
| 部署记录行（审计 / 回滚） | 与统计脱钩 | 见下 |
| 热缓存 | 3 / 30 分钟 | TTL |

**部署记录不要为了统计去全删。** 回滚选版需要本单元历史上的 `success` / `rollback_success` 快照。统计封账之后，读路径已经不再扫这些行。

建议（可分步，本切片至少把策略写进配置，不必第一周就删）：

| 行类 | 建议 | 落地 |
|------|------|------|
| `success` / `rollback_success` | **按单元保留最近 N 条成功**（默认 30）+ 时间下限 90 天，取较宽；再老的成功行只清 JSON、留维度列 | 窗口函数一次标 victim id，再 `IN (...)` 清 snapshot；**不删行** |
| `failed` / `cancelled` / 回滚失败与取消 | **90 天**后先 `UPDATE` 把 snapshot JSON 置空，再删行 | `retention_failed_delete=true`（默认）；`LIMIT` 分批 |
| 进行中卡住 | 不归统计清理；走已有超时/取消 | — |

清理 SQL 必须 `WHERE finished_at < ? LIMIT ?` 循环，或按 id 区间；**禁止** 无 LIMIT 的全表 DELETE。成功行「每单元留 N 条」用窗口函数一次标出 victim id 再 `IN (...)` 删 JSON，禁止对每个单元一条查询。

统计日表 25 个月以外直接删，不必滚周再删——日表已经够瘦。

### 6.3 配置

`deploy_stats.retention_daily_months=25`  
`deploy_stats.hot_ttl_seconds=180`  
`deploy_stats.cold_ttl_seconds=1800`  
`deploy_stats.idle_after_days=14`  

原始部署记录的保留与 JSON 剥离放 `service_deploy.retention_*`，和统计配置分开，避免有人把「统计保留 25 个月」理解成「原始行也留 25 个月还带双份 JSON」。

```text
service_deploy.retention_failed_days=90
service_deploy.retention_failed_delete=true
service_deploy.retention_success_keep=30
service_deploy.retention_success_min_days=90
service_deploy.retention_batch_size=500
service_deploy.retention_cron="0 20 4 * * *"
```

`retention_failed_days=0` 或 `retention_success_keep=0` 可关掉对应阶段；cron 置空则不注册定时任务。

---

## 7. API

包：`server/mdeploy/deploy_stats`。只读。窗口、排序、闲置天数、异常阈值走 catalog。

```text
GET /api/devops-server/v1/deploy_stats/catalog
    → 含 compare_trend_limit（默认 5）

GET /api/devops-server/v1/deploy_stats/environments/{id}
    ?window=30d
    → 合计、日趋势、占用现在、异常档、本空间行（若非 manage）

GET /api/devops-server/v1/deploy_stats/environments/{id}/spaces
    ?window=30d&sort=deploys   // 需 env:manage
    → 空间排行；每行可带 apps[]（默认 Top）

GET /api/devops-server/v1/deploy_stats/environments/{id}/compare_trend
    ?window=30d&keys=ns1,ns2   // 需 env:manage；keys=namespace，上限 catalog
    → series[]：各空间按日 forward_terminal（冷热同主趋势）

GET /api/devops-server/v1/deploy_stats/space
    ?window=30d&environment_id=   // namespace 取当前空间
    → 合计、日趋势、应用排行（可带 services[]）

GET /api/devops-server/v1/deploy_stats/space/compare_trend
    ?window=30d&environment_id=&keys=app1,app2
    → series[]：各应用按日 forward_terminal；只读本空间
```

响应只含计数与比率，**禁止** 带 snapshot、日志、实例列表。下钻到某次部署用已有 `GET /service_deploy`（权限仍是空间 deploy:read）。

前端禁止自己对部署列表做 reduce 当统计。

---

## 8. 性能纪律（实现时对照）

1. **补列 + 组合索引** 先于任何报表 SQL。  
2. **所有聚合在 SQL**（`GROUP BY` / `SUM` / 窗口函数）；Go 只做冷热相加和比率。  
3. **批量**：单元拷贝、`last_deploy_*` 回写、封账、清理、回填，全部 `IN` / `JOIN` / `INSERT SELECT`。出现 `for` 里打 DB = 不合格。  
4. **禁止** `SELECT *`、禁止为了统计加载 JSON 列。  
5. **热冷分开缓存**；历史窗口不得每次扫 `service_deploys`。  
6. **排行一条 SQL**；应用 Top 用子查询或同一天表二次 GROUP 后在 SQL 里 `ROW_NUMBER` 截断，或一次性取出后在内存按空间切 Top——行数已是「有活动的四元组」，不是全量单元。  
7. 列表页「最近发布」继续走现有批量水合，不改成打统计 API。

---

## 9. 非目标

- 默认给每个空间 / 应用各画一张趋势小图（应用点选叠线即可）  
- 平台总仪表盘 / 全环境一张榜  
- 项目管理侧栏再挂「部署统计 / 项目分析」菜单（与空间详情 Tab 同任务；见 §0.1 导航取舍）  
- 应用详情、单元详情再加统计 Tab  
- 把统计塞进交付 Hub 当第三套策略  
- DORA 四项齐（变更前置时间、MTTR 本页不算；缺流水线/事故时钟）  
- 自建 TSDB、QPS、CPU、SLO 自动回滚  
- 持久化周立方、月立方  
- 空间自定义成功率公式、环境级闲置阈值表单（本切片）  
- 用统计结果拦发版  
- 把占用理解成集群容量规划（那是设施/资源，最多以后深链）

---

## 10. 落地顺序

1. **本文 + 回滚 §7 字段已在库中**（intent / 两族 status / `replaced_*`）。缺这个不开统计。  
2. ServiceDeploy 维度列 + 单元 `last_deploy_*`；写路径批量拷贝；历史 JOIN 回填。  
3. 日事实 / 日占用表 + 封账 cron + 按日回填。  
4. 读 API + Redis/singleflight + catalog。  
5. 环境 Tab（合计 / 占用 / 趋势）；`env:manage` 再露空间排行。  
6. 空间 Tab（合计 / 应用排行 / 趋势 / 环境过滤）。  
7. 日表 25 个月删除 cron；部署记录 JSON/行清理按 §6.2 配置落地（可与 5–6 并行，但不要挡 UI）。**已落地**：失败 90 天清 JSON 后删行；成功按单元留最近 30 条且不少于 90 天，更早的只剥 snapshot。  

验收：demo 环境打开统计 Tab，30 天趋势来自日表（日志里不出现对 `service_deploys` 的跨天全扫）；当天数字 3 分钟内变化；环境排行一次请求返回。不新造发版矩阵。

---

## 11. 请拍板

| # | 问题 | 建议 | 备选 |
|---|------|------|------|
| T1 | 入口是不是就环境 Tab + 空间 Tab | **是**。不设平台统计菜单 | 环境做成独立页（观察面不是复杂表单，不必） |
| T2 | 环境上的空间排行要不要 `env:manage` | **要**。`env:read` 只看合计 + 自己的空间 | 全部 `env:read` 可见他空间（多租户不友好） |
| T3 | 预聚合是否只留日 | **是**。周/月读时加总 | 再物化月表（存储收益可忽略，运维成本高） |
| T4 | 日表保留 | **25 个月** | 13 个月（少一个同比） |
| T5 | 原始部署记录 | **与统计脱钩**；失败行 90 天清 JSON/行；成功行按单元留 N 条供回滚 | 统计一封账就删原始行（回滚选版会瞎） |
| T6 | 当天实时性 | **缓存 3 分钟** | 终态立即精确（要写失效；可做但不作为门槛） |

未勾选前：**不规划 Sprint、不改 UI。**

**落地记录（2026-09-15）**：T1–T6 按建议项实现：环境/空间 Tab、排行 `env:manage`、只留日表、日表 25 个月、原始行与统计脱钩（§6.2 cron）、当天缓存 3 分钟且终态 `Invalidate`。  
排行请求以后端 403 为准（不拿前端 `hasPerm` 在 authz 未就绪时清空）；占用-only 空间/应用/服务并入排行；应用排行含「最近部署」。

**加强（2026-09-16）**：Overview 露出变更失败率；排行勾选 ≤`compare_trend_limit` 叠部署次数趋势（环境比空间 / 空间比应用）；排行与日趋势各占一行（不并排挤列）；不拆 Tab、不默认多图。  
**灌数修复（2026-09-16）**：维度回填改为「先 Pluck id 再 `UPDATE … IN (?)`」（修 MySQL 多表 UPDATE+LIMIT 非法）；启动必跑回填并重封近 90 天；封账 SQL 对空维度 `COALESCE` 单元列。
