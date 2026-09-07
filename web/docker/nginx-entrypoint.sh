#!/bin/sh
# 根据 API_UPSTREAM 生成 SPA nginx 配置后启动。
set -eu

UPSTREAM="${API_UPSTREAM:-}"
CONF=/etc/nginx/conf.d/default.conf

{
  echo 'server {'
  echo '  listen 80;'
  echo '  server_name _;'
  echo '  root /usr/share/nginx/html;'
  echo '  index index.html;'
  if [ -n "$UPSTREAM" ]; then
    echo '  location /api/ {'
    echo "    proxy_pass ${UPSTREAM}/api/;"
    echo '    proxy_http_version 1.1;'
    echo '    proxy_set_header Host $host;'
    echo '    proxy_set_header X-Real-IP $remote_addr;'
    echo '    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;'
    echo '    proxy_set_header X-Forwarded-Proto $scheme;'
    echo '  }'
  fi
  echo '  location / {'
  echo '    try_files $uri $uri/ /index.html;'
  echo '  }'
  echo '  location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff2?)$ {'
  echo '    expires 7d;'
  echo '    add_header Cache-Control "public";'
  echo '  }'
  echo '}'
} > "$CONF"

exec nginx -g 'daemon off;'
