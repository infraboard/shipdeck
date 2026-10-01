# Rust artifact evidence plugins

Go 入口镜像内嵌 **Rust toolchain**，在 `workspace` 读取 `Cargo.toml` 后执行对应工具并上报证据。

| 插件 | kind | 默认 tool | 行为 |
|------|------|-----------|------|
| `rust_unit_test` | unit_test | `cargo_test` | `cargo test`，解析汇总行 |
| `rust_coverage` | coverage | `cargo_llvm_cov` | `cargo llvm-cov` 生成 Cobertura XML |
| `rust_code_quality` | code_quality | `clippy` | `cargo clippy --message-format=json` |
| `rust_sast` | sast | `clippy` | clippy 告警按 severity 计 SAST |
| `rust_sca` | sca | `trivy_fs` | `trivy fs`（同 java_sca） |

环境变量与 `plugins/artifact_evidence/common` 一致：`server_url`、`api_token`、`workspace`、`dry_run` 等。

构建（在 `plugins/artifact_evidence` 目录）：

```bash
docker build --pull=false -f rust/rust_unit_test/Dockerfile -t plugin_rust_unit_test:latest .
docker build --pull=false -f rust/rust_coverage/Dockerfile -t plugin_rust_coverage:latest .
# … 其余插件同理；rust_sca 需先准备 _tools/trivy
```

本地 e2e 可打 tag：`127.0.0.1:5001/base/plugin_rust_unit_test:latest`。

## 平台约束与自主报告

**平台约束数据**：各插件按 kind 上报计数（用例、覆盖率、告警数）。`report_path` 是 cargo test、Cobertura、clippy JSON 等工具输出，只用来算这些数。

**自主报告**：`report_file` 有则只上传该文件；没有则插件自己生成 HTML。平台不解析报告正文。
