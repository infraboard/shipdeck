# 构建（在 artifact_evidence 目录执行）:
#   docker build --pull=false -f signature/Dockerfile -t signature:latest .
#
# 本机需已有: golang:1.25、alpine:3.14
# 构建期下载 cosign 静态二进制；仅解析 report_path 时可不跑校验。

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY signature/ /src/signature/
WORKDIR /src/signature
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/signature .

FROM alpine:3.14 AS cosignbin
ARG COSIGN_VERSION=v2.4.1
RUN apk add --no-cache curl ca-certificates \
  && curl -fsSL -o /usr/local/bin/cosign \
    "https://github.com/sigstore/cosign/releases/download/${COSIGN_VERSION}/cosign-linux-amd64" \
  && chmod +x /usr/local/bin/cosign

FROM alpine:3.14
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
WORKDIR /workspace
COPY --from=builder /out/signature /usr/local/bin/signature
COPY --from=cosignbin /usr/local/bin/cosign /usr/local/bin/cosign
ENTRYPOINT ["/usr/local/bin/signature"]
