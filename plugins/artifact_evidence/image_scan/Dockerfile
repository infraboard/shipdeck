# 构建（在 artifact_evidence 目录执行）:
#   先准备 _tools/trivy（见 plugins/push-all.sh 预下载），再：
#   docker build --pull=false -f image_scan/Dockerfile -t ... .

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY image_scan/ /src/image_scan/
WORKDIR /src/image_scan
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/image_scan .

FROM alpine:3.14
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
WORKDIR /workspace
COPY --from=builder /out/image_scan /usr/local/bin/image_scan
COPY _tools/trivy /usr/local/bin/trivy
ENTRYPOINT ["/usr/local/bin/image_scan"]
