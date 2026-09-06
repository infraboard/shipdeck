# 腾讯云轻量应用服务器 → Resource Upsert 同步插件
# 构建（优先用本机已有基础镜像，避免拉 Docker Hub / 外网 apk）:
#   docker build --pull=false -t tencent_lighthouse_sync:latest .
#
# 本机需已有: golang:1.25、alpine:3.14

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/lighthouse_sync .

# 运行阶段不执行 apk（离线友好）；证书从 builder 拷贝
FROM alpine:3.14
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
WORKDIR /workspace
COPY --from=builder /out/lighthouse_sync /usr/local/bin/lighthouse_sync
ENTRYPOINT ["/usr/local/bin/lighthouse_sync"]
