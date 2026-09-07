# image_push — 镜像推送

支持三种模式：

| mode | 说明 | 依赖 |
|------|------|------|
| `copy`（默认） | **远程拉取后再推送**（`crane copy`），跨仓库/retag | 网络 + Registry 凭证 |
| `local` | 推送 Agent 宿主机本地 Docker 镜像 | `mount_docker_sock=true` |
| `oci` | 推送 BuildKit 导出的 OCI 布局/tar | 前序 `image_build.oci_output_path` |

## 幂等跳过（digest）

`skip_if_unchanged=true`（默认）：比较**内容 digest**，不是「tag 是否存在」。

| 条件 | 行为 |
|------|------|
| 源 digest == 目标 `name:tag` 当前 digest | 跳过推送，`skipped=true` |
| 目标不存在 / digest 不同 / 源 digest 解析失败 | 正常推送 |

说明：即使关闭本开关，Registry 仍会按 blob digest 跳过重复层上传；本开关主要省 `crane copy` / push 会话往返。

## 构建

```bash
cd plugins/container
docker build --pull=false -f image_push/Dockerfile -t image_push:latest .
```

## 导入

导入 `image_push.json`。`mode=local` 时请保持 runner `mount_docker_sock=true`。

## 示例

远程同步：

```text
mode=copy
source_image=docker.io/library/nginx:1.27
target_image=registry.example.com/mirror/nginx:1.27
skip_if_unchanged=true
registry_username=...
registry_password=...
```

本地推送（前序 `image_build` 已 `type=docker` 载入）：

```text
mode=local
source_image=registry.example.com/app:v1
target_image=registry.example.com/app:v1
```

OCI：

```text
mode=oci
oci_path=artifacts/app.oci
target_image=registry.example.com/app:v1
```

## 输出

`status` / `mode` / `target_image` / `image_digest` / `skipped`
