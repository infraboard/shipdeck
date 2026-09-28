# L0 runtime (alpine)
# 包源默认阿里云；海外构建可 --build-arg ALPINE_MIRROR=dl-cdn.alpinelinux.org
ARG ALPINE_MIRROR=mirrors.aliyun.com
FROM alpine:3.14
ARG ALPINE_MIRROR
RUN sed -i "s/dl-cdn.alpinelinux.org/${ALPINE_MIRROR}/g" /etc/apk/repositories \
	&& apk add --no-cache ca-certificates tzdata \
	&& update-ca-certificates \
	&& cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime 2>/dev/null || true
WORKDIR /workspace
