# Secret 多存储后端设计（Application / Vault）

> 状态：设计拍板稿（待实现）  
> 范围：`server/flow/secret` 敏感值 **at-rest** 存放引擎  
> 不替代：AccessPolicy / Domain / Rotation / MLE 传输密封 / deploy_config 的 Vault 配置拉取适配器

---

## 1. 背景与目标

### 1.1 现状

| 层 | 现状 |
|----|------|
| 元数据 | MySQL `mflow_secrets`（策略、域、版本号、引用…） |
| 敏感值 | **唯一路径**：`application.EncryptString` → 密文进 `secret_value` + `mflow_secret_versions` |
| 策略字段 | `StoragePolicy.engine` 已枚举 `application \| vault \| kms`，**非 application 被 Validate 拒绝** |
| 接口预留 | `StorageBackend{Put,Get,Delete}` 空壳，无实现、无接线 |
| 易混淆点 | `mdeploy/deploy_config` 的 `VaultKVAdapter` 是 **配置源拉取**，不是 Secret 仓库 |

### 1.2 目标

1. **多后端**：至少 `application`（默认内置）与 `vault`（HashiCorp Vault KV v2）。
2. **配置决定默认引擎**：进程级配置了可用的 Vault → **新建 Secret 默认 `engine=vault`**；未配置 → 默认 `application`。
3. **元数据仍在平台 DB**：Vault 只持有敏感载荷；策略、鉴权、域、轮转、引用、MLE 语义不变。
4. **MLE / AccessPolicy 正交**：传输密封与访问白名单不因引擎改变。
5. **与 deploy_config Vault 适配器解耦**：可共享 HTTP/认证小工具，**禁止**复用 `VaultKVAdapter` 语义。

### 1.3 非目标（本期）

- KMS 引擎实装（枚举保留，Validate 仍拒绝，直至单独设计）
- Agent/CSI「服务端永不看见明文」的 inject-only 路径（可后置）
- 跨集群多 Vault 联邦、每 Namespace 独立 Vault 凭证（一期全局集群配置）
- 把已有 `application` 密文自动静默迁到 Vault（提供显式迁移工具即可）

---

## 2. 行业对照（结论）

| 模式 | 做法 | 本产品选择 |
|------|------|------------|
| **A. Vault 作真相源** | DB 只存 path/version；值在 KV | ✅ **Vault 引擎采用** |
| **B. Vault Transit** | 值仍在 DB，用 Transit 加解密 | ❌ 不替代 A；与现有 `encrypt_key` 重复 |
| **C. Vault Agent/CSI** | 运行时注入，服务端不取密 | ⏳ 二期（Job/Agent）；一期仍由平台 Resolve 后注入/密封下发 |
| **D. 双写 DB+Vault** | 同步两份明文/密文 | ❌ 一致性与泄露面差 |

平台角色对齐 **「策略与编排层 + 可选自建密文仓」**：有 Vault 时平台不再把敏感值落库；无 Vault 时保持今日 application 加密落库。

---

## 3. 总体架构

```text
                    ┌─────────────────────────────────────────┐
                    │  API / Expand / Facility / DeployConfig  │
                    │  （AccessPolicy + Domain + MLE 不变）      │
                    └───────────────────┬─────────────────────┘
                                        │ plaintext in memory (short-lived)
                                        ▼
                    ┌─────────────────────────────────────────┐
                    │           Secret Material Store         │
                    │  ResolveEngine(sec) → StorageBackend    │
                    └─────────────┬───────────────┬───────────┘
                                  │               │
                     application  │               │ vault
                                  ▼               ▼
                     EncryptString            Vault KV v2
                     → MySQL secret_value     → engine_ref path
                     → mflow_secret_versions  → 版本在 Vault；
                       （含密文）                平台版本表仅元数据
```

**原则：一 Secret 一行元数据；敏感字节只存在于其声明的一个引擎。**

---

## 4. 配置与默认引擎

