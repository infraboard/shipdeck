ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY go/go_code_quality/ /src/go/go_code_quality/
WORKDIR /src/go/go_code_quality
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/go_code_quality .

FROM ${BASE_REGISTRY}/lang-go:1.25
WORKDIR /workspace
COPY --from=builder /out/go_code_quality /usr/local/bin/go_code_quality
COPY _tools/golangci-lint /usr/local/bin/golangci-lint
ENTRYPOINT ["/usr/local/bin/go_code_quality"]
