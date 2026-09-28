ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY rust/rust_coverage/ /src/rust/rust_coverage/
WORKDIR /src/rust/rust_coverage
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/rust_coverage .

FROM ${BASE_REGISTRY}/lang-rust:1
WORKDIR /workspace
COPY --from=builder /out/rust_coverage /usr/local/bin/rust_coverage
ENTRYPOINT ["/usr/local/bin/rust_coverage"]
