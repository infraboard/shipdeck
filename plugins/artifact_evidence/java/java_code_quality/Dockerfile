# 构建（在 artifact_evidence 目录）:
#   docker build --pull=false -f java/java_code_quality/Dockerfile -t java_code_quality:latest .

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY java/java_code_quality/ /src/java_code_quality/
WORKDIR /src/java_code_quality
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/java_code_quality .

FROM eclipse-temurin:17-jre
WORKDIR /workspace
COPY --from=builder /out/java_code_quality /usr/local/bin/java_code_quality
ENTRYPOINT ["/usr/local/bin/java_code_quality"]
