ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY java/java_sca/ /src/java/java_sca/
WORKDIR /src/java/java_sca
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/java_sca .

FROM ${BASE_REGISTRY}/trivy:latest
WORKDIR /workspace
COPY --from=builder /out/java_sca /usr/local/bin/java_sca
ENTRYPOINT ["/usr/local/bin/java_sca"]
