# 应用配置重设计：配置块（Config Block）

> 状态：**实现中（后端 + 前端主路径已落地，待联调）**  
> 包：`server/mdeploy/deploy_config`  
> 动机：现行「DeployConfig + LocalItem + ConfigAsset + Binding + 多 Provider」概念过多、单 Tab 堆叠、使用体验差。  
> 目标：以 **配置块** 为唯一配置内容载体；部署单元只做 **关联 +（文件）挂载路径**；部署时合并并按平台适配注入。

---

## 1. 产品原则

1. **创建 ≠ 部署**：配置块与关联只定义期望配置；真正注入发生在快速部署 / Pipeline。
2. **配置非必填**：部署单元**可以没有**任何配置关联；无配置时部署仅带空 EffectiveConfig，不阻断创建单元与发起部署。
3. **一个核心对象**：配置内容只存在于 **配置块（ConfigBlock）**，不再同时维护「本地项 / 资产 / Provider 业务配置」三条平行路径。
4. **关联即组装**：有需要时，单元通过关联多个配置块组成生效配置；合并规则清晰、冲突即失败。
5. **类型隔离**：环境变量块与文件块互不混挂；关联时按类型过滤。
6. **环境强制隔离（一等）**：每个配置块**必须**归属且仅归属一个 `environment_id`；**禁止**同一块被不同环境的部署单元挂载。跨环境对齐**只能**「复制创建」新块（§3.2.1 / §8.4）。
7. **跨环境复制：配置与 Secret 名一起走，密文绝不走（一等）**：复制创建目标环境配置块，并保留/建立 `secret_name` 引用；**禁止**拷贝 Secret 明文。可在目标空间创建 **pending（待补值）占位 Secret**（无密文、不可被取用），引导用户补值后启用（§8.4）。
8. **私有 / 公共分治**：私有块只服务一个单元；公共块在**同一环境内**按空间或按服务共享。单元侧可挂**本环境**公共块与新建私有块。
9. **敏感信息不落明文编辑区**：env 密文模式关联平台 Secret；文件内用 `${secret:secret_name}` 引用。
10. **版本可追溯、可回滚**：配置块内容与单元配置组合均有不可变版本；支持块级回滚与单元组合回滚（与「部署回滚」解耦）。
11. **权限可宽可紧**：同环境内挂载范围管「谁能挂」；环境级 ConfigPolicy 管「松/紧」与是否允许跨环境复制；密文仍走 `flow/secret`。

---

## 2. 现行模型问题（摘要）

| 现状 | 问题 |
|------|------|
| LocalItem + ConfigAsset + Binding + Providers | 四套概念，同一 env/file 效果有三条路径 |
| 单元详情「应用配置」单 Tab | Provider JSON、资产绑定、本地项、预览混在一起 |
| Publish 仅 revision++ | 无真正快照/发布语义 |
| SyncMode / 外部 Provider | 文档与实现不一致，干扰主路径 |
| SecretPayload 无平台 Secret 解析 | 密文能力半成品 |

**本设计废弃主路径上的**：`LocalConfigItem`、`ConfigAsset`、`ConfigBinding`、面向业务配置的外部 Provider 组合（Apollo/Nacos 等若仍需要，降级为「引导块 / 后续扩展」，不进入 P0）。

---

## 3. 领域模型

### 3.1 核心关系

```text
     Environment（强制隔离边界）
              │
              ▼
     ┌─────────────────────┐
     │   ConfigBlock       │  归属单一 environment_id
     │  kind=env|file      │
     │  visibility=…       │
     └──────────┬──────────┘
private │           │ public（仅本环境内共享）
        │           │
        ▼           ▼
 DeployUnit ◄── ConfigAttachment ──►（仅同环境 Unit 可挂）
        │     mount_path?(file)
        │
        │  跨环境 ──禁止直挂──► 只能 Copy → 目标环境新建块
        ▼
 部署时 Merge → EffectiveConfig → 平台适配
```

### 3.2 ConfigBlock（配置块）

| 字段 | 说明 |
|------|------|
| `id` | 主键 |
| `namespace` | 所属空间 |
| `environment_id` | **必填、创建后不可改**：块所属环境；关联与列表均以此隔离 |
| `name` | 同环境内短名唯一（公共块必填；私有块可自动生成）。唯一键：`(namespace, environment_id, name)` |
| `display_name` | 展示名 |
| `description` | 说明 |
| `kind` | **`env`** \| **`file`**（创建后不可改） |
| `visibility` | **`private`** \| **`public`**（创建后不可改） |
| `owner_deploy_unit_id` | 私有块必填：归属且仅可被该单元关联；且该单元的 `environment_id` 必须等于块的 `environment_id` |
| `share_scope` | 公共块：**仅在本环境内**生效：`namespace`（本环境内空间全员可挂）\| `services`（本环境内指定服务） |
| `service_ids` | `share_scope=services` 时的服务 Id 列表 |
| `write_mode` | 公共块写权限：`open` \| `maintainers`。私有块跟随单元写权限 |
| `maintainers` | `write_mode=maintainers` 时的用户名列表 |
| `file_format` | `kind=file`：`text` \| `json` \| `yaml` \| `properties` \| `toml` \| `xml` \| `nginx` \| `other` |
| `file_content` | `kind=file`：**legacy 单文件**文本内容（与 `file_entries[0]` 互相同步；可含 `${secret:name}`） |
| `default_mount_path` | `kind=file`：单文件或 `file_entries[0]` 的默认挂载路径 |
| `file_mode` | `kind=file`：单文件或 `file_entries[0]` 的权限，如 `0644` |
| `file_entries` | `kind=file`：**多文件条目**（见下）；`len>1` 时为多文件块 |
| `env_entries` | `kind=env`：条目列表（见下） |
| `status` | `active` \| `disabled` |
| `revision` | **当前头版本号**（内容变更自增，从 1 起） |
| `create_by` / `update_by` / 时间戳 | 审计 |

#### 3.2.1 环境隔离硬规则（一等，后端必须强制）

1. **块必有环境**：`environment_id` 非空；创建后不可改。
2. **禁止跨环境挂载**：`Attachment` 时 `unit.environment_id == block.environment_id`，否则 400。
3. **禁止跨环境「挂同一块」**：不存在「生产单元关联测试环境公共块」的路径；Available 列表只返回本环境块。
4. **跨环境唯一合法路径**：`copy-preview` / `copy-apply`（或前端等价编排）→ 在**目标环境**创建**新**块 + 新关联；可记 `copied_from_block_id`（可选元数据，不影响隔离）。
5. **复制与 Secret**：可创建目标侧 **pending 占位 Secret**（无密文）；**禁止**读取或写入任何 Secret 明文（§8.4）。

