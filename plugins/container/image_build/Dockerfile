# syntax=docker/dockerfile:1
# 构建（在 plugins/container 目录）:
#   docker build --pull=false -f image_build/Dockerfile -t image_build:latest .

FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY common /src/common
COPY image_build /src/image_build
WORKDIR /src/image_build
RUN go mod tidy && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/image_build .

FROM moby/buildkit:v0.18.2
COPY --from=builder /out/image_build /usr/local/bin/image_build
WORKDIR /workspace
ENTRYPOINT ["/usr/local/bin/image_build"]
