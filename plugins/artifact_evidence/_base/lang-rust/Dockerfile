# L1 Rust toolchain
ARG DEBIAN_MIRROR=mirrors.aliyun.com
FROM rust:1-bookworm
ARG DEBIAN_MIRROR
RUN set -eux; \
	if [ -f /etc/apt/sources.list.d/debian.sources ]; then \
		sed -i "s|deb.debian.org|${DEBIAN_MIRROR}|g; s|security.debian.org|${DEBIAN_MIRROR}|g" /etc/apt/sources.list.d/debian.sources; \
	fi; \
	if [ -f /etc/apt/sources.list ]; then \
		sed -i "s|deb.debian.org|${DEBIAN_MIRROR}|g; s|security.debian.org|${DEBIAN_MIRROR}|g" /etc/apt/sources.list; \
	fi; \
	apt-get update && apt-get install -y --no-install-recommends ca-certificates git \
	&& rm -rf /var/lib/apt/lists/*
WORKDIR /workspace
