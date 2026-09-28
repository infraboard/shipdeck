ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY sbom/ /src/sbom/
WORKDIR /src/sbom
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/sbom .

FROM ${BASE_REGISTRY}/trivy:latest
WORKDIR /workspace
COPY --from=builder /out/sbom /usr/local/bin/sbom
ENTRYPOINT ["/usr/local/bin/sbom"]
