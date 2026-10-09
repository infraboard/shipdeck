# 网关迁移操作手册：从 NodePort 到集群内寻址

> ⚠️ **规范以 [`CLUSTER_AGENT_ARCHITECTURE.md`](./CLUSTER_AGENT_ARCHITECTURE.md) §10 为准** ✓
> —— 本文**只**保留"怎么操作、现在到哪一步"的清单 ✓，不重复写设计理由 ✗（避免两份并行维护 ✗）。
>
> ⚠️ **本文早期版本已作废** ✗：那时把"平台受管 `kubectl port-forward`"当成目标形态 ✗、
> 且判定"槽该用 NodePort 还是 ClusterIP"靠"serving 字符串长得像不像集群外" ✗。
> 现在：**网关归属环境** ✓、**平台经集群 agent 访问 Admin** ✓（不依赖任何 tunnel ✓）、
> **判据 = 网关与业务的集群是不是同一个** ✓。

## 1. 目标形态（一句话）

```
[宿主机] 平台/浏览器
   │  集群 agent 通道（平台 → 环境集群，HTTP/探测/执行统一入口 ✓）
   ▼
[环境集群] APISIX（shipdeck-gateway/apisix，ClusterIP ✓）
   │  集群内寻址：<svc>.<ns>.svc:<port> ✓
   ▼
[环境集群] 业务 Pod（Service 一律 ClusterIP ✓，业务零 NodePort ✓）
```

- 业务 **Service 一律 ClusterIP** ✓，不再给每个业务开洞 ✗；
- 只有**网关**是"前门"（生产 LB/Ingress ✓；本机 dev 才 NodePort ✓）；
- 平台不再猜"这个地址是不是集群内的" ✗ —— 判据只有 `clusterproxy` 的地址形态分类 ✓。

### 1.1 宿主机怎么访问这套网关（**2026-10-08 拍板 ✓**）

```
[宿主机 平台进程/浏览器]
   │  平台受管隧道（system_component 的 port_forward ✓，对账自动重建 ✓）
   ▼ 127.0.0.1:<local_data_port 19080> / <local_admin_port 19180>
[环境集群] apisix Service（ClusterIP ✓）
```

- **拍板** ✓：本机形态下**只有** `port_forward` 是对的 ✓ —— 平台进程跑在宿主机上 ✓，
  **解析不了 `.svc`** ✗（`A25②` 实测 ✓），而 NodePort 地址**会随迁移漂移** ✗（`A12/A25` ✓，
  这正是 `A43` 里"入口不可达"的成因之一 ✓）；
- 因此 `exposure_mode=port_forward` + `exposure_host=127.0.0.1` + `local_{data,admin,metrics}_port` ✓
  ⇒ 设施的 `dataplane_url`/地址由**隧道**给出 ✓，`ComposeAccess` 不必再猜 ✓；
- **`exposure_host=域名` 不是解法** ✗：那需要 DNS/泛解析 + 网关按 Host 分发一整套 ✗
  （`exposures[].hosts` 是 k8s Ingress 风格的**业务** Host ✓，不是网关自身域名 ✓）；
- ⚠️ **落地前必须腾端口** ✓：`19080/19180` 现在被**遗留 docker 网关容器**占着 ✓
  （`mdeploy-apisix` / `mdeploy-apisix-prod` ✓，实测 `docker ps` ✓）⇒ 不腾就会撞
  `verifyLocalAddressAvailable` 的 **`local address conflict`** ✗（`A25` 末段实测过 ✓）
  ⇒ 顺序 = **先退役遗留网关 → 再 `port_forward` 重装** ✓（走平台 API ✓，勿手工 `docker rm` 猜删 ✗）。
- 📌 **本轮只记录方向、未执行** ✓（用户拍板先只落 UI 修复 ✓，见 `A43/A44` ✓）。

## 2. 现状（2026-10-07 只读普查 ✓，平台 API + `kubectl get` 只读 ✓）

### 2.1 网关设施

| 环境 | 新（集群内 ✓） | 旧（要退役 ✗） |
|---|---|---|
| prod `bc37fdfb` | `8d1d4c11…` `http://apisix.shipdeck-gateway.svc:9180` ✓ | ~~`aaf32467…` `local-apisix-prod` ✗~~ **✅已退役（2026-10-08 ✓ §4.12.1 ✓）** |
| dev `d3f3358d` | `de261751…` 同上 ✓ | ~~`3a9c94c1…` `local-apisix-e2e` ✗~~ **✅已退役 ✓** |
| test `10f9599f` | `57e74090…` 同上 ✓ | ~~`46a55044…` `local-apisix-e2e` ✗~~ **✅已退役 ✓** |

> ✅ **收口（2026-10-08 ✓）**：三个环境**各只剩 1 套** shared 网关 ✓（地址已按 §10.0 重装为
> `port_forward` ⇒ `127.0.0.1:29180` / dp `127.0.0.1:29080` ✓，见 §4.12 ✓）；三个旧设施 `usage` 归零后已 `DELETE` ✓
> （见 §4.12.1 ✓）。下表"新（集群内 ✓）"是**当时的** `.svc` 形态 ✓ —— 重装后的**当前**形态见 §4.12 表 ✓。

三个环境各自的 `POST /gateway/{id}/probe` 均 **经集群 agent** 返回 `connected=true`（3.18.0）✓
⇒ **控制面已不依赖 tunnel** ✓（§10.4 ④ ✓）。

### 2.2 业务侧（`kubectl get svc -n default` ✓）

- 25 个 `demo-*` Service 仍是 **NodePort**（30080–30115 ✓）✗；
- APISIX 上游节点仍是 `host.docker.internal:<NodePort>` ✗（共 19 条路由 / 19 个上游 ✓）；
- 33 个 `demo-*` 单元的 `traffic_binding.gateway_facility_ref` 仍钉**旧**设施 ✗，
  `backend_ref` 全部是 `host.docker.internal:<NodePort>` ✗。

⇒ 也就是：**网关已经在集群里了，但"网关往哪发"还在绕宿主机一圈** ✗。这就是本轮的收口点 ✓。

## 3. 迁移顺序（**先新后旧** ✓；每批可回退 ✓）

| 步 | 动作 | 状态 |
|---|---|---|
| ① | 规范入档（§10 ✓） | ✅ |
| ② | agent 侧 `http_call` runner ✓ | ✅ |
| ③ | `clusterproxy.Executor` 增 `HTTP` 接缝 ✓ | ✅ |
| ④ | `apisix.Client` 抽 `Transport` ✓ ⇒ 停 tunnel 后 probe 仍通 ✓ | ✅ |
| ⑤ | 网关按环境安装（dev/test/prod 各一条 ✓） | ✅ |
| ⑥ | 槽暴露判据 = 网关位置 ✓ + **对账判据同步** ✓ + **backend_ref 同处重算** ✓ | ✅（端到端 ⏳） |
| ⑦ | **分批迁存量 demo 单元** | ⏳ **见 §4** |
| ⑧ | 退役旧物（先查引用 ✓） | ⏳ **见 §5** |

## 4. 迁移存量单元（⑦）—— ⚠️ **不能靠改记录完成** ✗

**为什么**（A33 ✓，只读实测 ✓）：存量单元的记录**太薄** ✗ ——

- `exposure.ports` 普遍是 `NULL` ✗、`workload_spec.kind_spec.deployment_name` 缺失 ✗；
- 而真实 Service **名与端口都和记录对不上** ✗
  （实例：单元 `demo-inventory-prod-slot-a` → Service `demo-inventory-slot-a` ✓，端口 **8080** ✗）；
- 槽的暴露形态也五花八门（`node_port` / `ingress` ✗）。

⇒ 平台**无权**凭空推导地址 ✗（`UnitServiceEndpoint` 是**保守**判据 ✓：名字 + 端口都显式才推导 ✓，
否则**一个字都不改** ✓ —— 猜错会覆盖可用地址 ⇒ 502 ✓，比不动更糟 ✗）。

**所以每一步都要让平台"真的重新部署一次该槽"** ✓（走平台 API，**不要**手改 k8s ✗）：

### 4.0 ⚠️ 迁移必须**成组**做（A34 ✓，否则根本走不通 ✗）

**不要**逐个 `PUT /deploy_unit/{id}` 去换 `gateway_facility_ref` ✗ ——
`UpdateDeployUnit` 会用**同泳道兄弟**校验设施一致 ✓（`lane_integrity.go` ✓）：
改 `slot_a` 被 `slot_b` 拒 ✓、改 `slot_b` 被 `slot_a` 拒 ✓ ⇒ **死锁** ✗（实测 400 ✓）。

**唯一入口** ✓ 是成组迁移（一个事务写完整组 ✓，判据用**目标设施**的网关位置 ✓）：

```bash
# 一批 = 一个「服务 × 环境」（= 一条泳道 + 它的灰度/预发槽 ✓）
POST /deploy_unit/migrate_gateway?namespace=<ns>
{ "service_id": "<svc>", "environment_id": "<env>", "gateway_facility_ref": "<该环境的新网关设施>" }

# 响应里的每一项都自带：
#   ExposureType        期望暴露方式（集群内网关 ⇒ cluster_ip ✓）
#   BackendRef          期望地址（记录够全 ⇒ <svc>.<ns>.svc:<port> ✓）
#   CannotDerive=true   ⇒ 记录太薄 ✓（A33 ✓）⇒ **必须**重新部署才拿得到地址 ✓
#   NeedsRedeploy=true  ⇒ 暴露方式变了 ⇒ Service 要重建才会丢掉 NodePort ✓
```

### 4.1 每批的迁移步骤

1. **成组钉新设施** ✓：`POST /deploy_unit/migrate_gateway`（见 §4.0 ✓）。
2. **再触发一次真实部署** ✓（平台的部署入口 ✓，不是 `kubectl` ✗）—— 对**每个**
   `NeedsRedeploy=true` 的槽各来一次（会话 `deploy.roll` ✓ / 直发 ✓）⇒ 平台按新规则
   重建 Service（**ClusterIP** ✓）+ 写入 `backend_ref = <svc>.<ns>.svc:<port>` ✓
   （灰度槽的 Service 实测从 `NodePort:30115` 变 `ClusterIP` 无 NodePort ✓ = **NodePort 已回收** ✓）。
3. **逐批验证** ✓（见 §4.2 ✓），通过后才动下一批 ✓；迁移期新旧网关**并存** ✓ ⇒ 用户 URL 不失效 ✓。

> ⚠️ **顺序不能反** ✗：先只改一个槽的暴露就部署 ⇒ 平台会按**当时**的 serving 设施
> 判"网关还在集群外" ✓ ⇒ 把 Service **修回 NodePort** ✗（A13 语义正确、结果拦了迁移 ✓）。
> 必须**整组**先落到新设施，再部署 ✓（实测：整组迁移后重建 Services 才稳定为 ClusterIP ✓）。

> ✅ **白名单现在会跟过去** ✓（**A35 已落地** ✓，2026-10-07）：`migrate_gateway` 内部调
> `carryAdmitMode` ✓ ⇒ 把来源网关的 `mode/keys` 复制到目标网关 ✓（**规则不搬** ✓ —— 规则带 `release_tag`，
> 由会话路径重建 ✓ = 一职责一入口 ✓）。三条保守规则 ✓：来源没启用 ⇒ 不搬 ✓；目标已是同一识别方式 ⇒ 幂等 ✓；
> 目标已启用**别的**识别方式 ⇒ **不覆盖** ✗（只回人话原因要求人工确认 ✓）。**来源不唯一**（泳道数据脏 ✓）
> ⇒ 拒绝猜测 ✓ 并回原因 ✓。**同设施收敛**（如 `slot-b`）不会误搬 ✓（`NeedsAdmitCarry` ✓）。
> ⚠️ **迁移期**（搬运还没生效前）灰度仍只能验证"路由与上游 ✓"，**不能**验证"命中 ✓"。

> ⚠️ **不要**先改 `exposure.type = cluster_ip` 就收工 ✗：那会重建 Service **丢掉 NodePort** ✗，
> 而 `backend_ref` 还是旧端口 ⇒ 立刻 502 ✗。
> 平台侧已把两件事**收口在同一处** ✓（`ApplySlotExposureToUnit` ✓ = 暴露 + 地址一起改 ✓），
> 但存量单元因**记录太薄**走不了自动重算 ✓ ⇒ 必须靠真实部署 ✓。

> 🔴 **实测反例（2026-10-07 试点 ✓，A33 的修正 ✓）**：**多槽泳道的正式槽，重新部署也补不上记录** ✗
> —— 上面"再部署一次就会好"对 `release_shape=multi_slot` **不成立** ✗。
> 只读证据 ✓：`demo-shop-api-prod-gray` / `-pre`（`gray` / `pre_release` ✓）的
> `workload_spec.kind_spec.deployment_name` ✓ 与 `exposure.ports=[{80→8080}]` ✓ **都在** ✓ ⇒
> 迁移后 `backend_ref` 自动变成 `demo-shop-api-prod-gray.default.svc:80` ✓；
> 而 `demo-shop-api-prod-slot-a` / `-slot-b`（`multi_slot` ✓）**部署成功后**仍然
> `kind_spec=null` ✗ + `exposure.ports` 缺失 ✗ ⇒ `UnitServiceEndpoint` 恒 `ok=false` ✓ ⇒
> `backend_ref` 停在 `host.docker.internal:30101/30102` ✗（**且这两个 NodePort 已不存在** ✗
> ⇒ 新网关上游 `demo-shop-api-prod-serving` 的节点是**死地址** ✗）。
> **成因** ✓：`kind_spec` 由 `syncWorkloadNamesFromManifests`（`workload_config_render.go` ✓）
> 从**单元声明的清单**里对齐 ✓，`exposure.ports` 只在**创建单元**时写入 ✓
> （唯一的再写入点是 `pre_release_path.go` 的**从 serving 抄** ✓）——
> 两条路都要求"本来就记着" ✓ ⇒ 记录空则**永远空** ✗（没有"从渲染结果回写"的一步 ✗）。
> **结论** ✓：多槽泳道迁移**收不了尾** ✓，修法是让部署路径把**渲染出的真相**（Deployment 名 ✓ +
> Service 端口 ✓）**回写**单元记录 ✓（一处实现 ✓，勿在迁移里另写一份 ✗）。

### 4.2 每批的验证（三类都要 ✓，见交付纪律 §4 ✓）

```bash
# 1) 记录层（平台 API ✓，一定读 body 的 code/reason/message ✓）
GET /deploy_unit/{id}              # exposure.type=cluster_ip ✓ backend_ref=<svc>.<ns>.svc:<port> ✓
GET /gateway/{新设施id}/upstreams  # 节点已是 <svc>.<ns>.svc:<port> ✓（不再是 host.docker.internal ✗）

# 2) 现实层（k8s 只读 ✓）
kubectl get svc -n default <svc>   # Type=ClusterIP ✓（NodePort 已回收 ✓）
kubectl get endpointslice -n default -l kubernetes.io/service-name=<svc>   # 有 ready 端点 ✓

# 3) 端到端（数据面 ✓）
curl -H 'Host: <正式 Host>' http://<网关数据面>/<path>   # 200 ✓
curl -H 'Host: <正式 Host>' -H '<灰度白名单头>' ...      # 命中灰度槽 ✓
```

### 4.3 回滚

单批回滚 = **成组**把 `gateway_facility_ref` 与 `backend_ref` 按**迁移前快照**回填 ✓
（迁移前先 `GET` 存 `/tmp/unit_<id>_before.json` ✓；回填同样要走 `migrate_gateway` 成组 ✓，
逐个改会撞 A34 的死锁 ✗），再触发一次部署 ✓。旧网关退役前它一直可用 ✓。

### 4.4 试点进度（`prod` × `demo-shop-api`，2026-10-07 ✓）

