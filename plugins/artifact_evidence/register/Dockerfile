# 构建（在 artifact_evidence 目录）:
#   docker build --pull=false -f register/Dockerfile -t register_artifact:latest .

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY register/ /src/register/
WORKDIR /src/register
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/register_artifact .

FROM alpine:3.14
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
WORKDIR /workspace
COPY --from=builder /out/register_artifact /usr/local/bin/register_artifact
ENTRYPOINT ["/usr/local/bin/register_artifact"]
