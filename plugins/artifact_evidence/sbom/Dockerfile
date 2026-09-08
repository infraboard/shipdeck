# 构建（在 artifact_evidence 目录执行）:
#   先准备 _tools/trivy，再 docker build -f sbom/Dockerfile ...

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY sbom/ /src/sbom/
WORKDIR /src/sbom
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/sbom .

FROM alpine:3.14
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
WORKDIR /workspace
COPY --from=builder /out/sbom /usr/local/bin/sbom
COPY _tools/trivy /usr/local/bin/trivy
ENTRYPOINT ["/usr/local/bin/sbom"]
