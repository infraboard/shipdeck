ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY java/java_unit_test/ /src/java/java_unit_test/
WORKDIR /src/java/java_unit_test
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/java_unit_test .

FROM ${BASE_REGISTRY}/lang-java:17
WORKDIR /workspace
COPY --from=builder /out/java_unit_test /usr/local/bin/java_unit_test
ENTRYPOINT ["/usr/local/bin/java_unit_test"]
