# 构建（在 artifact_evidence 目录执行）:
#   docker build --pull=false -f go/go_coverage/Dockerfile -t go_coverage:latest .
#
# 本机需已有: golang:1.25
# 运行阶段保留 Go toolchain（容器内执行 go test -coverprofile）。

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY go/go_coverage/ /src/go/go_coverage/
WORKDIR /src/go/go_coverage
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/go_coverage .

FROM golang:1.25
ENV GOTOOLCHAIN=local
WORKDIR /workspace
COPY --from=builder /out/go_coverage /usr/local/bin/go_coverage
ENTRYPOINT ["/usr/local/bin/go_coverage"]
