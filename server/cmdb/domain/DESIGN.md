# 域名管理（domain）

> **状态：架构定稿（1A + 2A）· 同步规范对齐 Resource 插件**  
> **动机**：域名与 DNS 解析是独立控制面；网关 Route `hosts[]` 只是 L7 匹配条件。  
> **登记面**：`Facility kind=dns`（DNS/云账号接入点 + 凭证）。  
> **同步面**：**仅** `plugins/tencent_sync/*`（与 lighthouse 同一套资源同步规范）。  
> **业务面**：本模块 `cmdb/domain`（Zone 纳管、HostBinding、gateway 对账等扩展）。  
> **消费面**：`mdeploy/gateway` 等只调 `DomainService`，不直连云商 SDK。

---

## 0. 硬规则：同步唯一标准 = 插件

> **所有云资源同步的唯一标准**：适配在 `plugins/*_sync`，经平台 Upsert API 落库；**cmdb 主仓不内嵌云商 SDK、不做拉云分页。**  
> **除同步外的业务能力**：在 `cmdb/<业务域>` 独立扩展（本模块即域名业务域）。

| 层 | 放哪 | 例子 |
|----|------|------|
| **同步** | `plugins/tencent_sync/domain` | `DescribeDomainNameList` → `PUT /resource/upsert`（`type=domain`）；解析记录 → `POST /domain/zones/{id}/apply_records` |
| **业务** | `cmdb/domain` | Zone 纳管、HostBinding、`CheckGatewayHosts`、有限写云编排（经插件/Job，不手写 TC3） |
| **盘点** | `cmdb/resource` | `type=domain` 行（已购域名镜像） |
| **接入** | `cmdb/facility` `kind=dns` | 凭证与 Provider 登记 |

**禁止**：

- 在 `cmdb/domain` 内维护第二套拉云客户端（手写 TC3 / 直引腾讯云 SDK）
- 为域名再发明一套「非 Resource 同步」规范（两套标准）
- gateway / resource 包内嵌 DNSPod Client

与 lighthouse 对齐：一套 `sync.Run`，Docker Job 与平台触发共用；密钥与 API Token 由编排注入。

---

## 1. 决策摘要

| 项 | 定稿 |
|----|------|
| 归属 | [`server/cmdb/domain`](.)；产品归「资源中心」 |
| Zone 边界 | **1A 平台/组织级**：Zone 跨环境共用 |
| 同步 | **2A 云商 Pull 为准**；执行方 = **插件**，落库 = Resource / Domain Apply API |
| 身份 | DNS Provider 复用 `Facility(kind=dns)` |
| SDK | **只在插件** `go.mod` |

腾讯云两个产品 API（**同一插件内完成**，不是两套规范）：

| 云 API | 用途 | 落点 |
|--------|------|------|
| `domain.tencentcloudapi.com` `DescribeDomainNameList` | 已购域名盘点 | `Resource type=domain category=tencent_domain` |
| `dnspod.tencentcloudapi.com` `DescribeRecordList` | 解析记录 Pull | `POST /domain/.../apply_records` |

---

## 2. 三层模型

```text
登记面  cmdb/facility  kind=dns
同步面  plugins/tencent_sync/domain   ← 唯一拉云入口（官方 SDK）
盘点面  cmdb/resource  type=domain
业务面  cmdb/domain                   ← Zone / Binding / 对账 / 触发同步 Job
消费面  mdeploy/gateway               ← DomainService.CheckGatewayHosts
```

---

## 3. 归属层（IA）

| 层 | 管什么 | 谁改 |
|----|--------|------|
| **平台** | DNS Facility、同步 Job、根 Zone 纳管 | 平台运维 |
| **环境** | 解析目标（网关 dataplane）；同步用环境/凭证通道 | 环境设施维护者 |
| **空间/应用** | HostBinding | 空间管理员 |
| **网关** | Route hosts + DNS 摘要 | 发布/网关模块 |

**非目标（第一期）**：证书、CDN、Desired-State 全面 Push（2B）、主仓内嵌 SDK。

---

## 4. 核心对象（业务面）

| 对象 | 表 | 说明 |
|------|-----|------|
| DomainZone | `cmdb_domain_zones` | 平台级 Zone；`facility_ref`；sync_* 由 Apply/Job 回写 |
| DnsRecord | `cmdb_dns_records` | 插件 Apply 写入的 RR 镜像 |
| HostBinding | `cmdb_host_bindings` | 消费意图；漂移只标记不覆盖云 |

