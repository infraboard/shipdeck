# Java 代码质量上报（`java_code_quality`）

## 平台约束与自主报告

**平台约束数据**（门禁用，不读报告正文）：插件解析工具输出后按列上报，例如 `total` / `passed` / `failed` / `pass_rate` / `line_rate` / `diff_rate`，或本插件 kind 对应的计数。`report_path` 是工具原始输出（JSON、XML、coverprofile 等），只用来算这些数。

**自主报告**（给人看，原样进对象存储）：

- 设置 `report_file` 为自己的 HTML、Markdown 或文本时，只上传这个文件。
- 不设置时，由本插件自己生成 HTML 并上传。
- 平台按文件格式打开，不从报告正文里取通过或失败。

证据 kind：`code_quality` · 工具：`checkstyle`

解析 Checkstyle XML（`smell_count` / `score` / `rating` / `gate_status`）。  
空 `report_path` 时自动查找 `target/checkstyle-result.xml`（需工程已跑过 Checkstyle）。
