# 环境对象存储设施（Object Storage Facility）设计

> **状态**：**已定稿（P0 可实施）**（2026-09-08）— 含评审闭合 T1–T5；实施以本文 + [artifact DESIGN §12](../../flow/artifact/DESIGN.md) 为准；变更须修订决策表 §10。  
> 归属：`cmdb/facility`（接入点登记）+ `flow/artifact`（报告证据消费）+ Agent（同环境上传）。  
> 本地默认实现：**MinIO**（S3 API）；生产可换 OSS / S3 / COS，**控制面只依赖 S3 兼容 SDK**。

## 一句话

**把对象存储登记为环境级公共设施**；同环境 Agent **内网直连**私有桶上传报告；制品详情只存稳定 `raw_ref`（主用 `osf://`）；人查看时经控制面鉴权（反代/302 或短时签名）。浏览器 HTTP 入口**复用环境 APISIX**，不另建 Caddy/Nginx 边缘。

---

## 1. 为什么是「环境公共设施」

### 1.1 与现有 Facility 契约一致

[`cmdb/facility/README.md`](./README.md)：**公共设施 = 环境级共享接入点（可发现 + 可选用），不是资源清单。**

| 已有例子 | 本设施 |
|----------|--------|
| `kind=registry` 镜像仓 | `kind=object_storage` 通用对象存储 |
| Agent `env_name` 落在对应环境 | Agent **就近**访问本环境 MinIO |
| 凭证挂 `credential_secret_id` | AccessKey 进 Secret，设施只挂引用 |

### 1.2 行业对照（采纳理由）

| 路线 | 做法 | 本平台 |
|------|------|--------|
| **环境隔离存储** | 每 VPC/环境自有桶或自有 MinIO | **采纳**：网络可达、爆破半径、权限边界清晰 |
| 平台中心桶 + 前缀隔离 | 单一全局 S3，`{env}/...` | 不否定；多云/断网/强隔离场景不如环境设施 |
| 报告进 DB / 日志 | 大 HTML/SARIF 塞库 | **禁止**（与 artifact §12 一致） |

**结论**：环境 Facility + 私有桶 + 预签名，与 Harbor「环境仓」、制品「环境隔离登记」同一产品叙事，符合主流 DevOps / DevSecOps。

### 1.3 明确不管什么

| 管 | 不管 |
|----|------|
| 通用 blob：报告、静态站、非镜像包 | **容器镜像 / OCI**（继续 `kind=registry`） |
| S3 兼容接入与签发 | MinIO 集群运维安装（可由运维手册，不进控制面） |
| 稳定对象引用 + 短时访问 | 永久公开 URL |

---

## 2. 概念模型

```text
Environment（如 prod / test）
  ├── Facility kind=registry          → 镜像
  ├── Facility kind=object_storage    → MinIO/S3（本设计）
  │     ├── bucket 或前缀 reports/    → CI 证据全文
  │     ├── bucket 或前缀 static/     → 前端静态发布（P2）
  │     └── bucket 或前缀 packages/   → 环境内包分发（P2）
  └── Agents（env_name=该环境）
        └── 跑 Job → 上传报告 → PostEvidence(raw_ref)
```

### 2.1 设施类型

新增：

| 字段 | 值 |
|------|-----|
| `kind` | `object_storage` |
| catalog 分组 | **可选**（不计入建设完整度；无设施时证据仍可只报指标） |
| `provider` | `minio` \| `s3` \| `oss` \| `cos` \| `other` |
| `protocol` | 多为 `https` / `http`（内网 MinIO） |
| `address` / `host`+`port` | S3 API endpoint（如 `http://minio.env.svc:9000`） |
| `credential_secret_id` | 存 `access_key` / `secret_key`（或 STS 角色材料）的 Secret |
| `labels` / `extras`（建议约定） | 见 §2.2 |

与现有可选 `kind=artifact`（通用制品/包仓库）关系：

