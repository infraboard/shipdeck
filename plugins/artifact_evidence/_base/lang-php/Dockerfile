# L1 PHP 8.3 + composer + phpunit（全部来自 _tools，禁止 COPY --from=composer / composer global）
# 先：./scripts/ensure-tools.sh
ARG ALPINE_MIRROR=mirrors.aliyun.com
FROM php:8.3-cli-alpine
ARG ALPINE_MIRROR
RUN sed -i "s/dl-cdn.alpinelinux.org/${ALPINE_MIRROR}/g" /etc/apk/repositories \
	&& apk add --no-cache git unzip ca-certificates \
	&& update-ca-certificates
COPY _tools/composer /usr/local/bin/composer
COPY _tools/phpunit.phar /usr/local/bin/phpunit
RUN chmod +x /usr/local/bin/composer /usr/local/bin/phpunit \
	&& composer config -g repos.packagist composer https://mirrors.aliyun.com/composer/ \
	|| true
# 业务仓库 composer install 走阿里云 Packagist 镜像
ENV COMPOSER_ALLOW_SUPERUSER=1
WORKDIR /workspace
