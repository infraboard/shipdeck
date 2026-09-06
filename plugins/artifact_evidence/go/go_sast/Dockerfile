# 构建（在 artifact_evidence 目录执行）:
#   docker build --pull=false -f go/go_sast/Dockerfile -t go_sast:latest .
#
# 本机需已有: golang:1.25；构建期需能 go install gosec（或仅用 report_path 模式）

FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY go/go_sast/ /src/go/go_sast/
WORKDIR /src/go/go_sast
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/go_sast .
RUN go install github.com/securego/gosec/v2/cmd/gosec@v2.22.3

FROM golang:1.25
ENV GOTOOLCHAIN=local
WORKDIR /workspace
COPY --from=builder /out/go_sast /usr/local/bin/go_sast
COPY --from=builder /go/bin/gosec /usr/local/bin/gosec
ENTRYPOINT ["/usr/local/bin/go_sast"]