约束（续）：

- `kind=env` 时禁止填 `file_*`；`kind=file` 时禁止填 `env_entries`。
- 私有块：`owner_deploy_unit_id` 必填；禁止 `share_scope` / `service_ids`；owner 单元环境必须与块一致；`write_mode` 忽略。
- 公共块：`owner_deploy_unit_id` 为空；`share_scope` 必填；共享范围**不包含环境维度**（环境已由 `environment_id` 固定）；`write_mode` 默认受本环境 ConfigPolicy 约束（§3.3.1）。

每次内容变更（env_entries / file_content / file_format 等）必须：

1. `revision = revision + 1`
2. 写入一条不可变 **ConfigBlockRevision**（见 §3.4）
3. 不改写历史 revision 行

元数据变更（`display_name` / `description` / `share_scope` / `service_ids` / `status` / `write_mode` / `maintainers`）**默认不**升 content revision；P0：仅内容升版。

**EnvEntry（环境变量条目）**

| 字段 | 说明 |
|------|------|
| `key` | 环境变量名；块内唯一 |
| `value_mode` | **`plain`** \| **`secret`** |
| `value` | `plain` 时的明文值 |
| `secret_name` | `secret` 时：本空间 `flow/secret` 的 `secret_name`（部署解析） |
| `enabled` | 是否参与合并 |
| `remark` | 配置项说明（协作编辑时说明用途；可选） |

#### FileEntry（文件块内单文件条目）

| 字段 | 说明 |
|------|------|
| `mount_path` | **必填**：容器/主机绝对路径，如 `/etc/nginx/nginx.conf` |
| `file_mode` | 权限，默认 `0644` |
| `content` | 文件文本（可含 `${secret:name}`） |

**多文件块规则（P0 已落地）**：

1. `file_entries` 为权威列表；`file_content` / `default_mount_path` / `file_mode` 与 `file_entries[0]` **双向同步**（兼容旧单文件 API）。
2. `len(file_entries) > 1` 视为**多文件块**：各条目自带 `mount_path`，合并时**逐条展开**为 `EffectiveConfig.files` 的多个 key；关联层 `mount_path` 仅作展示/兼容，**不参与路径覆盖**。
3. `len(file_entries) == 1` 时行为与 legacy 单文件一致：关联 `mount_path` 可覆盖块内默认路径。
4. `file_format=nginx` 时服务端做基础语法校验（花括号/分号）；前端 CodeMirror 高亮与同类校验。
5. 同一单元下，多文件块展开后的**任一路径**均参与 `mount_path` 冲突检测；多文件块禁用 `mount_merge_mode`。
6. 版本 diff 按 `mount_path` 对比 `files_added` / `files_removed` / `files_modified`。

### 3.3 ConfigAttachment（部署单元 ↔ 配置块关联）

| 字段 | 说明 |
|------|------|
| `id` | 主键 |
| `namespace` | 冗余空间 |
| `deploy_unit_id` | 部署单元 |
| `config_block_id` | 配置块 |
| `enabled` | 是否参与合并 |
| `sort_order` | 合并优先级（小优先；后写覆盖前写需显式策略，默认 **冲突报错**） |
| `mount_path` | **仅 `kind=file`**：容器/主机挂载绝对路径，如 `/etc/app/config.yaml` |
| `pin_revision` | 钉住的块 content revision；**发布组合时必填落库**；编辑关联时可空表示「跟随最新」，发布瞬间固化 |
| `remark` | 备注 |

关联校验：

1. 块 `status=active`。
2. **环境隔离（硬）**：`unit.environment_id == block.environment_id`，否则拒绝。
3. **类型匹配**：不在关联层再选 env/file；块已定 kind。UI 按「挂环境变量 / 挂配置文件」入口过滤可选块。
4. **可见性（均在同环境内）**：
   - 私有块：仅 `owner_deploy_unit_id == deploy_unit_id`。
   - 公共块 `share_scope=namespace`：本环境内同空间任意单元。
   - 公共块 `share_scope=services`：本环境内且单元的 `service_id ∈ service_ids`。
5. **文件块必须填 `mount_path`**（单文件块）；**多文件块**（`len(file_entries)>1`）各路径已在块内定义，关联 `mount_path` 可选、仅兼容展示；**env 块禁止填 `mount_path`**。
6. 同一单元下：同一 `config_block_id` 不可重复关联；同一 `mount_path` 不可被两个启用中的文件关联占用（多文件块按展开后的全部路径校验）。
7. 本环境 ConfigPolicy：如 `allow_namespace_share` 等（§3.3.1）。

### 3.3.1 权限模型：可宽可紧（贴合现有架构）

目标：**线下（开发/测试）宽协同，生产可收紧**；不新建一套 RBAC，复用已有三层能力。

```text
┌─────────────────────────────────────────────────────────────┐
│ ⓪ 环境隔离（一等硬边界）  block.environment_id              │
│    → 跨环境禁止直挂；只能复制新建；可建 pending Secret 占位，永不拷密文 │
├─────────────────────────────────────────────────────────────┤
│ ① 挂载范围（同环境内） visibility + share_scope + service_ids│
│    → 回答：本环境哪些部署单元「能挂」这块                    │
├─────────────────────────────────────────────────────────────┤
│ ② 松紧默认（环境级 ConfigPolicy）                           │
│    → 本环境内共享宽/紧、是否允许跨环境复制、draft 部署等     │
├─────────────────────────────────────────────────────────────┤
│ ③ 密文权限（flow/secret）                                   │
│    → pending 不可取用；active 才可解析；复制只建占位不拷密文 │
└─────────────────────────────────────────────────────────────┘
```

#### 为什么不搞「块级完整 ACL」

- Secret 已有 `open/allowlist`；配置块再抄一套会双份维护。
- **跨环境误挂**已由 `environment_id` 硬隔离消灭；ConfigPolicy 只管同环境内宽紧与「能否发起复制」。
- 挂载粒度用 `share_scope=services`（本环境内）即可收口组内扩散。

#### ConfigPolicy（环境级，推荐）

与 `deploy_control.DeployPolicy` 同构：**按环境（或 env_type）挂一条，最具体优先；无显式策略则用环境派生默认**。

| 字段 | 宽（非生产默认） | 紧（`is_production=true` 默认） | 说明 |
|------|------------------|--------------------------------|------|
| `allow_namespace_share` | `true` | `false` | **本环境内**是否允许挂 `share_scope=namespace` 的公共块；生产默认只能挂 `services` |
| `require_service_scope_on_create` | `false` | `true` | 本环境新建公共块是否强制 `share_scope=services` |
| `public_write_mode_default` | `open` | `maintainers` | 本环境新建公共块的默认 `write_mode` |
| `allow_cross_env_copy_in` | `true` | `false` | 是否允许从其他环境 **复制创建**进本环境（仍是新块，不是挂源块） |
| `allow_cross_env_copy_out` | `true` | `false` | 是否允许本环境作为复制源 |
| `allow_deploy_unpublished` | `true` | `false` | 是否允许 draft 未 Publish 时部署 |

