# 构建（在 artifact_evidence 目录执行）:
#   docker build --pull=false -f go/go_unit_test/Dockerfile -t go_unit_test:latest .
#
# 本机需已有: golang:1.25
# 运行阶段保留 Go toolchain（容器内执行 go test）。

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY go/go_unit_test/ /src/go/go_unit_test/
WORKDIR /src/go/go_unit_test
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/go_unit_test .

FROM golang:1.25
ENV GOTOOLCHAIN=local
WORKDIR /workspace
COPY --from=builder /out/go_unit_test /usr/local/bin/go_unit_test
ENTRYPOINT ["/usr/local/bin/go_unit_test"]
