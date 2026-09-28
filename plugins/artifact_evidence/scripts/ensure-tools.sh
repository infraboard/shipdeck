#!/usr/bin/env bash
# 将构建镜像所需工具下载到 _tools/，Dockerfile 只 COPY，不依赖构建期外网。
# 网络不稳时：在能上网的机器跑本脚本，再把 _tools/ 拷到构建机。
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TOOLS="${ROOT}/_tools"
mkdir -p "$TOOLS"

arch="$(uname -m)"
case "$arch" in
  arm64|aarch64)
    trivy_arch=ARM64
    bin_arch=arm64
    jdk_arch=aarch64
    cosign_arch=arm64
    ;;
  x86_64|amd64)
    trivy_arch=64bit
    bin_arch=amd64
    jdk_arch=x64
    cosign_arch=amd64
    ;;
  *)
    echo "unsupported host arch: $arch" >&2
    exit 1
    ;;
esac

# 交叉构建 linux 镜像时覆盖：TARGET_ARCH=amd64|arm64
if [[ -n "${TARGET_ARCH:-}" ]]; then
  case "$TARGET_ARCH" in
    arm64|aarch64)
      trivy_arch=ARM64; bin_arch=arm64; jdk_arch=aarch64; cosign_arch=arm64
      ;;
    amd64|x86_64)
      trivy_arch=64bit; bin_arch=amd64; jdk_arch=x64; cosign_arch=amd64
      ;;
    *)
      echo "unsupported TARGET_ARCH=$TARGET_ARCH" >&2
      exit 1
      ;;
  esac
fi

curl_retry() {
  curl -fL --retry 8 --retry-delay 2 --http1.1 "$@"
}

need() {
  local path="$1"
  if [[ -e "$path" ]]; then
    echo "OK  $path"
    return 1
  fi
  return 0
}

echo "==> tools dir: $TOOLS (linux/${bin_arch})"

if need "$TOOLS/trivy"; then
  echo "==> download trivy"
  curl_retry -o /tmp/trivy.tgz \
    "https://github.com/aquasecurity/trivy/releases/download/v0.74.0/trivy_0.74.0_Linux-${trivy_arch}.tar.gz"
  tar -xzf /tmp/trivy.tgz -C "$TOOLS" trivy
  chmod +x "$TOOLS/trivy"
fi

if need "$TOOLS/cosign"; then
  echo "==> download cosign"
  curl_retry -o "$TOOLS/cosign" \
    "https://github.com/sigstore/cosign/releases/download/v2.4.1/cosign-linux-${cosign_arch}"
  chmod +x "$TOOLS/cosign"
fi

if need "$TOOLS/golangci-lint"; then
  echo "==> download golangci-lint"
  curl_retry -o /tmp/golangci.tgz \
    "https://github.com/golangci/golangci-lint/releases/download/v1.64.8/golangci-lint-1.64.8-linux-${bin_arch}.tar.gz"
  tar -xzf /tmp/golangci.tgz -C /tmp
  cp "/tmp/golangci-lint-1.64.8-linux-${bin_arch}/golangci-lint" "$TOOLS/golangci-lint"
  chmod +x "$TOOLS/golangci-lint"
fi

if need "$TOOLS/gosec"; then
  echo "==> download gosec"
  curl_retry -o /tmp/gosec.tgz \
    "https://github.com/securego/gosec/releases/download/v2.22.3/gosec_2.22.3_linux_${bin_arch}.tar.gz" \
    || curl_retry -o /tmp/gosec.tgz \
      "https://ghproxy.net/https://github.com/securego/gosec/releases/download/v2.22.3/gosec_2.22.3_linux_${bin_arch}.tar.gz"
  tar -xzf /tmp/gosec.tgz -C /tmp gosec
  cp /tmp/gosec "$TOOLS/gosec"
  chmod +x "$TOOLS/gosec"
fi

if need "$TOOLS/govulncheck"; then
  echo "==> build govulncheck (linux/${bin_arch})"
  unset GOBIN
  GOPROXY="${GOPROXY:-https://goproxy.cn,direct}" GOOS=linux GOARCH="$bin_arch" CGO_ENABLED=0 \
    go install golang.org/x/vuln/cmd/govulncheck@v1.1.4
  gopath="$(go env GOPATH)"
  cp "${gopath}/bin/linux_${bin_arch}/govulncheck" "$TOOLS/govulncheck"
  chmod +x "$TOOLS/govulncheck"
fi

if need "$TOOLS/composer"; then
  echo "==> download composer.phar"
  curl_retry -o "$TOOLS/composer" \
    "https://getcomposer.org/download/2.8.8/composer.phar"
  chmod +x "$TOOLS/composer"
fi

if need "$TOOLS/phpunit.phar"; then
  echo "==> download phpunit.phar"
  curl_retry -o "$TOOLS/phpunit.phar" \
    "https://phar.phpunit.de/phpunit-10.5.45.phar"
  chmod +x "$TOOLS/phpunit.phar"
fi