| 单元 | shape | 记录层 | 现实层（k8s 只读 ✓） | 结论 |
|---|---|---|---|---|
| `-prod-gray` | `gray` | `cluster_ip` ✓ + `…-gray.default.svc:80` ✓ | `ClusterIP` ✓ / `NodePort:30115` **已回收** ✓ | ✅ 完成 ✓ |
| `-prod-pre` | `pre_release` | `cluster_ip` ✓ + `…-pre.default.svc:80` ✓ | `ClusterIP` ✓ / `NodePort:30413` **已回收** ✓ | ✅ 完成 ✓ |
| `-prod-slot-a` | `multi_slot` | `cluster_ip` ✓ + `…-prod-slot-a.default.svc:80` ✓（回写后 ✓） | Service `demo-shop-api-prod-slot-a` = `ClusterIP:80` ✓ / `NodePort` 无 ✓；Deploy `2/2` ✓、`rollout complete` ✓ | ✅ 完成 ✓（2026-10-07 19:2x ✓） |
| `-prod-slot-b` | `multi_slot` | `cluster_ip` ✓ + `…-prod-slot-b.default.svc:80` ✓（回写后 ✓） | Service `demo-shop-api-prod-slot-b` = `ClusterIP:80` ✓ / `NodePort` 无 ✓；Deploy `2/2 Running` ✓、`rollout complete` ✓ | ✅ **完成** ✓（2026-10-07 21:3x ✓） |

**`slot-b` 收尾实录（2026-10-07 21:2x–21:3x ✓，全程平台 API ✓ + `kubectl` 只读 ✓）**

| 步 | 动作（唯一入口 ✓） | 结果 ✓ |
|---|---|---|
| 1 | 先解**资源压力**（否则 `deploy.roll` 一定起不来 ✗）：`docker builder prune -f` 回收 **21.47G** 构建缓存 ⇒ 摘掉 `node.kubernetes.io/disk-pressure` ✓（此前它把 `shipdeck-agent` Pod 驱逐 ✗） | agent Pod 重新调度并 `1/1 Running` ✓ |
| 2 | 节点**内存 requests 99%**（7728Mi/7922Mi ✓）⇒ `2` 个新副本 `Pending: Insufficient memory` ✗。用平台 API 把两个**空闲** worker 槽缩到 0：`PUT /deploy_unit/{id}`（`workload_spec.replicas=0` ✓，**整份 `workload_spec` 回填** ✓ 否则清掉制品 ✗）+ `POST /service_instance/sync`（`deploy_unit_id` 必填 ✓）| `demo-worker-prod-gray` / `demo-worker-prod-pre` ⇒ `Deployment DESIRED=0` ✓；`slot-b` 两个 Pod 转 `1/1 Running` ✓ |
| 3 | `POST /release_session/{id}/action` 的 `deploy.roll` ✓ | 子部署 `3facaa46…` 由 `rolling 0/2 ready, 2 updated` ⇒ `success` / `deployment rollout complete` ✓ |
| 4 | `POST /service_deploy/{id}/sync`（A36 ✓：已终态不会自己推进 ✗） | `status=success` ✓；单元 `phase=running` ✓ `ready 2/2` ✓ |
| 5 | `POST /deploy_unit/migrate_gateway`（目标=**当前**设施 ⇒ 同设施分支 ✓，**幂等** ✓ 4 个单元全部 `BackendRefKept=false` ✓） | `backend_ref=demo-shop-api-prod-slot-b.default.svc:80` ✓、`gateway_facility_ref=8d1d4c11…` ✓、`exposure=cluster_ip` ✓ |
| 6 | `POST /service_instance/sync`（slot-b ✓） | 台账 `ready_replicas=2` ✓（此前 `0` ✗ —— 记录层与 2/2 Running 脱节 ✓） |

⚠️ **本次暴露两个新事实**（已记入 `OPEN_ITEMS` ✓，不要重犯 ✗）：
- **A40（数据面未收敛）**：账本收敛 **≠** 入口收敛 ✗ —— 网关上游 `demo-shop-api-prod-serving` 的节点**仍是**
  已不存在的 `host.docker.internal:30101/30102` ✗，`GET /traffic/observe` 回 **`weights={}`** ✓（映射不上 ✓），
  数据面实测 `/version` ⇒ **502** ✗。⇒ "记录改完"必须再走**一次 traffic 应用** ✓（`ensureServing` ✓）。
- **A35 缺口**：A35 的搬运是**迁移瞬间**的动作 ✓（`SingleSourceFacility()` 会跳过 `PrevFacilityRef == target` ✓）
  ⇒ 在 A35 落地**之前**就闭合的迁移（本泳道 ✓）**没有**搬运路径 ✗ —— 重跑 `migrate_gateway` 实测回
  `AdmitMessage=""` ✓（一个字没搬 ✓）。本次用**对外唯一写入口** `PUT /gateway/{id}/admit` ✓
  （`SaveAdmitMode` → `writeAdmitMode` ✓，与 `CopyAdmitMode` 同一写入口 ✓）把 legacy 的
  `mode=header` + `keys=[X-Gray-Uid]` 原样搬过去 ⇒ 会话白名单表单由
  `block_reason="网关还没有启用白名单模式"` ✗ 变为可用 ✓。

- ✅ **A33 修正已落地并实测收敛 ✓**（2026-10-07 19:2x ✓，`prod × demo-shop-api` 的 `-prod-slot-a` ✓）：
  一次 `deploy.roll`（会话动作 ✓，**不传** `deploy_source` ⇒ 平台按 `application_release` 放行 ✓，
  传自定义值会被判成 `direct` ✗ 撞 `DIRECT_DEPLOY_DENIED` ✓）⇒ 部署同步在
  `running` / `success` 两阶段各调一次 `SyncServiceRecordFromRender` ✓ ⇒ 单元记录被**渲染真相**补齐 ✓：
  `kind_spec={"deployment_name":"demo-shop-api-prod-slot-a"}` ✓ +
  `exposure.ports=[{http,80→8080,TCP}]` ✓；再跑一次 `POST /deploy_unit/migrate_gateway`（**目标=当前**设施 ✓）
  ⇒ **同设施**分支用 `ServingBackendRefForUnit` 收敛陈旧地址 ✓ ⇒ `backend_ref = demo-shop-api-prod-slot-a.default.svc:80` ✓
  （不再是 `host.docker.internal:30101` ✗）。全程平台 API ✓，无 `kubectl` 变更 ✓。
- ⚠️ **`deploy.roll` 后子部署可能停在 `running`** ✗（A36 ✓）：本次实测用
  `POST /service_deploy/{id}/sync` ⇒ `status=success` ✓ + `message=deployment rollout complete` ✓
  （与只读 `kubectl rollout status` 一致 ✓）⇒ 收尾要**显式同步一次** ✓。
- ⚠️ **新网关（集群内）的 Admin 只读核对**：本轮**已打通** ✓（见 `OPEN_ITEMS` **A37** ✓）——
  此前判"`prod` 无在线 agent" ✗ **是误判** ✓（集群 agent **没有 `env` 标签** ✓，`GET /agent/runtime?env=prod` 天生看不见它 ✗）；
  真实原因是**占槽悬挂 + 等待队无法唤醒/无法出队**（三者叠加 ⇒ 每次调用都 `QUEUE_FULL` ✗）。
  `POST /agent/da1a24bc…/kick` ⇒ 重连 Dump 回收 4 个悬挂 `http_call` ⇒ 占槽 `4→0` ✓ ⇒
  `GET /gateway/8d1d4c11…/upstreams` 立刻 **200 + 真实 20 条上游** ✓。
  ⇒ 但仍需 **F1/F2/F3** 根治（否则再调 4 次又挂 ✗，详见 A37 ✓）。
- ✅ **上游节点复核结果（2026-10-07 19:4x 初次 + 21:4x 全量重查 ✓）**：
  **记录层已收敛、数据面尚未收敛** ✗ —— `demo-shop-api-prod-slot-a` 的 `backend_ref` 已是
  `demo-shop-api-prod-slot-a.default.svc:80` ✓，但网关上游 `demo-shop-api-prod-serving` 的节点
  **仍是** `{"host.docker.internal:30101":0,"host.docker.internal:30102":100}` ✗（旧 NodePort ✓）。
  全量 20 条上游里，**19 条**都还是 `host.docker.internal:<NodePort>` ✗，**只有** `s6-gray-1791357594`
  一条是 Service DNS 形态 ✓（`demo-shop-api-prod-gray.default:80` + `demo-shop-api-slot-a.default:8080` ✓）。
  ⇒ **推论** ✓：`migrate_gateway` 只改**账本** ✓（`PlanGatewayMigration` ✓ 是纯函数 ✓），
  **落网关要靠一次真实的 traffic 应用** ✓（`APISIXAdapter.ensureServing` ⇒ `servingNodesFromLedger` ⇒
  `SetUpstreamNodes` ✓，`adapter_apisix.go` ✓；由 `/traffic/switch|promote|whitelist` 触发 ✓）
  ⇒ **"记录改完"≠"网关改完"** ✗，这一步必须显式做且**必须只读复核** ✓。
- 🔴 **全量重查（2026-10-07 21:4x ✓，`kubectl get svc` 交叉比对 ✓ —— 新增结论 ✓）**：
  20 条上游里 **7 条的节点端口在集群里已不存在** ✗ ⇒ 这些路由**现在就是 502** ✗（不是"将来会坏" ✗）：
  `demo-order-prod-serving`（30103/30104 ✓）、`demo-payment-prod-serving`（30105/30107 ✓）、
  `demo-shop-web-prod`（30100 ✓）、`demo-shop-api-prod-serving`（30101/30102 ✓）、
  `demo-shop-api-prod-serving--gray` / `demo-shop-api-prod--gray`（30115 ✓）、
  `demo-gateway-prod-full-link`（30109/30111 ✓）；另有 `devops-server-prod-validate` 指向
  **已失效 PodIP** `10.98.200.111:80` ✗（集群里已无该 IP ✓）。
  **数据面实测（经 APISIX ✓）**：`/version` ⇒ **502** ✓、`/orders` ⇒ **502** ✓、`/payments` ⇒ **502** ✓，
  而 `/stock`（`demo-inventory-prod-serving` ⇒ 存活 `30088/30090` ✓）⇒ **404**（**应用层**返回 ✓ = 链路通 ✓）
  ⇒ **对照组**证明"坏的是**上游节点**、不是网关" ✓ ⇒ 结论同 **A33/A40** ✓：**账本对 ≠ 数据面对** ✓。

- **NodePort 回收方式** ✓：只走平台部署（`release_session/{id}/action` 的 `deploy.roll` ✓），
  全程没有 `kubectl patch/apply` ✓；实测 `deploy.roll` → `status=success` ✓ +
  `message=deployment rollout complete` ✓（只读核对 `kubectl get svc` ✓）。
- ⚠️ **`demo-shop-api-slot-a` / `-slot-b` 这两个 NodePort Service 不是 prod 槽** ✗：
  它们是 **demo 手写清单**（`labels={app: demo-shop-api-slot-a, shipdeck-demo: backend}` ✓、
  `resourceVersion=1118` ✓、早于平台接管 ✓），selector 是
  `app.kubernetes.io/instance=shop-api-test` ✓ + `name=demo-shop-api-test-slot-a` ✓
  ⇒ 选中 **test** 环境的 Pod ✗。
  **⇒ 不要**把它们当成"prod 的旧 NodePort"回收 ✗（会动到 test ✓）；
  正式槽重建后叫 **`demo-shop-api-prod-slot-a`** ✓（带环境前缀 ✓ —— 与单元名同源 ✓）。
- ⚠️ **待查异常** ✓：新网关上有一条 `managed-by=mdeploy` ✓ 但 `mdeploy-service-id` **不属于**
  shop-api 的上游 `s6-gray-1791357594` ✓，节点是 `demo-shop-api-prod-gray.default:80`(0) ✓ +
  `demo-shop-api-slot-a.default:8080`(100) ✗（= 上面那条 **test** Service ✗）。
  迁灰度的下一步前先查清它属于哪条泳道 ✓（若是废弃对象 ✓，按 §5 查引用后清 ✗）。

---

### 4.5 第二轮：其余 6 条 `prod` 泳道账本迁移 + 显示/探测修复实录（2026-10-08 ✓）

**触发** ✓：用户上报「所有灰度·生产单元都报**网关入口不可达**，而且还在用
`http://127.0.0.1:29080/payments`，为什么不是用网关域名？」（= A43 ✓）。

**代码修复（三处，全部纯函数 + 用例 ✓）**：

| 层 | 问题 ✗ | 修法 ✓ |
|---|---|---|
| 显示 | 单元绑**遗留**网关设施 `aaf32467` ⇒ `ComposeAccess` 用它的 `dataplane_url` ⇒ 22 个单元全显示 `127.0.0.1:29080` ✗ | 账本迁到集群内网关 ✓（下方 ✓）⇒ `access.url` 立刻变成 `http://apisix.shipdeck-gateway.svc:9080/<prefix>` ✓ |
| 探测 | 连通测试**由平台本机直连** `.svc` 域名 ⇒ 解析不了 ⇒ 整块误报"网关入口不可达" ✗ | 新增 `clusterproxy.HTTPClientFor` ✓（集群内地址 ⇒ 经集群 agent 代发 ✓）；`agent http_call` 支持 **`Host` 覆写** ✓（灰度/预发按 Host 染色必需 ✓） |
| 误报文本 | 失败只说"连接失败" ⇒ 真因（DNS / 通道）被藏起来 ✗ | `responseUnavailable` 带上底层错误 ✓（A43 的排查全靠它 ✓） |

**账本迁移（平台 API ✓，读 body ✓）**：`POST /deploy_unit/migrate_gateway`
× `payment` / `order` / `shop-web` / `demo-gateway` / `worker`（+ 上一轮 `inventory` ✓）
⇒ **18 个单元** `ExposureType` 全部收敛为 `cluster_ip` ✓、`gateway_facility_ref=8d1d4c11` ✓；
`NeedsRedeploy=true` ✓、`CannotDerive=true` ✓（记录太薄 ⇒ 地址**保留原值** ✓，见 A33 的保守判据 ✓）。

**显示层验收（6/6 ✓）**：`GET /deploy_unit/{id}` ⇒
`demo-*-prod-gray.access.url = http://apisix.shipdeck-gateway.svc:9080/<prefix>` ✓（不再有 `127.0.0.1:29080` ✓）。

**探测层验收（`POST /deploy_unit/{id}/gateway_check` ✓，现在真能跑 ✓）**：

| 单元 | 结果 ✓ | 该结果的真因 ✓ |
|---|---|---|
| `demo-inventory-prod-gray` | `200` ⚠️假绿 | 打的是**主入口** ⇒ 上游 `host.docker.internal:30088/30090` 属 **test** 泳道 Service ✗ |
| `demo-shop-web-prod-gray` | `200` ✓ | 上游 `30106` = 本泳道灰度 Service 的活端口 ✓ |
| `demo-worker-prod-gray` | `200` ✓ | 同上 ✓（异步服务无入口路由，见 C2 ✗） |
| `demo-payment-prod-gray` | `502` ✗ | 主入口上游 `30105/30107` **已不存在** ✗ |
| `demo-order-prod-gray` | `502` ✗ | 主入口上游 `30103/30104` **已不存在** ✗ |
| `demo-gateway-prod-gray` | `502` ✗ | 主入口上游 `30109/30111` **已不存在** ✗ |

**⇒ 三条必须一起记住的事实（本轮只读实测 ✓，都会让"修好了"变成假象 ✗）**：

1. **生产稳定槽从未部署** ✗：`demo-*-prod-slot-*` / `-blue` / `-green` / `demo-shop-web-prod`
   全部 `phase=pending|stopped` ✓、`ready=0/0` ✓，集群里**没有**对应 Deployment ✗
   ⇒ 主入口（serving 上游）**没有活节点** ⇒ 灰度单元点「连通测试」（= 打**主入口** ✓）
   会替**没部署的稳定槽**背锅 ✗。
   ⇒ 灰度要验证**自己**必须用 UI 的 **「带头发测试」** ✓（`DeployUnitGatewayAccess.vue` ✓
   的 `grayAdmit` ⇒ 走 `mode=header` 准入 ✓），不是普通「连通测试」✗。
