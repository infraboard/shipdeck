# 构建（在 artifact_evidence 目录执行）:
#   先准备 _tools/cosign，再 docker build -f signature/Dockerfile ...

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY signature/ /src/signature/
WORKDIR /src/signature
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/signature .

FROM alpine:3.14
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
WORKDIR /workspace
COPY --from=builder /out/signature /usr/local/bin/signature
COPY _tools/cosign /usr/local/bin/cosign
ENTRYPOINT ["/usr/local/bin/signature"]
