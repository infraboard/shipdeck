# mdeploy 部署插件

Pipeline / Job 侧调用 mdeploy HTTP API，不直连数据库。

| 插件 | 说明 |
|------|------|
| [release_session_open](./release_session_open/) | 创建发布会话并轮询直至办结（人工工作台） |
| [release_program_open](./release_program_open/) | 创建全链路发布并轮询直至 Program 办结 |
| [service_deploy_roll](./service_deploy_roll/) | 单 DeployUnit 原子部署（rolling/recreate/sequential） |
| [common](./common/) | 共用 HTTP 客户端、轮询、output.env |
| [examples](./examples/) | 蓝绿 / 全链路发布流水线模板示例 |

## 构建

在 **本目录** 执行（Docker 上下文需包含 `common/`）：

```bash
docker build --pull=false -f release_session_open/Dockerfile -t release_session_open:latest .
docker build --pull=false -f release_program_open/Dockerfile -t release_program_open:latest .
docker build --pull=false -f service_deploy_roll/Dockerfile -t service_deploy_roll:latest .
```

## 与设计对应

| 设计概念 | 插件 |
|----------|------|
| `release_session.open` + `awaiting_session` | `release_session_open` |
| `release_program.open` + `awaiting_program` | `release_program_open` |
| 蓝图内原子 `POST /service_deploy` | `service_deploy_roll` |
| 会话内 `deploy.roll` / 切流 | 人工在发布会话 UI 操作，不由 Job 插件代劳 |

## Pipeline 挂起

默认 **`use_pipeline_wait=false`**：插件创建后自行轮询，Job 成功/失败与 Pipeline 自然对齐。

创建时若带 `pipeline_task_id` + `task_id`（Job JSON 已默认 `${pipeline_task_id}` / `${task_id}`），服务端会把 `release_session_id` 或 `release_program_id` 写回任务 `output`，任务详情可直达工作台。

若设 `use_pipeline_wait=true`，创建时会写入 `pipeline_wait_token`，办结 API 会回调 Pipeline；任务已终态时回调幂等跳过（可与插件轮询二选一，勿双通道同时依赖）。

## 本地调试

```bash
cd release_session_open && go run .   # 需 export server_url api_token service_id environment_id ...
cd release_program_open && go run .   # 需 export members_json environment_id session_type ...
go test ./...
```

导入 Job：使用各插件目录下的 `*.json`。