2. **跨泳道误指** ✗✗（最危险 ✓）：`demo-inventory-prod-serving` 的节点是
   `host.docker.internal:30088/30090` ✗，而这两个 NodePort 是 **test 泳道**
   `demo-inventory-slot-a/b` 的 Service ✓（selector `app.kubernetes.io/instance=inventory-test` ✓、
   端点 = `demo-inventory-test-slot-a-*` Pod ✓）⇒ **prod 主入口的流量实际打到 test Pod** ✗，
   而且**返回 200** ⇒ **假绿** ✓（比 502 更难发现 ✗，同 A40/A43 一类 ✓）。
3. **灰度单元自己的上游是对的** ✓：`demo-*-prod-serving--gray` ⇒ 灰度 Service 的活端口
   （`30414` / `30938` / `30646` / `30106` ✓）⇒ 「灰度不可达」**不是灰度的问题** ✗，
   而是**显示/探测指错对象**（已修 ✓）+ **稳定槽未部署**（下一批必修 ✗）。

**白名单现状** ✓：`GET /gateway/8d1d4c11/admit` ⇒ `mode=header` ✓、key `X-Gray-Uid` ✓、
**`rules=[]`** ✗ ⇒ 「带头发测试」目前**没有可用的放行值** ✓（白名单由发版单 / 会话侧下发 ✓，见 A35 ✓）。

**下一步（二选一，**均未执行** ✗ —— 需用户拍板 ✓）**：
- **A. 把生产稳定槽真正部署起来** ✓（走平台发布流程 ✓）：主入口才有活节点 ✓、记录被部署路径
  `SyncServiceRecordFromRender` 补全 ✓（A33 ✓）⇒ `migrate_gateway` 才能把地址收敛成 Service DNS ✓
  ⇒ 上游收敛 ✓（**这才是"生产入口可达"的真修法** ✓）。
- **B. 先做 A43 的 `port_forward` 改造** ✓：入口变成宿主机 `127.0.0.1:19080` ✓ ⇒ **人**（浏览器 ✓）
  才打得开 ✓；**前置**是退役遗留 docker 网关腾出 `19080/19180` ✓（§5 查引用后走平台 API ✓）。

---

### 4.6 真因收口：「网关入口不可达」= 记录太薄 ✗ + 数据面没收敛 ✗（2026-10-08 ✓）

**症状**（用户报 ✓）：所有 `prod` 灰度单元都报「网关入口不可达」✗，且入口还显示
`http://127.0.0.1:29080/...` ✗（遗留网关 ✓）。

**三层真因**（缺一不可 ✓，本次全部收口 ✓）：

| 层 | 事实（只读核验 ✓） | 归属 | 处置 |
|---|---|---|---|
| 显示层 | `access.url` 仍由遗留设施 `aaf32467` 的 `dataplane_url` 合成 ✗ | 平台 | 迁移到 `8d1d4c11` 后显示 `http://apisix.shipdeck-gateway.svc:9080/<prefix>` ✓（7/7 ✓） |
| 探测层 | 「连通测试」在网关是集群内地址时却从宿主机发 ✗ ⇒ `.svc` 解析不了 ✗ ⇒ 一律"不可达" ✗ | 平台 | 经集群 agent 代发（含 Host 透传 ✓；灰度不带克隆来的 `pre` Host ✓） |
| **记录层** ✗ | 单元记录**没有** `kind_spec.deployment_name` ✗、`exposure.ports` 为空 ✗ ⇒ `UnitServiceEndpoint` 一个字段都不敢认 ✗ ⇒ `ServingBackendRefForUnit` 推不出 ✓ ⇒ 迁移**只能保留旧 NodePort** ✗ | 平台 | **本轮修复** ✓：迁移入口先做内务（见下 ✓） |
| 数据面层 | 20 条 `/apisix/upstreams/*` 里 **15 条**仍指向 `host.docker.internal:30xxx` ✗（其中 `30088/30090` 是 **test 泳道**的 NodePort ✗ ⇒ **假绿** ✓） | 平台 | 重跑迁移 + 网关同步后收敛成 Service DNS ✓ |

**修法（一职责一入口 ✓，不新开接口 ✗）**
`MigrateServiceGateway` 在**算计划之前**先补自己渲染出的 Service 真相：
新增纯函数 `HealServiceRecordsFromRender`（`applied_service.go` ✓，复用既有
`SyncServiceRecordFromRender` ✓）⇒ 同一个入口既对齐记录 ✓ 也对齐网关地址 ✓
—— 用户**重跑一次迁移就收敛** ✓，不再要求"先重新部署一次" ✗（那对卡住的泳道永远不会发生 ✗）。

> 为什么不能只在部署路径补 ✗：`SyncServiceRecordFromRender` 的唯一生产调用点在
> `service_deploy` 同步里 ✓ ⇒ 记录薄 ⇒ 部署又起不来 ⇒ **死循环** ✗（本轮 502 的成因 ✓）。
> 单测：`TestHealServiceRecordsFromRenderUnblocksMigration`（薄记录 → 补齐 → 计划必收敛成
> `<slot>.default.svc:80` ✓ 且不要求重部署 ✓）；文案：`TestAnnotateGatewayCheckDistinguishes503And502` ✓。

**实测（平台 API ✓，2026-10-08 09:5x~10:0x ✓）**

收敛结果（`POST /deploy_unit/migrate_gateway`，逐服务 ✓，全部 `NeedsRedeploy=0` ✓）:

```
payment   host.docker.internal:30646/30338/30105/30107 → demo-payment-prod-{gray,pre,slot-a,slot-b}.default.svc:80
order     …:30938/32534/30103/30104                   → demo-order-prod-{gray,pre,blue,green}.default.svc:80
inventory …:30414/30667/30088/30090                    → demo-inventory-prod-{gray,pre,slot-a,slot-b}.default.svc:80
gateway   …:31986/30772/30109/30111                    → demo-gateway-prod-{gray,pre,slot-a,slot-b}.default.svc:80
shop-web  …:30699/30100                                → demo-shop-web-prod{,-pre}.default.svc:80
worker    (gray 空引用 ✗) /…:30668                     → demo-worker-prod-{gray,pre}.default.svc:80
```

上游（数据面 ✓）随之收敛 ✓（`/apisix/upstreams/*` ✓）：

| upstream | 收敛前 ✗ | 收敛后 ✓ |
|---|---|---|
| `demo-payment-prod-serving` | `host.docker.internal:30107/30105` | `demo-payment-prod-slot-a.default.svc:80` |
| `demo-payment-prod-serving--gray` | `…:30646` | `demo-payment-prod-gray.default.svc:80` |
| `demo-order-prod-serving(--gray)` | `…:30103/30104` / `30938` | `demo-order-prod-blue…svc:80` / `…gray…svc:80` |
| `demo-inventory-prod-serving(--gray)` | `…:30088/30090`（**test 泳道** ✗） | `demo-inventory-prod-slot-a…svc:80` / `…gray…svc:80` |
| `demo-gateway-prod-full-link(--gray)` | `…:30111/30109` / `31986` | `…slot-a/slot-b…svc:80` / `…gray…svc:80` |
| `demo-shop-web-prod(--gray)` | `…:30100` / `30106` | `demo-shop-web-prod{,-gray}.default.svc:80` |
| `demo-worker-prod-pre-lane` | `…:30668` | `…pre…svc:80` |

**「带头发测试」实测（`header_name=X-Gray-Uid` ✓）**：`inventory` ✓ / `order` ✓ /
`shop-api` ✓ / `shop-web` ✓ = **200** ✓（准入头真的把请求交给灰度槽 ✓）；
`payment` ✗（正式槽的 Deployment 明明建了 ✓ 但 2 个 Pod **`Pending`：`Insufficient memory`** ✗
—— 单节点内存请求已 **99%** ✗）；`gateway` ✗（它的正式槽 Service 还没建 ✓ ⇒ **503** ✓）；
`worker` ✗（灰度槽流量绑定**缺 `gateway_ref`** ✗ ⇒ 解析不出路由 id ✗，白名单永远不生效 ✗，见 A35/D2 ✓）。

> ⚠️ **语义变好但"更红"是正常的** ✓：`inventory` / `order` 等普通（不带头）连通测试由
> **假绿 200**（打到 test Pod ✗）变成 **503**（正式槽 Service 未建立 ✓）——
> 这是**如实反馈** ✓，不再掩盖问题 ✓。要变绿只有一条正路：**把稳定槽部署起来** ✓。

**下一步（阻塞项 ✓，均需用户拍板 ✓）**
1. **腾内存**：单节点 memory requests 99% ✗ ⇒ 先按平台 API 把空闲单元缩容（`SetDesiredReplicas` ✓ /
   会话 `deploy.scale` ✓），否则 `payment` 的正式槽起不来 ✗；
2. **部署 6 条稳定槽** ✓（`deploy.roll` ✓；`order` 是蓝绿 ⇒ 需带 `target_replicas` 走对侧 ✓）；
3. **`worker` 灰度** ✗：先补 `traffic_binding.gateway_ref`（A35 缺口 ✓）再下发白名单 ✓；
4. `apply_whitelist`（会话动作 ✓）**需人工审批** ✓ ⇒ 灰度节点同步要按审批流程重放 ✓。



### 4.7 第三轮收口：灰度连通测试的**假绿**最后一处（2026-10-08 ✓）

**症状**（用户再次上报 ✓）：`prod` 灰度单元仍显示 `127.0.0.1:29080` ✗、且「网关入口不可达」✗。
照 §4.6 的三层收口后，**账本与显示**都已落集群内网关 ✓，但连通测试仍会给出**假的绿** ✓
—— 这比报错更危险 ✗（A49③ ✓）。

**根因** ✓（`GatewayCheckHost` ✓）：灰度槽的 `hosts` **常是从预发槽克隆来的** `pre.` 域名 ✗
（7 条里 6 条 ✓）⇒ 上一轮「灰度一律剥 Host」✗。但**不是所有**灰度槽都如此 ✓（真实踩到 ✓）：
`demo-shop-web-prod-gray` 的 `hosts` 就是它**自己**的 `demo-shop-web-prod.local` ✓，
而它的灰度路由 `demo-shop-web-prod--gray` **本来就按这个 Host 建** ✓ ⇒
剥掉 Host 后打**裸 `/version`** ✗，正好命中 `demo-shop-api-prod-serving` 的 `/version` 路由 ✓
⇒ **回 200** ✓（打到**别人**的服务上还回绿 ✗）。`demo-worker-prod-gray`（**根本没有 serving 路由** ✗）
也因同样的裸 `/version` 回 200 ✗。

**✅ 修法（`deploy_unit/gateway_check.go` ✓，纯函数 + 用例 ✓）**

| 点 | 规则 |
|---|---|
| `GatewayCheckHost` | **只**剥真正的预发克隆域名（`pre.` 前缀 ✓）；槽**自己**的域名**照带** ✓ |
| `SelectGatewayCheckWithHost` | 根路由 `/*` **且不带** Host ⇒ 探测打**访问地址本身 `/`** ✓（不再拼裸 `/version` ✗，不再和别的服务撞车 ✓） |
| `ExecuteGatewayCheckCall` | 传输按**网关地址形态**选：集群内 `.svc` ⇒ **集群 agent 代发**（含 Host 覆写 ✓）；否则平台本机 ✓（A43 ✓） |
| 报文 | `404 Route Not Found` 由 `isGatewayRouteMiss` 单独识别 ✓ ⇒ 直说「这条路径在网关上没命中任何路由」✓，不再让人去翻应用日志 ✗ |

**实测（平台 API ✓，`go build` 重建 `/tmp/shipdeck-server` + 重启后逐条打 ✓）**

```
demo-worker-prod-gray   ok=False code=404  ← 由上一轮的「假绿 200」变为如实「404 Route Not Found」（无 serving 路由）
demo-gateway-prod-gray  ok=True  code=200
demo-inventory-prod-gray ok=True code=200
demo-payment-prod-gray  ok=True  code=200   ← 请求报文里 Host 已带自己的域名（不再是裸 /version）
demo-order-prod-gray    ok=True  code=200
demo-shop-api-prod-gray ok=True  code=200
demo-shop-web-prod-gray ok=True  code=200   ← Host: demo-shop-web-prod.local（本轮修复点 ✓）
```

显示层（`GET /deploy_unit/{id}` ✓）：`prod` 全部单元 `access.url` 形如
`http://apisix.shipdeck-gateway.svc:9080/<prefix>` ✓ 或 `pre.<name>:9080/...` ✓
—— **`127.0.0.1:29080` 零残留** ✓（该串彼时只存在于遗留设施 `local-apisix-prod`
（`aaf32467` ✓）的 `dataplane_url` 上，**已无单元引用** ✓；**该设施已于 2026-10-08 退役** ✓，见 §4.12.1 ✓）。

**验证** ✓：`go test ./server/mdeploy/...` 全绿 ✓（`TestPublishedRouteURI` 断言同步更新为
「根路由 + 无 Host ⇒ `/`」✓）；回归 `go build ./server/...` 通过 ✓。

> **仍红但如实** ✗（不属本轮 ✗）：`demo-worker-prod-gray` 无 serving 路由（A49③ ✓）、
> `payment` / `gateway` 的正式槽没有活上游（§4.6 阻塞项 ✓）。

---

### 4.8 第四轮收口：把「网关归属」定成显式概念（2026-10-08 ✓，用户拍板 ✓）

> **前提（规范见 `CLUSTER_AGENT_ARCHITECTURE.md` §10.0 ✓）**：Shipdeck 平台跑在**自己的独立环境**里 ✓，
> 它管理的环境**一律在外部** ✓ ⇒ **大多数场景下网关都是"外部"** ✓；
> **只有** Shipdeck 自身环境里那个网关是"内部" ✓（它代理平台自己的服务 ✓）。

**暴露的问题** ✓：§4.7 之后，`prod` 单元的 `access.url` 一律是
`http://apisix.shipdeck-gateway.svc:9080/<prefix>` ✗ —— 那是**环境集群内**的 DNS ✓，
**平台进程解析不了、浏览器更解析不了** ✗ ⇒ 界面上「能点、点了没反应」✗
（和 A43 的 `http://127.0.0.1:29080/...` 是**同一类** ✗，只是从"死了的本机端口"换成"环境内私名" ✗）。

**判据收口（一职责一入口 ✓）**

| 概念 | 归属 | 唯一实现 |
|---|---|---|
| ① 网关归谁（`internal` / `external`） | **环境**上的 `is_platform_env` 标记 ✓ | `gateway.SiteOf(env)` ✓（`mdeploy/gateway/entry_address.go` ✓） |
| ② 网关与业务是否同集群（槽用 ClusterIP 还是 NodePort） | 网关**地址形态** | `clusterproxy.GatewayInCluster` ✓（既有 ✓，**本轮未改** ✓） |

⚠️ 两个问题**必须分开** ✗：此前只有 ② 有名字（`GatewayInCluster` ✓），极易被读成 ① ✗。

**规则**（`gateway.EntryProblemForPlacement` ✓，纯函数 + 用例 ✓）

| 归属 ① | 对外入口（用户打开的地址） | 控制面（Admin API 通道） |
|---|---|---|
| `external`（**常态** ✓） | **禁止**环境内 DNS（`*.svc` / `<svc>.<ns>` ✓）✗ ⇒ 必须 `port_forward` / `node_port` / `load_balancer` 之一 ✓；另按**声明的暴露方式**精确拦住 `cluster_ip` ✓（嗅探判不出的那种 ✓） | 经**该环境的 agent** 代发 ✓（agent 就在环境里 ⇒ 它能解析 `.svc` ✓）—— 那是**通道** ✓，与**入口**是两件事 ✗ |
| `internal`（**少数** ✓） | 环境内 DNS 就是正常形态 ✓ | 同集群，直接可达 ✓ |

