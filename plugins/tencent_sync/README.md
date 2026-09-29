# 腾讯云资源同步

云侧适配放在本目录各产品插件中；统一落库通过平台 Upsert / Apply API，**不直连库**。  
**这是资源同步的唯一标准**：cmdb 主仓不内嵌云商 SDK；除同步外的业务扩展在 `server/cmdb/<域>`。

| 插件 | 镜像 | 说明 |
|------|------|------|
| [lighthouse](./lighthouse/) | `tencent_lighthouse_sync:latest` | 轻量 → `Resource type=vm category=lighthouse` |
| [domain](./domain/) | `tencent_domain_sync:latest` | 已购域名 → `Resource type=domain category=tencent_domain`；可选 DNSPod → `POST /domain/zones/apply` |

约定：

1. 插件以 Docker Job（`docker_runner`）运行  
2. 使用环境/Job 入参中的 CAM 密钥拉云  
3. 使用个人中心 **API Token** 调平台 API  
4. Job 标签：`purpose=resource_sync` + `vendor` + `category`（供环境资产同步 / 单资源同步匹配）

## 构建

```bash
cd plugins/tencent_sync/lighthouse && docker build --pull=false -t tencent_lighthouse_sync:latest .
cd plugins/tencent_sync/domain && docker build --pull=false -t tencent_domain_sync:latest .
```

## 导入 Job

使用各插件目录下的 `*_sync.json` 在前端 **Job 列表 → 导入**。

| 插件 | Job 定义 |
|------|----------|
| lighthouse | [lighthouse/lighthouse_sync.json](./lighthouse/lighthouse_sync.json) |
| domain | [domain/domain_sync.json](./domain/domain_sync.json) |