- **`object_storage`**：S3 语义，预签名、桶策略、多前缀用途。  
- **`artifact`**：可继续表示 Nexus/Artifactory 等「包仓库产品」；**不**与本设施合并。  
- 若某环境只有 Nexus 无 MinIO，报告通道可后续做适配器；**MVP 只做 S3 兼容。**

### 2.2 设施约定配置（extras / labels）

建议在 Facility `extras`（JSON）或结构化扩展字段中固定：

| 键 | 说明 | 示例 |
|----|------|------|
| `s3_region` | 区域；MinIO 常用 `us-east-1` | `us-east-1` |
| `s3_force_path_style` | MinIO 通常为 true | `true` |
| `bucket_reports` | 报告桶（可与下两项同桶） | `shipdeck-reports` |
| `bucket_static` | 静态资源桶（P2） | `shipdeck-static` |
| `bucket_packages` | 包分发桶（P2） | `shipdeck-packages` |
| `key_prefix` | 可选全局前缀 | `shipdeck/` |
| `presign_endpoint` | **可选**；浏览器 / 控制面签名与 GetObject 用的 Host（与内网 `address` 可分离） | `https://minio.example.com` |
| `presign_get_ttl_sec` | GET 签名默认 TTL | `600` |
| `presign_put_ttl_sec` | PUT 签名默认 TTL | `900` |
| `max_upload_bytes` | 单对象上传上限（upload-url 校验） | `104857600`（100MB） |

**网络语义（T1 冻结）**：

| 字段 | 谁用 | 说明 |
|------|------|------|
| `address`（或 host:port） | **Agent 预签名 PUT** | 内网 S3 API；签名 Host 与此一致 |
| `labels.presign_endpoint` | **控制面反代 GetObject / 浏览器 302 预签名 GET** | 控制面或办公网可达的同一 MinIO 入口；未配则回退 `address` |

**禁止**默认假设「任意部署拓扑下控制面都能直连环境内网 `address`」。本地开发两者可同为 `http://127.0.0.1:9000`。

配置落在 Facility **`labels`**（当前无独立 extras 列）；键名与上表一致。

**MVP 允许三用途共用一个物理 bucket**，用 key 前缀隔离：`reports/`、`static/`、`packages/`。生产建议分桶以便策略与生命周期不同。

### 2.3 稳定对象引用 `raw_ref`

**库内只存稳定引用，不存带签名的 URL。**

**P0 主格式**（换 endpoint 不改行；打开报告按 URI 内嵌 env/facility 解析，见 T4）：

```text
osf://{environment_id}/{facility_id}/{bucket}/{key}
```

兼容解析（存量或外部工具）：

```text
s3://{bucket}/{key}
```

（`s3://` 打开时按**当前调用上下文的 environment_id** 再 Pick 设施，晋升场景优先 `osf://`。）

| 字段 | 存什么 |
|------|--------|
| `raw_ref` | 上式稳定引用；可选并列列存 `content_type` / `size`（P1） |
| `report_uri` | **对外展示用稳定入口**：如 `/api/.../evidence/{id}/report`（302/JSON 再换签）；**禁止**把 `?X-Amz-Signature=` 永久写入 |

---

## 3. 对象 Key 布局

### 3.1 报告（P0）

```text
reports/
  {namespace}/
    {environment_id}/
      {digest_or_build}/          # 优先 digest；构建级证据可用 build_id
        {kind}/                   # unit_test|coverage|sast|...
          {pipeline_task_id}/     # 或 evidence 写入前的 upload_id
            report.html           # 或 results.sarif / coverage.xml ...
            meta.json             # 可选：工具版本、生成时间
```

原则：

- **内容级证据**（镜像扫描、SBOM）→ key 含 **digest**。  
- **构建级证据**（单测、覆盖率）→ key 含 **build_id**，UI 经制品聚合展示。  
- 同 kind 多次运行 → 新 `pipeline_task_id` 追加；列表取最新成功。

### 3.2 静态发布（P2）

```text
static/{namespace}/{app_or_service}/{version_or_git_sha}/...
```

