ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY php/php_unit_test/ /src/php/php_unit_test/
WORKDIR /src/php/php_unit_test
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/php_unit_test .

FROM ${BASE_REGISTRY}/lang-php:8.3
WORKDIR /workspace
COPY --from=builder /out/php_unit_test /usr/local/bin/php_unit_test
ENTRYPOINT ["/usr/local/bin/php_unit_test"]
