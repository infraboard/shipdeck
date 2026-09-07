# Node.js 技术栈证据插件

| 插件 | kind | 默认工具 |
|------|------|----------|
| [node_unit_test](./node_unit_test/) | `unit_test` | Jest JSON / JUnit |
| [node_coverage](./node_coverage/) | `coverage` | Istanbul coverage-summary |
| [node_code_quality](./node_code_quality/) | `code_quality` | ESLint |
| [node_sast](./node_sast/) | `sast` | Semgrep（或 ESLint JSON） |
| [node_sca](./node_sca/) | `sca` | npm audit |

```bash
cd plugins/artifact_evidence
docker build --pull=false -f node/node_unit_test/Dockerfile -t node_unit_test:latest .
# …
```

模板：[`docs/templates/node/ci-image.pipeline.json`](../../../docs/templates/node/ci-image.pipeline.json)
