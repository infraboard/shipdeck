# Java 单元测试上报（`java_unit_test`）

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