解析顺序（与 DeployPolicy 一致）：

1. 显式 `ConfigPolicy`（`scope=environment` + `environment_id`）
2. 显式 `scope=env_type`（如所有 `prod`）
3. `defaultFromEnvironment(env)`：看 `is_production`

**强制校验点（后端硬拦截，不只靠 UI）**：

| 动作 | 校验 |
|------|------|
| `POST /attachments` | §3.3 全量校验（含环境相等）；再应用 `allow_namespace_share` |
| `POST /blocks` | 必须带 `environment_id`；应用本环境 `require_service_scope_on_create` / `public_write_mode_default` |
| 改公共块内容 / 共享元数据 | `write_mode` 规则 |
| `copy-preview` / `copy-apply` | 源/目标环境不同；复制门禁；目标侧可 `ensure_pending_secrets`；**零密文拷贝** |
| `CreateServiceDeploy` 且 draft | `allow_deploy_unpublished` |
| Merge / 部署解析 Secret | Secret 必须 `active`；`pending`/`inactive` → 明确失败「请补值并启用」 |

破窗（可选 P1，对齐 deploy_control breakglass）：复制进/出生产时允许 `breakglass_reason` + 审计事件 `config.copy_breakglass`；**不**默认开放。

#### 推荐落地姿势（产品话术）

| 场景 | 配置 |
|------|------|
| 开发/测试同环境协同 | 本环境公共块可 `namespace` 共享，`write_mode=open`；允许从其他环境复制预填 |
| 生产防扩散 | 本环境禁止 namespace 共享；公共块按服务；维护人可写；默认禁止跨环境复制 in/out |
| 跨环境对齐 | 复制新建配置块 + **pending 占位 Secret（同名 key）**；用户补值启用后再 Publish/部署 |
| 真正密钥 | 仅 `active` 可被 Merge/部署取用；pending 允许空密文 |

**一句话**：**环境硬隔离**；跨环境复制配置与 Secret **名/key**，用 **pending 占位**补密文闭环。

### 3.4 ConfigBlockRevision（配置块内容版本，不可变）

| 字段 | 说明 |
|------|------|
| `id` | 主键 |
| `config_block_id` | 所属块 |
| `revision` | 版本号（与块头同步写入） |
| `file_format` / `file_content` | file 快照 |
| `env_entries` | env 快照（JSON；secret 只存 `secret_name`，不存明文） |
| `content_digest` | 内容指纹（排重 / 对比） |
| `change_summary` | 可选：变更说明 |
| `create_by` / `create_at` | 谁在何时产生该版本 |

约束：`(config_block_id, revision)` 唯一；**禁止 UPDATE** 历史行。

### 3.5 ConfigRelease（单元配置组合发布版本，不可变）

单元侧「整包配置」的版本，是 **回滚的主对象**（比单块回滚更常用）。

| 字段 | 说明 |
|------|------|
| `id` | 主键 |
| `namespace` | 空间 |
| `deploy_unit_id` | 部署单元 |
| `release_no` | 单元内递增发布号（1,2,3…） |
| `deploy_config_revision` | 对应 DeployConfig.revision |
| `attachments_snapshot` | JSON：当时启用的关联列表 `{block_id, block_revision, kind, mount_path, file_entry_count?, file_entry_paths?, sort_order, enabled, block_name}` |
| `effective_preview` | 脱敏后的 EffectiveConfig 摘要（便于列表对比，不含明文 secret） |
| `effective_digest` | 合并结果指纹 |
| `source` | `publish` \| `rollback` \| `deploy_pin` |
| `rollback_from_release_no` | 若由回滚产生，记录来源发布号 |
| `remark` | 发布/回滚说明 |
| `create_by` / `create_at` | 审计 |

```text
ConfigBlock ──1:N──► ConfigBlockRevision     （块内容史）
DeployUnit   ──1:N──► ConfigRelease           （组合发布史）
                └── 每次 Publish / Rollback 追加一条
```

### 3.6 DeployConfig（组合根）

与 DeployUnit **仍 1:1**：

| 字段 | 说明 |
|------|------|
| `deploy_unit_id` | 唯一 |
| `revision` | 与最新 `ConfigRelease.release_no` 对齐的头版本（每次成功 Publish/Rollback +1） |
| `release_status` | `draft`（关联或块内容相对已发布有漂移）\| `published` |
| `current_release_no` | **期望发布号**：最近一次 Publish/Rollback 指向的组合版本（未必已上线） |
| `live_release_no` | **线上发布号**：最近一次**成功部署**所采用的 `config_release_no`；空=从未用配置部署成功 |
| `live_service_deploy_id` | 对应成功部署记录 Id |
| `live_at` | 该次部署成功时间 |
| `last_effective_digest` | 当前期望发布（current）的合并指纹 |

三者关系（常见场景「先改配置，后部署才生效」）：

```text
draft 编辑中 ──Publish──► current_release_no=N（已发布、未上线）
                              │
                         快速部署成功
                              ▼
                         live_release_no=N（线上生效 / 程序已加载）

若再改配置并 Publish 成 N+1，而尚未部署：
  current = N+1（期望）  live = N（线上仍是旧配置）→ UI 显示「已发布未上线」
```

**草稿规则**：

- 变更 Attachment（增删改顺序/挂载/启用）或任一已关联块产生新 content revision 且该关联为「跟随最新」→ `release_status=draft`。
- 成功 **Publish** 或 **Rollback** → `published`，并追加 `ConfigRelease`。

**生效配置**由 Attachment +（pin 或最新）BlockRevision 合并得出。

**惰性组合根**：

- 创建部署单元时**不必**强制 `EnsureDeployConfig`；无关联时视为「无配置」。
- 首次「关联公共块 / 新建私有块 / 从其他环境复制」时再创建 DeployConfig 行即可。
- `PreviewEffectiveConfig`：无 DeployConfig 或无启用 Attachment → 返回空 Env/Files（成功，非错误）。

---

## 4. 合并与生效配置

### 4.1 EffectiveConfig

```text
EffectiveConfig = {
  Env:            map[string]string   // 已解析 secret 后的值（快照时加密或脱敏存）
  Files:          map[mountPath]FileBlob
  SecretEnvKeys:  []string            // 来自 secret 模式的 env key
  SecretRefs:     []string            // 文件中出现的 secret_name 列表
  SourceTrace:    []MergeTrace        // 可选：key/path ← block_id（便于排障）
}

FileBlob = { Format, Content []byte, ContentText string }
```

