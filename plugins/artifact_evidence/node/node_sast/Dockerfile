FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY node/node_sast/ /src/node/node_sast/
WORKDIR /src/node/node_sast
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/plugin .

FROM golang:1.25-bookworm
ENV PATH="/opt/node/bin:${PATH}"
COPY _tools/node /opt/node
WORKDIR /workspace
COPY --from=builder /out/plugin /usr/local/bin/node_sast
ENTRYPOINT ["/usr/local/bin/node_sast"]
