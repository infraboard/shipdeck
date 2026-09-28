ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY node/node_unit_test/ /src/node/node_unit_test/
WORKDIR /src/node/node_unit_test
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/plugin .

FROM ${BASE_REGISTRY}/lang-node:20
WORKDIR /workspace
COPY --from=builder /out/plugin /usr/local/bin/node_unit_test
ENTRYPOINT ["/usr/local/bin/node_unit_test"]