### 4.2 合并算法（部署 / 预览）

1. 加载单元全部 **enabled** Attachment，按 `sort_order`、`id` 排序。
2. 对每个 Attachment：
   - 若 `pin_revision` 有值 → 读 **ConfigBlockRevision** 该版内容；
   - 否则 → 用块头 `revision` 对应内容（跟随最新）。
   - 块 `disabled` → 跳过并记告警（发布时应失败或需确认）。
3. **Env 块**：
   - 逐条处理 `env_entries`（enabled）。
   - `plain` → 写入 Env。
   - `secret` → 按 `namespace + secret_name` 调 `flow/secret` 取明文（受 AccessPolicy），写入 Env，并记入 `SecretEnvKeys`。
   - 同名 key 再次出现 → **冲突报错**（不允许静默覆盖，避免公共块踩私有块）。
4. **File 块**：
   - 使用 Attachment.`mount_path` 作为路径键。
   - 对 `file_content` 做 `${secret:secret_name}` 替换（见 §5）。
   - 同路径再次出现 → **冲突报错**。
5. 产出 EffectiveConfig；预览默认对 SecretEnvKeys / 文件内已替换的密文做掩码。

**覆盖策略（可选后续）**：若产品需要「私有覆盖公共」，可增加 `conflict_policy=error|override` 且仅允许 **后序私有块覆盖前序公共块**；P0 固定为 **error**。

**关于 `sort_order`（P0）**：在冲突=error 策略下，顺序**不改变**合并成败与结果；仅用于 UI 排列与未来 override。实现勿依赖顺序做「后者覆盖」。

### 4.3 部署类型适配（注入 / 挂载）

合并结果统一为 EffectiveConfig；各平台适配器负责落地：

| 平台 / Kind | Env | File |
|-------------|-----|------|
| **k8s / Deployment 等** | 写入 Pod `env`；敏感 key 可进 Secret 再 `envFrom`/`valueFrom` | ConfigMap/Secret volume + `volumeMount` 到 `mount_path` |
| **vm / 主机** | 写入进程环境 / systemd Environment | 写出到主机路径 `mount_path` |
| **aws / lambda 等** | 环境变量 / 参数 Store | 按运行时约定（层、S3、内嵌）——P1 适配 |

适配器接口（示意）：

```go
type Injector interface {
  Apply(ctx context.Context, unit *DeployUnit, eff *EffectiveConfig) (*InjectPlan, error)
}
```

`InjectPlan` 进入 Pipeline 参数（对齐现有 `PipelineInjectParams` 思路：`env.*` / `file.*` / `secret_env_keys`）。

**P0 落地路径（闭环不依赖原生 Injector）**：Merge → 写入 ServiceDeploy.`ConfigSnapshot` + Pipeline 注入参数；由现有流水线/Job 消费。K8s ConfigMap/Secret 对象级 Injector 仍为 P1（§11）。

---

## 5. 版本管理与回滚

配置版本分两层，避免「只回滚一个公共块却影响所有单元」与「只留部署快照无法改期望配置」两种极端。

| 层级 | 对象 | 回答的问题 |
|------|------|------------|
| **块内容版本** | `ConfigBlockRevision` | 这块配置第 N 版写了什么？ |
| **单元组合版本** | `ConfigRelease` | 该单元当时挂了哪些块的哪些版、挂到哪？ |

### 5.1 块内容升版

触发：更新 `env_entries` / `file_content` / `file_format`（内容字段）。

```text
编辑保存
  → block.revision++
  → INSERT ConfigBlockRevision(revision=N, 全量内容快照)
  → 所有「跟随最新」挂了该块的单元 → DeployConfig.release_status=draft
```

列表/详情可查看版本历史、两版本 diff（env：按 key；file：文本 diff）。

### 5.2 单元组合发布（Publish）

```text
Publish(deploy_unit_id, remark?)
  → 合并校验（冲突 / 缺 Secret / 缺 pin 解析失败则拒绝）
  → 将各 Attachment 的 pin_revision 固化为当前所用 revision（跟随最新的写成头版本）
  → release_no = max+1
  → INSERT ConfigRelease(attachments_snapshot, effective_preview, source=publish)
  → DeployConfig.revision / current_release_no / published / digest 更新
```

发布 **不**自动触发集群变更；真正上线仍走「快速部署」（部署记录可引用 `config_release_no`）。

### 5.3 块级回滚

```text
RollbackBlock(block_id, to_revision, summary?)
  → 校验 to_revision 存在
  → 将该版内容复制为新头：revision++，INSERT 新 ConfigBlockRevision（内容=历史版，change_summary 注明 rollback from M）
  → 不删除历史；审计完整
  → 关联单元（跟随最新）变 draft
```

说明：块级回滚是「再发一版等于旧内容」，**不是**把 head 指针改回去（避免已 pin 旧版的单元语义混乱）。

### 5.4 单元组合回滚（主路径）

```text
RollbackUnitConfig(deploy_unit_id, to_release_no, remark?)
  → 读取目标 ConfigRelease.attachments_snapshot
  → 校验其中每个 (block_id, block_revision) 仍可读（块已删或 revision 物理删除则失败）
  → 用快照重写当前 Attachment 集合（增删改 + pin_revision + mount_path + sort_order）
  → 再执行与 Publish 相同落库：新 release_no，source=rollback，rollback_from_release_no=目标号
  → DeployConfig → published，指向新 release_no
```

**不**原地改写历史 `ConfigRelease`；回滚本身也是一条新版本（Git 式：revert 产生新 commit）。

可选参数：

- `also_redeploy=true`：回滚配置后自动发起一次快速部署（使用新 `config_release_no` + 当前制品或上次成功制品）——P1，默认只改配置期望态。

### 5.5 与「部署回滚」的边界

| 能力 | 模块 | 效果 |
|------|------|------|
| **配置回滚** | `deploy_config` | 恢复单元期望配置组合（Attachment + pin）；需再次部署才进集群 |
| **部署回滚** | `service_deploy` | 用历史部署记录的制品 + ConfigSnapshot 再发一版；不改当前 Attachment 编辑态（除非显式联动） |

推荐运维路径：先 **配置回滚**（期望态正确）→ 再 **发起部署**；紧急时可用部署回滚带上当时 ConfigSnapshot。

### 5.6 保留策略

| 对象 | 默认 |
|------|------|
| ConfigBlockRevision | 每块保留最近 **50** 版；可配置；最少保留仍被任一 Attachment/`ConfigRelease` 引用的版本 |
| ConfigRelease | 每单元保留最近 **30** 次发布；被「当前 current_release_no」引用的不可删 |