# Temurin JDK 17（unit_test 需要 javac；勿用仅含 JRE 的 _tools/jre）
# 禁止从 Debian openjdk 插件镜像 COPY：其 conf/security/java.security 等会 symlink
# 到 /etc/java-*-openjdk/，runtime-bookworm 基座无该路径 → javac 启动失败。
jdk_ok() {
  [[ -x "$TOOLS/jdk/bin/javac" ]] || return 1
  local sec="$TOOLS/jdk/conf/security/java.security"
  [[ -e "$sec" ]] || return 1
  if [[ -L "$sec" ]]; then
    local target
    target="$(readlink "$sec")"
    case "$target" in
      /*)
        echo "WARN  broken JDK: $sec -> $target (outside _tools/jdk)" >&2
        return 1
        ;;
    esac
    [[ -e "$TOOLS/jdk/conf/security/$(basename "$target")" ]] || return 1
  fi
  return 0
}

install_jdk_from_temurin_tarball() {
  echo "==> download Temurin JDK 17 (${jdk_arch})"
  rm -rf "$TOOLS/jdk"
  curl_retry -o /tmp/temurin17.tgz \
    "https://api.adoptium.net/v3/binary/latest/17/ga/linux/${jdk_arch}/jdk/hotspot/normal/eclipse?project=jdk"
  mkdir -p /tmp/temurin17-extract
  tar -xzf /tmp/temurin17.tgz -C /tmp/temurin17-extract
  jdk_src="$(find /tmp/temurin17-extract -maxdepth 1 -type d -name 'jdk-17*' | head -1)"
  mv "$jdk_src" "$TOOLS/jdk"
  chmod +x "$TOOLS/jdk/bin/"*
}

install_jdk_from_docker() {
  local img="${TEMURIN_JDK_IMAGE:-eclipse-temurin:17-jdk}"
  echo "==> extract Temurin JDK from docker image ${img}"
  rm -rf "$TOOLS/jdk"
  mkdir -p "$TOOLS/jdk"
  local cid
  if ! cid="$(docker create "$img" 2>/dev/null)"; then
    return 1
  fi
  if ! docker cp "${cid}:/opt/java/openjdk/." "$TOOLS/jdk/" 2>/dev/null; then
    docker rm -f "$cid" >/dev/null 2>&1 || true
    return 1
  fi
  docker rm -f "$cid" >/dev/null 2>&1 || true
  chmod +x "$TOOLS/jdk/bin/"* 2>/dev/null || true
  return 0
}

if ! jdk_ok; then
  if command -v docker >/dev/null 2>&1; then
    if install_jdk_from_docker && jdk_ok; then
      echo "OK  jdk from docker"
    else
      echo "WARN: docker JDK extract failed or invalid; falling back to Adoptium tarball" >&2
      install_jdk_from_temurin_tarball
    fi
  else
    install_jdk_from_temurin_tarball
  fi
  if ! jdk_ok; then
    echo "ERROR: _tools/jdk still invalid after install" >&2
    exit 1
  fi
else
  echo "OK  $TOOLS/jdk"
fi

# Maven（若缺）
if [[ ! -x "$TOOLS/maven/bin/mvn" ]]; then
  echo "==> download Maven 3.9.9"
  curl_retry -o /tmp/maven.tgz \
    "https://dlcdn.apache.org/maven/maven-3/3.9.9/binaries/apache-maven-3.9.9-bin.tar.gz"
  mkdir -p /tmp/maven-extract
  tar -xzf /tmp/maven.tgz -C /tmp/maven-extract
  rm -rf "$TOOLS/maven"
  mv /tmp/maven-extract/apache-maven-3.9.9 "$TOOLS/maven"
fi

# Trivy DB：优先本地 seed；失败不阻断（镜像构建期可再试 / 运行时 empty-report）
mkdir -p "$TOOLS/trivy-db"
if [[ ! -f "$TOOLS/trivy-db/db/trivy.db" && ! -f "$TOOLS/trivy-db/trivy.db" ]]; then
  if [[ "${SEED_TRIVY_DB:-1}" == "1" ]]; then
    db_repo="${TRIVY_DB_REPOSITORY:-ghcr.nju.edu.cn/aquasecurity/trivy-db}"
    seeded=0
    # macOS 无法直接跑 linux trivy 二进制 → 优先 docker 挂载 seed
    if command -v docker >/dev/null 2>&1; then
      echo "==> seed trivy DB via docker (linux binary / mac host)"
      if docker run --rm \
        -v "$TOOLS/trivy-db:/root/.cache/trivy" \
        -v "$TOOLS/trivy:/usr/local/bin/trivy:ro" \
        --entrypoint trivy \
        alpine:3.14 \
        image --download-db-only --db-repository "$db_repo"; then
        seeded=1
      fi
    fi
    if [[ "$seeded" -eq 0 && -x "$TOOLS/trivy" ]]; then
      echo "==> seed trivy DB via host _tools/trivy"
      export TRIVY_CACHE_DIR="$TOOLS/trivy-db"
      if "$TOOLS/trivy" image --download-db-only --db-repository "$db_repo"; then
        seeded=1
      fi
    fi
    if [[ "$seeded" -eq 0 ]]; then
      echo "WARN: trivy DB seed failed; place db under _tools/trivy-db or retry later"
      touch "$TOOLS/trivy-db/.keep"
    fi
  else
    echo "SKIP trivy DB seed (SEED_TRIVY_DB=0); keep empty _tools/trivy-db for COPY"
    touch "$TOOLS/trivy-db/.keep"
  fi
else
  echo "OK  trivy DB already present under _tools/trivy-db"
fi

echo "==> ensure-tools done"
ls -lah "$TOOLS" | head -40
