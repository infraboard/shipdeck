FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY python/python_sca/ /src/plugin/
WORKDIR /src/plugin
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/plugin .
FROM python:3.12-slim
RUN pip install --no-cache-dir pip-audit
WORKDIR /workspace
COPY --from=builder /out/plugin /usr/local/bin/python_sca
ENTRYPOINT ["/usr/local/bin/python_sca"]
