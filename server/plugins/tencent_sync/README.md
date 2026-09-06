# 腾讯云资源同步

云侧适配放在本目录各产品插件中；统一落库通过平台 `cmdb/resource` 的 Upsert API，**不直连库**。

| 插件 | 镜像 | 说明 |
|------|------|------|
| [lighthouse](./lighthouse/) | `tencent_lighthouse_sync:latest` | 轻量同步；核心在 `lighthouse/sync`，Docker Job 与 `POST /resource/{id}/sync` 共用 |

约定：

1. 插件以 Docker Job（`docker_runner`）运行
2. 使用环境/Job 入参中的 CAM 密钥拉云
3. 使用个人中心 **API Token** 调用 `PUT /api/devops-server/v1/resource/upsert`
4. 映射字段遵循 [resource README](../../cmdb/resource/README.md) 的多云统一抽象

## 构建

以轻量同步为例：

```bash
cd server/plugins/tencent_sync/lighthouse
go test ./...
# --pull=false：不访问 Docker Hub，使用本机已有 golang:1.25 / alpine:3.14
docker build --pull=false -t tencent_lighthouse_sync:latest .
```

本地试跑（明文）：

```bash
docker run --rm --network host \
  -e secret_id=AKIDxxxx \
  -e secret_key=xxxx \
  -e environment=prod \
  -e region=ap-shanghai \
  -e server_url=http://127.0.0.1:8010 \
  -e api_token=<api_token> \
  tencent_lighthouse_sync:latest
```

Agent 所在机器需能拉取/已有同名镜像；平台调度时 `runner_spec.image` 与本地构建标签保持一致。

## 导入 Job

使用各插件目录下的 `*_sync.json`（或等价 Job 定义）在前端 **Job 列表** 点击 **导入**：

1. 选择例如 `server/plugins/tencent_sync/lighthouse/lighthouse_sync.json`
2. 跳转创建表单并预填（名称、镜像、入参 schema）
3. 按环境补齐 `environment`（编码如 prod）/ `region` / 云账号与 API Token（可写 Secret 引用）
4. 确认后提交创建 → **发布** 后再被流水线 / 定时 / 调试运行引用

| 插件 | Job 定义文件 | 默认镜像 |
|------|--------------|----------|
| lighthouse | [lighthouse/lighthouse_sync.json](./lighthouse/lighthouse_sync.json) | `tencent_lighthouse_sync:latest` |

平台调度入参示例（名称按你的 Secret 实际命名）：

```text
server_url  = ${devops_api_token.metadata.server_url}
api_token   = ${devops_api_token.value}
environment = prod
secret_id   = ${tencent_prod.metadata.ak}
secret_key  = ${tencent_prod.value}
```

详情见各子目录 README，如 [lighthouse](./lighthouse/)。