GC 任务可 P1；P0 只实现写入与回滚 API。

### 5.7 敏感信息与版本

- Revision / Release 快照中 **永不落 Secret 明文**；只存 `secret_name` 与脱敏 preview。
- 回滚后再次 Merge/Deploy 时按 **当时的 secret_name** 解析 **当前** Secret 值（Secret 轮转后回滚配置会用新密文——符合常见密钥轮转语义）。若需「密文也钉死」，属密钥版本域，不在本模块 P0。

### 5.8 版本引用与上线态（是否被程序加载）

运维高频场景：**先改配置并发布 → 再部署后才真正进集群被进程加载**。版本记录必须回答：

1. 这个版本被哪些部署单元 / 环境「引用」过？  
2. 是否已经「上线」（对应成功部署，可视为程序已按该配置加载）？  
3. 期望配置与线上配置是否一致（有没有「改了还没部署」）？

#### 5.8.1 三态模型

| 状态 | 含义 | 判定 |
|------|------|------|
| **仅草稿** | 编辑中，未 Publish | 无对应 ConfigRelease；或相对 current 有漂移 `draft` |
| **已发布未上线** | 组合已 Publish，但集群仍跑旧配置（或从未部署过该版） | 存在 `ConfigRelease`，且对该单元 `live_release_no != release_no`（或 live 为空） |
| **线上使用中** | 最近一次成功部署采用了该 `config_release_no` | 单元 `live_release_no == release_no` |

「集群」在本平台落点为 **部署单元**（绑定环境 + 投放目标）；列表展示时带上 `env_name` / `platform` / `unit.name`，不必另建集群实体。

#### 5.8.2 写入时机（与 service_deploy 联动）

```text
ServiceDeploy 成功（status=success / pipeline success）
  → 读取本次钉住的 config_release_no（可空）
  → 若非空：更新该单元 DeployConfig：
        live_release_no = config_release_no
        live_service_deploy_id = deploy.id
        live_at = finished_at
  → 可选：给 ConfigRelease 打标 last_live_at / live_deploy_count++
```

部署失败 / 取消：**不**改 `live_*`（线上仍视为上一成功版）。

部署时若用 draft 合并且未 Publish：仍写入 Deploy 的 ConfigSnapshot，但 **不**更新 `live_release_no`（或写入 `live_release_no` 为空并记 `live_from_draft=true`）——P0 建议：**仅 published 的 release_no 可进入 live**，draft 部署成功只记 snapshot，UI 提示「线上来自未发布草稿，请尽快 Publish 对齐」。

#### 5.8.3 单元组合版本（ConfigRelease）列表展示

每条发布记录除内容摘要外，附带：

| 字段 / 徽标 | 说明 |
|-------------|------|
| `rollout_status` | `pending_deploy`（已发布未上线）\| `live`（本单元线上）\| `superseded`（既非 current 也非 live 的历史）\| `current_not_live`（是 current 但不是 live） |
| `referenced_by` | 对本单元：是否 current / 是否 live；以及关联的 `service_deploy_id`、部署时间、制品 tag |
| 环境 / 单元 | `environment_id`、`env_name`、`deploy_unit_id`、`unit_name`（本记录本就属于一单元；块级视图见下） |

#### 5.8.4 块内容版本（ConfigBlockRevision）引用查询

公共块常被多单元挂载。版本历史每条需汇总：

```text
GET /blocks/{id}/revisions/{rev}/refs
→ {
    pinned_attachments: [ { unit_id, unit_name, env_name, pin_revision, follow_latest? } ],
    in_releases:        [ { unit_id, env_name, release_no, source, create_at } ],
    live_on:            [ { unit_id, env_name, live_release_no, live_at, service_deploy_id } ],
    summary:            { attachment_count, release_count, live_unit_count }
  }
```

判定：

- **被引用**：出现在任一启用 Attachment 的 `pin_revision`，或任一 ConfigRelease.attachments_snapshot 中。  
- **线上使用中**：存在单元 `live_release_no` 对应的 snapshot 含 `(block_id, revision)`。  
- **仅期望未上线**：在某单元 `current_release_no` 的 snapshot 中，但不在任何单元的 live snapshot 中。

UI：块版本列表列「引用单元数 / 线上单元数」，点开看明细；线上徽标绿色，已发布未上线橙色。

#### 5.8.5 应用配置 Tab 总览条

```text
期望配置：release #N（published|draft）
线上配置：release #M · 部署于 {time} · {env}/{unit} · 部署记录链接
若 N≠M：警告「配置已更新但未部署，线上仍为 #M」+ 按钮「发起部署」
若无 live：提示「尚未通过部署加载配置」
```

---

## 6. 敏感信息

### 6.1 Env 密文模式

- 条目 `value_mode=secret`，只存 `secret_name`，**不存** Secret 明文。
- 解析：`secret.GetSecretForResourceByName(namespace, secret_name)`（或等价 API），失败则部署失败。
- 预览：值显示为 `***`，key 进 `SecretEnvKeys`。

### 6.2 文件内占位符

语法（固定）：

```text
${secret:secret_name}
```

- `secret_name`：本空间 Secret 名，字符集与 Secret 模块一致。
- 部署/预览解析时全文替换；未解析到则 **失败**（禁止带占位符上线）。
- 编辑态可「试解析（脱敏）」校验引用是否存在。
- 可选转义：`$${secret:x}` → 字面量 `${secret:x}`（P1）。

### 6.3 与平台 Secret 边界

| 职责 | 模块 |
|------|------|
| 密文存储、轮转、权限、生命周期态、**产品域 `domain`** | `flow/secret` |
| 引用与合并解析 | `mdeploy/deploy_config` |
| 运行时挂载形态 | 平台 Injector / Pipeline |
| 环境松紧 / 跨环境复制门禁 | `ConfigPolicy`（§3.3.1） |

**产品域**：部署侧创建 / `ensure` 的 pending 占位 Secret 固定 `domain=ops`；配置表单选密默认只拉 `ops`。研发交付 Job 用密走 `delivery`。跨域复用走 Secret 引用，不改域。见 `flow/secret/DESIGN.md`「产品域（双入口）」。

### 6.4 Secret 生命周期与「待补值」占位（配合跨环境复制）

> 采纳产品方案：**占位可建、密文后补、启用才可用**；不引入第二套密钥体系。

Secret 在空间维度（非环境维度）。状态建议：

