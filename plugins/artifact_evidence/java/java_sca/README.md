# Java SCA 上报（`java_sca`）

证据 kind：`sca` · 工具：`trivy_fs`（也可解析 OWASP Dependency-Check JSON）

1. 有 `report_path` → 自动识别 Trivy / OWASP DC JSON  
2. 否则查找 `target/dependency-check-report.json`  
3. 再否则镜像内执行 `trivy fs`（Dockerfile 基于 `aquasec/trivy`）
