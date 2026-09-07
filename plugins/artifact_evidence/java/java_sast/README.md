# Java SAST 上报（`java_sast`）

证据 kind：`sast` · 工具：`spotbugs`

解析 SpotBugs `spotbugsXml.xml`，按 priority 映射 critical/high/medium/low。  
空 `report_path` 时查找 `target/spotbugsXml.xml`（需工程已跑过 SpotBugs）。
