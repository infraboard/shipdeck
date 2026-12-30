ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY provenance_verifier/ /src/provenance_verifier/
WORKDIR /src/provenance_verifier
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/provenance_verifier .

FROM scratch
COPY --from=builder /out/provenance_verifier /usr/local/bin/provenance_verifier
ENTRYPOINT ["/usr/local/bin/provenance_verifier"]
