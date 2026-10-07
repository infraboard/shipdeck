# shipdeck-agent 镜像（集群任务执行架构 ✓，见 docs/CLUSTER_AGENT_ARCHITECTURE.md）
#
# 刻意采用"**宿主机交叉编译 + 镜像只 COPY**" ✓：
#   · 本环境容器内**无网络** ✗（`go mod download` 会失败 ✓，docker.io 走未运行的本地代理 ✗）
#   ⇒ 用宿主机（模块缓存已就绪 ✓）编译出**静态二进制** ✓，镜像阶段零依赖 ✓✓
#   · 基础镜像取自**本地仓库** ✓（127.0.0.1:5001/base/alpine:3.14 ✓）
#   · 不装 kubectl/curl ✓：probe 是纯 Go（net/http ✓）；exec/observe 走 k8s API（Go client ✓）
FROM 127.0.0.1:5001/base/alpine:3.14
RUN mkdir -p /app/etc /app/data/workspace /app/data/shared
WORKDIR /app
# 二进制由 `make agent-image` / 手动 `CGO_ENABLED=0 GOOS=linux go build -o agent-dist/shipdeck-agent ./agent` 产出 ✓
COPY agent-dist/shipdeck-agent /app/shipdeck-agent
EXPOSE 8848
ENTRYPOINT ["/app/shipdeck-agent"]
CMD ["start", "-f", "/app/etc/application.toml"]
