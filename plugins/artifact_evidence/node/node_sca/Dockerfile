ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY node/node_sca/ /src/node/node_sca/
WORKDIR /src/node/node_sca
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/plugin .

FROM ${BASE_REGISTRY}/lang-node:20
WORKDIR /workspace
COPY --from=builder /out/plugin /usr/local/bin/node_sca
ENTRYPOINT ["/usr/local/bin/node_sca"]