| 状态 | 含义 | 密文 | `GetSecretForResource*` | 配置 Merge / 部署 |
|------|------|------|-------------------------|-------------------|
| **`pending`** | 待补值（复制/向导创建的占位） | **允许空** | **拒绝** | **拒绝**（提示去补值启用） |
| **`active`** | 启用 | **必须非空** | 按 AccessPolicy | 允许 |
| **`inactive`** | 停用（运维关闭，曾有值） | 保留历史 | **拒绝** | **拒绝** |

说明：

- 现有 catalog 已有 `active` / `inactive`；**新增 `pending`**，避免与「停用」语义混淆（停用≠从未填过）。
- 启用（`pending|inactive` → `active`）时校验：密文非空；L2+ AccessPolicy 合法。
- 配置块仍只存 `secret_name`；复制后 **保留同名引用**，使 key 与引用关系不断。

**为何不「禁用=随便填假值」**：假值进库仍有泄漏与误启用风险；`pending` + 空密文更干净。UI 文案可用「未启用 / 待补值」。

---

## 7. API 设计（建议）

Base：`/api/devops-server/v1/deploy_config`（可保留前缀，资源名换成 block）。

### 7.1 配置块

| Method | Path | 说明 |
|--------|------|------|
| GET | `/blocks/catalog` | kind / format / visibility / share_scope 字典 |
| GET | `/blocks` | 列表；**`environment_id` 必填或强过滤**；`visibility`/`kind`/`service_id`/`keywords` |
| POST | `/blocks` | 创建（必填 `environment_id`；私有须 `owner_deploy_unit_id`；写入 revision=1） |
| GET | `/blocks/{id}` | 详情（secret 值不回明文；含当前 revision） |
| PUT | `/blocks/{id}` | 更新内容 → `revision++` + 写 BlockRevision |
| POST | `/blocks/{id}/disable` | 停用 |
| DELETE | `/blocks/{id}` | 删除（有启用关联则拒绝） |
| GET | `/blocks/{id}/revisions` | 块版本列表 |
| GET | `/blocks/{id}/revisions/{rev}` | 某版内容（脱敏） |
| GET | `/blocks/{id}/revisions/diff` | `from`/`to` 对比 |
| POST | `/blocks/{id}/rollback` | 块级回滚：`{ to_revision, change_summary? }` |

### 7.2 关联（单元侧）

| Method | Path | 说明 |
|--------|------|------|
| GET | `/attachments` | `deploy_unit_id` 必填 |
| POST | `/attachments` | 关联；文件必传 `mount_path`；可选 `pin_revision` |
| PUT | `/attachments/{id}` | 改顺序 / 挂载路径 / enabled / pin |
| DELETE | `/attachments/{id}` | 解除关联（不删块） |

### 7.3 组合根 / 预览 / 发布 / 回滚

| Method | Path | 说明 |
|--------|------|------|
| GET | `/by-deploy-unit` | DeployConfig 元信息（含 `current_release_no`、draft/published） |
| GET | `/preview-effective` | 合并预览（默认掩码）；可选 `release_no` 预览历史组合 |
| POST | `/publish` | 固化 pin + 追加 ConfigRelease + published |
| GET | `/releases` | `deploy_unit_id` 必填；含 rollout_status（live / pending_deploy / …） |
| GET | `/releases/{id}` | 详情 + 是否 live + 关联 service_deploy |
| POST | `/rollback` | 单元组合回滚：`{ deploy_unit_id, to_release_no, remark? }` |
| GET | `/blocks/{id}/revisions/{rev}/refs` | 该块版本被哪些单元引用 / 哪些线上使用 |

### 7.4 可选块列表（关联弹窗数据源）

`GET /blocks/available?deploy_unit_id=&kind=env|file`

返回：该单元**同环境**可挂的私有块 + 本环境可见公共块（不可能出现其他环境的块）。

### 7.5 跨环境复制预填（读源，写由前端编排）

| Method | Path | 说明 |
|--------|------|------|
| GET | `/copy-preview` | 不同环境；预览将建的块 + 将 ensure 的 Secret 清单（已存在 active/pending/inactive 分类） |
| POST | `/copy-apply` | 目标环境新块+关联；可选 `ensure_pending_secrets=true`（默认 true）；**禁止**读源密文 |

### 7.6 配置松紧策略（ConfigPolicy）

| Method | Path | 说明 |
|--------|------|------|
| GET | `/config-policies/effective` | `environment_id`；返回生效策略（含是否派生自 is_production） |
| GET | `/config-policies` | 列表 |
| POST | `/config-policies` | Ensure（按 scope 幂等） |
| PUT | `/config-policies/{id}` | 更新 |
| DELETE | `/config-policies/{id}` | 删除后回落默认 |

权限：改策略 = 空间管理员（与 DeployPolicy 一致）。

---

## 8. 前端信息架构

### 8.1 运维部署 → **公共配置**（新菜单）

- 列表页（Hero）：仅 `visibility=public`；**必须按环境筛选**（默认当前运维上下文环境或强制选环境）；展示当前 revision。
- 独立创建/编辑页：必选 `environment_id`（创建后不可改）、kind、共享范围（本环境内）、内容；保存即升版。
- Env：表格编辑 entries；密文模式选 Secret。
- File：格式选择 + 内容编辑器；提示 `${secret:name}`。
- File（多文件）：`ConfigFileEntriesEditor` 折叠面板编辑多个 `file_entries`；底部「添加文件 / 导入本地文件」；挂载路径支持「常用」预设；`file_format=nginx` 时语法高亮 + 基础校验。
- 详情增加 **版本历史** Tab：列表 / diff（含 `files_added|removed|modified`）/ **回滚到此版本**；每版展示 **引用单元数 / 线上单元数**（均限于本环境单元）。

### 8.2 部署单元详情 → **应用配置** Tab

配置为**可选项**：空态友好提示「尚未关联配置，部署将不注入额外 env/文件」，主按钮引导操作即可。

去掉：外部 Provider、配置资产、本地配置项三栏。

改为：

1. 顶栏总览：**期望 release #N** vs **线上 release #M**（不一致则警告「已改配置未部署」）；**发布配置**、**配置历史 / 回滚**、**发起部署**。
2. **已关联配置块**表格：名称 / kind / 来源（公共|私有） / 钉住版本 / 挂载路径(file) / 顺序 / 启用。
   - **多文件块**：挂载列展示「N 个文件」+ 路径 tooltip；隐藏单文件「同步块默认路径 / 路径落后」提示。
   - **单文件块**：保留挂载路径编辑、与块默认路径同步、merge/overwrite 模式。
3. 主操作（与空态一致）：
   - **关联公共配置**（按 kind 过滤 available）
   - **添加私有配置**（跳独立创建页，`owner=当前单元`）
   - **从其他环境复制**（向导，见 §8.4）
