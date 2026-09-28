ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY rust/rust_unit_test/ /src/rust/rust_unit_test/
WORKDIR /src/rust/rust_unit_test
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/rust_unit_test .

FROM ${BASE_REGISTRY}/lang-rust:1
WORKDIR /workspace
COPY --from=builder /out/rust_unit_test /usr/local/bin/rust_unit_test
ENTRYPOINT ["/usr/local/bin/rust_unit_test"]
