# syntax=docker/dockerfile:1
# 构建（在 plugins/container 目录）:
#   docker build --pull=false -f image_push/Dockerfile -t image_push:latest .

FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY common /src/common
COPY image_push /src/image_push
WORKDIR /src/image_push
RUN go mod tidy && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/image_push .

# crane 二进制
FROM ghcr.io/google/go-containerregistry/crane:v0.20.2 AS crane

FROM alpine:3.20
RUN apk add --no-cache ca-certificates docker-cli
COPY --from=crane /ko-app/crane /usr/local/bin/crane
COPY --from=builder /out/image_push /usr/local/bin/image_push
WORKDIR /workspace
ENTRYPOINT ["/usr/local/bin/image_push"]
