# docker build --pull=false -f node/node_unit_test/Dockerfile -t node_unit_test:latest .
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY node/node_unit_test/ /src/plugin/
WORKDIR /src/plugin
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/plugin .

FROM node:22-bookworm-slim
WORKDIR /workspace
COPY --from=builder /out/plugin /usr/local/bin/node_unit_test
ENTRYPOINT ["/usr/local/bin/node_unit_test"]
