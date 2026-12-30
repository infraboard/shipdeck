ARG BASE_REGISTRY=registry.cn-hangzhou.aliyuncs.com/godev
FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY iac_plan_normalizer/ /src/iac_plan_normalizer/
WORKDIR /src/iac_plan_normalizer
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/iac_plan_normalizer .

FROM scratch
COPY --from=builder /out/iac_plan_normalizer /usr/local/bin/iac_plan_normalizer
ENTRYPOINT ["/usr/local/bin/iac_plan_normalizer"]
