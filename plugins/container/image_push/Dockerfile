FROM golang:1.25 AS builder
WORKDIR /src
ENV GOTOOLCHAIN=local
COPY common /src/common
COPY image_push /src/image_push
WORKDIR /src/image_push
RUN go mod tidy && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/image_push .

ARG ALPINE_MIRROR=mirrors.aliyun.com
FROM alpine:3.14
ARG ALPINE_MIRROR
# mode=local 需要 docker CLI + 挂载 docker.sock
RUN sed -i "s/dl-cdn.alpinelinux.org/${ALPINE_MIRROR}/g" /etc/apk/repositories \
	&& apk add --no-cache docker-cli
WORKDIR /workspace
COPY --from=builder /out/image_push /usr/local/bin/image_push
COPY _tools/crane /usr/local/bin/crane
ENTRYPOINT ["/usr/local/bin/image_push"]
