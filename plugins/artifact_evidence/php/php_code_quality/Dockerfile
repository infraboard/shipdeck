ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY php/php_code_quality/ /src/php/php_code_quality/
WORKDIR /src/php/php_code_quality
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/php_code_quality .

FROM ${BASE_REGISTRY}/lang-php:8.3
WORKDIR /workspace
COPY --from=builder /out/php_code_quality /usr/local/bin/php_code_quality
ENTRYPOINT ["/usr/local/bin/php_code_quality"]