经环境网关 / CDN 暴露时，Facility 可另配 `public_base_url`（与 API endpoint 分离）。

### 3.3 包分发（P2）

```text
packages/{namespace}/{name}/{version}/{filename}
```

供同环境安装脚本、Agent、跳板机拉取；**不是**替代 registry 的镜像分发。

---

## 4. 核心流程

### 4.1 上报报告（Agent → 存储 → 证据）

```text
┌─────────┐   ① 申请上传凭证      ┌──────────────┐
│  Agent  │ ───────────────────► │  Control     │
│ (env)   │   POST upload-url    │  Plane       │
└────┬────┘ ◄─ presigned PUT ── │  (鉴权+选设施)│
     │                           └──────┬───────┘
     │ ② PUT 对象到本环境 MinIO          │
     ▼                           ┌──────▼───────┐
┌─────────┐                      │ Facility     │
│  MinIO  │ ◄───────────────────│ object_storage│
└────┬────┘                      └──────────────┘
     │ ③ PostEvidence(kind, metrics, raw_ref)
     ▼
┌──────────────┐
│ artifact     │
│ evidence 表  │  raw_ref=osf://...  metrics=摘要
└──────────────┘
```

**推荐路径（P0）**：

1. Job 解析完本地 `report_path`，得到摘要指标。  
2. 调用控制面 `POST /artifact/evidence/upload-url`（或挂在 facility 下的等价 API）：  
   - 入参：`environment_id`（= **制品/证据所属环境**，非 Agent `env_name`）、`kind`、`digest`/`build_id`、`content_type`、`filename`  
   - 出参：`raw_ref`（`osf://...`）、`upload_url`（Host=`address`）、`headers`、`expires_at`  
3. Agent **HTTPS PUT** 到 MinIO（流量不经控制面；须能解析 `address`）。  
4. `POST /artifact/evidence/{kind}`，带上 metrics + `raw_ref`；服务端可回填平台 `report_uri`。

**备选**：控制面收 multipart 再转存（实现简单、流量大；仅适合小报告或本地开发）。

### 4.2 查看报告（人 → 控制面 → 签名 URL / 反代）

```text
用户打开制品详情 Evidence 卡片「查看报告」
  → GET /artifact/evidence/{evidence_id}/report-url
     或 GET .../report（平台稳定路径，推荐写入 report_uri）
  → 鉴权：能读该制品所属 namespace / environment
  → 按 raw_ref（osf://）解析 **源** environment_id + facility_id（不按当前制品行 env 猜）
  → Resolve 源设施 + Secret；GetObject / 签名 Host = presign_endpoint||address
  → P0 推荐：控制面反代对象流 或 302 到短时预签名 GET
  → 内网用户可选：直接返回签到可达 Host 的 URL
  → 前端新窗口打开 或 iframe（须沙箱，见 §6）
```

浏览器与 APISIX / 直连的完整分工见 **§4.4**。

也可提供 **浏览器直达**：

`GET /artifact/evidence/{evidence_id}/report` → **反代**或 **302** 到签名 URL（便于 `report_uri` 填平台路径）。

### 4.3 设施解析（与 Agent 同环境）

```text
ResolveObjectStorage(environment_id):
  1. List Facility where environment_id AND kind=object_storage AND enabled
  2. 优先 labels["default"]=true 或 sort_order 最小
  3. 无设施 → 明确错误码 OBJECT_STORAGE_NOT_CONFIGURED（证据可无全文，不阻断仅指标上报）
  4. ResolveFacilityAccess → endpoint + Secret 材料
```

流水线 / Job 侧通过 DeployUnit / 任务上下文注入 `environment_id`；与现有「制品强制绑环境」一致。

### 4.4 网关与直连分工（APISIX，不另建 Caddy/Nginx）

行业在「对象存储前再挂 Nginx/Caddy」多见于**没有**统一环境边缘的场景。本平台环境已具备 `kind=gateway`（默认 APISIX），**标准件不再单独建设第二套 HTTP 边缘**。

