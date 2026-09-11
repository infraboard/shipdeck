# Java CI 流水线模板

| 文件 | 说明 |
|------|------|
| [ci-image.pipeline.json](./ci-image.pipeline.json) | 完整 Java 镜像 CI |

## 拓扑

```text
clone
  ├─ java_unit / java_cov / java_lint / java_sast / java_sca   （并行，读 SharedDir）
  └─→ build → push → register
                      ├─ image_scan / sbom / sign   （并行）
```

- `workspace_affinity=pipeline`：clone→证据→build→push 同 Agent SharedDir  
- `java_unit` 失败 **阻断**；其它源码证据 `continue`
- `java_sast` / `java_code_quality`：优先读 SpotBugs / Checkstyle 报告；缺报告时 `status=skipped`（模板默认 `continue`）
- `java_unit_test` / `java_coverage` 镜像含 **JDK**（可 `mvn test`）；勿再用仅 JRE 的旧镜像

## 导入前准备

1. **导入 Job**：`git_clone`、`image_build`、`image_push`、`register_artifact`、五项 `java_*`、`image_scan` / `sbom` / `signature`
2. **Secret**：`devops_api_token`、`registry`（推送用）
3. 各步骤 `agent_lable.env_name` 默认 `dev`，导入后改成实际环境

## 运行参数

与 Go 模板相同：`git_*` / `context_path` / `image` / `namespace` / `service_id` / `environment_id` / `dry_run`。

仅镜像（无 java_*）可用 [`../_shared/ci-image.pipeline.json`](../_shared/ci-image.pipeline.json)。
