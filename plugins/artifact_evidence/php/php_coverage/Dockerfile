ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY php/php_coverage/ /src/php/php_coverage/
WORKDIR /src/php/php_coverage
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/php_coverage .

FROM ${BASE_REGISTRY}/lang-php:8.3
WORKDIR /workspace
COPY --from=builder /out/php_coverage /usr/local/bin/php_coverage
ENTRYPOINT ["/usr/local/bin/php_coverage"]