### 4.1 配置块（IOC，对齐 `[lock]` / `[mle_platform]`）

挂在 `SecretServiceImpl` 或独立 `secret.StorageConfig`：

```toml
[secret.storage]
  # 显式默认；空则：vault 已启用 → vault，否则 application
  # default_engine = "vault"

  [secret.storage.vault]
    enabled = true
    address = "https://vault.example.com:8200"
    # 认证：Token 或 AppRole 二选一（都配时优先 Token）
    token = ""                    # 或 env VAULT_TOKEN
    # token_file = "/run/secrets/vault_token"
    # role_id = ""
    # secret_id = ""
    # secret_id_file = "/run/secrets/vault_secret_id"
    # approle_mount = "approle"
    namespace = ""                 # Vault Enterprise namespace，可空
    kv_mount = "secret"           # KV v2 mount
    path_prefix = "devops/mflow"  # 逻辑前缀
    # ca_cert_file = "/etc/ssl/certs/vault-ca.pem"
    tls_skip_verify = false
    timeout_seconds = 10
```

环境变量覆盖（建议）：`SECRET_STORAGE_DEFAULT_ENGINE`、`SECRET_VAULT_ENABLED`、`VAULT_ADDR`、`VAULT_TOKEN`、`VAULT_TOKEN_FILE`、`VAULT_ROLE_ID`、`VAULT_SECRET_ID`、`VAULT_NAMESPACE`、`VAULT_CACERT`。

### 4.2 默认引擎解析

```text
DefaultEngine():
  if config.default_engine 显式设置 → 用它（须已启用）
  else if vault.enabled && address+token 可用 → vault
  else → application

Create 时：
  storage_policy.engine 空 → DefaultEngine()
  engine=vault 但 vault 未启用 → 400
  engine=application 始终允许（即使默认是 vault，便于迁移/逃生）
```

**产品文案**：控制台创建页「存储引擎」默认选中 `DefaultEngine()`；catalog 中 Vault 项仅在 `vault.enabled` 时 `Disabled=false`。

### 4.3 引擎是否可变更

| 操作 | 约定 |
|------|------|
| 创建后改 `engine` | **禁止**（避免半迁移状态） |
| 迁仓 | 走显式 `POST /secret/{id}/migrate-storage`（见 §10） |
| 改 `engine_ref` | **禁止**（创建时生成，稳定身份） |
| 改 `max_versions` | 允许；Vault 侧按策略 prune / 平台侧截断元数据 |

---

## 5. 数据模型

### 5.1 `StoragePolicy`（保持字段，语义收紧）

```text
engine: application | vault | kms(预留)
engine_ref: 引擎内稳定引用
max_versions: 平台保留的历史版本上限
```

**`engine_ref` 生成（Vault）**

```text
{path_prefix}/{namespace}/{secret_id}
→ Vault API: /v1/{kv_mount}/data/{engine_ref}
```

- 用 **secret_id** 而非 name：改名不影响路径。
- `namespace` 为产品 Namespace（租户空间），不是 Vault Enterprise namespace（后者在客户端 Header）。

**`engine_ref`（application）**

- 可空；敏感值仍在行内 `secret_value`。
- `encrypt_type=application` 保持现状。

### 5.2 行内 `secret_value` 约定

| Engine | `secret_value` 列 | `encrypt_type` |
|--------|-------------------|----------------|
| application | app 密文（或 pending 空） | `application` |
| vault | **恒空**（或固定哨兵 `__vault__`，推荐空 + 只认 engine） | `vault` |
| reference | 空（逻辑不变） | — |

管理端 Get/List **永远脱敏**；不得把 Vault path 当秘密，但 path 可出现在详情非敏感区（`storage_policy.engine_ref` 已是 JSON 字段）。

### 5.3 版本表 `mflow_secret_versions`

