# 构建（在 plugins/git 目录）:
#   DOCKER_BUILDKIT=0 docker build --pull=false -f git_clone/Dockerfile -t git_clone:latest .

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY git_clone /src/git_clone
WORKDIR /src/git_clone
RUN go mod tidy && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/git_clone .

# bookworm 基础镜像本地已有，且自带 git/openssh，避免 apk/Hub
FROM golang:1.25-bookworm
WORKDIR /workspace
COPY --from=builder /out/git_clone /usr/local/bin/git_clone
ENTRYPOINT ["/usr/local/bin/git_clone"]
