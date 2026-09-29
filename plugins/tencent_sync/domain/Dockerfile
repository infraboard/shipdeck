# 腾讯云已购域名 + DNSPod 解析 → Resource / Domain Apply
#   docker build --pull=false -t tencent_domain_sync:latest .

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
ENV GOPROXY=https://goproxy.cn,direct
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/domain_sync .

FROM alpine:3.14
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
WORKDIR /workspace
COPY --from=builder /out/domain_sync /usr/local/bin/domain_sync
ENTRYPOINT ["/usr/local/bin/domain_sync"]
