# 构建（先 make base-trivy）:
#   docker build --pull=false --build-arg BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev \
#     -f image_scan/Dockerfile -t registry.cn-hangzhou.aliyuncs.com/godev/plugin_image_scan:latest .

ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY image_scan/ /src/image_scan/
WORKDIR /src/image_scan
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/image_scan .

FROM ${BASE_REGISTRY}/trivy:latest
WORKDIR /workspace
COPY --from=builder /out/image_scan /usr/local/bin/image_scan
ENTRYPOINT ["/usr/local/bin/image_scan"]
