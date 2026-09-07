# Node SAST 上报（`node_sast`）

kind=`sast` · tool=`semgrep`

解析 Semgrep JSON（或 ESLint JSON severity）。空 `report_path` 时查找 `semgrep.json` 等（需工程已产出报告）。
