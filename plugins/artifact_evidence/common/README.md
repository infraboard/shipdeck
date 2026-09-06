# artifact_evidence/common

六项制品证据上报插件的共用库（P2 骨架）。

| 文件 | 职责 |
|------|------|
| `config.go` | 从环境变量加载 `server_url` / `api_token` / `digest` / `build_id` … |
| `client.go` | `POST {server_url}/api/devops-server/v1/artifact/evidence/{kind}` |
| `output.go` | 写 `/tmp/output.env` |

约定与 [flow/artifact DESIGN §12.10](../../../server/flow/artifact/DESIGN.md) 对齐。

- 默认 `dry_run=true`：只打印 JSON，不打真实 API（等后端 evidence 接口落地后再关）
- 凭证：`api_token` 使用平台 API Token / PAT（Secret 注入），禁止匿名
