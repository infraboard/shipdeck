# 流水线模板（docs/templates）

按语言存放 **CI 流水线模板**（导入用 JSON）。  
目标链路：

```text
clone → 构建 → 上传 →（制品凭据注入）→ 制品登记 → 证据上报（并行）
```

| 步骤 | 形态 |
|------|------|
| clone / 构建 / 上传 | `git_clone` / `image_build` / `image_push` |
| 制品凭据 | Secret `devops_api_token`（非独立 Job） |
| 制品登记 | `register_artifact` |
| 证据 | 语言 `*_` + 通用 `image_scan` / `sbom` / `signature` |

---

## 已落地模板

| 语言 | 模板 | 形态 |
|------|------|------|
| 共享 | [`_shared/ci-image.pipeline.json`](./_shared/ci-image.pipeline.json) | 仅镜像（薄） |
| **Web / SPA** | [`web/ci-image.pipeline.json`](./web/ci-image.pipeline.json) | Nginx 静态镜像 → Registry 制品 |
| **Go** | [`go/ci-image.pipeline.json`](./go/ci-image.pipeline.json) | **完整**（源码证据 + 镜像链路） |
| **Java** | [`java/ci-image.pipeline.json`](./java/ci-image.pipeline.json) | **完整** |
| **Node** | [`node/ci-image.pipeline.json`](./node/ci-image.pipeline.json) | **完整** |
| **Python** | [`python/ci-image.pipeline.json`](./python/ci-image.pipeline.json) | **完整** |

导入说明：[`IMPORT.md`](./IMPORT.md)、[`_shared/README.md`](./_shared/README.md)、各语言 README。

控制台：**流水线模板** → **从内置创建** 可直接载入本目录 JSON；**插件市场** → **从内置导入** 可批量上架对应 Job 包。

平台标准模板归属、跨空间执行与凭证引用的产品设计见：  
[`server/flow/template/PLATFORM_SCOPE_DESIGN.md`](../../server/flow/template/PLATFORM_SCOPE_DESIGN.md)。

---

## 插件就绪

| 能力 | 状态 |
|------|------|
| 镜像 CI 全链路 Job | ✅ |
| Go / Java / Node / Python 源码证据五项 | ✅ → 完整模板已有 |

薄模板仍保留：[`_shared/ci-image.pipeline.json`](./_shared/ci-image.pipeline.json)（仅镜像、无语言证据）。
