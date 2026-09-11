FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY image_build /src/image_build
WORKDIR /src/image_build
RUN go mod tidy && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/image_build .

FROM alpine:3.14
COPY _tools/buildkit/bin/ /usr/local/bin/
# 仓库内可追踪脚本（_tools/ 被 gitignore）；覆盖/补齐 daemonless 入口
COPY image_build/scripts/buildctl-daemonless.sh /usr/local/bin/buildctl-daemonless.sh
RUN chmod +x /usr/local/bin/buildctl-daemonless.sh
COPY --from=builder /out/image_build /usr/local/bin/image_build
WORKDIR /workspace
ENTRYPOINT ["/usr/local/bin/image_build"]
