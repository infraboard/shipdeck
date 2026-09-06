# debug_task

用于验证 docker_runner 的正常调度运行。

## 行为

容器启动后读取入参 `sleep_time_second`（秒），sleep 对应时长后退出 0，并尽量写入 `/tmp/output.env`。

| 参数 | 类型 | 默认 | 说明 |
|------|------|------|------|
| `sleep_time_second` | text | `5` | 容器内 sleep 秒数 |

## 构建

```bash
cd server/plugins/debug_task
docker build -t debug_task:latest .
```

本地试跑：

```bash
docker run --rm -e sleep_time_second=3 debug_task:latest
```

## 导入 Job

使用 `debug_task.json` 在前端 Job 列表页点击 **导入**：

1. 选择 `server/plugins/debug_task/debug_task.json`
2. 跳转到创建表单并预填
3. 确认后提交创建

也可直接新建 Job：image 填 `debug_task:latest`，入参加 `sleep_time_second`，`container_command` 留空。