#### 4.4.1 流量切分（冻结）

| 流量面 | 客户端 | 路径 | 说明 |
|--------|--------|------|------|
| **S3 数据面** | Agent、控制面 SDK | **内网直连** `object_storage` Facility 的 S3 endpoint | 预签名 PUT/GET；**默认不经 APISIX** |
| **浏览器入口面** | 人（报告 / 后期静态站） | **复用环境 APISIX**，或 P0 **控制面反代/302** | 见下表；禁止再标准建设环境级 Caddy/Nginx |

```text
                    ┌─────────────────┐
   浏览器 ─────────►│ APISIX (gateway) │──► 静态站 / 可选报告反代（P2）
                    └─────────────────┘
   浏览器 ─────────► Control Plane ──► 302/反代 ──► MinIO（P0 报告推荐）
   Agent  ─────────────────────────────────────────► MinIO S3 API（直连）
```

#### 4.4.2 为何 S3 API 不默认过 APISIX

- 预签名对 **Host、Path、部分 Header、body 传输方式** 敏感；网关改写易导致 `SignatureDoesNotMatch`。  
- Agent 与 MinIO 同环境，直连更稳、少一跳。  
- Facility `address` = Agent/SDK 使用的 **S3 API endpoint**（集群内 DNS 或内网 VIP）。

若必须经统一出口：仅允许「**透传且 Host 与签名一致**」的专用路由，并列入运维特例；**不作为 MVP 默认**。

#### 4.4.3 浏览器如何够到报告

| 场景 | 做法 | 分期 |
|------|------|------|
| 人在办公网 / VPN / 同 VPC | `report-url` 签到 MinIO **内网**地址，浏览器直开 | P0 |
| 人在公网需要打开报告 | **优先**：`GET .../evidence/{id}/report` 由**控制面鉴权后反代**对象流，或 302 到短时签名（MinIO 仍不对公网裸露） | **P0 推荐** |
| 公网 + 希望域名挂在环境网关 | APISIX 路由（路径或独立域名）反代桶/前缀；鉴权用网关插件或仅反代控制面已校验的一次性路径 | P1～P2 |
| 把整个 MinIO S3 API 裸暴露到公网 APISIX | **禁止**作为标准方案 | — |

`report_uri` 继续填**平台稳定路径**（§8），不依赖用户是否能解析内网 MinIO Host。

#### 4.4.4 静态站与包分发（P2）与 APISIX 联动

- **静态发布**：对象写入 `static/` 后，在环境 **APISIX** 配置路由（如 `https://{app}.env.example/` → MinIO 前缀或 website endpoint）。Facility 可增补 `extras.public_base_url` / `extras.gateway_facility_id` 便于编排发现。  
- **包分发**：安装脚本 / 跳板机优先 **内网 S3 GET**（预签名或环境内凭证）；若需浏览器下载，同样走 APISIX 或控制面，不另起 Nginx。  
- **镜像**：仍只走 `kind=registry`，与本设施、与网关静态路由无关。

#### 4.4.5 何时才考虑额外 Nginx/Caddy

| 允许 | 不允许（标准架构） |
|------|-------------------|
| MinIO Console 临时保护、单机排障反代 | 每环境再标配一套「对象存储专用」Caddy/Nginx 边缘 |
| CDN / 云厂商静态加速（APISIX 回源） | 与 APISIX 并行的第二套南北向入口（双证书、双路由真相源） |

**一句话**：**数据面直连 MinIO；入口面复用 APISIX；报告 P0 可用控制面反代/302，避免为看报告再买一套网关。**

---

## 5. API 草案（控制面）

> 前缀沿用 `/api/devops-server/v1`；具体路径实施时可微调，但语义冻结。

