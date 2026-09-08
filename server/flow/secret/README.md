# secret 模块

保存敏感信息，供任务 / 设施 / 环境 / 应用引用。

**设计文档（必读）**：[DESIGN.md](./DESIGN.md)  
**多存储后端（Vault）**：[STORAGE_BACKEND_DESIGN.md](./STORAGE_BACKEND_DESIGN.md)  
**全生命周期通知**：[LIFECYCLE_NOTIFY_DESIGN.md](./LIFECYCLE_NOTIFY_DESIGN.md)

## 安全约束

1. Secret Value 不能明文回显（管理端 API 脱敏为 `******`）
2. Secret Value：`application` 引擎落库密文；`vault` 引擎敏感值仅在 Vault KV，DB 不存密文；历史版本元数据在独立表，**明文不进 Event**
3. 明文仅经 `GetSecretForResource` 内部引用，并校验 AccessPolicy

## 产品域（双入口）

| `domain` | 含义 | 入口 |
|----------|------|------|
| `delivery` | 研发交付（Job / 流水线） | `/develop/secrets` |
| `ops` | 运维部署（配置 / 设施 / 环境） | `/ops/secrets` |

与 `secret_kind`（凭证形态）、AccessPolicy（谁能取明文）正交。创建时由入口写入；**不**根据关联对象自动改写。细则见 [DESIGN.md「产品域（双入口）」](./DESIGN.md)。

## 用途类型

| `secret_kind` | 含义 |
|---------------|------|
| `general` | 通用 |
| `cloud_account` | 云商账号 |
| `kubeconfig` / `token` / `password` / `database` / `certificate` / `other` | 其他 |
| `reference` | 跨空间引用（一级指针，本地无密文） |

## 跨空间引用（一级指针）

1. **目标** Secret 配置 `SharePolicy`（`PUT /secret/{id}/share`）：`mode=allowlist` + `allowed_namespaces`
2. **引用方**空间新建 `secret_kind=reference`，填写 `ref_secret_id`（目标须已授权本空间；目标不可再是 reference）
3. 取密（`GetSecretForResource*`）时：校验本空间 AccessPolicy → 解引用一次 → 校验目标仍授权 → 使用目标密文
4. 查询可引用目标：`GET /secret/shareable`

### 托管平台 CI 引用（Managed Platform CI Ref）

约定名：`devops_api_token`、`registry`（见 `PLATFORM_SCOPE_DESIGN.md` §6）。

| 能力 | 入口 |
|------|------|
| 开通 | `POST /secret/provision_platform_ci`（`flow.secret:provision_platform_ci`） |
| 普通 Create | **拒绝**约定名与伪造 `source=platform_ci` / `managed` |
| 冻结 | 禁止改绑 / 改值类型 / 本地密文 / Share |
| 关闭 | `Delete`（`flow.secret:manage`） |

与**平台标准流水线模板**的配合见  
[`../template/PLATFORM_SCOPE_DESIGN.md`](../template/PLATFORM_SCOPE_DESIGN.md)。

## 安全等级

| Level | 含义 | Access | 到期 / 通知 |
|-------|------|--------|-------------|
| l1 | 一般 | 可 open | 到期可选；失败通知默认可配 |
| l2 | 内部 | 必须 allowlist | 到期可选；临期默认 14/7/1 天 |
| l3 | 机密 | allowlist | **建议** `expires_at` / `max_age` / 自动轮转；临期+轮转结果都通知 |
| l4 | 绝密 | allowlist 具体对象 | **必须**到期或 automatic 其一；逾期重提醒；轮转成败强制通知 |

到期与提醒文案（有自动轮转则提示下次执行时间，否则催手动）见 [LIFECYCLE_NOTIFY_DESIGN.md](./LIFECYCLE_NOTIFY_DESIGN.md)。

## 策略摘要

- **AccessPolicy**：独立配置页 + `PUT /secret/{id}/access`；与基础编辑分离
- **SharePolicy**：独立配置页 + `PUT /secret/{id}/share`；控制哪些空间可创建一级引用
- **StoragePolicy**：引擎 `application` / `vault`（见 [STORAGE_BACKEND_DESIGN.md](./STORAGE_BACKEND_DESIGN.md)）、MaxVersions；创建后改引擎须迁仓 API
- **RotationPolicy**：manual / automatic；**配置与基础编辑分离**（`PUT /secret/{id}/rotation` + 独立配置页）；运行时见 DESIGN；引用类型不支持轮转
- **LifecyclePolicy + NotifyPolicy**：到期、临期/逾期提醒、轮转成败通知；负责人/维护人；见 [LIFECYCLE_NOTIFY_DESIGN.md](./LIFECYCLE_NOTIFY_DESIGN.md)
- **通知 API 摘要**：`PUT /secret/{id}/owners|lifecycle`、`POST /secret/lifecycle/scan`、`GET /secret/lifecycle/stats`、`GET|POST /secret/{id}/notify/preview`、`GET /secret/notify/inbox`、`POST /secret/notify/inbox/read`
- **验收**：`make test-secret-lifecycle`（单测）；`make smoke-secret-lifecycle`（HTTP，需服务已启动）
- **RotationToken**：表 `mflow_secret_rotation_tokens`；`GET/POST /secret/rotate*` + `POST /secret/{id}/rotate/trigger`
- **SecretVersion**：多版本表 `mflow_secret_versions`（Vault 时密文列空，记 `backend_version`）；列表 / 详情 / 回滚见 DESIGN
- **标签 / 元数据**：按 `secret_kind` 有推荐键（见 DESIGN「标签与元数据」）
