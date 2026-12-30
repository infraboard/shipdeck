ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY plugin_sample/ /src/plugin_sample/
WORKDIR /src/plugin_sample
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/plugin_sample .

FROM ${BASE_REGISTRY}/trivy:latest
WORKDIR /workspace
COPY --from=builder /out/plugin_sample /usr/local/bin/plugin_sample
ENTRYPOINT ["/usr/local/bin/plugin_sample"]