| 方法 | 路径 | 谁用 | 说明 |
|------|------|------|------|
| POST | `/artifact/evidence/upload-url` | Agent（ROLE_API） | 申请 PUT 预签名 + 分配 `raw_ref` |
| POST | `/artifact/evidence/{kind}` | Agent | 已有；强制可带 `raw_ref`；`report_uri` 可由服务端写成平台稳定路径 |
| GET | `/artifact/{id}/evidence` | 人 | 已有；摘要卡片增加 `has_report` |
| GET | `/artifact/evidence/{evidence_id}/report-url` | 人 | JSON 短时 URL |
| GET | `/artifact/evidence/{evidence_id}/report` | 人 | 302 到签名 URL |
| GET | `/facility` / CRUD | 人 | 已有；登记 `kind=object_storage` |

**upload-url 请求（示意）**

```json
{
  "environment_id": "...",
  "kind": "coverage",
  "digest": "sha256:...",
  "build_id": "...",
  "pipeline_task_id": "...",
  "filename": "coverage.html",
  "content_type": "text/html; charset=utf-8",
  "content_length": 123456
}
```

**upload-url 响应（示意）**

```json
{
  "raw_ref": "s3://shipdeck-reports/reports/ns/env/sha256:abc/coverage/task1/coverage.html",
  "upload_url": "http://minio:9000/...",
  "method": "PUT",
  "headers": { "Content-Type": "text/html; charset=utf-8" },
  "expires_at": "2026-09-08T14:20:00+08:00"
}
```

---

## 6. 安全与权限

| 项 | 要求 |
|----|------|
| 桶策略 | **私有**；禁止匿名 List/Get |
| 上传 | 仅持 ROLE_API + 空间/环境授权的 Agent；PUT URL 短 TTL、key 由服务端指定（防乱写路径）；**PUT 目标为内网 S3 endpoint** |
| 下载 | 与制品读权限一致；签发前校验 evidence → artifact/ns/env；公网用户优先走控制面 `.../report` 反代，避免 MinIO 对公网开放 |
| Secret | Facility `credential_secret_id`；最小权限 IAM（桶内前缀读写） |
| HTML 报告 | 当不可信内容：`Content-Disposition` 或 iframe `sandbox`；CSP 限制 |
| 审计 | 记录谁在何时对哪个 `raw_ref` 申请了 GET/PUT 签名 |
| 网关 | **不**将完整 S3 API 作为标准公网暴露面；浏览器 HTTP 复用 `kind=gateway`（APISIX），见 §4.4 |

---

## 7. 保留与 GC

| 策略 | 说明 |
|------|------|
| 默认 TTL | 报告对象可配置生命周期（如 90 天）；与制品 yank 可联动 |
| 删制品 | 已有按 `artifact_id` 清证据行；**P1** 增加按 `raw_ref` 删对象（异步队列） |
| digest 晋升 | **不复制**证据行（artifact §12）；对象仍留在**产生环境**的桶。若需 prod 环境也能打开全文：P2「晋升时拷贝对象到目标环境桶」或「跨环境读源环境设施」（网络与权限更严，默认不做） |

---

## 8. 与插件 / Job 的衔接

现有 `plugins/artifact_evidence`：

1. 本地 `report_path` 解析 → 指标。  
2. **新增步骤**：有文件则 `upload-url` → PUT → `PostEvidence(..., raw_ref)`。  
3. 无 `object_storage` 设施：仅上报指标，`raw_ref` 空；日志提示（不静默当成功有全文）。  
4. `dry_run=true` 时跳过真实 PUT。

控制面 `report_uri` 建议在写入证据时自动设为：

```text
/api/devops-server/v1/artifact/evidence/{evidence_id}/report
```

前端制品详情 Evidence Tab：「查看报告」→ 调 `report-url` 或直接打开上述路径。

---

## 9. 本地开发（MinIO）

Compose 入口：仓库 [`docs/docker-compose.yml`](../../../docs/docker-compose.yml)（`make deps-up`）。历史单文件样例：[`dev/minio-compose.yml`](./dev/minio-compose.yml)（不要并行 up）。

```bash
make deps-up
# API http://127.0.0.1:9000  Console http://127.0.0.1:9001
# Root: minioadmin / minioadmin ；deps-up 会确保 private 桶 shipdeck-reports
```

