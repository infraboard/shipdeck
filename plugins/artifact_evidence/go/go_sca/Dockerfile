ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY go/go_sca/ /src/go/go_sca/
WORKDIR /src/go/go_sca
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/go_sca .

FROM ${BASE_REGISTRY}/lang-go:1.25
WORKDIR /workspace
COPY --from=builder /out/go_sca /usr/local/bin/go_sca
COPY _tools/govulncheck /usr/local/bin/govulncheck
ENTRYPOINT ["/usr/local/bin/go_sca"]
