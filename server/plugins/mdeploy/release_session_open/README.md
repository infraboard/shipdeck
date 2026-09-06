# release_session_open

Pipeline 步骤插件：调用 `POST /release_session`，轮询 `GET /release_session/{id}` 直至 `completed` / `cancelled` / `failed`。

## 输出 (output.env)

| 键 | 说明 |
|----|------|
| `release_session_id` | 会话 Id |
| `status` | 终态 |
| `plugin_status` | `ok` / `failed` |

## 构建

```bash
cd ../..   # server/plugins/mdeploy
docker build --pull=false -f release_session_open/Dockerfile -t release_session_open:latest .
```