建议登记 Facility：

```text
name=dev-minio
kind=object_storage
provider=minio
address=http://127.0.0.1:9000
labels.s3_force_path_style=true
labels.bucket_reports=shipdeck-reports
# 本地可不设；与 address 相同时省略
# labels.presign_endpoint=http://127.0.0.1:9000
Secret: JSON {"access_key":"minioadmin","secret_key":"minioadmin"}
```

Agent 与 MinIO 须网络互通（同 docker network 或宿主机端口）。控制面查看报告时须能访问 `presign_endpoint||address`。

证据 Job 须注入 **`environment_id`=制品环境**（以及 `dry_run=false`）才会上传全文；无设施时只报指标。

---

## 10. 决策表（冻结）

| # | 议题 | 决策 |
|---|------|------|
| 1 | MinIO 定位 | **环境公共设施** `kind=object_storage` |
| 2 | 与 Registry | **分离**；镜像不进 MinIO |
| 3 | 报告挂载点 | **制品证据**（digest/build）；详情可查看 |
| 4 | URL | 库内 **raw_ref**；访问 **动态预签名** 或控制面反代 |
| 5 | 上传主体 | **Agent 直传**（预签名 PUT 到**内网** S3）；控制面签发 |
| 6 | 多用途 | 同设施；**前缀/分桶** 隔离 reports/static/packages |
| 7 | 无设施时 | 允许只报指标；全文可选 |
| 8 | 跨环境报告 | 默认不拷贝；晋升只复用 digest 证据元数据 |
| 9 | catalog | 后端维护 `object_storage`；前端不写死 |
| 10 | 完整度 | **可选**设施，不计入强制建设完整度 |
| 11 | S3 是否过 APISIX | **默认否**；Agent/SDK **内网直连** MinIO |
| 12 | 浏览器入口 | **复用环境 APISIX**；报告 P0 可用**控制面反代/302** |
| 13 | 另建 Caddy/Nginx | **不作为环境标准件**；仅排障/Console 等特例 |
| 14 | upload 选桶依据 | **制品/证据的 `environment_id`**，非 Agent `env_name`（§14.4） |
| 15 | CP↔MinIO 可达性 | **冻结方案②**：`address`=Agent PUT；`presign_endpoint`=CP/浏览器 GET（可空回退 address）；不假设任意拓扑 CP 都能打内网 |
| 16 | raw_ref 主格式 | P0 主用 **`osf://...`**；兼容解析 `s3://` |
| 17 | 与 Workspace object_storage | **概念分离**；P0 不合并实现 |
| 18 | 多文件报告 | P0 **单文件**（含整包 zip）；zip 内浏览进 P1 |

---

## 11. 分期

| 阶段 | 内容 | 退出标准 |
|------|------|----------|
| **P0** | `kind=object_storage` catalog + 登记；Secret 解析；upload-url；evidence 落 `raw_ref`；`report` **控制面鉴权反代或 302**；1～2 个示范插件；制品详情入口；**S3 内网直连** | 本地 MinIO 上传→详情可打开报告（公网用户不依赖直连 MinIO Host） |
| **P1** | 全量 artifact_evidence 插件接入；删除/GC 清对象；审计日志；TTL 配置；可选 APISIX 报告路径联调 | 主流证据 kind 均有全文能力 |
| **P2** | `static/` 发布 API；`packages/` 分发；**APISIX 静态域名/路由联动**；可选晋升拷贝 | 业务前端经环境网关访问静态发布 |
| **P3** | STS 临时角色替代长期 AK；多设施选主；服务端加密 / KMS | 生产强化 |

---

## 12. 实施检查清单（P0）

