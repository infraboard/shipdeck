# Java SCA 上报（`java_sca`）

## 平台约束与自主报告

**平台约束数据**（门禁用，不读报告正文）：插件解析工具输出后按列上报，例如 `total` / `passed` / `failed` / `pass_rate` / `line_rate` / `diff_rate`，或本插件 kind 对应的计数。`report_path` 是工具原始输出（JSON、XML、coverprofile 等），只用来算这些数。

**自主报告**（给人看，原样进对象存储）：

- 设置 `report_file` 为自己的 HTML、Markdown 或文本时，只上传这个文件。
- 不设置时，由本插件自己生成 HTML 并上传。
- 平台按文件格式打开，不从报告正文里取通过或失败。

证据 kind：`sca` · 工具：`trivy_fs`（也可解析 OWASP Dependency-Check JSON）

1. 有 `report_path` → 自动识别 Trivy / OWASP DC JSON  
2. 否则查找 `target/dependency-check-report.json`  
3. 再否则镜像内执行 `trivy fs`（Dockerfile 基于 `aquasec/trivy`）
