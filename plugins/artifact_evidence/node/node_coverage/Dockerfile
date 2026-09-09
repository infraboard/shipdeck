FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY node/node_coverage/ /src/node/node_coverage/
WORKDIR /src/node/node_coverage
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/plugin .

FROM golang:1.25-bookworm
ENV PATH="/opt/node/bin:${PATH}"
RUN apt-get update && apt-get install -y --no-install-recommends git ca-certificates \
	&& rm -rf /var/lib/apt/lists/*
COPY _tools/node /opt/node
WORKDIR /workspace
COPY --from=builder /out/plugin /usr/local/bin/node_coverage
ENTRYPOINT ["/usr/local/bin/node_coverage"]
