# 构建（在 artifact_evidence 目录）:
#   docker build --pull=false -f java/java_sca/Dockerfile -t java_sca:latest .
# 镜像内带 trivy，空 report_path 时对 workspace 跑 trivy fs。

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY java/java_sca/ /src/java_sca/
WORKDIR /src/java_sca
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/java_sca .

FROM aquasec/trivy:latest
WORKDIR /workspace
COPY --from=builder /out/java_sca /usr/local/bin/java_sca
ENTRYPOINT ["/usr/local/bin/java_sca"]
