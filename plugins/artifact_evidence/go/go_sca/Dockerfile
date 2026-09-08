# 构建（在 artifact_evidence 目录执行）:
#   docker build --pull=false -f go/go_sca/Dockerfile -t go_sca:latest .
#
# 本机需已有: golang:1.25；以及 _tools/govulncheck（push-all.sh ensure_tools 会拉取）

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY go/go_sca/ /src/go/go_sca/
WORKDIR /src/go/go_sca
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/go_sca .

FROM golang:1.25
ENV GOTOOLCHAIN=local
WORKDIR /workspace
COPY --from=builder /out/go_sca /usr/local/bin/go_sca
COPY _tools/govulncheck /usr/local/bin/govulncheck
ENTRYPOINT ["/usr/local/bin/go_sca"]