| Engine | `secret_value` 列 | 新增建议字段 |
|--------|-------------------|--------------|
| application | 历史 app 密文（现状） | — |
| vault | **空** | `backend_version`（Vault KV v2 version 号） |

列表/回滚 API 对外仍暴露平台 `version`（单调）；内部映射 `backend_version`。

Rollback（Vault）：

1. 读历史行的 `backend_version`（或当时值已不在平台 → 调 Vault `?version=` Get）  
2. `Get(ref, backend_version)` → `Put(ref, plaintext)` 写成最新  
3. 追加平台版本元数据；按 `max_versions` prune（删平台元数据；Vault 可用 `delete_metadata` / `destroy` 按策略，一期可只 destroy 超出部分）

---

## 6. StorageBackend 接口（实装级）

替换空壳为可版本化接口：

```go
type PutOptions struct {
    // 可选：CAS / 预期版本；一期可空
}

type PutResult struct {
    BackendVersion int    // Vault KV v2 version；application 可用平台 current_version
    Ref            string // 确认后的 engine_ref
}

type GetOptions struct {
    Version int // 0 = latest
}

type StorageBackend interface {
    Engine() STORAGE_ENGINE
    // EnsureRef 创建时分配/校验 ref
    EnsureRef(sec *Secret) (string, error)
    Put(ctx context.Context, ref string, plaintext []byte, opt PutOptions) (*PutResult, error)
    Get(ctx context.Context, ref string, opt GetOptions) ([]byte, error)
    Delete(ctx context.Context, ref string) error
    // DestroyVersions 按 max_versions 销毁后端历史（Vault）；application no-op
    DestroyVersions(ctx context.Context, ref string, keepRecent int) error
}
```

实现：

| 实现 | 包建议 | 说明 |
|------|--------|------|
| `ApplicationBackend` | `secret/storage/application.go` | 包装现 `EncryptString`/`DecryptString`；Put 写入调用方传入的 Secret 行由 Service 落库，或 Backend 只负责编解码由 Service 写库——**推荐 Backend 无 DB 依赖，只做 codec；DB 写入仍在 impl** |
| `VaultKV2Backend` | `secret/storage/vault.go` | HTTP KV v2；值结构见下 |
| `Registry` | `secret/storage/registry.go` | `Get(engine) (StorageBackend, error)` |

**更干净的职责切分（推荐）**：

```text
MaterialCodec / Backend:
  - Vault: 真正的远程 Put/Get/Delete
  - Application: Encode/Decode（encrypt_key）；「Put」=返回密文字节，「Get」=解密

SecretServiceImpl:
  - 事务：写元数据 + 调 Backend + 写版本行
  - application：Backend.Encode 后写入 secret_value
  - vault：Backend.Put 后清空 secret_value，记 backend_version
```

为少改动，也可让 `ApplicationBackend.Put` 直接改 `sec.SecretValue` 密文；**Vault.Put 禁止写 MySQL**。

### 6.1 Vault KV 载荷格式

```json
{
  "data": {
    "value": "<plaintext string>",
    "meta": {
      "secret_id": "...",
      "namespace": "...",
      "domain": "delivery|ops"
    }
  }
}
```

- 单字段 `value`：对齐平台「一个 Secret 一个字符串值」模型（含 JSON/多行）。
- 不做 map 展开，避免与 deploy_config Vault env map 混淆。

### 6.2 认证与韧性

- **Token**：静态 `token` / `token_file`（优先）。
- **AppRole**：`role_id` + `secret_id`（或 `secret_id_file`）；login 后缓存 `client_token`，按 `lease_duration` 提前刷新；401/403 清缓存并 **自动重登重试一次**。
- **TLS**：默认系统根证书；可选 `ca_cert_file`；仅排障用 `tls_skip_verify`。
- **Enterprise namespace**：请求头 `X-Vault-Namespace`。
- **启动探测**：Init 时 `GET /v1/sys/health`（失败只 Warn，不阻断注册）。
- **保留策略**：写入 / 改 `max_versions` 时同步 Vault path `max_versions`（best-effort）。
- 超时、4xx/5xx 映射为 `exception`（Vault 不可用 → 创建/取密失败，**不降级读 DB 空值**）；错误体优先解析 `errors[]`。
- 不在平台缓存明文。

