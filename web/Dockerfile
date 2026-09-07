# ShipDeck Web 控制台：多阶段 npm → nginx。
# 同源示例：plugins/container/image_build/examples/Dockerfile.nginx
# syntax=docker/dockerfile:1
#
# 可选同域反代（私有化 demo）：
#   --build-arg API_UPSTREAM=http://host.docker.internal:8080
# 流水线 build_args 可写：API_UPSTREAM=http://devops-server:8080

FROM node:20-alpine AS build
WORKDIR /src

COPY package.json package-lock.json* pnpm-lock.yaml* yarn.lock* ./
RUN --mount=type=cache,target=/root/.npm \
    if [ -f package-lock.json ]; then npm ci; \
    elif [ -f pnpm-lock.yaml ]; then corepack enable && pnpm i --frozen-lockfile; \
    elif [ -f yarn.lock ]; then yarn install --frozen-lockfile; \
    else npm install; fi

COPY . .
ARG BUILD_CMD="npm run build-only"
RUN --mount=type=cache,target=/root/.npm \
    sh -c "$BUILD_CMD"

ARG DIST_DIR=dist
RUN test -d "/src/${DIST_DIR}" || (echo "缺少构建产物目录: ${DIST_DIR}" && ls -la /src && exit 1)

FROM nginx:1.27-alpine
ARG DIST_DIR=dist
ARG API_UPSTREAM=
ENV API_UPSTREAM=${API_UPSTREAM}
COPY --from=build /src/${DIST_DIR} /usr/share/nginx/html
COPY docker/nginx-entrypoint.sh /nginx-entrypoint.sh
RUN chmod +x /nginx-entrypoint.sh
EXPOSE 80
ENTRYPOINT ["/nginx-entrypoint.sh"]
