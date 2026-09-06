# 应用配置（deploy_config）

> **状态：实现中（Config Block 主路径已落地）**  
> 设计：[DESIGN.md](./DESIGN.md)

## 目标模型

| 概念 | 说明 |
|------|------|
| **ConfigBlock** | 配置内容权威：`env` / `file`；`private` / `public`；**强制 `environment_id`** |
| **ConfigAttachment** | 单元关联块（仅同环境）；文件块需 `mount_path` |
| **ConfigBlockRevision** | 块内容不可变版本 |
| **ConfigRelease** | 单元组合发布版本；`current` vs `live` |
| **DeployConfig** | 与单元 1:1 组合根（惰性创建） |
| **ConfigPolicy** | 环境松紧（共享 / 跨环境复制 / draft 部署） |
| **跨环境** | 仅复制创建新块；可 `ensure` **pending** 占位 Secret；零密文拷贝 |

## 主要 API

前缀：`/api/devops-server/v1/deploy_config`

- `GET /catalog`
- `/blocks` CRUD、revisions、rollback、available
- `/attachments` CRUD
- `/by-deploy-unit`、`/preview-effective`、`/publish`、`/releases`、`/rollback`
- `/copy-preview`、`/copy-apply`
- `/config-policies` + `/effective`

旧 LocalItem / ConfigAsset / Binding / Provider **业务主路径已移除**（`provider/` 包文件保留但未接入）。

## 前端

- 运维部署：**公共配置**（`/ops/config-blocks`）；文件块支持**多文件**编辑（折叠面板 + Nginx 格式）
- 部署单元详情 Tab：**应用配置**（关联 / 私有 / 跨环境复制 / 发布历史）；多文件块展示文件数与路径 tooltip
- 前端 UI 规约：[CONFIG_BLOCK_UI.md](./CONFIG_BLOCK_UI.md)
