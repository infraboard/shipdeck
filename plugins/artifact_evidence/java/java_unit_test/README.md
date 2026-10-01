# Java 单元测试上报（`java_unit_test`）

## 平台约束与自主报告

**平台约束数据**（门禁用，不读报告正文）：插件解析工具输出后按列上报，例如 `total` / `passed` / `failed` / `pass_rate` / `line_rate` / `diff_rate`，或本插件 kind 对应的计数。`report_path` 是工具原始输出（JSON、XML、coverprofile 等），只用来算这些数。

**自主报告**（给人看，原样进对象存储）：

- 设置 `report_file` 为自己的 HTML、Markdown 或文本时，只上传这个文件。
- 不设置时，由本插件自己生成 HTML 并上传。
- 平台按文件格式打开，不从报告正文里取通过或失败。

证据 kind：`unit_test` · 工具：`surefire`

## 行为

1. `report_path` 为文件 → 解析单个 Surefire XML  
2. `report_path` 为目录 → 聚合目录下 `TEST-*.xml`  
3. 否则在 `workspace` 执行 `mvn -B {maven_goals}`（默认 `test`），再解析 `target/surefire-reports`  
4. 上报后写 `/tmp/output.env`；有失败用例时 exit 1

## 本地

```bash
cd plugins/artifact_evidence
docker build --pull=false -f java/java_unit_test/Dockerfile -t java_unit_test:latest .
GOWORK=off go test .   # 在 java/java_unit_test 目录
```