- [x] `facility.KIND_OBJECT_STORAGE` + catalog / README  
- [x] extras 约定与校验（endpoint、path style、bucket）— labels  
- [x] S3 兼容客户端封装（presign PUT/GET；**签名 Host = 内网 address / control**）  
- [x] `upload-url` / `report-url` / `report`（**P0 含控制面反代或 302**）+ 权限  
- [x] evidence 模型确认 `raw_ref` 列（GORM AutoMigrate）  
- [x] 插件 common：UploadReportFile / AttachReport；**全量证据插件**成功路径已接入  
- [x] 制品详情 Evidence：「查看报告」  
- [x] 本地 MinIO：[`dev/minio-compose.yml`](./dev/minio-compose.yml) + §9  
- [x] 文档明确：**不**标配环境级 Caddy/Nginx；静态发布走 APISIX（P2）；T1 冻结 address/presign_endpoint  
- [x] Job JSON 增加 `environment_id` 入参（证据类）；已导入 Job 可用 `make migrate-job-evidence-env-id`  
- [x] Facility 表单：`object_storage` provider / 桶 / path-style / `presign_endpoint`  


---

## 13. 参考

- [facility README](./README.md) — 公共设施契约  
- [artifact DESIGN §12](../../flow/artifact/DESIGN.md) — 证据分型、`report_uri` / `raw_ref`  
- [mdeploy/gateway DESIGN](../../mdeploy/gateway/DESIGN.md) — 环境 APISIX 网关  
- [plugins/artifact_evidence](../../../plugins/artifact_evidence/) — 上报 Job  
- 行业：Harbor/Artifactory 证据旁路、S3 预签名、GitLab Job Artifacts（权限对象存储）

---

## 14. 设计评审纪要（对照行业 + 仓库整体，2026-09-08）

### 14.1 总评

| 维度 | 结论 |
|------|------|
| 行业主流对齐 | **合理**：环境隔离对象存储 + 私有桶 + 预签名/鉴权下载 + 证据摘要进制品域，与 Harbor/Artifactory/GitLab Artifacts 同类 |
| 与 Facility 契约 | **符合**：环境共享接入点、凭证走 Secret、与 `registry` 分离 |
| 与 artifact §12 | **符合**：大报告不进 body；`raw_ref` + 稳定 `report_uri`；digest 挂载 |
| 与网关策略 | **符合**：不另建 Caddy/Nginx；S3 直连、浏览器走 CP/APISIX |
| 能否直接开工 P0 | **可以**，但须先闭合下方 **P0 阻塞级** 缺口（尤其控制面↔环境网络、平台 CI 存哪套桶） |

### 14.2 与整体设计的张力 / 潜在矛盾

| # | 张力点 | 说明 | 建议闭合（决策） |
|---|--------|------|------------------|
| T1 | **控制面如何够到环境 MinIO** | P0「控制面反代报告」需要 CP 能访问某条 S3 Host；预签名 Host 须与浏览器可达 Host 一致 | **已冻结方案②**：`address`（Agent PUT）与 `labels.presign_endpoint`（CP GetObject / 浏览器 GET 签名）分离；未配则回退 `address`（适合本地/同 VPC）。专线/VPN 属部署增强，不另作产品分支。**禁止**默认假设任意拓扑 CP 都能打内网 `address` |
| T2 | **平台 CI（`system` + `env=ci`）vs 业务环境桶** | [PLATFORM_SCOPE](../../flow/template/PLATFORM_SCOPE_DESIGN.md) 允许任务在平台 Runner 跑、制品登记到业务 `environment_id`。Agent 在 **ci 环境**，桶若按「Agent 所在环境」选会装错；按「制品环境」选则 **ci Agent 可能访问不到业务 MinIO** | **冻结**：`upload-url` 的 `environment_id` = **制品/证据所属环境**（与 Register 一致），**不是** Agent 的 `env_name`。网络：平台 CI 须能访问目标环境 object_storage（对等连通或平台 CI 专用中转桶 + 异步拷贝，后者进 P2）。文档与 API 校验写死此语义 |
| T3 | **同名「object_storage」两套概念** | Pipeline `workspace_backend=object_storage`（SharedDir tar，且现阶段 **拒绝 s3://**）与 Facility `kind=object_storage` 易混淆 | **命名区分**：文档与 UI 称「**环境对象存储设施**」；Workspace 保持「共享目录后端」。P1 可评估 Workspace 复用同一 Facility，但 **P0 不合并实现** |
| T4 | **晋升不拷贝对象 vs 在 prod 打开全文** | artifact：prod 行按 digest 复用证据元数据；对象仍在 **产生环境** 桶。用户在 prod 制品页点「查看报告」→ Resolve **哪套** Facility？ | **冻结**：打开报告时按 `raw_ref` 内嵌的 `environment_id`/`facility_id`（推荐 `osf://`）解析**源设施**，不按当前制品行的 env 猜。若源 MinIO 控制面不可达 → 明确错误「报告存于环境 X，当前无法拉取」。拷贝到目标环境 = P2 可选 |
| T5 | **`kind=artifact` vs `object_storage`** | 运维可能把 MinIO 登记成「制品库」 | Catalog 文案写清；创建 Facility 时 `provider=minio\|s3` 引导 `object_storage`；`artifact` 留给 Nexus 等 |

