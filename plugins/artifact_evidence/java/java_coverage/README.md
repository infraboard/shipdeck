# Java 覆盖率上报（`java_coverage`）

证据 kind：`coverage` · 工具：`jacoco`

优先解析 `report_path`（JaCoCo XML）；空则 `mvn test jacoco:report` 并查找 `target/site/jacoco/jacoco.xml`。
