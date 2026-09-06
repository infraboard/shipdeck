# 构建（在 artifact_evidence 目录执行）:
#   docker build --pull=false -f go/go_code_quality/Dockerfile -t go_code_quality:latest .
#
# 本机需已有: golang:1.25；构建期需能下载 golangci-lint

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY go/go_code_quality/ /src/go/go_code_quality/
WORKDIR /src/go/go_code_quality
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/go_code_quality .
RUN curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/v1.64.8/install.sh \
    | sh -s -- -b /go/bin v1.64.8

FROM golang:1.25
ENV GOTOOLCHAIN=local
WORKDIR /workspace
COPY --from=builder /out/go_code_quality /usr/local/bin/go_code_quality
COPY --from=builder /go/bin/golangci-lint /usr/local/bin/golangci-lint
ENTRYPOINT ["/usr/local/bin/go_code_quality"]
