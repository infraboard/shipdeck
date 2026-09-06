# 应用管理

Application + AppService：应用绑定代码仓库，服务是可独立构建/部署单元。

**发版 / 环境推进**：权威设计见 **[mdeploy/apprelease/DESIGN.md](../../mdeploy/apprelease/DESIGN.md)**。  
本模块只负责应用与服务元数据，供发版单引用；**不**承载发版状态机。

## 模型

| 实体 | 表 | 说明 |
|------|-----|------|
| Application | `mflow_applications` | 空间隔离；用途描述 + 仓库 |
| AppService | `mflow_services` | 归属应用；路径、构建/部署属性；**`criticality`（业务关键级）** 供制品质量门禁分档（见 `flow/artifact` DESIGN §12.5） |

## Catalog

`GET /application/catalog` → `criticalities[]` / `statuses[]`（含选档 description）。前端 `ensureApplicationCatalog()`，禁止写死 OPTIONS。

| criticality | 标签 |
|-------------|------|
| critical | 核心 |
| high | 高 |
| medium | 中（默认） |
| low | 低 |

## 空间隔离

创建 / 查询 / 详情 / 删除均按 Token 当前 Namespace 过滤。

## 体验

- 创建应用：填写用途与仓库；选择单仓单服 / 单仓多服，卡片填写服务后一次提交
- `POST /application` 支持 `services[]` 事务内一并创建（推荐）
- 应用详情「服务」Tab：继续增删改
- 服务表单 / 详情：业务关键级下拉与展示

## API

`/api/devops-server/v1/application`（及 `/{id}/services`、`/catalog`）

创建应用时可传：

```json
{
  "name": "devops-platform",
  "repo_url": "https://...",
  "create_default_service": false,
  "services": [
    { "name": "server", "path": "/server", "criticality": "high", "build_command": "make build" }
  ]
}
```