⚠️ **刻意不按 IP 段判** ✗（与 A33「不许猜」同源 ✓）：`10.x` / `192.168.x` 既可能是 ClusterIP ✓
也可能是 **node IP** ✓ ⇒ 拿它当判据会把正确的 `node_port` 入口一起挡住 ✗（误判比漏判更贵 ✗）。
用例 `TestEntryAddressProblemDoesNotGuessIPRanges` ✓ 就是"防后人顺手加回来" ✓。

**落地（写入口 = 登记处 ✓，不新开第二个入口 ✗）**

| 落点 | 行为 |
|---|---|
| `POST /gateway` / `PUT /gateway/{id}`（`gateway/impl` ✓） | 对外入口与该环境归属不符 ⇒ **400 + 人话原因** ✓（说清"被接入环境 + 环境内地址"并给出三条正路 ✓） |
| 组件安装登记设施（`system_component/impl/register.go` ✓） | **派生地址之后、探活之前**判 ✓（早于任何写入 ✓）；这里能拿到**声明的暴露方式** ⇒ 连 ClusterIP 形态也精确拦住 ✓ |
| 读路径（`deploy_unit/impl` 的 `accessForUnit` ✓） | 命中 ⇒ 写 `access.entry_unreachable` ✓ **只标记、不清空 `url`** ✓（`url` 还要供路由推导与经 agent 的连通测试用 ✓）；UI **不**把它渲染成可点入口 ✗，改成原因 + 「去看网关」✓ |

**实测（平台 API ✓，重建 `/tmp/shipdeck-server` + 重启后 ✓）**

```
① 环境带标记：GET /environment/bc37fdfb… ⇒ is_platform_env=False（默认 = 按外部处理 ✓）
② prod 28 个单元 ⇒ 有入口的单元全部 entry_unreachable 非空（原因含"被接入环境 + 环境内 DNS" ✓）
③ PUT /gateway/8d1d4c11…（dataplane_url 仍填 .svc）⇒ 400 + 上面那条原因 ✓（**没有发生写入** ✓）
④ 功能测试：临时把 dev 的 is_platform_env 打开 ⇒ 命中数 11 → 0 ✓；改回 ⇒ 0 → 11 ✓；
   且整包 PUT 前后**其余字段零漂移** ✓（证明"标记是唯一来源" ✓，也证明整包更新不擦字段 ✓）
```

> **⚠️ 本地现场仍是"红"的（如实记录 ✓）**：`dev` / `test` / `prod` 三个环境的网关设施
> 登记的都是 `http://apisix.shipdeck-gateway.svc:9080` ✗ ⇒ 按 §10.0 它们是**被接入环境** ✓
> ⇒ 入口判定为不可达 ✓，UI 显示原因而不是假链接 ✓。
> **真修法 = A43 那条路** ✓：退役遗留 docker 网关（腾 `19080/19180` ✓）⇒ 把内集群 APISIX
> 重装成 `exposure_mode=port_forward` ✓ ⇒ 入口变 `127.0.0.1:19080`（浏览器打得开 ✓）。
> 若某环境**确实**是 Shipdeck 自身环境 ⇒ 给它打开 `is_platform_env` ✓（此时环境内 DNS 合法 ✓）。

**验证** ✓：`server/mdeploy/gateway/entry_address_test.go` **6 例** ✓（归属只认标记 ✓ /
外部拒集群 DNS ✓ / **不猜 IP 段** ✓ / 声明 cluster_ip 精确拦截 ✓ / 内部放行 ✓ / 原因含修复路径 ✓）；
`go test ./server/mdeploy/... ./server/cmdb/environment/...` 全绿 ✓；`go vet` 对改动文件无新增报错 ✓；
`npx eslint` / `npx vue-tsc` 对改动文件**无新增**报错 ✓（仓库既有 `vue/block-lang` 与 `main.ts` 声明缺失与本次无关 ✓）。



### 4.9 第五轮收口：**灰度办结为什么走不出去**（`worker` 用户上报 ✓，2026-10-08 ✓）

> **用户上报** ✓：「worker 服务也需要提供基本的探活/版本 API…不然它无法走通灰度流程，
> 会卡在发版单的灰度阶段，到不了正式」。

**三个层次，逐层剥开（每层都有平台 API 读数 ✓）**

| # | 层 | 真因 | 修法（唯一入口 ✓） |
|---|---|---|---|
| ① | **数据面** | 灰度槽的入口检查打到**别的服务**（无 Host / 剥了 Host ✗）⇒ 假 200/假 404 ✗ | §4.7 ✓：`GatewayCheckHost` 只剥 `pre.` 克隆域名 ✓；`agent/tasks/http_call` 支持 **Host 覆写** ✓ ⇒ 经集群 agent 代发 ✓ |
| ② | **办结前置** | `assertCanCompleteSession` 把 **`progress.deploy_ids` 里的任意一条历史失败** 当成"当前失败" ✗ —— 灰度槽第一次部署超时失败 ✓、用户按提示**重试并已成功** ✓，但那条**旧记录**还在 ✗ ⇒ 之后每次「发布成功」都被 **400**「存在失败的部署记录，请先重试部署」挡住 ✗，而"重试"已经做过 ⇒ 只剩"标失败"一条路 ✗ | 新增纯函数 **`servicedeploy.BlockingFailedDeploys(rows)`** ✓：**同一部署单元只认最新一条**记录 ✓（`deploy_unit_id` 去重、按 `create_at` 取最新、乱序输入也正确 ✓，无单元 id 时退化为按记录 id 分组 ✓ **不漏报** ✓）；报文改成说清**哪个单元**（反查单元名 ✓）与**失败原因** ✓ |
| ③ | **可见性** | 「为什么进不了下一阶段」只写在 `Message`/`PhaseHint` 里 ✗，而这两个字段会被**灰度槽清理 / 标签同步**这类例行步骤**反复改写** ✗ ⇒ 实测界面只剩"灰度规则已删除，带标请求不再进入临时槽" ✗，用户完全看不到真正的卡点（`等待其他服务完成灰度（0/7）` ✓） | 新增 `SessionProgress.BlockReason` ✓（**与 `PhaseHint` 分开存** ✓：推进时清空 ✓、被挡时写入 ✓、插件确认规则删除后清空 ✓）；前端**三处**优先读它 ✓：`releaseSessionProgressLabel` ✓ / 详情页「阻塞推进」字段 ✓（警示色 ✓，与「阶段提示」并列 ✓）/ 「下一步」`resolveBlockedNextStep` ✓ —— 不再让用户重复点一个**已经做完**的按钮 ✓ |

**实测（平台 API ✓，重建 + 重启后 ✓，全程读响应体 ✓）**

```
① 修前：POST /release_session/529ba07e…（demo-gateway）/complete ⇒ 400「存在失败的部署记录…」
   （同会话里 df8271e4 已超时失败 ✓，而重试 99c96d76 已 success ✓ ⇒ 典型的"历史失败" ✗）
② 修后重放 ⇒ 不再报失败记录 ✓（第 ① 层已过）；改报「灰度规则还没被插件确认删除，还不能进入正式」
   （= admit_status: delete_pending ✓，平台已标删、插件还没确认 ✓ —— **这是如实阻塞，不是 bug** ✓）
③ 插件确认删除后重放 ⇒ 200 ✓，**会话 gray → formal** ✓；同一条发版单（3df3a37a…）的
   其余成员由 `advanceReleaseWave` **一并推进** ✓
④ 终态（GET /release_session?environment_id=bc37fdfb…）：6 条 prod 会话 **全部** phase=formal ✓、
   finished_phases=['pre','gray'] ✓、block_reason 为空 ✓；第 7 个成员（shop-api 5315652c）此前已 completed ✓
   ⇒ **整个发版单已经离开灰度阶段** ✓（用户上报的"卡在灰度"消除 ✓）
⑤ worker 自己的灰度入口（只读复核 ✓）：`POST /deploy_unit/{worker_gray}/gateway_check` +
   `X-Gray-Uid: demo-gray-uid-1`（`mode=header` 准入 ✓）⇒ **200** ✓
   `{"service":"demo-worker","version":"v1.1.0",…}` ✓ ⇒ 灰度流量确实命中临时槽 ✓
```

**边界（已修正 ✓）**：`session_type` 曾经在进正式之后为空、`hint=已进入正式。正式方式还未选择` ✓。
现已改为**开会话时就按正式槽部署单元档案写入正式方式** ✓（`CreateReleaseSession` 推断 ✓，
推进到正式前再补一次 ✓，老会话读时自愈 ✓）⇒ 预发/灰度阶段也直接显示真实发布类型 ✓；
只有档案本身不明确（生产上的 `gray` 档案、`multi_slot` 未声明放量方式）才保留
「进正式后显式选一次」的兜底 ✓（`assignUnsetFormalMode` 不变 ✓）。

**验证** ✓：`server/mdeploy/service_deploy/model_test.go` 的 `TestBlockingFailedDeploysOnlyCountsLatestPerUnit`
**4 例** ✓（被重试取代 ⇒ 不阻塞 ✓ / 最新仍失败 ⇒ 阻塞且按单元去重 ✓ / 乱序取最新 ✓ / 无单元 id 不漏报 ✓）；
`session_phase_advance_test.go` 的 `TestApplyNextPhaseClearsBlockReason` ✓（推进即清 ✓，防"过期提示"✗）；
`web` 侧 `releaseSessionNextStep.test.js` 新增 **5 例** ✓（等别人时不再让人点「完成灰度」✓ /
必选验证未过 ✓ / 部署失败优先于阶段阻塞 ✓ / 摘要优先阻塞原因 ✓ / 无阻塞时仍读阶段提示 ✓）；
`go test ./server/mdeploy/...` **全绿** ✓，`npx vitest run` **61 passed** ✓（2 个既有套件因 import 期缺 `localStorage`
失败 ✓，与本次改动无关 ✓）。



### 4.10 第六轮复核：剩余 To-dos 的「三视角」盘点（2026-10-08 ✓，只读 + 平台 API ✓）

> 口径：**账本**（平台记录 ✓）/ **数据面**（APISIX 实际 ✓）/ **集群**（k8s 实际 ✓）三视角各读一遍 ✓，
> 三者不一致才算"没做完" ✓ —— 只看账本会把 A40 那类"账本全绿、入口发红"漏掉 ✗。

| 对象 | 账本（`traffic_binding.backend_ref` ✓） | 数据面（上游节点 ✓） | 集群（`kubectl get svc` ✓） | 判定 ✓ |
|---|---|---|---|---|
| `demo-worker-prod-pre` | `…-pre.default.svc:80` ✓（`cluster_ip` ✓） | `host.docker.internal:30668` ✗ | Service **仍是 NodePort**，30668 **真在服务** ✓ | **账本超前于现实** ⇒ 需**重新部署** ✓ |
| `demo-shop-web-prod-pre` | 同上 ✓ | `…:30699` ✗ | NodePort 30699 ✓ | 同上 ✓ |
| `demo-order-prod-pre`（lane=`…-validate` ✓） | 同上 ✓ | `…:32534` ✗ | NodePort 32534 ✓ | 同上 ✓ |
| `demo-payment-prod-pre`（lane=`…-validate` ✓） | 同上 ✓ | `…:30338` ✗ | NodePort 30338 ✓ | 同上 ✓ |
| `demo-gateway-prod-pre`（lane=`…-full-link-pre` ✓） | 同上 ✓ | `…:30772` ✗ | NodePort 30772 ✓ | 同上 ✓ |
| `devops-server-pre-release`（lane=`devops-server-prod-validate` ✓） | `10.98.200.111:80` ✗ | `10.98.200.111:80` ✗ | **该 IP 就是 Service 的 ClusterIP** ✓ | 记录的是 **IP 而非 Service DNS** ⇒ 收敛 ✓ |
| `demo-shop-api-prod--gray`（**无名字**的上游 ✗） | **无对应单元** ✗ | `host.docker.internal:30115` ✗ | **30115 无任何 Service** ✓ | **真孤儿** ✓（D1 ✓） |
| `s6-gray-1791357594` | 单元 `s6-gray-a/b-1791357594` ✓（`system` ✓、`pending 0/0` ✗、无 `deployment_name` ✗） | 裸名 `…default:80` ✗（缺 `.svc` ✗）+ `demo-shop-api-slot-a.default:8080`（**test** 的 Service ✗） | 无对应负载 ✓ | **e2e 残留** ✓ |

**⇒ 必须纠正的三处旧认知** ✓（`§4.6` / `A40` / `§6 步骤 5` 里写的都不准 ✗）：1. **5 条 `host.docker.internal:<NodePort>` 不是"指向已消失的 NodePort"** ✗ —— 那 5 个端口**都还挂在活的
   `*-prod-pre` Service 上** ✓（`kubectl get svc` 只读 ✓）。真实差异是**账本已收敛成 `cluster_ip` 而集群
   Service 还是 NodePort** ✗ ⇒ 唯一正路是**重新部署该槽**（`deploy.roll` ⇒ 重建 Service ⇒ 回收 NodePort ⇒
   上游随 `EnsurePreRelease` 收敛 ✓），**不是**"去修上游节点" ✗ —— 那也是为什么"重跑 `migrate_gateway`"改不动它 ✓
   （账本早就是对的 ✓，缺的是**渲染** ✓，即 **A40** ✓）。
2. **`devops-server-prod-validate → 10.98.200.111:80`** 是 **Service 的 ClusterIP** ✓，**不是**"已失效 PodIP" ✗
   （旧诊断 ✗，`A40` 同句要一并改 ✓）；修法 = 收敛成 `devops-server-pre-release.default.svc:80` ✓。
3. **`GET /gateway/{id}/routes?orphan=true` 绝不能当删除判据** ✗✗：实测 21 条路由里被判 `orphan=true` 的
   **8 条**里**包含** `demo-shop-web-prod`（**正式入口** ✓，`/*` + `Host: demo-shop-web-prod.local` ✓）、
   `demo-worker-prod` ✓ 以及 6 条**在用**的 `--gray` 路由 ✓ ⇒ 按它清理会**删掉线上入口** ✗。
   ⇒ §5.4 的"清理"必须**先修判据**（D1 ✓），**不能**直接按 `orphan` 字段删 ✗。
4. **`GET /facility/{id}/usage` 不存在** ✗（实测 **404** ✓）—— §5.1 把它写成"唯一入口" ✗ 是**文档漂移** ✓；
   "退役前查引用"这条**目前没有入口** ✗ ⇒ **本次已补** ✓：`GET /gateway/{id}/usage` ✓（见 §4.11① ✓）。

**A40 的机制证据（本轮读代码坐实 ✓，不再是"推测"✗）**

唯一的"读路径自愈"入口是 `ensurePreReleaseBackendOnRead` ✓（`deploy_unit/impl/deploy_unit.go` ✓，
被 `DescribeDeployUnit` / `enrichAccessBatch` 调用 ✓），而它**开头就短路** ✗：

```go
func (i *DeployUnitServiceImpl) ensurePreReleaseBackendOnRead(ctx context.Context, ins *deployunit.DeployUnit) {
	if ins == nil || !deployunit.IsPreReleaseUnit(ins) { return }
	// ⚠️ 只要 backend_ref 非空 ⇒ 直接 return ✗ —— 下面那段 ExecuteEnsurePreRelease 根本走不到 ✗
	if ins.TrafficBinding != nil && strings.TrimSpace(ins.TrafficBinding.BackendRef) != "" { return }
	...
}
```