4. **生效预览**：无关联时展示空；有关联则脱敏 Env + 文件列表。
5. **配置发布历史**：每条标注 `pending_deploy` / `live` / `superseded`；可点进看该版是否被本单元线上使用及部署记录链接。

### 8.3 路由建议

| 路由 | 页 |
|------|----|
| `/ops/config-blocks` | 公共配置列表 |
| `/ops/config-blocks/create` | 新建公共块 |
| `/ops/config-blocks/:id` | 公共块详情（含版本 Tab） |
| `/ops/config-blocks/:id/edit` | 编辑（升版） |
| `/ops/deploy-units/:id/config-blocks/create` | 新建私有块 |
| `/ops/deploy-units/:id/config-blocks/:blockId/edit` | 编辑私有块 |
| `/ops/deploy-units/:id/config-releases` | 单元配置发布历史（可选独立页） |
| `/ops/deploy-units/:id/config-copy` | 从其他环境复制配置（独立向导页，复杂交互） |

### 8.4 从其他环境复制配置（预填向导）——唯一跨环境路径

**目的**：目标环境对齐源环境的**配置结构与 Secret 引用名**；密文由目标侧补齐。

**硬约束（一等）**：

1. **只复制创建配置块**：目标环境新建块；禁止挂源环境同一 `block id`。
2. **复制配置 + Secret 的 key/引用名；永不复制密文**。
3. **可创建 pending 占位 Secret**（推荐默认开启）：目标空间若不存在该 `secret_name`，则创建 `status=pending`、空密文的占位对象；配置块继续引用该名。
4. 受 ConfigPolicy `allow_cross_env_copy_in/out` 约束。

**推荐范围**：同一 `service_id`、不同 `environment_id`。

**向导步骤**：

1. **选源** → 2. **勾选关联项** → 3. **映射** → 4. **确认应用**。

**映射策略**：

| 源内容 | 目标行为 |
|--------|----------|
| 配置块（公共/私有） | 目标环境 **新建块**（默认私有；可选建成目标环境公共块） |
| `plain` 条目 / 无 secret 的文件 | 完整复制 |
| `value_mode=secret` | **复制 env `key` + 保留 `secret_name`**；按下方「Secret 确保」处理占位 |
| 文件 `${secret:name}` | **保留占位符原文**；对 `name` 做同样的 Secret 确保 |
| `mount_path` | 预填，可改；多文件块展示 `file_entry_paths` |

**Secret 确保（`ensure_pending_secrets`，copy-apply 内事务外调 Secret API）**：

```text
对每个引用到的 secret_name（去重）：
  若目标 namespace 已存在：
    - active   → 复用（不改密文）；列入「已存在可直接用」
    - pending  → 复用；列入「待补值启用」
    - inactive → 不改密文；列入「已停用，请启用或换名」
  若不存在：
    → CreateSecret(name, status=pending, value空, 元数据可拷 description/kind)
    → 列入「已创建占位，请补值启用」
  全程：禁止 Decrypt 源 Secret，禁止把源密文写入目标
```

**同空间多名冲突提醒**：Secret 按 **namespace** 唯一、**不按环境**。若测试/生产同空间且共用一名，复制后会指向**同一** Secret——向导需提示「同空间已存在该 Secret，将共享；若生产需独立密钥请改名后再绑」。可选高级：建议名 `{env_code}-{secret_name}`（用户确认后写块引用）。

**确认应用结果**：

- 目标 Block + Attachment（draft）
- `pending_secrets[]`：需补值启用的清单（深链到 Secret 编辑/启用页）
- `reused_active_secrets[]` / `blocked_inactive_secrets[]`

**非目标**：挂源块；拷贝密文；把 pending Secret 当成可部署。

**闭环**：

```text
copy-apply
  → 配置 draft + pending Secrets
  → 用户补值并启用 Secret（active）
  → Publish 配置 → 部署（Merge 仅接受 active）
```

---

## 9. Catalog

`GET /deploy_config/catalog`（或 `/blocks/catalog`）：

- `kinds`：env / file  
- `file_formats`  
- `visibilities`：private / public  
- `share_scopes`：namespace / services  
- `write_modes`：open / maintainers  
- `value_modes`：plain / secret  
- `release_sources`：publish / rollback / deploy_pin  
- `rollout_statuses`：pending_deploy / live / superseded / current_not_live  
- 文案 hint/detail 后端维护（遵守 backend-catalog 规约）

---

## 10. 与部署流水线

`CreateServiceDeploy`：

1. **无配置关联**：允许部署；EffectiveConfig 为空；`config_release_no` 可空；成功后 `live_release_no` 保持空。
2. **有关联且已 published**：按 `current_release_no` 的 snapshot Merge；请求/记录写入 `config_release_no`。
3. **有关联但仍为 draft**：若目标环境 `allow_deploy_unpublished=false`（生产默认）→ **拒绝部署**；否则允许但 UI/API **警告**，成功默认**不**写入 `live_release_no`（见 §5.8.2）。
4. 写入 `ConfigSnapshot`（可空）+ Pipeline 注入参数（P0 主路径，见 §4.3）。
5. **部署成功回调**：若有合法 `config_release_no` → 更新 DeployConfig.`live_*`（§5.8.2），使版本历史出现「线上使用中」。

**配置回滚**只改期望组合（current）；**不**自动改 live。需再次成功部署后 live 才追上。**部署回滚**若带历史 ConfigSnapshot 且成功，应按该次钉住的 `config_release_no` 更新 live（若快照中带有）。

---

## 11. 迁移策略

| 阶段 | 动作 |
|------|------|
| P0 | 新表 `config_blocks` / `block_revisions` / `attachments` / `config_releases`；Publish/Rollback + 复制预览 API + UI |
| P0.1 | 迁移：LocalItem → 私有块 + rev1；Binding+Asset → 块；已有配置的单元生成 release #1；无配置单元不强制建根 |
| P1 | 下线旧 LocalItem/Asset/Binding 写接口；GC；块 diff |
| P1 | K8s Injector；`${secret:}` 全链路 |

---

## 12. 非目标（P0 不做）

- 强制每个部署单元必须配置 / 必须 Publish 才能部署。
- Apollo / Nacos / Vault 作为配置内容主来源。
- 配置块跨空间共享。
- **配置块跨环境直挂 / 共享同一 block id**（跨环境只允许复制创建）。
- 跨环境复制时拷贝 Secret **明文**或把 pending Secret 当作可部署。
- 用「假密文」填充禁用 Secret 以骗过校验（只允许 pending 空密文）。
- 配置块级完整 IAM / 按人 ACL 矩阵（用环境隔离 + ConfigPolicy + write_mode 代替）。
- 文件块二进制上传（先文本）。
- 运行时热更新 / 配置中心 watch。
- 回滚配置后自动 redeploy（P1 可选）。
- Secret 值钉死到某一密钥版本。
- `allowed_env_types` 白名单式「软隔离」（已由强制 `environment_id` 取代）。

