# Node 覆盖率上报（`node_coverage`）

## 增量覆盖率

配置 `base_ref` 时：读取同目录 `coverage-final.json`（Istanbul statementMap）∩ `git diff`，写 `diff_rate` 与 IDE 风格 HTML（优先挂证据报告）。镜像含 `git`。

| 参数 | 说明 |
|------|------|
| `base_ref` | 基线；空则不算增量 |
| `compare_ref` | 默认 `HEAD` |

```bash
cd node/node_coverage && GOWORK=off go test .
```

## 平台约束与自主报告

**平台约束数据**（门禁用，不读报告正文）：插件解析工具输出后按列上报，例如 `total` / `passed` / `failed` / `pass_rate` / `line_rate` / `diff_rate`，或本插件 kind 对应的计数。`report_path` 是工具原始输出（JSON、XML、coverprofile 等），只用来算这些数。

**自主报告**（给人看，原样进对象存储）：

- 设置 `report_file` 为自己的 HTML、Markdown 或文本时，只上传这个文件。
- 不设置时，由本插件自己生成 HTML 并上传。
- 平台按文件格式打开，不从报告正文里取通过或失败。

kind=`coverage` · tool=`istanbul`

解析 `coverage/coverage-summary.json`；空则 `npm run test -- --coverage --coverageReporters=json-summary --coverageReporters=json`。
