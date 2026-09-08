FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY node/node_code_quality/ /src/node/node_code_quality/
WORKDIR /src/node/node_code_quality
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/plugin .

FROM golang:1.25-bookworm
ENV PATH="/opt/node/bin:${PATH}"
COPY _tools/node /opt/node
WORKDIR /workspace
COPY --from=builder /out/plugin /usr/local/bin/node_code_quality
ENTRYPOINT ["/usr/local/bin/node_code_quality"]
