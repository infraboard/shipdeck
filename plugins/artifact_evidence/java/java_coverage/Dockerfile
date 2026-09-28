ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY java/java_coverage/ /src/java/java_coverage/
WORKDIR /src/java/java_coverage
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/java_coverage .

FROM ${BASE_REGISTRY}/lang-java:17
WORKDIR /workspace
COPY --from=builder /out/java_coverage /usr/local/bin/java_coverage
ENTRYPOINT ["/usr/local/bin/java_coverage"]
