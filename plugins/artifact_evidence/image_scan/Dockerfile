# 构建（在 artifact_evidence 目录执行）:
#   docker build --pull=false -f image_scan/Dockerfile -t image_scan:latest .
#
# 本机需已有: golang:1.25、alpine:3.14
# 可选本机已有 aquasec/trivy；否则构建期从 GitHub 拉 trivy 二进制。
# 仅解析 report_path 时可不装 trivy（删掉 tools 阶段即可）。

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY image_scan/ /src/image_scan/
WORKDIR /src/image_scan
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/image_scan .

# 优先拷贝本地 trivy 镜像中的二进制；没有则下载 release
FROM aquasec/trivy:0.58.1 AS trivybin

FROM alpine:3.14
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
WORKDIR /workspace
COPY --from=builder /out/image_scan /usr/local/bin/image_scan
COPY --from=trivybin /usr/local/bin/trivy /usr/local/bin/trivy
ENTRYPOINT ["/usr/local/bin/image_scan"]
