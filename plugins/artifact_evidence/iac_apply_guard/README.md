# iac_apply_guard — IaC apply 前置门禁 Job

这是一个 **guard Job**：不执行 Terraform/OpenTofu apply，只调用 ShipDeck：

`POST /api/devops-server/v1/artifact/{artifact_id}/iac-apply-check`

环境变量：

- 公共 `server_url` / `api_token` / `artifact_id`
- `plan_digest`：本次 Terraform/OpenTofu plan 文件 sha256；必须与 `devsecops/iac_plan@v1` plugin evidence 一致

退出码 0 才表示 allowed。把本任务配置为 pipeline 中 apply 任务的**前置 job / 依赖**，否则仍算不上强制约束。

仍需注意：核心只做预检；如果单独运行 apply 任务而绕过 guard 依然是平台无法阻止的。下一步应把“apply 必须依赖 guard”写进正式 pipeline 模板。
