ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY python/python_code_quality/ /src/python/python_code_quality/
WORKDIR /src/python/python_code_quality
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/plugin .

FROM ${BASE_REGISTRY}/lang-python:3.12
WORKDIR /workspace
COPY --from=builder /out/plugin /usr/local/bin/python_code_quality
ENTRYPOINT ["/usr/local/bin/python_code_quality"]
