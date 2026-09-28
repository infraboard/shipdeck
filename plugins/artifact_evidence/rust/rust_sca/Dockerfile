ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY rust/rust_sca/ /src/rust/rust_sca/
WORKDIR /src/rust/rust_sca
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/rust_sca .

FROM ${BASE_REGISTRY}/trivy:latest
WORKDIR /workspace
COPY --from=builder /out/rust_sca /usr/local/bin/rust_sca
ENTRYPOINT ["/usr/local/bin/rust_sca"]