**非矛盾、需写清的配合点（已合理）**：

- Agent **只拿预签名、不持有桶长期密钥** → 与 Secret 最小暴露、平台 Runner S2 方向一致。  
- 镜像仍 `registry` → 与 mdeploy 拉镜像路径一致。  
- 无设施只报指标 → 与「可选设施」一致。

### 14.3 相对行业的能力缺口（非否定设计）

| 缺口 | 行业常见 | 本设计 | 建议分期 |
|------|----------|--------|----------|
| G1 | 多文件报告（HTML+CSS/JS、SARIF 附件） | 当前像单文件 `filename` | P0：支持 **zip 上传 + 服务端或约定解压索引 `index.html`**；或目录前缀 + 多次 PUT |
| G2 | 上传配额 / 单对象大小限制 | 未写 | P0：`max_upload_bytes`（如 50～100MB）写进 upload-url 校验 |
| G3 | 报告恶意内容 / XSS | 仅提到 sandbox | P0：强制 sandbox + 不默认同域 cookie；P1：可选类型白名单 |
| G4 | 证据不可篡改（WORM/合规） | 未要求 | P2+ 可选桶版本或对象锁 |
| G5 | 自动创建网关路由 | 静态发布常要 GitOps/API 配路由 | P2：与 APISIX 管理 API 或「仅文档化手工路由」二选一写明 |
| G6 | 统一可观测（上传失败率、桶用量） | 未写 | P1：Facility 健康检查 + 用量指标 |
| G7 | `s3://` 与 `osf://` 双方案 | 并存 | **P0 主用 `osf://`**（换 endpoint 不改行）；对外兼容解析 `s3://` |
| G8 | 构建尚未有 digest 时的上传 | 有 build_id 路径 | 保持；Register 后 UI 靠 build_id 聚合即可 |

### 14.4 与 §10 决策表的增量（已冻结，见 §10 #14–18）

| # | 议题 | 决策 |
|---|------|------|
| 14 | upload 选桶依据 | **证据/制品的 `environment_id`**，非 Agent `env_name` |
| 15 | 控制面↔MinIO 可达性 | **方案②**：`presign_endpoint` 与 `address` 分离 |
| 16 | raw_ref 主格式 | **P0 主用 `osf://{env}/{facility}/{bucket}/{key}`** |
| 17 | Workspace 对象存储 | **不与本设施混谈**；后续另评是否复用 |
| 18 | 多文件报告 | P0 文档限定 **单文件**（html/xml/json/sarif/zip 整包）；zip 内多文件浏览进 P1 |

### 14.5 结论

- **方向正确、与 ShipDeck 整体设计自洽；T1–T5 已闭合，P0 可实施。**  
- 实现期须守住：选桶=制品环境、打开报告=osf 源设施、Agent 签 `address`、人/CP 签或拉 `presign_endpoint||address`。  
- 行业增强项（配额已进 labels、多文件浏览、WORM、自动路由）不阻塞主路径。