---

## 7. 写路径（Create / Update / Rotate / Rollback）

统一伪代码：

```text
writeMaterial(sec, plaintext, reason):
  if reference or pending&&plaintext=="" → 跳过 Backend；DB 按现状
  be := registry.Must(sec.StoragePolicy.Engine)
  ref := sec.StoragePolicy.EngineRef or be.EnsureRef(sec)
  res := be.Put(ctx, ref, plaintext)
  switch engine:
    application:
      sec.SecretValue = ciphertext from put
      append Version{secret_value: ciphertext, ...}
    vault:
      sec.SecretValue = ""
      sec.EncryptType = "vault"
      append Version{secret_value: "", backend_version: res.BackendVersion, ...}
  sec.CurrentVersion++
  pruneVersions + be.DestroyVersions(ref, max_versions)
```

| 入口 | 变化 |
|------|------|
| `CreateSecret` / `UpdateSecret` | 去掉「先 Encrypt 再无脑存」；改为 `writeMaterial` |
| `RotateWithToken` | 同上 |
| `RollbackVersion` | 按引擎取历史 → `writeMaterial` |
| `DeleteSecret` | soft-delete 元数据；Vault **可选** `Delete` metadata（建议 soft-delete 时标记，硬删/GC 任务再 destroy，防误删） |
| MLE `secret_value_sealed` | **先** Unseal 得明文，**再** `writeMaterial`（顺序不变） |
| CREDENTIAL_SYNC | 走 Create/Update，自动吃 `DefaultEngine()` |

**事务边界**：

- application：DB 事务内完成（与今一致）。
- vault：**先 Vault Put 成功，再提交 DB**；若 DB 失败 → **补偿** Delete 新 path（创建/迁入）或 Destroy 新 `backend_version`（更新）；补偿失败记 Warn 留审计，可人工 reconcile。  
  避免「DB 成功 Vault 失败」导致有元数据无值。  
  顺序：**Vault → DB**（宁可短暂孤儿密文，不可「可取用的空 Secret」）。

---

## 8. 读路径（Resolve / Expand / Facility…）

```text
readMaterial(sec):
  if reference → 解析目标后递归（一层）
  if pending/inactive → 拒绝（现状）
  be := registry.Must(engine)
  switch engine:
    application:
      Decrypt(sec.SecretValue) 或 be.Get(row ciphertext)
    vault:
      be.Get(engine_ref, latest)
  return plaintext
```

`GetSecretForResource*` 仍：`AuthorizeDomain` → `AuthorizeAccess` → `readMaterial`。  
上层 Expand / merge / Facility **无感**。

MLE 密封下发：在 `readMaterial` **之后** `SealIfRequested`（不变）。

---

## 9. 与现有能力矩阵

| 能力 | application | vault |
|------|:-----------:|:-----:|
| AccessPolicy / Domain / Share / Reference | ✅ | ✅ |
| 版本列表 / 回滚 / MaxVersions | ✅ | ✅（Vault 真源 + 平台元数据） |
| Rotation Token / Job | ✅ | ✅ |
| MLE 上传密封 / 响应密封 / Agent 密封 | ✅ | ✅ |
| pending 占位 | ✅（空密文） | ✅（不 Put，无 ref 或空 ref） |
| CREDENTIAL_SYNC | ✅ | ✅（默认引擎） |
| 浏览器控制台明文展示 | ❌（始终脱敏） | ❌ |
| deploy_config VaultKVAdapter | 无关 | 无关（不同用例） |

---

## 10. 迁移

`POST /secret/{id}/migrate-storage`

```json
{
  "target_engine": "vault",
  "confirm": true,
  "destroy_source": false
}
```

