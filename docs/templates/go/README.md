# Go CI 流水线模板

| 文件 | 说明 |
|------|------|
| [ci-image.pipeline.json](./ci-image.pipeline.json) | 完整 Go 镜像 CI |

## 拓扑

```text
clone
  ├─ go_unit / go_cov / go_lint / go_sast / go_sca   （并行，读 SharedDir）
  └─→ build → push → register
                      ├─ image_scan / sbom / sign   （并行）
```

- `workspace_affinity=pipeline`：clone→证据→build→push 同 Agent SharedDir  
- `go_unit` 失败 **阻断**；其它源码证据 `continue`  
- 门禁仍在部署 EvaluateQuality，证据 Job 只上报事实  

## 导入前准备

1. **导入 Job**（控制台插件市场 / Job 导入）：
   - `git_clone`、`image_build`、`image_push`
   - `register_artifact`
   - `go_unit_test`、`go_coverage`、`go_code_quality`、`go_sast`、`go_sca`
   - `image_scan`、`sbom`、`signature`
2. **Secret**
   - `devops_api_token`：`value`=API Token，`metadata.server_url`=平台根地址  
   - `registry`（可选）：镜像仓库用户名/密码，供 `image_push`
3. Agent 环境：模板步骤默认 `env_name=dev`，导入后请改成实际环境。
4. **铺路契约**（增量覆盖 + 报告上传）：见 [EVIDENCE_REPORT_E2E.md](../EVIDENCE_REPORT_E2E.md)（`clone.depth=0`、证据 Job 带 `environment_id`、`dry_run` 默认 false）。

## 导入方式

流水线模板页 → 导入 → 选择 `ci-image.pipeline.json` → 确认参数与步骤 → 保存。

## 运行参数要点

| 参数 | 说明 |
|------|------|
| `git_url` / `git_ref` / `repo_name` | 源码 |
| `context_path` | 构建上下文（相对 shared，常=repo_name） |
| `image` | 目标 `registry/ns/app:tag` |
| `namespace` / `service_id` / `environment_id` | 制品登记归属 |
| `dry_run` | 联调 `true`；生产 `false` |

## 输出串联

| 下游 | 引用 |
|------|------|
| 源码证据 `git_sha` | `${clone.commit_sha}` |
| register `digest` | `${push.image_digest}` |
| 镜像证据 `artifact_id` | `${register.artifact_id}` |

## 仅镜像（无 go_*）

若不需要源码证据，可用共享薄模板：[`../_shared/ci-image.pipeline.json`](../_shared/ci-image.pipeline.json)。
