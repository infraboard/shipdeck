# 插件 (Job)

仓库顶层概念：以 Docker 镜像形式运行的 Job 插件，由 Agent `docker_runner` 调度。与 `server` / `agent` / `web` 平级。

| 插件 | 说明 |
|------|------|
| [debug_task](./debug_task/) | 验证 docker_runner 调度 |
| [stateful_demo](./stateful_demo/) | 有状态步骤示范：`exit 42` 工单/分批、`exit 44` 门禁 |
| [tencent_sync/lighthouse](./tencent_sync/lighthouse/) | 腾讯云轻量 → Resource Upsert |
| [artifact_evidence](./artifact_evidence/) | 制品证据上报：`go/*` + 通用 `image_scan` / `sbom` / `signature` |
| [mdeploy](./mdeploy/) | 部署：`release_session_open`（发布会话）+ `service_deploy_roll`（原子部署） |


约定：

1. 每个插件自带 `Dockerfile` + 导入用 `*.json`（Job 定义）
2. `input_params` 注入为容器环境变量；结果尽量写 `/tmp/output.env`
3. 云资源同步 / 制品证据上报插件只调平台 HTTP API，不直连数据库
4. 上报类插件必须带 `api_token`（平台 API Token / PAT），默认可 `dry_run`
