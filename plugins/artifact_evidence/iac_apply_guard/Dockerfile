ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY iac_apply_guard/ /src/iac_apply_guard/
WORKDIR /src/iac_apply_guard
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/iac_apply_guard .

FROM scratch
COPY --from=builder /out/iac_apply_guard /usr/local/bin/iac_apply_guard
ENTRYPOINT ["/usr/local/bin/iac_apply_guard"]
