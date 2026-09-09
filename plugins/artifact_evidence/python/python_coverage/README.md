# Python 覆盖率上报（`python_coverage`）

kind=`coverage` · tool=`coverage_py`

解析 Cobertura/`coverage.xml`；空则 `coverage run -m pytest && coverage xml`。

## 增量覆盖率

配置 `base_ref` 时：Cobertura `<line hits>` ∩ `git diff` → `diff_rate` + IDE 风格 HTML。镜像含 `git`。

| 参数 | 说明 |
|------|------|
| `base_ref` | 基线；空则不算增量 |
| `compare_ref` | 默认 `HEAD` |

```bash
cd python/python_coverage && GOWORK=off go test .
```
