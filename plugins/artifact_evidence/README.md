# 制品证据上报插件（artifact_evidence）

> **阶段：P2b + P3** — 核心六项 + SBOM/签名通用插件已实现（默认 `dry_run=true`）。  
> 设计：[flow/artifact DESIGN §12 / §12.10](../../server/flow/artifact/DESIGN.md)

## 目录怎么分（拍板）

| 放哪 | 放什么 | 例子 |
|------|--------|------|
| **`{lang}/`** | 与语言/构建工具强绑定的证据 Job | [`go/`](./go/)，后期 `java/`、`node/` … |
| **本目录直下** | **跨语言通用** 的证据 Job | [`image_scan/`](./image_scan/)、[`sbom/`](./sbom/)、[`signature/`](./signature/) |
| **`common/`** | 共用上报客户端 | `PostEvidence` |

```text
artifact_evidence/
  README.md
  common/
  image_scan/          ← 通用 · 已实现
  sbom/                ← 通用 · P3
  signature/           ← 通用 · P3
  go/
    go_unit_test/ …
  java/                ← 预留
```

## 插件清单

### 通用

| 插件 | Job `name` | kind | 工具 |
|------|------------|------|------|
| [image_scan](./image_scan/) | `image_scan` | `image_scan` | trivy |
| [sbom](./sbom/) | `sbom` | `sbom` | trivy（CycloneDX/SPDX） |
| [signature](./signature/) | `signature` | `signature` | cosign |

### Go（[`go/`](./go/)）

| 插件 | kind | 工具 |
|------|------|------|
| [go_unit_test](./go/go_unit_test/) | `unit_test` | go test -json |
| [go_coverage](./go/go_coverage/) | `coverage` | go test -coverprofile |
| [go_code_quality](./go/go_code_quality/) | `code_quality` | golangci-lint |
| [go_sast](./go/go_sast/) | `sast` | gosec |
| [go_sca](./go/go_sca/) | `sca` | govulncheck |

## 约定

1. 只吃环境变量；Secret 由平台展开后注入  
2. 必须 `api_token`（空间服务账号，见 [flow/artifact README](../../server/flow/artifact/README.md)「上报凭证」）  
3. 默认 `dry_run=true`；联调/生产显式 `false`  
4. 扫描有 findings ≠ Job 失败；门禁由 criticality Profile + 环境 on_fail 判定  
5. 写 `/tmp/output.env`  
6. 禁止把 Token 写进 Git

## 构建

```bash
cd plugins/artifact_evidence
docker build --pull=false -f go/go_unit_test/Dockerfile -t go_unit_test:latest .
docker build --pull=false -f go/go_coverage/Dockerfile -t go_coverage:latest .
docker build --pull=false -f go/go_code_quality/Dockerfile -t go_code_quality:latest .
docker build --pull=false -f go/go_sast/Dockerfile -t go_sast:latest .
docker build --pull=false -f go/go_sca/Dockerfile -t go_sca:latest .
docker build --pull=false -f image_scan/Dockerfile -t image_scan:latest .
docker build --pull=false -f sbom/Dockerfile -t sbom:latest .
docker build --pull=false -f signature/Dockerfile -t signature:latest .
```

## 分期

1. ~~平台 `POST /artifact/evidence/{kind}`~~  
2. ~~`go_*` + `image_scan`~~  
3. ~~`sbom` + `signature`~~  
4. 需要时加 `java/` 等同构目录
