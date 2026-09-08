# 构建（在 artifact_evidence 目录）:
#   先准备 _tools/trivy，再 docker build -f java/java_sca/Dockerfile ...

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY java/java_sca/ /src/java/java_sca/
WORKDIR /src/java/java_sca
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/java_sca .

FROM alpine:3.14
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
WORKDIR /workspace
COPY --from=builder /out/java_sca /usr/local/bin/java_sca
COPY _tools/trivy /usr/local/bin/trivy
ENTRYPOINT ["/usr/local/bin/java_sca"]
