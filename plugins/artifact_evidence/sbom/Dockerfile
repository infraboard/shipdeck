# 构建（在 artifact_evidence 目录执行）:
#   docker build --pull=false -f sbom/Dockerfile -t sbom:latest .
#
# 本机需已有: golang:1.25、alpine:3.14
# 可选本机已有 aquasec/trivy；用于对 target_image 生成 CycloneDX/SPDX。

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY sbom/ /src/sbom/
WORKDIR /src/sbom
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/sbom .

FROM aquasec/trivy:0.58.1 AS trivybin

FROM alpine:3.14
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
WORKDIR /workspace
COPY --from=builder /out/sbom /usr/local/bin/sbom
COPY --from=trivybin /usr/local/bin/trivy /usr/local/bin/trivy
ENTRYPOINT ["/usr/local/bin/sbom"]
