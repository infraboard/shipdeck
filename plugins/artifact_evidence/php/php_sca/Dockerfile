# php_sca：语言基线 + 预置 trivy DB（composer audit 为主，trivy 可选）
ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY php/php_sca/ /src/php/php_sca/
WORKDIR /src/php/php_sca
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/php_sca .

FROM ${BASE_REGISTRY}/trivy:latest AS trivybase
FROM ${BASE_REGISTRY}/lang-php:8.3
COPY --from=trivybase /usr/local/bin/trivy /usr/local/bin/trivy
COPY --from=trivybase /root/.cache/trivy /root/.cache/trivy
ENV TRIVY_CACHE_DIR=/root/.cache/trivy
WORKDIR /workspace
COPY --from=builder /out/php_sca /usr/local/bin/php_sca
ENTRYPOINT ["/usr/local/bin/php_sca"]
