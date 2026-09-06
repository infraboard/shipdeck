# 轻量应用服务器同步

将腾讯云[轻量应用服务器](https://console.cloud.tencent.com/api/explorer?Product=lighthouse&Version=2020-03-24&Action=DescribeInstances) 实例同步到平台通用资源池（`cmdb/resource`）。

## 设计原则

本 Job **独立可调试**：只读环境变量入参，**不**内嵌查询 mflow Secret / 环境云账号。  
外部编排（Pipeline / 手工 Run）负责把参数传进来；敏感值可用 Secret 引用，由运行时展开后再注入容器。

**一套逻辑、两种入口**（把插件当灵活函数）：

| 入口 | 调用 | Upserter |
|------|------|----------|
| Docker Job（`main`） | `sync.LoadConfigFromEnv` → `sync.Run` | HTTP `PUT /resource/upsert` |
| 平台 `POST /resource/{id}/sync` | 构造 `sync.Config` → `sync.Run` | 进程内 `resource.UpsertResource` |

核心包：[`sync/`](./sync/)（`Run` / `ListInstances` / `MapInstance`）。**不要**在 `cmdb` 再复制一份云侧映射。

| 场景 | 入参写法 |
|------|----------|
| 本地 / docker 调试 | 直接填明文 `secret_id` / `secret_key` / `api_token` |
| 平台调度 | 引用 Secret，如 `${my_cloud.value}`、`${my_cloud.metadata.ak}` |

`cloud_account` 类 Secret 约定：SK 在 `value`，AK 在 `metadata.ak`（也可自建 `metadata.secret_id`）。

## 行为

1. 使用腾讯云 SDK 调用 `DescribeInstances`
   - **全量**（默认）：分页拉取当前地域全部实例
   - **精准**（传入 `instance_ids`）：按 InstanceId 批量查询（每次最多 100）
2. 映射为统一 Resource：`vendor=tencent` / `type=vm` / `category=lighthouse`
3. 调用开发 API：`PUT {server_url}/api/devops-server/v1/resource/upsert`（`server_url` 只填主机根地址；路径前缀插件内置）
4. **云侧不存在检测**（仅精准模式）：请求的 ID 未出现在响应中 → Upsert `phase=deleted`，`message` 标明可能已删除
5. 将结果写入 `/tmp/output.env`（含 `deleted_count` / `missing_ids` / `sync_mode` 等）

Upsert 键：`(environment_id, vendor, external_id)`，`external_id` = 云侧 `InstanceId`。

| 云字段 | Resource |
|--------|----------|
| InstanceId | Meta.external_id |
| Uuid | Meta.id（云商有则用；无则服务端生成） |
| InstanceName | Spec.name |
| Zone | Spec.zone；Region 取入参 |
| InstanceState | Status.phase + message（见下表） |
| Private/Public/IPv6 | Status.addresses |
| Tags | Labels `cloud.tag.<key>` |
| CreatedTime / ExpiredTime | Spec.created_at / expire_at |
| InstanceChargeType | Spec.charge_type：PREPAID→prepaid（统一枚举） |
| RenewFlag | Spec.renew_flag：NOTIFY_AND_AUTO_RENEW→auto，NOTIFY_AND_MANUAL_RENEW→manual，DISABLE_*→none |
| InstanceRestrictState | Status.restrict_state：NORMAL→normal，NETWORK_RESTRICT→network_restrict；其余→unknown |
| CPU/Memory/Blueprint/SystemDisk/Internet/LatestOperation/IPv6/Violation… | Attrs |

### InstanceState → phase

依据[官方 Instance 文档](https://cloud.tencent.com/document/api/1207/47576#Instance)：

| 云商状态 | phase | message |
|----------|-------|---------|
| PENDING | pending | PENDING（创建中） |
| LAUNCH_FAILED | failed | LAUNCH_FAILED（创建失败） |
| RUNNING | running | RUNNING（运行中） |
| STOPPED | stopped | STOPPED（关机） |
| STARTING | starting | STARTING（开机中） |
| STOPPING | stopping | STOPPING（关机中） |
| REBOOTING | rebooting | REBOOTING（重启中） |
| SHUTDOWN | terminating | SHUTDOWN（停止待销毁） |
| TERMINATING / DELETING | terminating | … |
| FREEZING | freezing | FREEZING（冻结中） |
| ENTER/EXIT_RESCUE_MODE / RESCUE_MODE | rescue | … |
| 其他/空 | unknown | 原值或空 |

## 入参

| 参数 | 必填 | 说明 |
|------|------|------|
| `server_url` | 是* | 平台服务根地址；默认 `${devops_api_token.metadata.server_url}`（兼容旧键 `endpoint`；路径前缀插件内置）。**macOS/Windows Docker Desktop**：用 `http://host.docker.internal:8080`，容器内 `127.0.0.1` 不是宿主机（即便 `--network host`） |
| `api_token` | 是* | 平台 **API Token**；默认 `${devops_api_token.value}` |
| `environment` | 是 | 环境编码（`Environment.name`），如 `prod`；运行时解析为环境 Id 再 Upsert |
| `region` | 是 | 腾讯云地域，默认 `ap-shanghai` |
| `secret_id` | 是 | 腾讯云 CAM SecretId（AK）；默认 `${tencent_prod.metadata.ak}` |
| `secret_key` | 是 | 腾讯云 CAM SecretKey（SK）；默认 `${tencent_prod.value}` |
| `sync_by` | 否 | 同步身份 |
| `instance_ids` | 否 | 精准同步：轻量 `InstanceId`，逗号/空白分隔；留空=全量。云侧未返回 → 标记 `deleted` |
| `dry_run` | 否 | `true` 时只拉云不 Upsert |
| `debug` | 否 | `true` 时输出详细排查日志（HTTP/云侧分页/映射字段）；默认步骤日志已足够阅读 |

精准同步示例：

```bash
-e instance_ids=lhins-xxxx,lhins-yyyy
# 或单个
-e instance_id=lhins-xxxx
# 可选：写入资源标签 sync.job / sync.task_id（平台单资源同步会自动注入）
-e sync_job=tencent_lighthouse_sync
-e sync_task_id=<task-uuid>
```

\* `dry_run=true` 时可省略 `server_url` / `api_token`。  
兼容环境变量别名：`TENCENTCLOUD_SECRET_ID` / `TENCENTCLOUD_SECRET_KEY`。

> 注意：`secret_id` / `secret_key` 是**腾讯云 CAM 密钥**，不是平台 Secret 资源的 UUID，也不是云账号 UID（`metadata.account_id`）。

## 构建与导入

```bash
cd plugins/tencent_sync/lighthouse
go test ./...
# 使用本机已有 golang:1.25 / alpine:3.14，避免拉 Docker Hub
docker build --pull=false -t tencent_lighthouse_sync:latest .
```

前端 Job 列表 → **导入** → 选择 `lighthouse_sync.json` → 填入参 → 发布运行。

本地试跑（明文；macOS/Windows 用 `host.docker.internal`）：

```bash
docker run --rm \
  -e secret_id=AKIDxxxx \
  -e secret_key=xxxx \
  -e environment=prod \
  -e region=ap-shanghai \
  -e server_url=http://host.docker.internal:8080 \
  -e api_token=<api_token> \
  tencent_lighthouse_sync:latest
```

平台调度示例（入参 value，名称按你的 Secret 实际命名）：

```text
server_url  = ${devops_api_token.metadata.server_url}
api_token   = ${devops_api_token.value}
environment = prod
region      = ap-shanghai   # 须与环境「资源地域列表」一致；腾讯轻量用 ap-*，勿用 cn-*
secret_id   = ${tencent_prod.metadata.ak}
secret_key  = ${tencent_prod.value}
```

环境侧请在创建/编辑环境时维护 **资源地域列表**（`resource_regions`）；资产同步弹窗从此列表选择本次同步的 Region，不再盲写 Job 默认值。

建议先建 `token` 类 Secret（如 `devops_api_token`）：`value` = API Token，`metadata.server_url` = 平台根地址（旧文档中的 `metadata.endpoint` 已废弃，请改用 `server_url`）。

## 相关

- [通用资源池](../../../server/cmdb/resource/README.md)
- [腾讯云资源同步](../README.md)
- [Secret](../../../server/flow/secret/README.md)
