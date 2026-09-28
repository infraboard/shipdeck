# Trivy 运行基线：二进制 + 预置漏洞库（业务 CI 用 --skip-db-update，不再每次拉 DB）。
# 构建（在 artifact_evidence 目录）:
#   ./scripts/ensure-tools.sh   # 先把 trivy + trivy-db 落到 _tools/
#   docker build --pull=false -f _base/trivy/Dockerfile -t registry.cn-hangzhou.aliyuncs.com/godev/trivy:latest .
#
# 周更：重新 seed DB 后 build 本镜像；与业务 CI 解耦。

ARG ALPINE_MIRROR=mirrors.aliyun.com
FROM alpine:3.14
ARG ALPINE_MIRROR
RUN sed -i "s/dl-cdn.alpinelinux.org/${ALPINE_MIRROR}/g" /etc/apk/repositories \
	&& apk add --no-cache ca-certificates git \
	&& update-ca-certificates
COPY _tools/trivy /usr/local/bin/trivy
# 优先 COPY 本地 seed；目录可为空（ensure-tools 会 touch .keep）
COPY _tools/trivy-db /tmp/trivy-db-seed
ENV TRIVY_CACHE_DIR=/root/.cache/trivy
ARG TRIVY_DB_REPOSITORY=ghcr.nju.edu.cn/aquasecurity/trivy-db
RUN mkdir -p "${TRIVY_CACHE_DIR}" \
	&& if [ -f /tmp/trivy-db-seed/db/trivy.db ] || [ -f /tmp/trivy-db-seed/trivy.db ]; then \
		echo "using local _tools/trivy-db seed"; \
		cp -a /tmp/trivy-db-seed/. "${TRIVY_CACHE_DIR}/"; \
	else \
		echo "no local trivy DB seed; trying download-db-only"; \
		trivy image --download-db-only --db-repository "${TRIVY_DB_REPOSITORY}" \
			|| echo "WARN: trivy DB download failed; image usable with empty-report fallback"; \
	fi \
	&& rm -rf /tmp/trivy-db-seed
WORKDIR /workspace
