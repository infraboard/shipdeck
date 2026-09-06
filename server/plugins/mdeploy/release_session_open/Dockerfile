# 在 server/plugins/mdeploy 目录构建：
#   docker build --pull=false -f release_session_open/Dockerfile -t release_session_open:latest .

FROM golang:1.25 AS builder
WORKDIR /src/release_session_open
ENV GOTOOLCHAIN=local
COPY common/go.mod /src/common/go.mod
COPY release_session_open/go.mod /src/release_session_open/go.mod
RUN cd /src/release_session_open && go mod download
COPY common/ /src/common/
COPY release_session_open/ /src/release_session_open/
RUN cd /src/release_session_open && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/release_session_open .

FROM alpine:3.14
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
WORKDIR /workspace
COPY --from=builder /out/release_session_open /usr/local/bin/release_session_open
ENTRYPOINT ["/usr/local/bin/release_session_open"]
