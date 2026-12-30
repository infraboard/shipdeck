ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY finding_normalizer/ /src/finding_normalizer/
WORKDIR /src/finding_normalizer
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/finding_normalizer .

FROM scratch
COPY --from=builder /out/finding_normalizer /usr/local/bin/finding_normalizer
ENTRYPOINT ["/usr/local/bin/finding_normalizer"]
