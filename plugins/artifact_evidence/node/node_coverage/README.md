# Node 覆盖率上报（`node_coverage`）

kind=`coverage` · tool=`istanbul`

解析 `coverage/coverage-summary.json`；空则 `npm run test -- --coverage --coverageReporters=json-summary --coverageReporters=json`。

## 增量覆盖率

配置 `base_ref` 时：读取同目录 `coverage-final.json`（Istanbul statementMap）∩ `git diff`，写 `diff_rate` 与 IDE 风格 HTML（优先挂证据报告）。镜像含 `git`。

| 参数 | 说明 |
|------|------|
| `base_ref` | 基线；空则不算增量 |
| `compare_ref` | 默认 `HEAD` |

```bash
cd node/node_coverage && GOWORK=off go test .
```
