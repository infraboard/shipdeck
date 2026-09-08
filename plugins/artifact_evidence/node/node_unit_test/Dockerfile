FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY node/node_unit_test/ /src/node/node_unit_test/
WORKDIR /src/node/node_unit_test
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/plugin .

FROM golang:1.25-bookworm
ENV PATH="/opt/node/bin:${PATH}"
COPY _tools/node /opt/node
WORKDIR /workspace
COPY --from=builder /out/plugin /usr/local/bin/node_unit_test
ENTRYPOINT ["/usr/local/bin/node_unit_test"]
