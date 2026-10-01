# artifact_evidence/common

六项制品证据上报插件的共用库（P2 骨架）。

| 文件 | 职责 |
|------|------|
| `config.go` | 从环境变量加载 `server_url` / `api_token` / `digest` / `build_id` … |
| `client.go` | `POST {server_url}/api/devops-server/v1/artifact/evidence/{kind}` |
| `output.go` | 写 `/tmp/output.env` |
| `diffcov.go` / `diff_report.go` | 增量覆盖报告（单独一份 HTML） |
| `fullcov.go` / `coverage_bundle.go` | 全量覆盖报告（另一份 HTML，不和增量合成一份） |

约定与 [flow/artifact DESIGN §12.10](../../../server/flow/artifact/DESIGN.md) 对齐。

- 默认 `dry_run=true`：只打印 JSON，不打真实 API（生产显式 `dry_run=false`）
- 凭证：`api_token` 使用平台 API Token / PAT（Secret 注入），禁止匿名
- 另见 [`PostRegister`](./client.go) 供 `register_artifact` 使用
- 增量：`base_ref` 非空时 `ApplyDiffCoverage` 写入 `diff_rate`。给人看的报告见下面「平台约束与自主报告」
- **平台约束数据**：`total` / `passed` / `failed` / `line_rate` / `diff_rate` 等列。来源是 `report_path`（工具输出）或插件自己跑命令。门禁只认这些列
- **自主报告**：`report_file` 有文件就原样上传；没有则插件生成 HTML 再上传。平台不解析报告正文
- **多份报告**：`AttachReports` 上传 `reports[]`（`name` / `title` / `sort` / `raw_ref`）。`sort` 最小的一份同时写入信封 `raw_ref`。`report_file` 有值时只上传那一份
