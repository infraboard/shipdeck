# 构建（在 artifact_evidence 目录执行）:
#   docker build --pull=false -f go/go_sast/Dockerfile -t go_sast:latest .
#
# 本机需已有: golang:1.25；以及 _tools/gosec（push-all.sh ensure_tools 会拉取）

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY go/go_sast/ /src/go/go_sast/
WORKDIR /src/go/go_sast
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/go_sast .

FROM golang:1.25
ENV GOTOOLCHAIN=local
WORKDIR /workspace
COPY --from=builder /out/go_sast /usr/local/bin/go_sast
COPY _tools/gosec /usr/local/bin/gosec
ENTRYPOINT ["/usr/local/bin/go_sast"]
