ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY go/go_unit_test/ /src/go/go_unit_test/
WORKDIR /src/go/go_unit_test
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/go_unit_test .

FROM ${BASE_REGISTRY}/lang-go:1.25
WORKDIR /workspace
COPY --from=builder /out/go_unit_test /usr/local/bin/go_unit_test
ENTRYPOINT ["/usr/local/bin/go_unit_test"]