| 字段 | 说明 |
|------|------|
| `target_engine` | `application` \| `vault` |
| `confirm` | 必须 `true` |
| `destroy_source` | 成功后销毁源数据：application→清空版本表密文列；vault→`Delete` 旧 path。默认 `false` |

流程：

1. 权限：`flow.secret:manage`
2. 拒绝引用类型、同引擎、目标未启用
3. 有值：`readMaterial`（源）→ 切 `storage_policy.engine` → `writeMaterial`（目标）→ 追加平台版本
4. 无值（pending）：仅切换引擎元数据；目标为 vault 时预分配 `engine_ref`
5. `destroy_source` 按上表清理源
6. 审计事件：`secret.storage_migrated`（无明文）

批量迁移：运维脚本循环调用同一 API；不做静默后台全量。示例：

```bash
# 将列表中的 application Secret 迁到 vault（需管理端 Token）
BASE=https://devops.example/api/devops-server/v1
TOKEN=...   # Bearer
for id in sid-1 sid-2; do
  curl -sS -X POST "$BASE/secret/${id}/migrate-storage" \
    -H "Authorization: Bearer $TOKEN" \
    -H "Content-Type: application/json" \
    -d '{"target_engine":"vault","confirm":true,"destroy_source":false}'
  echo
done
```

迁仓后抽检：详情 `storage_policy.engine=vault`、`engine_ref` 非空、版本行有 `backend_version`。

---

## 11. API / Catalog / 前端

| 面 | 变更 |
|----|------|
| `GET /secret/catalog` | `storage_engine`；`default_engine`；`vault_configured` / `vault_healthy` / `vault_address` |
| `GET /secret/storage/status` | 存储后端状态；`refresh=true` 时再 Ping Vault |
| Create/Update OpenAPI | `storage_policy.engine` 可选；默认服务端填充 |
| 详情 | 展示引擎、engine_ref（非密）、不可编辑引擎；「迁仓」Modal 可选 `destroy_source` |
| 新建页 | 默认引擎 = catalog.default_engine；未配 Vault 不展示或灰置 Vault |
| 列表页 | 「存储」列展示引擎标签 |

---

## 12. 安全与运维

1. **Vault Token / AppRole** 最小权限：仅 `path_prefix/*` 的 create/update/read/delete/destroy。  
2. **审计**：平台 Event 仍禁止明文；记 `engine`, `engine_ref`, `backend_version`, `secret_id`。  
3. **备份**：application 随 DB；vault 随 Vault 快照——文档写清 RPO。  
4. **泄露面**：平台内存取密窗口与今相同；Vault 把「磁盘上的第二份密文」从业务 DB 挪走。  
5. **失败模式**：Vault 宕机 → 该引擎 Secret 读写失败；application Secret 不受影响（多引擎并存价值）。
6. **写补偿**：Vault Put 成功但 DB 提交失败时，Create/迁入 Vault 会 Delete path；Update 会 Destroy 刚写入的 `backend_version`（补偿失败仅打日志，可人工 reconcile）。

### 12.1 推荐 Vault Policy（示例）

```hcl
# 仅允许平台 path_prefix 下 KV v2 数据与元数据
path "secret/data/devops/mflow/*" {
  capabilities = ["create", "update", "read"]
}
path "secret/metadata/devops/mflow/*" {
  capabilities = ["read", "delete", "list", "update"]
}
path "secret/destroy/devops/mflow/*" {
  capabilities = ["update"]
}
```

AppRole 建议：`token_ttl` 短、`secret_id_ttl` 可控；生产用 `secret_id_file` / `token_file` 注入，勿把长期 Token 写进配置仓。

### 12.2 运维检查清单

