ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY sbom_components/ /src/sbom_components/
WORKDIR /src/sbom_components
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/sbom_components .

FROM scratch
COPY --from=builder /out/sbom_components /usr/local/bin/sbom_components
ENTRYPOINT ["/usr/local/bin/sbom_components"]
