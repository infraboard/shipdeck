# Node 单元测试上报（`node_unit_test`）

kind=`unit_test` · tool=`jest`

优先 `report_path`（Jest JSON 或 JUnit XML）；否则自动查找；再否则 `npm run test -- --json`。