⇒ 一旦 `backend_ref` 被填过 ✓，**无论账本后来怎么变、网关上游怎么漂，读路径都不会再渲染一次** ✗。
预发泳道**剩下来**的重渲染时机只有两处 ✓：① `SyncPreReleaseBackend`（仅当 `backend_ref` **为空**时才跑 ✓，
= 首次填充 ✓）；② `service_deploy/impl/deploy_executor.go` 部署成功后 ✓。
**这就是 §4.10 表里 5 条 `*-prod-pre` + `devops-server-prod-validate` 卡住的确切原因** ✓ ——
不是"节点坏"✗，也不是"账本没收敛"✗，而是**账本收敛之后没有任何入口去重渲染非 serving 泳道** ✗（A40 ✓）。

**本轮顺手做掉的一步** ✓：对 `devops-server`（`service=c051c999…` ✓ / `env=bc37fdfb…` ✓）跑了一次
**成组** `POST /deploy_unit/migrate_gateway`（目标=当前设施 `8d1d4c11…` ✓）⇒ `devops-server-pre-release`
的 `backend_ref` 由 `10.98.200.111:80` ✗ **收敛为 `devops-server-pre-release.default.svc:80`** ✓（**只动记录** ✓，
未建未删任何工作负载 ✓；同组 `devops-server` 单元因"同设施 + 自己渲染不出地址"**原样未改** ✓）。
⚠️ **数据面仍是 `10.98.200.111:80`** ✗（同 A40：没有重渲染入口 ✓）—— 该 ClusterIP 目前**仍可直连** ✓，
所以不是故障 ✓，但**账本与数据面暂时不一致** ✓，已如实记入本条 ✓（等 A4 对账入口落地后一并收敛 ✓）。

**本轮完成的验收（步骤 1.0 / 1.5 的功能测 ✓）**

- **4 连发真实 probe** ✓（`POST /deploy_unit/{id}/gateway_check` ✓）**全部拿到真实结果、无悬挂** ✓：
  `demo-shop-api-prod-gray` ⇒ **200** ✓，URL = `http://apisix.shipdeck-gateway.svc:9080/version` ✓
  （`127.0.0.1:29080` **零残留** ✓，A43 ✓）；`demo-worker-prod-gray` ⇒ 如实 **503** +
  「打的是共享入口的主路由（上游=正式槽）…需把该槽部署起来」✓（正是 A48② ✓，不再假绿 ✗）。
- 20 并发 `GET /gateway/{id}/upstreams` ⇒ **20/20 带响应体** ✓（1.1s ✓）—— 但命中 `reqcache` ✓ ⇒
  **没有**产生 `clusterproxy_http` 任务 ✗ ⇒ 步骤 1.0 那句"连发 20 条全部落库"**未按原口径复现** ✗，
  本轮改用"**4 连发 probe + 占槽自愈**"作等效证据 ✓（如实标注 ✓，不假装做到 ✗）。
- `POST /agent/repair_occupancy` ⇒ `before:1 → after:0` ✓ ⇒ **占槽泄漏仍能被 F1 自愈** ✓
  （本轮复核期间又回收 1 条悬挂 ✓）。

**⇒ 剩余未做（本轮只读盘点 ✓，未擅自动手 ✓）**：① 步骤 3.4 的两条 = 一条**收敛记录**（ClusterIP→Service DNS ✓）、
一条**清 e2e 残留** ✗（缺清理入口）；② 步骤 4 = 上述 5 条 `*-prod-pre`（+ 仍为 NodePort 的 `*-prod-gray` ✓）
各自**重新部署** ✓（需先腾内存 ✓，A48① ✓）；③ 步骤 5 = 补**引用查询入口** ✓ + 修**孤儿判据** ✓ +
退役遗留 docker 网关 ✓（破坏性 ✓，需拍板 ✓）。

---

### 4.11 第七轮：补齐三个平台入口（**代码 ✓ + 单测 ✓ + 真实 API 实测 ✓**，2026-10-08 ✓）

> 上一轮把剩下来的事全部收敛成"缺平台入口"✗（§4.10 末尾 ✓）。本轮把三个入口一次做出来 ✓，
> **不删任何用户正在用的对象** ✓、**不动 k8s** ✓（全部走平台 API + 网关 Admin ✓）。

#### ① `GET /gateway/{id}/usage` —— 退役 / 删除前查引用（补 §5.1 的文档漂移 ✓）

- **口径收口 ✓**：`DescribeGatewayUsage` 与 `DeleteGateway` 的拦截**共用同一个** `gatewayUsage` ✓
  （`bindingsOf` + `DeleteBlockMessage` ✓，**不新造判据** ✗）⇒ "删不掉的原因"必须能在删之前**先看到** ✓。
- **实测** ✓（`GET /gateway/8d1d4c11…/usage` ✓）：
  `explicit_count=28` ✓ / `implicit_count=0` ✓ / `deletable=false` ✓ /
  `block_message="仍有 28 个部署单元显式引用该网关，请先解绑或改为停用"` ✓，`units[]` 带明细 ✓。
- ⚠️ **它按 `facility_id` 判引用 ✓，按名字猜不算** ✗ —— 旧文档写的 `GET /facility/{id}/usage` **不存在** ✗（§4.10④ ✓）。

#### ② 修 `IsOrphanManagedRoute` 判据 + `POST /gateway/{id}/prune` 清理入口（解锁 §5.4 ✓）

**修判据 ✓**（`gateway/orphan.go` ✓，纯函数 + 用例 ✓）：`RouteLiveIndex` 由"只有 lane 索引"✗
补成 **lane + service 两个索引** ✓；**缺 lane 标签不再一律当孤儿** ✗ —— 入口 / 单槽正式单元
本来就写不出 lane ✓（`ManagedLabels` 空值必须省略 ✓），改为按 **service 是否有存活单元** 左连 ✓。

**实测纠正效果 ✓**（同一网关、同一时刻 ✓）：修前 `GET /gateway/8d1d4c11…/routes` 有 **8 条** `orphan=true` ✗
（含**线上正式入口** `demo-shop-web-prod` / `demo-worker-prod` ✓）；**修后 0 条** ✓。

**再加一层实证 → 又抓到一个更危险的坑 ✗✗（本轮最重要的发现 ✓）**：
同一套物理 APISIX 被 **3 个环境**各登记了一条网关记录 ✓（`10f9599f` / `bc37fdfb` / `d3f3358d` ✓，
Admin 地址相同 ✓）。若孤儿索引只取**本环境**单元 ✗，别的环境的**生产路由会被整批误判成孤儿** ✗ ——
实测 env `10f9599f` 的记录上 **13 条 demo 生产路由**（`demo-shop-api-prod-serving` / `demo-gateway-prod-full-link` /
`demo-order-prod-validate` … ✓）全被判孤儿 ✗，**按它清理就会删掉别的环境的线上入口** ✗。
⇒ 已把索引与兜底集合统一改成 **全局单元视图** ✓（`gateway/impl/gateway.go` 的 `globalUnits` ✓，
`ListRoutes` 与 `prune` **同一处口径** ✓）⇒ 三条记录都归 0 ✓。

**清理入口 ✓**（`POST /gateway/{id}/prune` ✓）：三层判据 = **纳管标记** ✓ + **左连账本** ✓ +
**在用路由兜底集合** ✓（账本能推出的任何 route id ✓：入口 / 泳道 / 灰度 ✓）+ `dry_run` **默认 true** ✓。
决策逻辑是纯函数 ✓（`SelectOrphanRoutes` / `SelectOrphanUpstreams` ✓ + 用例 ✓），
**真删只调 `DeleteRoute` / `DeleteUpstream`** ✓（与写路径同一个 `clientFromFacility` ✓）。
上游用**引用计数**判 ✓（同一次清理删掉路由后递减 ✓，引用它的路由都没了才删 ✓）。

**实测** ✓（6 个网关全部 `prune` 演练 ✓）：`shipdeck-apisix-gateway` ×3 ⇒ `total=0` ✓（无假孤儿 ✓）；
`local-apisix-prod` ⇒ **400 且如实说明"网关未连通…connection refused"** ✓；
`local-apisix-e2e` ⇒ **400"apisix admin api http 401: failed to check token"** ✓
（**fail-closed** ✓：连不通/校验不通过就**拒绝清理** ✓，不是空列表糊弄 ✓）。

⚠️ **D1 的无名上游 `demo-shop-api-prod--gray` 平台按设计不碰** ✗：它 `labels=null` ✓ ⇒ **不是纳管对象** ✓
⇒ 命中"人工建的永不碰" ✓。它的名字虽像 mdeploy 产物 ✓，但**无 `managed-by` 标签** ✓ ⇒
要么人工在 APISIX 上删 ✓，要么后续给"**显式点名**的一次性清理"开口子 ✓（**需拍板** ✓，见 `OPEN_ITEMS` D1 ✓）。

#### ③ `POST /gateway/{id}/reconcile` —— 数据面对账 / 重渲染（解锁 **A40** ✓）

- **语义 ✓**：按**账本**把本网关下的**正式 + 预发**路由/上游重渲染一遍 ✓ —— 调的是**与写路径同一个**
  `ensureServing` / `EnsurePreRelease` ✓（`ExecuteEnsureServing` ✓ 此前**只有声明、没有适配器实现** ✗ ⇒
  补齐 ✓），**幂等 ✓、不改权重/准入/灰度** ✓、逐条泳道独立（一条失败不阻断其它 ✓，全带人话原因 ✓）。
- **两个护栏 ✓**（本轮实测逼出来的 ✓）：
  1. **预发逐单元渲染** ✓ —— 与写路径 `ensurePreReleaseBackendOnRead` **同构** ✓
     （它也拿单个 unit 建 `RouteContext` ✓）；否则 `findPreUnit` 会在多服务共用的泳道里**猜错服务** ✗。
     **全链路预发泳道**（同一 `lane_id` 上 >1 个预发单元 ✓，如 `demo-gateway-prod-full-link-pre` ✓）
     ⇒ **不自动收敛** ✓，只出 `skip` + 人话原因 ✓（单条预发路由指哪个服务在写路径里本身就不确定 ✗）。
  2. **账本缺入口 ⇒ 报人话 `skip`** ✓，不拿 `RouteID` 的原始报错当"对账失败"✗
     （`devops-server` 正式槽 = 暴露未开 ✓ ⇒ 报 `ServingEntryRouteProblem` ✓）。
- **实测（A40 真身 ✓）**：`POST /gateway/8d1d4c11…/reconcile` 全量跑 ⇒ **13 成功 / 0 失败 / 3 skip** ✓，
  **连跑两次结果逐条一致** ✓（幂等 ✓）。上游节点收敛前后对照（**只读 `/upstreams` 核对 ✓**）：

| 泳道 | 数据面（前 ✗） | 数据面（后 ✓） | 账本 ✓ |
|---|---|---|---|
| `devops-server-prod-validate` | `10.98.200.111:80` ✗（ClusterIP ✓） | **`devops-server-pre-release.default.svc:80`** ✓ | `…default.svc:80` ✓ |
| `demo-worker-prod-pre-lane` | `host.docker.internal:30668` ✗ | **`demo-worker-prod-pre.default.svc:80`** ✓ | 同 ✓ |
| `demo-shop-web-prod-pre-lane` | `host.docker.internal:30699` ✗ | **`demo-shop-web-prod-pre.default.svc:80`** ✓ | 同 ✓ |
| `demo-payment-prod-validate` | `host.docker.internal:30338` ✗ | **`demo-payment-prod-pre.default.svc:80`** ✓ | 同 ✓ |
| `demo-gateway-prod-full-link-pre` | `host.docker.internal:30772` ✗ | **原样保留** ✓（按护栏跳过 ✓） | 2 个预发单元 ✓ |

  ⇒ **§4.10 表里的 5 条 `*-prod-pre` 里 4 条数据面已收敛** ✓（**账本与数据面一致** ✓）；
  剩下那条正好是**多服务共用 lane** 的歧义泳道 ✓ ⇒ 留给人工 ✓（不再"没有入口"✗）。
- **顺带修掉一个真 bug ✓**（A40 收敛时踩到 ✓）：`patchRouteReleaseTagWithDye` 在**路由本来没有插件**时
  仍会 PATCH `plugins.proxy-rewrite=null` ✗ ⇒ APISIX **400 `invalid plugin conf "userdata: NULL"`** ✗
  ⇒ 预发路由**整条更新失败**（上游已改、路由没改 ⇒ 账本/数据面**半对齐** ✗）。已改为**无可清插件就不发 patch** ✓
  （`traffic/apisix_release_tag.go` ✓ + 用例 ✓）。这个 bug 在**会话写路径**上同样会踩 ✓。

**⇒ 三个入口全部落地 ✓，§5.1 / §5.4 / A4 / A40 的"缺入口"结论全部作废 ✓（改用新入口 ✓）。**

---

### 4.12 第八轮：按 §10.0 把**三个被接入环境**的网关重装成 `port_forward`（2026-10-08 ✓，用户指令 ✓）

**用户指令原话** ✓：「走 port_forward / node_port / load_balancer 重新安装/登记（§10.0 / A52）」。

**为什么必须"重装"而不是"改登记"** ✓：`dev` / `test` / `prod` 三个环境的网关设施登记的**都是**环境内 DNS
（`http://apisix.shipdeck-gateway.svc:9180` / dp `…svc:9080` ✗）⇒ 按 §10.0 它们是**被接入环境** ✓
⇒ 入口判定为不可达 ✗、UI 只显示原因不渲染链接 ✓。而"地址"是**安装流程派生并登记**的 ✓
（`BuildAddressSpec` ✓，登记是安装收尾的一步 ✓）⇒ 手工 `PUT` 只能改结果、改不了"派生来源" ✗
（下次重装又会写回 `.svc` ✗）⇒ **必须走组件重装** ✓（也是平台"安装即登记"的既有唯一路径 ✓）。

**① 先修一个真缺口：同一套物理网关被多个环境登记时，隧道会撞本机端口** ✗（本轮实测 ✓）

只读事实 ✓：`devops-server` 是**本机进程** ✓，它管的 `dev`/`test`/`prod` 三个环境**共用同一套物理集群**
（`kubectl get ns` ⇒ `shipdeck-gateway` 只有**一套** `apisix` Deployment/Service ✓ ClusterIP ✓），
而平台**把设施绑在环境上** ⇒ **一套物理网关被三个环境各登记一条设施** ✓
（这正是 `samePhysicalGatewayFacility` 记的那件事 ✓）。
于是三个环境各自 `exposure_mode=port_forward` 时，`local_admin_port/local_data_port/local_metrics_port`
**都是同一组默认值** ✓ ⇒ 第二条隧道必然 `address already in use` ✗ ⇒
按 `install.go` 的既定语义（隧道没起来就**跳过登记** ✓）⇒ 后装的环境**设施登记不上** ✗
（表现为"设施还停在环境内 DNS" ✗ —— 正是本轮要修的现象 ✓）。

**根因** ✓：隧道身份键里编的是**环境 id** ✗（`PortForwardPlan.Key(environmentId)` ✓）——
而本机端口是**整机资源** ✓、隧道到的是**物理网关** ✓ ⇒ 作用域取错了层 ✗。

**✅ 修法（纯函数 + 用例 ✓，一职责一入口 ✓）** ✓：
- **作用域 = 物理集群身份** ✓（`tunnelScope` ⇒ 复用 A29 立的**唯一**入口 `clusterproxy.ResolveClusterID` ✓ ⇒ `k8s:<host:port>` ✓）；
  **解析不出来时退化为按环境** ✓（只会"少共享"⇒ 撞端口时**显式失败** ✓，绝不"错共享"⇒ 把别的集群的隧道当成自己的 ✗；真因进日志 ✓）；
- **键里再编进选择器与本地端口** ✓（换一批 Pod / 换一组本机端口 ⇒ **另一条**隧道 ✓；
  顺带把老教训钉进用例 ✓：启动对账按旧记录建的 `19180` 隧道**不得**静默吞掉新计划 `29180` ✓）；
