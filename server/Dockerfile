# 在仓库根目录（devops/）构建。
#
# ── 方式 A（推荐，纯本地离线）宿主机编译 + 打运行时镜像 ──
#   make linux
#   docker build --pull=false -f server/Dockerfile --target package -t devops-server:latest .
#
# ── 方式 B 容器内编译（需 go mod vendor + 首次可下载 go1.26 toolchain）──
#   go mod vendor
#   docker build --pull=false -f server/Dockerfile --target release -t devops-server:latest .
#
# 若本机已有 golang:1.26，可将下方 builder 的 FROM 改为 golang:1.26，并设 GOTOOLCHAIN=local。
#
# 运行：
#   docker run --rm -p 8080:8080 \
#     -v "$(pwd)/server/etc/application.toml:/etc/devops/application.toml:ro" \
#     --add-host=host.docker.internal:host-gateway \
#     devops-server:latest

FROM golang:1.25 AS builder

WORKDIR /src

ARG TARGETOS=linux
ARG TARGETARCH
ARG GOPROXY=https://goproxy.cn,direct
ARG GIT_BRANCH=local
ARG GIT_COMMIT=local
ARG GIT_TAG=UnTag
ARG BUILD_TIME=unknown

ENV GOTOOLCHAIN=auto \
    CGO_ENABLED=0 \
    GOOS=${TARGETOS} \
    GOARCH=${TARGETARCH} \
    GOPROXY=${GOPROXY}

COPY . .

RUN test -f vendor/modules.txt || (echo "请先执行: go mod vendor" && exit 1)

RUN go build -trimpath -mod=vendor \
  -ldflags="-s -w \
    -X 'github.com/infraboard/mcube/v2/ioc/config/application.GIT_BRANCH=${GIT_BRANCH}' \
    -X 'github.com/infraboard/mcube/v2/ioc/config/application.GIT_COMMIT=${GIT_COMMIT}' \
    -X 'github.com/infraboard/mcube/v2/ioc/config/application.BUILD_TIME=${BUILD_TIME}' \
    -X 'github.com/infraboard/mcube/v2/ioc/config/application.GO_VERSION=go1.26' \
    -X 'github.com/infraboard/mcube/v2/ioc/config/application.GIT_TAG=${GIT_TAG}'" \
  -o /out/devops-server ./server

# 宿主机 make linux 后打包（不经过 builder 阶段）
FROM golang:1.25 AS certsrc

FROM alpine:3.14 AS package

COPY --from=certsrc /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

WORKDIR /app

COPY dist/devops-server /usr/local/bin/devops-server
COPY server/etc/application.toml /etc/devops/application.toml

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/devops-server"]
CMD ["start", "-f", "/etc/devops/application.toml"]

# 容器内编译产物（默认 target）
FROM alpine:3.14 AS release

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

WORKDIR /app

COPY --from=builder /out/devops-server /usr/local/bin/devops-server
COPY server/etc/application.toml /etc/devops/application.toml

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/devops-server"]
CMD ["start", "-f", "/etc/devops/application.toml"]
