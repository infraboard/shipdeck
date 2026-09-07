# 制品证据 / 登记插件（artifact_evidence）

> **阶段：P2b + P3 + register** — 证据六项 + SBOM/签名 + **制品登记**（默认 `dry_run=true`）。  
> 设计：[flow/artifact DESIGN §12 / §12.10](../../server/flow/artifact/DESIGN.md)

## 目录怎么分（拍板）

| 放哪 | 放什么 | 例子 |
|------|--------|------|
| **`{lang}/`** | 与语言/构建工具强绑定的证据 Job | [`go/`](./go/)、[`java/`](./java/)、[`node/`](./node/)、[`python/`](./python/) |
| **本目录直下** | **跨语言通用** Job | [`register/`](./register/)、[`image_scan/`](./image_scan/)、[`sbom/`](./sbom/)、[`signature/`](./signature/) |
| **`common/`** | 共用 HTTP 客户端 | `PostEvidence` / `PostRegister` |

## 插件清单

### 通用

| 插件 | Job `name` | 说明 |
|------|------------|------|
| [register](./register/) | `register_artifact` | 制品台账登记（非证据） |
| [image_scan](./image_scan/) | `image_scan` | kind=`image_scan` · trivy |
| [sbom](./sbom/) | `sbom` | kind=`sbom` |
| [signature](./signature/) | `signature` | kind=`signature` |

### Go（[`go/`](./go/)）

| 插件 | kind | 工具 |
|------|------|------|
| [go_unit_test](./go/go_unit_test/) | `unit_test` | go test -json |
| [go_coverage](./go/go_coverage/) | `coverage` | go test -coverprofile |
| [go_code_quality](./go/go_code_quality/) | `code_quality` | golangci-lint |
| [go_sast](./go/go_sast/) | `sast` | gosec |
| [go_sca](./go/go_sca/) | `sca` | govulncheck |

### Java（[`java/`](./java/)）

| 插件 | kind | 工具 |
|------|------|------|
| [java_unit_test](./java/java_unit_test/) | `unit_test` | Surefire |
| [java_coverage](./java/java_coverage/) | `coverage` | JaCoCo |
| [java_code_quality](./java/java_code_quality/) | `code_quality` | Checkstyle |
| [java_sast](./java/java_sast/) | `sast` | SpotBugs |
| [java_sca](./java/java_sca/) | `sca` | Trivy fs / OWASP DC |

### Node.js（[`node/`](./node/)）

| 插件 | kind | 工具 |
|------|------|------|
| [node_unit_test](./node/node_unit_test/) | `unit_test` | Jest / JUnit |
| [node_coverage](./node/node_coverage/) | `coverage` | Istanbul |
| [node_code_quality](./node/node_code_quality/) | `code_quality` | ESLint |
| [node_sast](./node/node_sast/) | `sast` | Semgrep |
| [node_sca](./node/node_sca/) | `sca` | npm audit |

### Python（[`python/`](./python/)）

| 插件 | kind | 工具 |
|------|------|------|
| [python_unit_test](./python/python_unit_test/) | `unit_test` | pytest |
| [python_coverage](./python/python_coverage/) | `coverage` | coverage.py |
| [python_code_quality](./python/python_code_quality/) | `code_quality` | Ruff |
| [python_sast](./python/python_sast/) | `sast` | Bandit |
| [python_sca](./python/python_sca/) | `sca` | pip-audit |

## 约定

1. 只吃环境变量；Secret 由平台展开后注入  
2. 必须 `api_token`（空间服务账号）  
3. 默认 `dry_run=true`；生产显式 `false`  
4. 写 `/tmp/output.env`；禁止 Token 进 Git  
5. **制品凭据不是独立 Job**：Secret `devops_api_token` 注入 `server_url` + `api_token`

## 构建

```bash
cd plugins/artifact_evidence
docker build --pull=false -f register/Dockerfile -t register_artifact:latest .
docker build --pull=false -f go/go_unit_test/Dockerfile -t go_unit_test:latest .
docker build --pull=false -f java/java_unit_test/Dockerfile -t java_unit_test:latest .
docker build --pull=false -f node/node_unit_test/Dockerfile -t node_unit_test:latest .
docker build --pull=false -f python/python_unit_test/Dockerfile -t python_unit_test:latest .
# … 其余同前
```

语言 CI 模板与导入清单见 [`docs/templates`](../../docs/templates/)、[`docs/templates/IMPORT.md`](../../docs/templates/IMPORT.md)。

一键构建：

```bash
cd plugins/artifact_evidence
make build-all   # 或 make build-go / build-java / build-node / build-python / build-common
make test
```
