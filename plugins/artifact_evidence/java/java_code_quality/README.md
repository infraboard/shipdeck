# Java 代码质量上报（`java_code_quality`）

证据 kind：`code_quality` · 工具：`checkstyle`

解析 Checkstyle XML（`smell_count` / `score` / `rating` / `gate_status`）。  
空 `report_path` 时自动查找 `target/checkstyle-result.xml`（需工程已跑过 Checkstyle）。
