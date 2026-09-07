# 构建（在 artifact_evidence 目录）:
#   docker build --pull=false -f java/java_sast/Dockerfile -t java_sast:latest .

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY java/java_sast/ /src/java_sast/
WORKDIR /src/java_sast
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/java_sast .

FROM eclipse-temurin:17-jre
WORKDIR /workspace
COPY --from=builder /out/java_sast /usr/local/bin/java_sast
ENTRYPOINT ["/usr/local/bin/java_sast"]
