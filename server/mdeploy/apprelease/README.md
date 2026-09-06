# 应用发布（apprelease）

> 状态：**P0–P3 已关单**；**P3+ 进行中** — 发版通知 Webhook 已落地；**空间发版策略已迁出 extras**（见 [SPACE_DELIVERY_SETTINGS.md](../SPACE_DELIVERY_SETTINGS.md)）  
> 包路径：`server/mdeploy/apprelease`  
> 权威设计：[DESIGN.md](./DESIGN.md)（含 **§15–§18**；空间交付配置见上级 `SPACE_DELIVERY_SETTINGS.md`）

## 一句话

**发版单（ApplicationRelease）**：一次要发 **哪些应用下的哪些服务**、过哪些环境、质量是否合格、何时打开 Session/Program、如何按基线回滚——**跨应用多服务** 的发布意图与补救编排（菜单名「应用发布」≠ 单应用单据）。  
**不管**蓝绿切流等放量细节（仍在 `release_session` / `release_program`）。

## 同域依赖

| 包 | 关系 |
|----|------|
| `release_session` / `release_program` | `open-execution` / 办结回写（C4 → stage verified） |
| `service_deploy` | baseline、rollback API |
| `deploy_unit` | 解析槽位 / workload 制品标识 |
| `deploy_control` | `source=application_release` Evaluate |

## 网关联调（paved road）

前置：APISIX + `smoke-apisix-gateway` + devops-server。

```bash
make smoke-apisix-apprelease-program
```

覆盖：Create/Start/Bind → `open-execution full_link` → Program 入口染色 → complete → 发版单阶段 `verified` + 清 `x-release-tag`。

## 跨域调用（单向）

`flow/application` · `flow/artifact` · `flow/pipeline` —— **禁止** flow 依赖本包。

## API（规划）

前缀：`/api/devops-server/v1/application_release`  
详见 [DESIGN.md §7](./DESIGN.md)。

## 产品入口

研发交付 → 发版计划 → **应用发布**（菜单原「版本迭代」）。
