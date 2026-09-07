# 构建（在 artifact_evidence 目录）:
#   docker build --pull=false -f java/java_coverage/Dockerfile -t java_coverage:latest .

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY java/java_coverage/ /src/java_coverage/
WORKDIR /src/java_coverage
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/java_coverage .

FROM maven:3.9-eclipse-temurin-17
WORKDIR /workspace
COPY --from=builder /out/java_coverage /usr/local/bin/java_coverage
ENTRYPOINT ["/usr/local/bin/java_coverage"]
