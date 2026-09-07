# syntax=docker/dockerfile:1
# 构建（在 plugins/git 目录）:
#   docker build --pull=false -f git_clone/Dockerfile -t git_clone:latest .

FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY common /src/common
COPY git_clone /src/git_clone
WORKDIR /src/git_clone
RUN go mod tidy && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/git_clone .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates git openssh-client
COPY --from=builder /out/git_clone /usr/local/bin/git_clone
WORKDIR /workspace
ENTRYPOINT ["/usr/local/bin/git_clone"]
