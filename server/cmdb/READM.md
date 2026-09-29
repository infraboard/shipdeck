# 资源中心（CMDB）

当前已接入模块：

- [环境管理](./environment/README.md) — 逻辑部署环境（治理边界）
- [环境生命周期状态机](./environment/LIFECYCLE.md)
- [环境公共设施](./facility/README.md) — **接入通道**（含多套集群、流量网关、DNS；凭证→Secret）
- [通用资源池](./resource/README.md) — **多云统一资源**（CRUD；同步 Job 调 API 录入）
- [域名管理](./domain/DESIGN.md) — **域名业务面**（Zone/Binding/对账）；云同步唯一走 [`plugins/tencent_sync/domain`](../../plugins/tencent_sync/domain/)

> **资产同步**产出的是**资源**（EC2 / RDS / SaaS / K8s Workload…），不是公共设施。  
> 同步适配在 Job / `plugins/*_sync` 内完成，调用 Resource API 写入；手动录入为兜底。  
> **云商账号**不单独建实体：在环境「运行平台」关联 Secret（`cloud_account_secret_id`，用途 `cloud_account`），并设置安全等级。

## 分层

```text
Environment          治理边界（可见性 / 审批 / 生命周期）
  ├── account_id + cloud_account_secret_id → 云账号标识 + 凭证 Secret
  ├── Facility       公共设施 = 共享接入点 / 服务目录（DNS、K8s、网关、跳板、监控…）
  ├── Resource       多云统一资产（列 + 标签侧表 + 多 IP 侧表）
  │     └── Allocation  分配到单一 Namespace（自动/手动）→ 二次分配（公用/应用独占）
  └── Domain         平台级 DNS Zone / Record（Pull 纳管；不依赖 Environment 拥有 Zone）

Secret               敏感真源（secret_kind / security_level）
同步 Job             拉云 → normalize → Resource API（主流录入）
```

| 概念 | 是什么 | 不是什么 |
|------|--------|----------|
| **公共设施** | 环境共享的接入点（怎么连） | 不是云商账号；不是同步出来的 EC2/RDS |
| **云商账号** | 环境运行平台上的账号标识 + 关联的 Secret | 不是公共设施；不是独立 CMDB 实体 |
| **资源** | 多云统一可盘点对象（同步主流 / 手动兜底） | 不是「再登记一套设施」；不为每云产品建表 |
| **域名 / DNS** | 平台级 Zone + RR 镜像与有限写回；供网关 Host 对账 | 不是网关路由表；不是 Resource `type=domain` 行当控制面 |
| **分配** | 资源从环境池归属到一个空间，再公用或应用独占 | 不是多空间共享同一资源行；冲突需人工 |

生产环境：建议 ≥2 套同构 Kubernetes 设施且同 `pool`（页面提示，不阻断部署）。