Resource `type=domain`：**盘点真源之一**（插件 Upsert）；Zone 纳管可关联 apex，但不把 RR 塞进 Resource Attrs。

---

## 5. 同步语义（2A · 插件执行）

1. 运行 `tencent_domain_sync` Job（或环境资产同步对接同 Job）  
2. 插件：拉已购域名 → `PUT /resource/upsert`  
3. 插件：按 apex 拉 DNSPod 记录 → `POST /domain/zones/apply`（按 apex 找或建 Zone，再 apply records）  
4. 本地以云为准；云侧消失的 RR → `phase=missing`  
5. Drift：HostBinding 期望与本地记录不一致 → 标记，不静默改云  

`POST /domain/zones/{id}/sync`：**提交**同步 Job（与 `POST /resource/{id}/sync` 同构），**不**在进程内调云。

有限写云（Upsert/Delete Record）：业务 API 编排，执行仍走插件能力（后续 `write` 模式）；第一期 Pull 优先。

---

## 6. DomainService

```go
type Service interface {
    QueryZones / DescribeZone / CreateZone / DeleteZone
    SyncZone          // 提交插件 Job，非进程内拉云
    ApplyZoneSync     // 插件入站：回写 Zone + RR 镜像（2A）
    QueryRecords / DescribeRecord
    ResolveHostname / CheckGatewayHosts
    BindHostname / UnbindHostname / QueryBindings
}
```

依赖：`mdeploy → cmdb/domain → facility/secret`；**domain 不 import 腾讯云 SDK**。

---

## 7. 与 gateway

| 动作 | 模块 |
|------|------|
| 拉域名/解析 | 插件 |
| Zone / Binding / 对账 | domain |
| routes `dns_status` | gateway → `CheckGatewayHosts` |

---

## 8. HTTP（业务面）

前缀：`/api/devops-server/v1/domain`  
权限：`cmdb.domain:read` / `cmdb.domain:manage`  
插件入站：`POST /zones/apply`（OpenAPI + manage 权限，与 resource upsert 同级开放策略）

---

## 9. 反例

- cmdb 内嵌 TC3 / 腾讯云 SDK 做 Pull  
- 为 DNS 再开第二套「非插件同步」管道  
- 把 RR CRUD 塞进网关 Tab  
- Resource 行内嵌整表 RR 当控制面  

---

## 10. 前端 IA（产品入口）

> 主入口唯一；网关只摘要 + 跳转，禁止复制完整域名表单。

| 入口 | 路径 / 位置 | 职责 | 谁改 |
|------|-------------|------|------|
| **域名管理（主入口）** | 资产中心 → `/resource/domains` | Zone 列表 / 纳管 / 同步 / RR 镜像 / Binding | 平台运维（`cmdb.domain:*`） |
| Zone 详情 | `/resource/domains/:id?tab=` | Tab：概览 · 解析记录 · Host 绑定 | 同上 |
| 纳管 Zone | `/resource/domains/create` | 独立表单：apex + DNS Facility + 可选立即同步 | manage |
| **网关（消费面）** | 网关详情 → 路由 Tab | `dns_status` 标签 + 问题 Host 提示 + 跳转域名管理 | 只读摘要，不改 RR |
| **定时任务（周期同步）** | 研发交付 → `/develop/schedules`（调度归属 **system**，`is_public`） | 目标 Job=`tencent_domain_sync`；覆盖 `environment` / `facility_ref` / `instance_ids` | 平台运维；与 Zone「立即同步」共用插件 |

**菜单**：`ResourceSystem` →「域名管理」（`DomainZoneList`，`ui.cmdb:domain` ← `cmdb.domain:read`），排在环境与网关之间。

**同步触发（两入口，同一 Job）**

| 入口 | 行为 |
|------|------|
| Zone 详情「同步」 | `POST /domain/zones/{id}/sync` → `RunAssetSync`（自动填 apex / facility / secret） |
| 定时任务 | 归属 **system**（`labels.purpose=resource_sync`，公开）；`target_type=job` + `input_params` |

**非目标（UI）**：网关内 RR CRUD；空间详情再塞一套完整域名表；为 DNS 再拆空 Tab。
