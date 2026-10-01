# 制品证据 / 登记插件（artifact_evidence）

> **阶段：P2b + P3 + register** — 证据六项 + SBOM/签名 + **制品登记**（默认 `dry_run=true`）。  
> 设计：[flow/artifact DESIGN §12 / §12.10](../../server/flow/artifact/DESIGN.md)

## 目录怎么分（拍板）

| 放哪 | 放什么 | 例子 |
|------|--------|------|
| **`{lang}/`** | 与语言/构建工具强绑定的证据 Job | [`go/`](./go/)、[`java/`](./java/)、[`node/`](./node/)、[`python/`](./python/) |
| **本目录直下** | **跨语言通用** Job | [`register/`](./register/)、[`image_scan/`](./image_scan/)、[`sbom/`](./sbom/)、[`signature/`](./signature/) |
| **`common/`** | 共用 HTTP 客户端 | `PostEvidence` / `PostRegister` / `AttachReport`（预签名上传） |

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
6. **报告分成两截**。平台约束数据是按列上报的门禁数字（`failed`、`pass_rate`、`line_rate` 等），来自 `report_path` 或插件自己跑命令。自主报告是给人看的文件：一份走 `common.AttachReport`，多份走 `common.AttachReports`（`name` / `title` / `sort`）。`report_file` 有则只上传该文件。须注入 **`environment_id`=制品所属环境**（非 Agent `env_name`）；环境需登记 `kind=object_storage`（本地 MinIO 见 [OBJECT_STORAGE_DESIGN §9](../../server/cmdb/facility/OBJECT_STORAGE_DESIGN.md)）  
7. 主报告的 `raw_ref`（`osf://...`）等于 `sort` 最小的那一份；其余在 `reports[]`。勿把本地路径或预签名 URL 写入 `report_uri`

## 构建

默认推到 **阿里云 ACR `godev`**（清本地缓存后可直接 `docker pull`，不必重打）：

`registry.cn-hangzhou.aliyuncs.com/godev/plugin_<name>:latest`

```bash
cd plugins/artifact_evidence
make ensure-tools           # 缺啥下载到 _tools/（网络不稳时优先离线拷贝本目录）
make build-base push-base   # L0/L1 + trivy → ACR godev
make build-all push-all     # 插件 → ACR godev
make test

# 本地联调 registry：
# make push-all REGISTRY=127.0.0.1:5001/base PLUGIN_REGISTRY=127.0.0.1:5001/base
```

**本地工具优先**：[`_tools/`](./_tools/README.md)（trivy / jdk / maven / node / composer / phpunit / pywheels…）。Dockerfile 只 `COPY`，禁止构建期 `composer global` / `apt install openjdk` / 裸拉 DB。周更漏洞库：`make seed-trivy-db && make build-base`。

**国内包源**：基座 `apk`/`apt` 默认 `mirrors.aliyun.com`（`ALPINE_MIRROR` / `DEBIAN_MIRROR`）；PHP 镜像预置阿里云 Packagist。

基座目录：[`_base/`](./_base/)（`runtime-*` / `lang-*` / `trivy`）。扫描类插件 `FROM …/trivy` 并默认 `--skip-db-update`。

全仓插件（含 git/container/mdeploy 等）：

```bash
cd plugins && REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev ./push-all.sh
```
