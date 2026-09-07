# register_artifact — 制品登记

调用平台 `POST /api/devops-server/v1/artifact/register`，把 **已推送** 的镜像（或其它制品）登记进制品台账。

> **不是**证据上报；证据 Job（`image_scan` / `go_*` …）应在本步骤之后，用输出的 `artifact_id` / `digest` 关联。

## 在流水线中的位置

```text
git_clone → image_build → image_push
  → register_artifact          ← 本插件
  → [并行] image_scan / sbom / go_* / signature
```

## 凭证（制品凭据）

不单独做「凭据上报」插件。平台约定：

1. 空间建「制品上报」服务账号 + API Token  
2. Token 存 Secret（推荐名 `devops_api_token`）  
3. Job 入参引用：
   - `server_url=${devops_api_token.metadata.server_url}`
   - `api_token=${devops_api_token.value}`

详见 [flow/artifact README](../../../server/flow/artifact/README.md)「上报凭证」。

## 构建

```bash
cd plugins/artifact_evidence
docker build --pull=false -f register/Dockerfile -t register_artifact:latest .
```

导入 Job：`register_artifact.json`。

## 典型入参

```text
server_url / api_token     # Secret
namespace / service_id / environment_id
digest=${image_push.image_digest}
image=${image_push.target_image}
type=image
dry_run=false
```

## 输出

`artifact_id` / `digest` / `uri` / `status` / `dry_run`
