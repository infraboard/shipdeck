ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY go/go_coverage/ /src/go/go_coverage/
WORKDIR /src/go/go_coverage
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/go_coverage .

FROM ${BASE_REGISTRY}/lang-go:1.25
WORKDIR /workspace
COPY --from=builder /out/go_coverage /usr/local/bin/go_coverage
ENTRYPOINT ["/usr/local/bin/go_coverage"]
