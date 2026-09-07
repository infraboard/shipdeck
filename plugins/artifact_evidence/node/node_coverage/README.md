# Node 覆盖率上报（`node_coverage`）

kind=`coverage` · tool=`istanbul`

解析 `coverage/coverage-summary.json`；空则尝试 `npm run test -- --coverage --coverageReporters=json-summary`。