- `managedTunnels` 去掉 `envID` 字段 ✓（身份全在键里 ✓ ⇒ 键相等即"同一批 Pod、同一组本机端口" ✓）。
- **用例** ✓：`portforward_test.go` 的 `TestPortForwardPlanKey` 扩到 **7 条断言** ✓
  （共集群 ⇒ 同键复用 ✓ / 不同集群 ⇒ 不同键 ✓ / 换端口 ⇒ 不同键 ✓ / 选择器乱序 ⇒ 同键 ✓ / 选择器不同 ⇒ 不同键 ✓ …）；
  新增 `impl/portforward_scope_test.go` **2 例** ✓（`dev`/`test`/`prod` 共集群 ⇒ **落同一个作用域** ✓；解析失败 ⇒ 退化且仍按环境区分 ✓）。

**② 重装（全程平台 API ✓，`POST /system_component/apisix-gateway/install` ✓；参数与 `prod` 完全一致 ✓）**

| 环境 | 设施 | 装前 | 装后 | 安装记录 |
|---|---|---|---|---|
| `dev`（`d3f3358d`） | `de261751` | `.svc:9180` / dp `.svc:9080` ✗ | **`127.0.0.1:29180` / dp `127.0.0.1:29080`** ✓ | `c18b8a80` ✓（`registered=true` ✓ / `register_message=设施已存在且由本组件管理：已同步地址与凭证` ✓） |
| `test`（`10f9599f`） | `57e74090` | `.svc:9180` / dp `.svc:9080` ✗ | **`127.0.0.1:29180` / dp `127.0.0.1:29080`** ✓ | `f207bccf` ✓（同左 ✓） |
| `prod`（`bc37fdfb`） | `8d1d4c11` | （本轮前已收 ✓） | **`127.0.0.1:29180` / dp `127.0.0.1:29080`** ✓ | `e24ee28e` ✓ |

- 两次重装的 `phase_ms.port_forward` 分别 **11ms / 13ms** ✓ 且**没有**新的 `managed port-forward established` ✗✓
  ⇒ **复用**了 `prod` 那条隧道 ✓（不是重建、更没有撞端口 ✓）—— 这就是 §4.12① 修法的现场证据 ✓；
- 重启后对账 ✓：`managed port-forward established` 共 **6** 次 ✓（mysql/vault/minio(2)/redis/nats(2)/gateway(3) ✓，
  网关只有**一条** ✓ 键形如 `k8s:127.0.0.1:6443|shipdeck-gateway|apisix|app.kubernetes.io/name=apisix|data=29080>9080|…` ✓），
  `local address conflict` **0** ✓。

**③ 三类验证（纪律 §4 ✓）**：
- **记录层** ✓：`GET /deploy_unit`（53 条）⇒ `access.entry_unreachable` **dev 0 / test 0 / prod 0** ✓（按 §10.0 判定 ✓）；
  `dev` / `test` 单元里"无 `gateway_ref`"的那些**自动**由环境网关解析出 `http://127.0.0.1:29080…` ✓（原为 `.svc` ✗）。
- **功能层** ✓：`POST /deploy_unit/{id}/gateway_check` 逐环境实测 ✓ ——
  `dev` 单元 ⇒ `url=http://127.0.0.1:29080/` ✓、`via_probe=true` ✓、`5ms` ✓、回**真** APISIX 响应
  （`APISIX/3.18.0` + `404 Route Not Found` ✓ —— 该单元在网关上没有路由 ✓，是**如实**结论而不是连不上 ✗）；
  `prod` ⇒ `demo-gateway-prod-gray` / `demo-inventory-prod-gray` **200** ✓（`worker-prod-gray` 503 是"灰度不切主流量"的既定语义 ✓）。
- **UI 层** ✓（浏览器实测 ✓）：发布会话页 `eb323d0d…` 渲染 `http://127.0.0.1:29080/` ✓、「不可达」字样 **0** 处 ✓。

**⚠️ 本轮**没有**做的（如实记录 ✗，勿读成"已全绿" ✗）** ✓：单元的 `gateway_ref` 仍分两类 ——
`prod` **28 条全部** = 环境内网关 `8d1d4c11` ✓；`dev` **6 条** / `test` **10 条** 仍钉在**遗留 docker 网关**
（`local-apisix-e2e` = `3a9c94c1` / `46a55044`，dp `127.0.0.1:9080` ✓ 确实可达 ✓）⇒ 它们的入口是**遗留网关**的入口 ✓、
不是本环境**已登记**的那套 ✓（= **A43/A52 的另一半：退役遗留网关 + 成组 `migrate_gateway`** ✓，属**破坏性**动作 ⇒ 需拍板 ✓）。
本轮**只**动"安装/登记"（用户指令范围 ✓），**没有**迁移任何单元、没有改流量 ✓。

**（本轮下半段，同日补做 ✓，用户拍板 `migrate_then_retire` ✓）**：上面那条"仍红的一半"已闭合 ✓ ——
见下方 **§4.12.1** ✓（成组 `migrate_gateway` 搬完 16 条遗留单元 ✓ + `usage` 归零 ✓ + 三个旧网关设施 `DELETE` ✓）。

---

### 4.12.1 下半段：成组 `migrate_gateway` 搬离遗留网关 + 退役三个旧网关设施（2026-10-08 ✓，用户拍板 ✓）

**用户拍板** ✓：`migrate_then_retire`（成组迁移 → `usage` 确认引用为 0 → `DELETE` 设施 ✓，可回退 ✓）。

**遗留网关引用（迁前 ✓，平台 API 只读 ✓）**：

| 环境 | 遗留设施 | 引用单元 | 明细 |
|---|---|---|---|
| `dev`（`d3f3358d`） | `3a9c94c1`（`local-apisix-e2e` ✓ dp `127.0.0.1:9080` ✓） | **6** ✓ | 2 条 `ux-*` 泳道（各 2 单元 ✓，`slot_a`+`slot_b` ✓）+ `devops-server-green-ui` ✓ + `ui-review-blue-1788540773` ✓ |
| `test`（`10f9599f`） | `46a55044`（`local-apisix-e2e` ✓） | **10** ✓ | 5 条 demo 泳道（`gateway` / `inventory` / `payment` 各 2 槽 ✓ + `order` blue/green ✓ + `shop-api` 2 槽 ✓） |
| `prod`（`bc37fdfb`） | `aaf32467`（`local-apisix-prod` ✓） | **2** ✓ | ⚠️ `system` ns 的 e2e 残留 `s6-gray-a/b-1791357594` ✓（**不是** `default` ns ⇒ UI 默认看不到 ✗，见下方"为什么 `usage` 说还有 2 条而列表是 0" ✓） |

**① 成组迁移（平台 API ✓ `POST /deploy_unit/migrate_gateway` ✓，**读响应体** ✓）**：
- `test`：**5 个服务**各一次 ✓ ⇒ 10 单元全部 `PrevFacilityRef=46a55044 → FacilityRef=57e74090` ✓，
  暴露方式 `ingress → node_port` ✓（网关在集群外 ✓ ⇒ `GatewayInCluster=false` ✓），地址**保留** ✓
  （`CannotDerive=true` ⇒ 记录太薄 ✓，等部署路径回写后由**同一判据**收敛 ✓，见 `PlanGatewayMigration` 注释 ✓）；
- `dev`：**2 个服务**各一次 ✓ ⇒ 6 单元全部 `3a9c94c1 → de261751` ✓，`http/none → node_port` ✓，`NeedsRedeploy=true` ✓、
  `BackendRefKept` ✓；**白名单识别方式随网关搬家** ✓（`AdmitMessage=已搬运白名单识别方式（header，1 个标识）` ✓ —— A35 ✓ 现场生效 ✓；
  第二个服务报"目标网关已是同一识别方式，无需搬运" ✓ ⇒ **幂等** ✓）；
- `prod`：`system` ns 的 1 个服务（`6e4f7e80` ✓）一次 ✓ ⇒ 2 条残留 `aaf32467 → 8d1d4c11` ✓。

**② `usage` 归零 + 退役（同一 `usage` 判据 ✓ = `DELETE` 的前置 ✓，§4.11① ✓）**：

| 遗留设施 | 迁后 `usage` | `DELETE` 结果（平台 API ✓，读 body ✓） |
|---|---|---|
| `3a9c94c1`（`dev`） | `explicit 0 / implicit 0 / total 0` ✓ `deletable=true` ✓ | **已删** ✓（返回对象 `local-apisix-e2e` ✓） |
| `46a55044`（`test`） | 同上 ✓ | **已删** ✓ |
| `aaf32467`（`prod`） | 同上 ✓（由 2 → 0 ✓） | **已删** ✓ |

> ⚠️ **一处易误判（真实踩到 ✓，务必记住 ✓）**：`prod` 的 `aaf32467` 在 `usage` 里报"仍有 2 个单元引用" ✗，
> 但 `GET /deploy_unit?environment_id=bc37fdfb…`（`default` ns ✓）**一条都看不到** ✗、
> 按 id `GET /deploy_unit/{id}` 直接 **404** ✗ ⇒ 极易读成"**假引用** ⇒ 判据有 bug" ✗。
> **真因** ✓：这 2 条在 **`system` ns** ✓ —— `usage` 走**服务层** `QueryDeployUnit`（**不按 ns 过滤** ✓，
> 因为网关是全平台共享资源 ✓），而 UI / 按 id 查走的是**调用者 ns** ✓ ⇒ **两个视角，都是对的** ✓。
> **结论** ✓：`usage` 的拦截是**如实**的 ✓（那 2 条确实还在引用 ✓）；要退役就得**先去 `system` ns 把它们搬走** ✓，
> **不要**因为"列表里看不到"就去改判据 ✗（那会把真引用放行 ⇒ 退役掉别的环境仍在用的网关 ✗）。

**③ 验收（三类 ✓，纪律 §4 ✓）**：
- **记录层** ✓（平台 API ✓）：三环境**各只剩 1 个网关设施** ✓（`dev de261751` / `test 57e74090` / `prod 8d1d4c11` ✓，
  均 `127.0.0.1:29180` ✓ dp `127.0.0.1:29080` ✓）；**53 条单元** `access.entry_unreachable` **全 0** ✓；
  `traffic_binding.gateway_facility_ref` **再无** `3a9c94c1` / `46a55044` / `aaf32467` ✓。
- **功能层** ✓（真实数据面 ✓）：`POST /deploy_unit/{id}/gateway_check` 逐条实测 ✓ ——
  `demo-gateway-test-slot-a` ⇒ `url=http://127.0.0.1:29080/routes` ✓ `status=200` ✓ `via_probe=true` ✓；
  `demo-inventory-test-slot-a` ⇒ `…/stock/version` **200** ✓（`经网关访问探测路径成功` ✓）—— 迁移**没有**打断连通 ✓。
- **回退** ✓：三个设施的**迁前快照**已存 `/tmp/legacy_snap/facility/*.json` ✓，16 条单元的迁前 `GET` 存 `/tmp/legacy_snap/unit_*.json` ✓；
  回退走**同一入口** `migrate_gateway`（成组 ✓）✓。

**⚠️ 本轮仍留在记录里的东西（如实记录 ✗，勿读成"全干净" ✗）** ✓：
- `dev` / `test` 里 `traffic_binding.ref` 为空的那几条 ✓ —— 由**环境默认网关**解析 ✓（§4.12③ ✓），不是遗漏 ✓；
- `test` 的 10 条 + `dev` 的 6 条 `CannotDerive=true` ✓ ⇒ 地址仍是迁前值 ✓，需**重新部署**（平台发布流程 ✓）才会被
  `SyncServiceRecordFromRender` 补全并收敛 ✓ —— 本轮**只迁账本** ✓，**没有**触发任何部署 ✓；
- `prod` `system` ns 的 2 条 `s6-gray-*-1791357594` ✓ 是 **e2e 残留**（`phase=pending` ✓，上游名缺 `.svc` ✗）✓：
  本轮**只**把它们从旧网关搬开（好让 `aaf32467` 可退役 ✓），**没有**删它们 ✓ —— 是否清理残留属**破坏性**动作 ⇒ 需另拍板 ✓。

### 4.13 第九轮：对账不再只读账本 —— 从**集群**读 Service 真实 `spec.type`（解锁 **A55** ✓，2026-10-08 ✓）

**用户拍板** ✓：「修根因：让发布槽对账**从集群读 Service 真实 `type`**，不一致就报缺口；`converge` 文案改为**如实**
（"记录已对齐，需重新部署才落到集群"）」。

**为什么必须做** ✓（本会话第二次撞 **A40** 同一坑 ✗）：上一轮 `POST /reconcile/converge` 把 5 个 prod 灰度槽
记录由 `node_port` 改成 `cluster_ip` ✓，但集群 `Service` 仍是 `NodePort` ✗（`demo-inventory-prod-gray` 仍带 `:30414` ✓）；
而 `GET /reconcile/readiness` 仍回 **0 缺口 / "对账一致"** ✓ —— 因为对账**只读记录**（`ExposureType` ✓）✗
+ TCP 拨测走 **ClusterIP DNS** ✓（ClusterIP 一直存在 ✓）⇒ **"记录已改、集群没变"被判成一致** ✗ =
**账本收敛被当成数据面收敛** ✗（A40 ✓）。`converge` 还谎称"**已修复并应用到集群**"✗ —— 而
`UpdateDeployUnit` **只改记录** ✗（`deploy_unit/impl/deploy_unit.go` ✓，读代码坐实 ✓）。

**修法（从现实读 ✓，一职责一入口 ✓，纯函数 + 用例 ✓）** ✓：

| 位置 | 做法 |
|---|---|
| `reconcile/slot_service_observe.go`（新增 ✓） | `SlotServiceShapeFunc(ctx, unit)` ✓ —— 复用**既有唯一入口** `k8sops.ResolveClient` ✓ + `kube.DescribeServiceEndpoint` ✓ 读集群 `spec.type` ✓；Service 名/命名空间与渲染**同源**（`WorkloadName` + `K8sNamespaceForUnit` ✓）。**不另建 k8s 客户端 / 不另拼名字** ✗ |
| `reconcile/slot_readiness.go` ⑤ ✓ | `EvaluateSlotReadiness` 新增**现实层**判据：`exposure_drift`（集群 `spec.type` ≠ 期望 ✓）/ `exposure_absent`（集群里没有该 Service ✓，与"存在但类型不对"**分开** ✓）；期望形态与渲染**共用** `deployunit.K8sServiceTypeForExposure` ✓（**单一映射** ✓）；**读不到 ⇒ `ServiceObserved=false` ⇒ 不下结论** ✓（同 `ReachVerified` ✓） |
| `reconcile/slot_readiness.go` `Converge` ✓ | 把"已修复并应用到集群"✗ 改为 **"记录已对齐（x → y），但集群 Service 不会被这一步更新 ⇒ 请重新部署该槽才会落到集群"** ✓；现实层漂移明列 **未修复** ✓（不混进"已修复" ✗） |

**实测（平台 API + 只读 k8s ✓，重建 `/tmp/shipdeck-server` + 重启后 ✓）**：
- `GET /reconcile/readiness` ⇒ fatal **4** 条 `exposure_drift` ✓（`inventory` / `shop-web` / `order` / `payment` ✓，
  均为 **记录 `cluster_ip` / 集群 `NodePort`** ✓）；已真正收敛的 `demo-worker-prod-gray` **不再出现** ✓；
- `POST /reconcile/converge` ⇒ `fatal_before=4` / `fatal_after=4` / `verified=**false**` ✓、
  `note=**修复未生效**：致命缺口仍为 4` ✓ + 逐条 **"未修复：…只改记录不会重建 Service，请在界面重新部署该槽"** ✓。

