ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY rust/rust_sast/ /src/rust/rust_sast/
WORKDIR /src/rust/rust_sast
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/rust_sast .

FROM ${BASE_REGISTRY}/lang-rust:1
WORKDIR /workspace
COPY --from=builder /out/rust_sast /usr/local/bin/rust_sast
ENTRYPOINT ["/usr/local/bin/rust_sast"]
