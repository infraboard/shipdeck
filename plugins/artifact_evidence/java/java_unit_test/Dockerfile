# 构建（在 artifact_evidence 目录）:
#   docker build --pull=false -f java/java_unit_test/Dockerfile -t java_unit_test:latest .

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY java/java_unit_test/ /src/java_unit_test/
WORKDIR /src/java_unit_test
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/java_unit_test .

FROM maven:3.9-eclipse-temurin-17
WORKDIR /workspace
COPY --from=builder /out/java_unit_test /usr/local/bin/java_unit_test
ENTRYPOINT ["/usr/local/bin/java_unit_test"]