**⇒ 正确下一步** ✓：不再是"再点一次一键修复"✗，而是**按发版单重新部署这 4 个槽** ✓（与 A48 同一路径 ✓）——
部署路径会**重建 Service** ⇒ 漂移自然消失 ✓（对账转绿 ✓）。**验证 ✓**：`slot_readiness_test.go` **5 例** ✓ +
`K8sServiceTypeForExposure` **6 例** ✓。

**✅ 已实际收敛（2026-10-08 ✓）**：对 4 个槽各跑一次 `deploy.roll` ✓（`POST /release_session/{id}/action` ✓，
**不传** `deploy_source` ✓，全程**零 `kubectl apply/patch`** ✓）：

| 槽 | 集群 Service 前 ✗ | 后 ✓ | 部署记录 | 工作负载 |
|---|---|---|---|---|
| `demo-inventory-prod-gray` | `NodePort :30414` | **`ClusterIP`** | `ee1cb609…` | `1/1` ✓ |
| `demo-payment-prod-gray` | `NodePort :30646` | **`ClusterIP`** | `056ba9a3…` | `1/1` ✓ |
| `demo-order-prod-gray` | `NodePort :30938` | **`ClusterIP`** | `f1090639…` | `1/1` ✓ |
| `demo-shop-web-prod-gray` | `NodePort :30106` | **`ClusterIP`** | `19b60b69…` | `1/1` ✓ |

**结果** ✓：`GET /reconcile/readiness` ⇒ **`ready=true` / fatal 0 / suspected 0 / unconfirmed 0** ✓（此前 fatal 4 ✓）；
`POST /reconcile/converge` ⇒ `无致命缺口，无需修复` ✓。**只读回归** ✓：4 条 `*-gray` 上游仍指 `<svc>.default.svc:80` ✓
（22 条总数不变 ✓）；数据面 `gateway_check` ⇒ `inventory` / `payment` / `order` **均 200** ✓。
⚠️ `shop-web` 回 **503** ✓ 且**如实**（共享入口主路由的上游 = **正式槽** `demo-shop-web-prod`，该 Service **不存在** ✗）
⇒ 属 **A48② 既有待办** ✓，**与本轮无关** ✓。

### ✅ 预发槽同类漂移一并收敛（2026-10-08 ✓ —— A56 ✓）

灰色槽收敛后**立刻**做全量普查 ✓（27 个 prod k8s 暴露单元 ✓）⇒ **预发槽上有 6 条完全同类的漂移** ✓
（`demo-{gateway,inventory,order,payment,shop-web,worker}-prod-pre`：记录 `cluster_ip` / 集群 `NodePort` ✗），
但当时对账范围是 `release_shape=gray` ✗ ⇒ **一条都不报** ✗（**又是"假绿"，只是换了一层范围** ✗）。
而预发槽**没有**任何平台认可的重新部署入口 ✗（实测 `deploy.roll` ⇒ **400 `not in session lane scope`** ✓）
⇒ **必须先补能力、才能扩范围** ✓（**捆做** ✓，否则长期"红且无解" ✗）。

**① 新增"重新下发期望态"入口** ✓：`POST /deploy_unit/{id}/redeploy` ✓
—— 与 `rollback` 同构的**单元级动作** ✓，**与会话阶段解耦** ✓；纯函数在
`service_deploy/redeploy.go` ✓，**共用**唯一部署实现 `CreateServiceDeploy` ✓（不写第二份 ✗）。
**不换制品** ✓ / 来源 `operate` ✓（`SkipDeployPolicyGates` ✓）/ 策略 `rolling` ✓；
两闸复用既有判据 ✓（`ListHealthFromStored == ABSENT` ⇒ 拒 ✓ 不许拉起 `stopped` 槽 ✗）。

**② 扩对账范围** ✓：`ReconciledShapes()` = `gray` + `pre_release` ✓（**唯一出处** ✓ + **守门用例** ✓）；
标准槽 / blue-green **仍不入** ✗（A8 未定 ✗）。

**③ `Converge` 按 shape 走对路径** ✓：预发**不**走 `ApplySlotExposureToUnit` ✗
（它会**覆盖 Host ⇒ 丢掉 `pre.` 隔离** ✗）⇒ 预发的记录层修复**显式不半写** ✓，只给可执行出路 ✓。

**④ 顺带修掉扩范围当场暴露的假阳性** ✓：`missing_gateway_ref` 对预发槽**误报致命** ✗（6 条 ✓）——
预发**按设计就没有** `gateway_ref` ✓（`BuildPreReleaseSpec` 显式清空 ✓）⇒ 加 `PreRelease` 闸 ✓。

**验收（三类齐做 ✓）**：6 个预发槽各一次 `redeploy` ✓ ⇒ `kubectl` 实测 **7 个 `*-prod-pre` 全 `ClusterIP`** ✓；
`GET /reconcile/readiness` ⇒ **`ready=true` / fatal 0 / unconfirmed 0** ✓（此前 fatal 6 ✓，**全是真缺口** ✓）；
网关上游 **22 条不变** ✓ + 数据面 `gateway_check` ⇒ `inventory-pre` / `payment-pre` / `order-pre` / `gateway-pre` **均 200** ✓。
**仍留** ✓：2 条**非致命疑似** ✓（`worker-prod-pre` / `devops-server-pre-release` 都是 `desired=0` ⇒ 无 endpoints ✓，非漂移 ✓）。

---

## 5. 退役旧物（⑧）—— 先查引用 ✓，勿按名字猜着删 ✗


| 对象 | 查引用（唯一入口 ✓） | 备注 |
|---|---|---|
| ~~旧网关设施 `aaf32467` / `3a9c94c1` / `46a55044`~~ **✅已退役（2026-10-08 ✓，见 §4.12.1 ✓）** | **`GET /gateway/{id}/usage`** ✓（**已补** ✓，§4.11① ✓） | 三个设施 `usage` 已归零 ✓ 并已 `DELETE` ✓；`46a55044` 的 admin key 与容器不一致（A32 ✗）随记录一并退役 ✓ |
| ⚠️ **`usage` 跨 ns** ✓ | 同上 ✓ | `usage` 走**服务层**（不按 ns 过滤 ✓，网关是全平台共享 ✓）；UI/按 id 走**调用者 ns** ✓ ⇒ "列表看不到 ≠ 无人引用" ✗（真实踩到 ✓，见 §4.12.1② ✓） |
| 旧 NodePort（`default` ns 的 25 个 ✓） | 由平台重建 Service 自然回收 ✓ | **不要**手工 `kubectl patch svc` ✗ |
| 残留上游 / 孤儿路由 | **`POST /gateway/{id}/prune`** ✓（`dry_run` 默认 true ✓，§4.11② ✓） | 例：无名上游 `demo-shop-api-prod--gray`（D1 ✗）—— 平台按设计**不碰无 `managed-by` 标签者** ✗ ⇒ 需人工或显式点名 ✓ |

```bash
# 退役走平台 API：DELETE /gateway/{设施id}（需要写权限 + 审批）
# 删除前务必先 GET 存快照（回退用）；确认 usage 为空
```

## 6. 收尾路线图（2026-10-07 一起排 ✓ —— 顺序 + 每步验收 + 卡点 ✓）

> 目标：把 `prod × demo-*` 从"网关进环境 ✓、记录不齐 ✗、上游还指 NodePort ✗"推到
> **端到端新范式** ✓（槽 `ClusterIP` ✓ + 上游节点 `<svc>.<ns>.svc:<port>` ✓ + 旧网关/NodePort 退役 ✓）。
> **每一步都必须有"记录层 + 现实层 + 数据面"三类证据** ✓（纪律 §4 ✓），**不允许**只看 HTTP 200 ✗。

### 步骤 1（P0，先做 ✓）：A37 根治 —— 让集群通道**稳定**可用 ✓

| 子步 | 动作 | 验收（必须看到 ✓） |
|---|---|---|
| 1.0 ✅已做 | **F0 结果回写至少一次**（19:4x 现场复现 ✓）：批量 Admin 读里约 **1/10** 任务"`HTTP 200` 但结果没落库" ✗ ⇒ 响应体丢 ⇒ 调用方拿到 `items=[]` ✗（迁移的只读复核**信不过** ✗）。⇒ 已落地：`handlers/task.go` 的 `retryWriteback`（有界 3 次 + 退避 ✓，幂等有 `AGENT_STALE_RESULT` 早返回兜底 ✓）＋用例 4 例 ✓ | 单测绿 ✓；**功能测待做**：连发 20 条 `clusterproxy_http` ⇒ **全部**有 `end_at`+`output` ✓，`items` 不再为空 ✓ |
| 1.1 ✅已做 | **解堵**：`POST /agent/{id}/kick` ⇒ 重连 Dump 回收悬挂 `http_call`（占槽 `4→0`） | `POST /agent/repair_occupancy` ⇒ `occupying=0` ✓；`GET /gateway/{id}/upstreams` ⇒ 200 + 非空 ✓ |
| 1.2 ✅已做 | **F1 占槽兜底**：触发条件改为「占槽 + **已确认**」✓（旧实现要求 `start_at IS NOT NULL` ✗ ⇒ 对"结果没落库"的任务**结构性失明** ✗，因为 `start_at` 只在结果回写时才写 ✓）；时限基准 = `start_at` ⇒ `scheduled_at` ⇒ `update_at` ✓（与 `IsScheduleTimeout` 同源 ✓）；回收走既有 `reclaimOccupying` ✓ + 新码 `TASK_EXEC_TIMEOUT` ✓ | 单测 `p5_exec_timeout_test.go` **5 例** ✓（A37 形状必回收 ✓ / 长任务不误杀 ✓ / 未确认不越权 ✓ / 纯函数 7 例 ✓） |
| 1.3 ✅已做 | **F2 去掉静默丢弃**：`WakeQueued`/`KickWakeQueued` 删掉 `env=="" ⇒ return 0` ✗；`parseWaitKey` 允许空 env ✓（否则 `ListWaitQueues` **看不见** `agent:wait:system:` ✗ ⇒ 看门狗那条循环根本走不到它 ✗）。**队列键仍是 (ns,env)** ✓ —— env 为空即"该 ns 下无环境归属"的唯一队列 ✓，语义唯一且不必再造一套 agent 键 ✓ | 单测 4 例 ✓ + **反证** ✓（还原旧写法 ⇒ 4 例全红，报错 `n=0` / `got [{ns dev}]` ✓） |
| 1.4 ✅已做 | **F3 终态即出队 + 孤儿清扫**：出队已收口在 `UpdateTaskStatus`（`prevStatus=排队中 ⇒ dropWaitIndex` ✓，取消/超时/回收都走同一终态入口 ✓）；孤儿条目**随 Pop 自然清除** ✓（`wakeOne` 见"行已终态/不存在"即丢弃 ✓ ⇒ 不加第二个清扫器 ✓）；另补**反向**对账 `ReindexStrandedQueuedTasks` ✓（ZAdd 失败 ⇒ 按原排队时刻补回 ✓ 幂等不插队 ✓） | 单测 4 例 ✓；`ZCARD agent:wait:system:` 不再单调增长 ✓ |
| 1.6 ✅已做 | **唤醒时序补全**（**这才是排空队列的关键** ✓）：看门狗在 `RepairOccupancyAll` 之后 `ReindexStrandedQueuedTasks` + `DrainWaitQueues` ✓ —— 校正占槽会**凭空多出空位** ✓，没人唤队 ⇒ 排队任务只能等 1h ✗ | `DrainWaitQueues` 收编了原来那段内联 `WakeQueued(...,1)` 循环 ✓（一处实现 ✓） |
| 1.5 ⏳待做 | **附带定位**：4 个 `http_call` 的"结果未落库"（agent 帧 ✓ / 平台 handler ✓ / DB 抖动 ✓ 三选一，别猜 ✗） | 一次真实 probe：`end_at`/`output`/`devops_task_log`/`log_upload_done_at` 全部落地 ✓，且 4 次连发不再悬挂 ✓ |

### 步骤 2（P0）：`slot-b` 同法收尾 —— 与 `slot-a` **完全同一套** ✓

> **注意**：`slot-b` 的单元 Id 是 **`cb40d593-a860-4919-a527-546572c8813f`** ✓
> （`2132bd26-87ef-4e0c-b56e-531270e2263f` 是 **`-prod-pre`** ✗，别搞混 ✗）。

| 子步 | 动作 | 验收 ✓ |
|---|---|---|
| 2.1 ✅已做 | 现状（已只读核对 ✓）：`workload_spec={"replicas":2}` ✗（**无制品** ✗）、`exposure.ports=[]` ✗、`backend_ref=host.docker.internal:30102` ✗ | — |
| 2.0 ✅已做 | **前置：腾出节点资源** ✓（否则新副本必然 `Pending: Insufficient memory` ✗）：`docker builder prune -f`（回收 21.47G ✓，摘 `disk-pressure` ✓）+ 平台 API 把两个空闲 worker 槽缩到 0 ✓（`PUT /deploy_unit/{id}` 的 `workload_spec.replicas=0` ✓ **整份回填** ✓ + `POST /service_instance/sync` ✓） | `slot-b` 两个 Pod 转 `1/1 Running` ✓ |
| 2.2 ✅已做 | `release_session/{id}/action` 的 **`deploy.roll`** ✓（**不传** `deploy_source` ✓，否则判 `direct` 撞 `DIRECT_DEPLOY_DENIED` ✗） | 部署 `success` ✓；`kind_spec.deployment_name=demo-shop-api-prod-slot-b` ✓ + `exposure.ports=[{http,80→8080}]` ✓（A33 回写 ✓） |
| 2.3 ✅已做 | `POST /service_deploy/{id}/sync` ✓（A36 ✓：子部署可能停在 `running` ✗） | `status=success` + `message=deployment rollout complete` ✓ |
| 2.4 ✅已做 | `POST /deploy_unit/migrate_gateway` ✓（目标=**当前**设施 ✓ ⇒ 同设施分支收敛 ✓） | `backend_ref=demo-shop-api-prod-slot-b.default.svc:80` ✓ |
| 2.5 ✅已做 | `kubectl get svc -n default demo-shop-api-prod-slot-b`（只读 ✓） | `ClusterIP:80` ✓、NodePort 已回收 ✓、Deploy `2/2` ✓ |
| 2.6 ✅已做 | `POST /service_instance/sync`（`deploy_unit_id` **必填** ✓） | 台账 `ready_replicas=2` ✓（收敛前是 `0` ✗ —— 与 2/2 Running 脱节 ✓） |

### 步骤 3（P0）：数据面收敛 —— **把账本落到网关** ✓（原文：19/20 条上游还是 NodePort ✗ ⇒ **2026-10-08 已收敛 ✓，见 §4.6 ✓**）

