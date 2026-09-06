# service_deploy_roll

Pipeline 步骤插件：调用 `POST /service_deploy`，可选轮询 `GET /service_deploy/{id}?sync_pipeline=true`。

`strategy` 仅支持 `rolling` | `recreate` | `sequential`。蓝绿/金丝雀请使用 `release_session_open`。

## 输出 (output.env)

| 键 | 说明 |
|----|------|
| `service_deploy_id` | 部署记录 Id |
| `status` | 终态或创建后状态 |
| `plugin_status` | `ok` / `failed` |

## 构建

```bash
cd ../..   # server/plugins/mdeploy
docker build --pull=false -f service_deploy_roll/Dockerfile -t service_deploy_roll:latest .
```
