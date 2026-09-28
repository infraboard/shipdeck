# 本地预置工具（gitignored）
#
# 构建策略：**先下载到本目录，Dockerfile 只 COPY**。
# `image_push` 需要 `crane`；`image_build` 需要 `buildkit/bin/*`。
#
# ```bash
# ./scripts/ensure-tools.sh
# # 或
# make -C .. ensure-tools   # 若 Makefile 已挂目标
# ```
#
# | 路径 | 用途 |
# |------|------|
# | `crane` | 镜像 push / copy（go-containerregistry） |
# | `buildkit/bin/` | buildctl / buildkitd（daemonless 构建） |
#
# 交叉构建：`TARGET_ARCH=amd64 ./scripts/ensure-tools.sh`