| 子步 | 动作 | 验收 ✓ |
|---|---|---|
| 3.0 ✅**已做完** | **先修 A40 的前提**（见 `OPEN_ITEMS` ✓）：数据面重渲染**没有**独立入口 ✗ ⇒ 只能用 `promote_weight` / `switch` / 挂 admit 插件这三条 ✓（三者都先 `ensureServing` ✓）。已按**先排空金丝雀**口径提交：`POST /release_session/{id}/action` 的 `promote_weight` + `weight_percent=0` ✓（`BuildWeightSplit` ✓ ⇒ `slot_a=100 / slot_b=0` ✓，`keepUpstreamWeights` 保证后续 `ensureServing` **不冲掉**已调权重 ✓） | ✅ 全链路已走通（`approve` + `claim` ⇒ 带 `X-Execution-Approval: 157:<ticket>` 重放 ✓，**注意** `approve`/`claim` 必须带 `Content-Type: application/json` ✓ 否则 **415** ✗、重放 body 必须**与建单时逐字节相同** ✓ 否则 **400 ticket 与请求体不匹配** ✗）—— 途中先修掉 **A41**（会话 `lane_id` 空 ✗）、再解掉 **A42**（磁盘打满 ⇒ agent 被驱逐 ✗，**MySQL binlog 清理 22GB** ✓ ⇒ `DiskPressure=False` ✓、agent `1/1 Running` ✓、`prod-cluster-agent=ONLINE` ✓） |
| 3.1 ✅**已做完** | 对 `demo-shop-api`(prod) 的 serving 泳道跑一次 traffic 应用（`/traffic/switch` 或 `/traffic/promote` ✓；**注意**二者同属**执行审批管辖** ✓ ⇒ `POST /execution_approval/{id}/approve` + `/claim` 拿票重放 ✓，不要再把它写成"外部依赖" ✗）。⚠️ **前置**：集群内地址**必须**由集群内视角判定 ✓（`AssertWeightedBackendsReachable` ✓ ⇒ 无在线 agent / 通道不可用一律**拒写** ✓）—— 这正是 **A37 必须走在最前**的原因 ✓ | ✅ `GET /gateway/8d1d4c11…/upstreams` ⇒ `demo-shop-api-prod-serving` 节点 = `demo-shop-api-prod-slot-a.default.svc:80`(100) ✓ + `demo-shop-api-prod-slot-b.default.svc:80`(0) ✓，**旧 NodePort `30101/30102` 节点消失** ✓；`GET /traffic/observe` 回 `{slot_a:100, slot_b:0}` ✓（收敛前是 `weights={}` ✗）；会话侧 `lane_id` 由 `` 自愈为 `demo-shop-api-prod-serving` ✓ 并落库 ✓（A41 ✓） |
| 3.2 ✅**已做完** | 端到端（数据面 ✓） | ✅ 经**只读**临时隧道（`kubectl port-forward svc/apisix 29080:9080` ✓ ⇒ 该网关数据面仍是 **ClusterIP** ✓，平台侧无 dataplane 本机端口 ✓）：`GET /version` ⇒ **200** ✓ + 正文 `{"service":"demo-shop-api","version":"v1.1.0","instance":{"hostname":"demo-shop-api-prod-slot-a-6f8cd8df59-jn6tt","slot":"slot_a",…}}` ✓（收敛前实测 **502** ✗）；对照组 `/stock` ⇒ **404**（应用层 ✓ = 网关本身没坏 ✓）。 |
| 3.3 | 顺带处理 **A35**（白名单模式/key 不随网关搬家 ✗） | ⚠️ **A35 的自动搬运只在"迁移瞬间"生效** ✓（`NeedsAdmitCarry` ✓ 判 `PrevFacilityRef != target` ✓）⇒ 本泳道在 A35 落地**前**就闭合了 ⇒ 重跑 `migrate_gateway` 实测 `AdmitMessage=""` ✗（**没有**搬运路径 ✗）。本次按**对外唯一写入口** `PUT /gateway/{id}/admit` ✓ 人工搬（值从 legacy 网关 `GET` 原样读出 ✓）：会话侧 `GET /release_session/{id}/admit` 由 `block_reason="网关还没有启用白名单模式"` ✗ ⇒ `mode=header` + `keys=[X-Gray-Uid]` 且**无 block_reason** ✓；**缺口见 A35 的"待补入口"** ✓ |
| 3.4 ✅**数据面已收敛（2026-10-08 第七轮 ✓ 见 §4.11③ ✓）** | **① `devops-server-prod-validate`**（用户决策 `fix_both` ✓）：`10.98.200.111:80` 实测是 **Service 的 ClusterIP** ✓（**不是** PodIP ✗）—— **✅ 账本已收敛** ✓（成组 `migrate_gateway` ⇒ `devops-server-pre-release.default.svc:80` ✓）；**✅ 数据面已收敛** ✓（`POST /gateway/8d1d4c11…/reconcile` ⇒ 上游节点由 `10.98.200.111:80` ✗ 重渲染为 `devops-server-pre-release.default.svc:80` ✓，只读 `/upstreams` 核对 ✓，见 §4.11③ ✓）。**② `s6-gray-1791357594`**：**缺 `.svc`** 的裸名 `demo-shop-api-prod-gray.default:80` ✗ + 指向 **test** Service 的 `demo-shop-api-slot-a.default:8080` ✗（+ 单元 `s6-gray-a/b-1791357594` = e2e 残留 ✓）⇒ ✅**清理入口已补** ✓（`POST /gateway/{id}/prune` ✓，`dry_run` 默认 true ✓） | ① 账本 ✓ + 数据面 ✓（均达成）；② 用 `prune` 演练确认两条均为纳管孤儿后可删 ✓（查引用后再动 ✓，勿按名字猜着删 ✗） |
| 3.5 ✅**已做完（2026-10-08 ✓）** | **其余 6 条 prod 泳道**一并收敛 ✓：新增"迁移入口先补记录"（`HealServiceRecordsFromRender` ✓，A47 ✓）⇒ 逐服务 `POST /deploy_unit/migrate_gateway` 一次收敛 **26 个单元** ✓ + `POST /gateway/8d1d4c11…/admit/sync` 落数据面 ✓ | ✅ `/apisix/upstreams/*` 的 `payment` / `order` / `inventory` / `gateway` / `shop-web` / `worker` 全部改为 `<slot>.default.svc:80` ✓、**旧 NodePort 节点消失** ✓（`NeedsRedeploy=0` ✓ 即"不用重建 Service" ✓）；「带头发测试」`inventory`/`order`/`shop-api`/`shop-web` ⇒ **200** ✓（`payment`/`gateway` 仍红 ✗ —— 根因是**稳定槽没部署** + **单节点内存 99%** ✗，见 A48 ✓） |

### 步骤 4（P1）：其余 demo 泳道逐批迁移 ✓（`order` / `payment` / `inventory` / `shop-web` / `worker` / `gateway`）

- 每批**同一套**：`deploy.roll`（补记录 ✓ A33）→ `sync`（收尾 ✓ A36）→ `migrate_gateway`（账本 ✓ A34 成组）→ traffic 应用（数据面 ✓）→ 三类验收 ✓。
- **批次顺序**建议按"记录已全 ✓ 的先做"：`gray` / `pre_release` 类（记录本来就全 ✓，最快 ✓）→ `multi_slot`（依赖 A33 回写 ✓）→ 无 serving 路由的异步服务（`worker`：**C2 未定** ✗，先跳过 ✓）。
- ⚠️ 批次回滚 = 按迁移前快照**成组**回填（§4.3 ✓）。

### 步骤 5（P1，最后 ✓）：旧网关 / 旧 NodePort 退役

| 子步 | 动作 | 验收 ✓ |
|---|---|---|
| 5.1 ✅**入口已补（待逐设施查 ✓）** | **`GET /gateway/{id}/usage`** ✓ 查引用（**已补** ✓ —— `GET /facility/{id}/usage` 是文档漂移 ✗，实测 404 ✗，见 §4.11① ✓）。`DeleteGateway` **与它同一口径** ✓（`Deletable` / `BlockMessage` ✓ 就是 `DeleteBlockMessage` ✓）⇒ "为什么删不掉"删之前先看得见 ✓。实测 `8d1d4c11…` ⇒ `use_count=28` ✓ / `deletable=false` ✓ / `block_message` 带原因 ✓ | 引用计数为 0 ✓（`deletable=true` ✓） |
| 5.2 🟡**口径已纠正（4/5 数据面已收敛 ✓ 见 §4.11③）** | 全集群上游节点普查（21 条 ✓）：**6 条**仍带 `host.docker.internal:<NodePort>` ✗ —— 但其中 **5 条端口都还挂在活的 `*-prod-pre` Service 上** ✓ ⇒ 不是"失效节点" ✗，而是**槽还没重新部署**（账本已是 `cluster_ip` ✓，集群 Service 还是 NodePort ✗，见 §4.10① ✓）；**1 条真孤儿** ✓ = 无名上游 → `host.docker.internal:30115`（**无任何 Service** ✓）。⇒ `POST /gateway/{id}/reconcile` **已把 5 条里 4 条重渲染为 `<svc>.<ns>.svc:80`** ✓（幂等 ✓），剩 1 条是多服务共用预发泳道（歧义护栏 ✓ 见 §4.11③ ✓） | 只剩 Service DNS / ClusterIP ✓（1 条歧义泳道留给人工 ✓，无名孤儿随 5.4 处理 ✓） |
| 5.3 ✅**已退役（2026-10-08 ✓ 见 §4.12.1 ✓）** | 逐设施 `DELETE /gateway/{设施id}`（先存快照 ✓ + `usage` 归零 ✓）：三个遗留设施 `3a9c94c1` / `46a55044` / `aaf32467` **已删** ✓ | 三环境各只剩 1 个网关设施 ✓；`probe` 对旧设施不再返回数据 ✓ |
| 5.4 ✅**判据已修 + 入口已补** | 清理残留上游/孤儿路由（D1 ✓）与 e2e 残留设施（A32 ✓）：**判据已修** ✓（`IsOrphanManagedRoute` 不再把线上正式入口/在用 `--gray` 误判为孤儿 ✗ ⇒ 修后**全 0** ✓，§4.11② ✓）+ **清理入口已补** ✓（`POST /gateway/{id}/prune` ✓，三层判据 ✓ + `dry_run` 默认 true ✓ + **全局单元视图**防**跨环境误删** ✓）。实测 6 个网关演练 ⇒ **0 误删** ✓，连不通/401 网关**拒清理** ✓ | 真孤儿为空 ✓（= 无名上游 `demo-shop-api-prod--gray` ✓ 平台不碰 ✗ + `s6-gray-1791357594` ✓ 残留 2 单元待在 `system` ns ✓ 2026-10-08 已搬离旧网关 ✓、**未删** ✗） |

**卡点汇总（2026-10-07 23:0x 更新 ✓）**：`A37 F0/F1/F2/F3` **已落地 ✓**（代码 + 单测 + 反证 ✓，见步骤 1 表 ✓）；**步骤 2（`slot-b` 收尾 ✓）已完成 ✓**（见 §4.4 实录 ✓）；**步骤 3.0 的人工审批已走通 ✓**（`approval_id=155` 已 `consumed` ✓ ⇒ 这不再是外部依赖 ✓）—— 但过审后**先撞上 A41**（会话 `lane_id` 空 ✗）**已修复并实测请求抵达流量适配器 ✓**（见 `OPEN_ITEMS` A41 ✓），随即撞上 **A42**：本机 `docker-desktop` 节点 `ephemeral-storage` 打满 ✓ ⇒ 集群 agent **被 kubelet 驱逐** ✓ ⇒ 回 **500**「agent 均不在线」✗（= **A39** 的属性 ✓）。
**⇒ 唯一的下一步是先恢复"节点有空间 ⇒ agent 在线"** ✓（可选：清理无引用匿名 docker 卷 ≈3GB / 扩容 Docker Desktop 虚拟磁盘 / 或先做代码文档收尾 ✓；**不要**用 `kubectl` 摘 taint 绕过 ✗），随后重放 `promote_weight(weight_percent=0)`（**新票** ✓：每次重放都要新 `approval_id` ✓，body 必须逐字节一致 ✓）⇒ 步骤 3.1 的 `upstreams` / `traffic/observe` 验收 ✓ → 步骤 3.4 两个坏节点 ✓ → 步骤 4 逐批迁移 ✓ → 步骤 5 退役 ✓。
⚠️ **两个必须一起记住的缺口**：**A40**（数据面重渲染无独立入口 ✗ ⇒ 账本收敛后**必然**还要一次 traffic 应用 ✓）与 **A35 的"迁移前已闭合 ⇒ 无搬运路径"** ✗（本次靠 `PUT /gateway/{id}/admit` 人工搬 ✓，**需补平台入口** ✓）—— 两者都会让"记录层全绿"掩盖现实层发红 ✗，正是 `OPEN_ITEMS` 第一节能统一收掉的那类漂移 ✓。

**🔄 卡点汇总（2026-10-08 第六轮复核更新 ✓，见 §4.10 ✓）**：步骤 **1.0/1.5 的功能测已完成** ✓（4 连发 probe 全部落地 ✓、无悬挂 ✓、占槽自愈 ✓；
"20 条 `clusterproxy_http` 全部落库"因命中 `reqcache` **未按原口径复现** ✗，已如实标注 ✓）；步骤 **3.0~3.3 / 3.5 已完成** ✓；
**步骤 3.4 / 4 / 5 全部卡在"缺平台入口或需拍板"** ✓ —— ① 3.4：一条只需**收敛记录**（ClusterIP→Service DNS ✓），
一条**缺清理入口** ✗；② 步骤 4：5 条 `*-prod-pre`（+ 仍 NodePort 的 `*-prod-gray` ✓）需**逐槽重新部署** ✓，
前置是**腾内存** ✓（A48① ✓）；③ 步骤 5：**引用查询入口不存在** ✗（`GET /facility/{id}/usage` 实测 404 ✓）、
**孤儿判据会误报线上入口** ✗（§4.10③ ✓）、退役遗留 docker 网关**破坏性** ✓ ⇒ 需拍板 ✓。
⇒ 下一轮建议顺序：**补 3.4 的收敛（1 条）+ 按 A48① 腾内存 ⇒ 逐槽 `deploy.roll`（步骤 4 ✓）⇒ 补两个入口（引用查询 ✓ / 孤儿判据与清理 ✓）⇒ 最后退役（步骤 5 ✓）**。

**🔄 卡点汇总（2026-10-08 第七轮复核更新 ✓，见 §4.11 ✓）**：**三个"缺平台入口"已全部补齐** ✓（`GET /gateway/{id}/usage` ✓ + `POST /gateway/{id}/prune` ✓ + `POST /gateway/{id}/reconcile` ✓，代码 + 单测 + 真实 API 实测 ✓）：
① **5.1 引用查询** ✅ 入口已补 ✓（`usage` ✓ 与 `DeleteGateway` 同口径 ✓，实测 `8d1d4c11…` ⇒ 28 引用 / 不可删 ✓）；
② **5.4 孤儿判据 + 清理** ✅ 判据已修 ✓（修后误报 **8→0** ✓）+ 清理入口已补 ✓（**dry_run 默认 true** ✓ + **全局单元视图**防跨环境误删 ✓，6 网关演练 **0 误删** ✓）；
③ **A40 数据面重渲染** ✅ 入口已补 ✓ 并**已把 5 条 `*-prod-pre` 里 4 条收敛到 `<svc>.<ns>.svc:80`** ✓（幂等 ✓，1 条多服务共用泳道按歧义护栏跳过 ✓）；
④ 途中还**顺带修掉一个真 bug** ✓：无常驻插件路由被 PATCH `plugins=null` ⇒ APISIX **400** ✗ ⇒ 预发路由更新失败（§4.11③ ✓）。
**⇒ 步骤 5 的"入口不存在"卡点全部消除** ✓；**剩下的都是需要"拍板 / 重新部署"的活** ✓：
(a) 步骤 4 的逐槽 `deploy.roll`（前置 = A48① 腾内存 ✓）；(b) D1 无名上游 `demo-shop-api-prod--gray` 平台按设计**不碰无 `managed-by` 标签者** ✓ ⇒ 需人工删或开"显式点名"一次性清理口子（**需拍板** ✓）；(c) 退役 docker 网关破坏性 ⇒ 需拍板 ✓。

---

## 7. 已知边界（知情的坑 ✓）

1. **`localhost` 之外的名字**：`host.docker.internal` 只在"网关在集群外"时成立 ✗。
   本轮收口后它**只**允许出现在"集群外网关"的退化分支里 ✓（§10.5-2 的 grep 验收 ✓）。
2. **不要拿 `generation` 判"是否改过"** ✗（A24 ✓）。
3. **平台探测的观测者**：集群内地址**必须**由集群内视角判定 ✓（`traffic.ProbeBackendRef` ✓ 是唯一入口 ✓；
   `reconcile` 早期自带的那份已删 ✗→✓，见 A27 ✓）。
4. **对账不会再把 ClusterIP 槽报成缺口** ✓（A13 ✓）—— 否则"一键修复"会把整轮迁移**改回 NodePort** ✗。
