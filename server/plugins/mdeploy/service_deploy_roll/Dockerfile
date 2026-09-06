# 在 server/plugins/mdeploy 目录构建：
#   docker build --pull=false -f service_deploy_roll/Dockerfile -t service_deploy_roll:latest .

FROM golang:1.25 AS builder
WORKDIR /src/service_deploy_roll
ENV GOTOOLCHAIN=local
COPY common/go.mod /src/common/go.mod
COPY service_deploy_roll/go.mod /src/service_deploy_roll/go.mod
RUN cd /src/service_deploy_roll && go mod download
COPY common/ /src/common/
COPY service_deploy_roll/ /src/service_deploy_roll/
RUN cd /src/service_deploy_roll && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/service_deploy_roll .

FROM alpine:3.14
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
WORKDIR /workspace
COPY --from=builder /out/service_deploy_roll /usr/local/bin/service_deploy_roll
ENTRYPOINT ["/usr/local/bin/service_deploy_roll"]