| 项 | 命令 / 观察点 |
|----|----------------|
| 配置就绪 | `enabled` + `address` + Token 或 AppRole |
| 进程日志 | `vault storage backend registered` / health Warn |
| Catalog / Status | `GET /secret/storage/status`；`vault_healthy` |
| 抽检 | 新建 Secret → 详情 `engine_ref` 非空、DB `secret_value` 为空 |
| 回滚 | 版本表有 `backend_version`，回滚成功后 Vault 最新版本递增 |

### 12.3 本地联调（Docker Vault）

```bash
bash server/scripts/vault-dev-up.sh
source server/etc/vault.dev.env
go test ./server/flow/secret/storage -run Live -count=1 -v
```

进程接入：在 `application.toml` 启用 `[secret.storage.vault]`，或依赖 `vault.dev.env` 中的环境变量（需 IOC 能绑定嵌套 `env`；最稳妥是写 toml）。当前本机 MySQL/Redis 未起时，可只跑上述 storage live 单测验证后端。

---

## 13. 实施分期

| 阶段 | 内容 | 验收 |
|------|------|------|
| **P0** | 抽出 `storage` 包；`ApplicationBackend`；Service 全路径改走 Registry；行为与今字节级兼容 | 现有单测 / 联调无回归 | ✅ 已落地：`WriteMaterial`/`ReadMaterial`、引擎冻结、catalog `default_engine` |
| **P1** | Vault 配置 + `VaultKV2Backend`；默认引擎逻辑；放开 Validate/catalog | 配 Vault 后新建默认进 Vault；Resolve/Rotate/Rollback 通 | ✅ 已落地：KV v2 Put/Get/Delete/DestroyVersions；`backend_version`；删除清 path |
| **P2** | `migrate-storage` API + 运维说明；版本 prune/destroy | 抽样 Secret 迁仓可逆或可销毁 | ✅ 已落地：`POST /secret/{id}/migrate-storage`；`destroy_source`；事件 `secret.storage_migrated` |
| **P3** | AppRole、Vault 产品化与韧性 | AppRole 可登录；新建默认引擎；详情可迁仓 | ✅ AppRole + 401 重试、CA、health、max_versions 同步、列表/迁仓 UI；**KMS 不做** |

**明确不做**：双写、Transit 替代 application、默认把 Namespace 强制全部 Vault。

---

## 14. 决策冻结

| 项 | 决策 |
|----|------|
| 默认引擎 | Vault 配置可用 → `vault`，否则 `application` |
| 敏感值位置 | 单引擎单场所；Vault 时 DB 不存密文 |
| 版本真相 | Vault：KV v2；平台表存元数据 + `backend_version` |
| 与 MLE | 正交；先 Unseal/后 Seal，中间 `read/writeMaterial` |
| 与 deploy_config Vault | 产品与代码隔离 |
| 引擎切换 | 仅显式迁移 API |
| KMS | **本期不做**（接口枚举预留，Validate/新建均不可选） |
| 写事务 | Vault 先成功再提交 DB |

---

## 15. 代码落点（预期）

```text
server/flow/secret/
  STORAGE_BACKEND_DESIGN.md          ← 本文
  storage/
    registry.go                      ← Config / Backend / Registry
    application.go
    vault.go                         ← KV v2 + AppRole + Ping + 补偿用 Destroy
  material.go                        ← WriteMaterial / ReadMaterial
  catalog.go                         ← default_engine + vault 可用性
  impl/secret.go / rotation.go / migrate_storage.go
  impl/impl.go                       ← 注入 Storage、注册 Vault、启动 Ping
server/etc/application.toml          ← [secret.storage] 示例
```

---

## 16. 开放问题（可默认关闭）

| 问题 | 建议默认 |
|------|----------|
| Soft-delete 是否立刻删 Vault 数据 | 否；GC/硬删时 destroy |
| pending 是否预创建 Vault path | 否；首次有值再 Put |
| 是否允许租户自带 Vault | 否（一期全局）；二期再谈 |
| application 是否在「默认 vault」后禁止新建 | 否；保留逃生与渐进迁移 |
