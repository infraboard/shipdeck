ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY go/go_sast/ /src/go/go_sast/
WORKDIR /src/go/go_sast
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/go_sast .

FROM ${BASE_REGISTRY}/lang-go:1.25
WORKDIR /workspace
COPY --from=builder /out/go_sast /usr/local/bin/go_sast
COPY _tools/gosec /usr/local/bin/gosec
ENTRYPOINT ["/usr/local/bin/go_sast"]
