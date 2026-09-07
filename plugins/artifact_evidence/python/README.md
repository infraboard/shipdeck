# Python 技术栈证据插件

| 插件 | kind | 默认工具 |
|------|------|----------|
| [python_unit_test](./python_unit_test/) | `unit_test` | pytest JUnit |
| [python_coverage](./python_coverage/) | `coverage` | coverage.py XML |
| [python_code_quality](./python_code_quality/) | `code_quality` | Ruff |
| [python_sast](./python_sast/) | `sast` | Bandit |
| [python_sca](./python_sca/) | `sca` | pip-audit |

```bash
cd plugins/artifact_evidence
docker build --pull=false -f python/python_unit_test/Dockerfile -t python_unit_test:latest .
# …
```

模板：[`docs/templates/python/ci-image.pipeline.json`](../../../docs/templates/python/ci-image.pipeline.json)
