# release_program_open

Pipeline Job 插件，对应设计 **`release_program.open`**。

## 行为

1. `POST /release_program` 创建全链路发布（批量建 ReleaseSession + 共享 `release_tag`）
2. 轮询 `GET /release_program/{id}` 直至 `completed` / `cancelled` / `failed`
3. 写回 `release_program_id`、`release_tag` 到任务 output

## 构建

在 `server/plugins/mdeploy` 目录：

```bash
docker build --pull=false -f release_program_open/Dockerfile -t release_program_open:latest .
```

导入 Job：`release_program_open.json`

## 关键参数

| 参数 | 说明 |
|------|------|
| `environment_id` | 环境 Id |
| `session_type` | `canary` / `gray` / `blue_green` |
| `members_json` | JSON 数组，至少 2 个成员 |
| `entry_service_id` / `entry_lane_id` | 可选入口成员 |
| `use_pipeline_wait` | 默认 `false`（插件轮询）；`true` 时 Program 办结/取消回调 Pipeline |

## members_json 示例

```json
[
  {"service_id": "order-api", "lane_id": "lane-order", "order": 1, "phase": "core"},
  {"service_id": "pay-api", "lane_id": "lane-pay", "order": 2, "phase": "core"},
  {"service_id": "gateway-api", "lane_id": "lane-gw", "order": 3, "phase": "edge"}
]
```

## 本地调试

```bash
cd release_program_open
export server_url=http://127.0.0.1:8080 api_token=... environment_id=... session_type=canary
export members_json='[{"service_id":"a","lane_id":"l1"},{"service_id":"b","lane_id":"l2"}]'
go run .
```
