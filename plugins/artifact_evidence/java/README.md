# Java 技术栈证据插件

与 [`../go/`](../go/) 同构：解析主流 Java 工具报告并上报平台证据。

| 插件 | kind | 默认工具 / 报告 |
|------|------|----------------|
| [java_unit_test](./java_unit_test/) | `unit_test` | Surefire `TEST-*.xml`；空 `report_path` 时 `mvn test` |
| [java_coverage](./java_coverage/) | `coverage` | JaCoCo XML；空则 `mvn test jacoco:report` |
| [java_code_quality](./java_code_quality/) | `code_quality` | Checkstyle XML |
| [java_sast](./java_sast/) | `sast` | SpotBugs `spotbugsXml.xml` |
| [java_sca](./java_sca/) | `sca` | Trivy fs / OWASP DC JSON；空则 `trivy fs` |

镜像扫描等通用 Job 仍用 [`../image_scan`](../image_scan/) 等，不要放进本目录。

## 构建

```bash
cd plugins/artifact_evidence
docker build --pull=false -f java/java_unit_test/Dockerfile -t java_unit_test:latest .
docker build --pull=false -f java/java_coverage/Dockerfile -t java_coverage:latest .
docker build --pull=false -f java/java_code_quality/Dockerfile -t java_code_quality:latest .
docker build --pull=false -f java/java_sast/Dockerfile -t java_sast:latest .
docker build --pull=false -f java/java_sca/Dockerfile -t java_sca:latest .
```

完整 CI 模板：[`docs/templates/java/ci-image.pipeline.json`](../../../docs/templates/java/ci-image.pipeline.json)。
