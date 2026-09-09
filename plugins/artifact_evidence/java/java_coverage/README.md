# Java 覆盖率上报（`java_coverage`）

证据 kind：`coverage` · 工具：`jacoco`

优先解析 `report_path`（JaCoCo XML）；空则 `mvn test jacoco:report` 并查找 `target/site/jacoco/jacoco.xml`。

## 增量覆盖率（`diff_rate`）

提供 `base_ref` 时：`git diff base_ref...compare_ref` 的新增行 ∩ JaCoCo `<line>`（`ci>0` 为覆盖）。

| 参数 | 说明 |
|------|------|
| `base_ref` | 基线；空则 `diff_rate=0` |
| `compare_ref` | 默认 `HEAD` |

镜像已装 `git`。路径会尝试 `com/example/Foo.java` 与 `src/main/java/...` 后缀匹配。

有 `base_ref` 时生成 **IDE 风格 HTML 增量报告**（绿/红行 + 内嵌 JSON + AI digest），优先挂 `raw_ref`；制品页「查看增量覆盖」抽屉交互浏览，助手仍可用 `get_report_excerpt`。

自研为平台兜底；Codecov/Sonar 等另做对接插件。

```bash
cd java/java_coverage && go test ./...
```
