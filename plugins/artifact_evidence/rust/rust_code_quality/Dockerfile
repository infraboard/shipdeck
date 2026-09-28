ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY rust/rust_code_quality/ /src/rust/rust_code_quality/
WORKDIR /src/rust/rust_code_quality
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/rust_code_quality .

FROM ${BASE_REGISTRY}/lang-rust:1
WORKDIR /workspace
COPY --from=builder /out/rust_code_quality /usr/local/bin/rust_code_quality
ENTRYPOINT ["/usr/local/bin/rust_code_quality"]