---

## 13. 验收标准

1. 新建部署单元可不配任何配置，仍可发起部署（空注入）。
2. 单元「应用配置」Tab 可：**关联公共配置**、**添加私有配置**、**从其他环境复制预填**。
3. 运维可在「公共配置」按**环境**维护 env/file 块，并在本环境内按服务授权。
4. 私有块仅本单元可见可挂；**跨环境挂载 API 返回 400**；越权关联 403/400。
4.1 生产环境默认：不可挂本环境 namespace 级公共块；跨环境复制 in/out 默认拒绝；公共块默认 `write_mode=maintainers`；禁止 draft 部署。
4.2 非生产环境默认：本环境可 namespace 共享、可从其他环境复制创建、公共块默认可协同改写。
5. 预览与部署对 `${secret:name}` 与 env secret 模式均能解析；缺 Secret 失败信息明确。
6. 同 key / 同 mount_path 冲突时明确报错并指出冲突块。
7. 块内容升版 / 单元 Publish / 块级与组合回滚行为符合 §5。
8. 跨环境复制：目标环境新块；保留 secret **key/引用名**；默认可建 **pending 占位 Secret**；清单引导补值启用；**绝不**拷贝密文。
9. **版本上线态**：Publish 后未部署显示「已发布未上线」；部署成功后该 release 显示「线上使用中」，且 `live_release_no` 更新；`current ≠ live` 时 **应用配置** Tab 明确提示并引导部署。
10. 块版本历史可查 **refs**（仅本环境单元）。

---

## 14. 实现清单（建议顺序）

1. `enum.go` / `catalog.go` / `model.go`（Block 含必填 `environment_id` + BlockRevision + Attachment + ConfigRelease + 惰性 DeployConfig；`write_mode`）
2. ConfigPolicy：默认派生 + Ensure/Effective；同环境挂载 / 跨环境复制 / draft 部署门禁
3. `impl`：CRUD、升版（`base_revision`）、Available（按单元环境过滤）、Merge、Secret 解析；环境不相等硬拒
4. `impl`：Publish、Rollback、copy-preview/apply（新块 + `ensure_pending_secrets`）+ 审计
4.1 Secret：`pending` 态、空密文合法、`GetSecretForResource*`/配置 Merge 拒绝非 `active`；启用须非空密文
5. API + 公共配置菜单（按环境）与独立表单页 + 版本 Tab
6. 部署单元 **应用配置** Tab（空态 + 挂本环境公共 / 加私有 + 发布历史）
7. **从其他环境复制**独立向导（配置复制 + pending Secret 清单 / 深链补值）
8. `service_deploy`：无配置可部署；draft 门禁；live_* 回写；P0 ConfigSnapshot/Pipeline
9. 版本列表 / refs（本环境）与前端徽标
10. 迁移：旧数据写入块时带上单元/资产所属 `environment_id`

---

## 15. 修订记录

| 日期 | 说明 |
|------|------|
| 2026-08-16 | 首版：配置块取代 LocalItem/Asset/Binding/Provider 主路径 |
| 2026-08-16 | 增补：ConfigBlockRevision + ConfigRelease；块级/单元组合回滚；与部署回滚边界 |
| 2026-08-16 | 配置非必填；单元侧挂公共/加私有；跨环境复制预填向导 |
| 2026-08-16 | 增补：current vs live；版本引用/上线态；部署成功回写 live_* |
| 2026-08-16 | 增补：权限可宽可紧（ConfigPolicy）；§16 设计评审与 P0 补强 |
| 2026-08-16 | **一等原则**：配置块强制环境隔离；跨环境仅复制创建；复制不带 Secret |
| 2026-08-16 | 修订：复制保留 secret key/引用；可建 `pending` 占位 Secret，补值启用后再用（§6.4 / §8.4） |

---

## 16. 设计评审结论（合理性 / 闭环 / 完整性）

> 对照：K8s ConfigMap·Secret + 挂载、GitOps Desired vs Live、Helm Release、配置中心**分环境**、十二要素。  
> 结论：**主模型合理、主闭环完整**；环境隔离 + 跨环境复制（配置/key 可拷、密文不可拷、pending 占位）为一等原则。

### 16.1 合理性（做得对的）

| 点 | 行业对齐 | 评价 |
|----|----------|------|
| 配置块 = 内容权威；Attachment = 组装 | ConfigMap 与 Pod 引用分离 | 正确 |
| 创建/编辑 ≠ 上线；`current` vs `live` | GitOps Desired / Synced | 正确，亮点 |
| **块强制绑定 environment** | 配置中心分 env | **一等正确** |
| **复制配置+Secret 名，pending 占位补密文** | 晋升降级拷模板、密钥后补 | **一等正确**；优于只列待办 |
| 冲突默认 error、Merge 仅 active Secret | 安全默认 | 正确 |
| 同环境 ConfigPolicy 宽紧 | 对齐 DeployPolicy | 正确 |

### 16.2 主闭环（已闭合）

```text
编辑块/关联 → draft → Publish(current) → Deploy 成功(live)
跨环境：copy → 新块@目标环境 + pending Secret
       → 用户补值并启用 → Publish → Deploy（仅 active 可解析）
```

### 16.3 其余 P0 实现约束

| # | 项 | 约束 |
|---|----|------|
| 1 | 环境隔离 | `environment_id` 硬相等 |
| 2 | 生产 draft 部署 | `allow_deploy_unpublished=false` |
| 3 | P0 注入路径 | ConfigSnapshot / Pipeline 参数 |
| 4 | `sort_order` | P0 仅 UI |
| 5 | 公共块爆炸半径 | 本环境 `affected_unit_count` |
| 6 | 并发写 | `base_revision` → 409 |
| 7 | 审计 | 含 copy / pending secret 创建 |
| 8 | Secret | **零密文拷贝**；`ensure_pending_secrets`；Merge 仅 `active` |
| 9 | 同名 Secret | 同空间复用并提示共享；可选改名 |

### 16.4 有意不做

- 热更新、跨空间共享块、块级 IAM、跨环境直挂、复制密文、pending/inactive 可部署、用假密文骗过启用。

### 16.5 总评

| 维度 | 评分 | 说明 |
|------|------|------|
| 合理性 | 高 | pending 占位闭环完整 |
| 闭环性 | 高 | 配置与密钥待办一条链路打通 |
| 完整性 | 高 | 须处理 Secret **按空间**唯一的同名提示 |

**建议**：`GetSecretForResource*` 与配置 Merge **单测必盖** pending/inactive 拒绝路径。
