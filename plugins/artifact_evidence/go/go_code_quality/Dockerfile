# 构建（在 artifact_evidence 目录执行）:
#   docker build --pull=false -f go/go_code_quality/Dockerfile -t go_code_quality:latest .
#
# 本机需已有: golang:1.25；以及 _tools/golangci-lint（push-all.sh ensure_tools 会拉取）

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY go/go_code_quality/ /src/go/go_code_quality/
WORKDIR /src/go/go_code_quality
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/go_code_quality .

FROM golang:1.25
ENV GOTOOLCHAIN=local
WORKDIR /workspace
COPY --from=builder /out/go_code_quality /usr/local/bin/go_code_quality
COPY _tools/golangci-lint /usr/local/bin/golangci-lint
ENTRYPOINT ["/usr/local/bin/go_code_quality"]
