#!/usr/bin/env bash
# 将 container 插件镜像所需工具下载到 _tools/，Dockerfile 只 COPY。
# 网络不稳时：先在本机跑本脚本，再 docker build。
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TOOLS="${ROOT}/_tools"
mkdir -p "$TOOLS"

arch="$(uname -m)"
case "$arch" in
  arm64|aarch64) bin_arch=arm64 ;;
  x86_64|amd64) bin_arch=amd64 ;;
  *)
    echo "unsupported host arch: $arch" >&2
    exit 1
    ;;
esac

if [[ -n "${TARGET_ARCH:-}" ]]; then
  case "$TARGET_ARCH" in
    arm64|aarch64) bin_arch=arm64 ;;
    amd64|x86_64) bin_arch=amd64 ;;
    *)
      echo "unsupported TARGET_ARCH=$TARGET_ARCH" >&2
      exit 1
      ;;
  esac
fi

curl_retry() {
  curl -fL --retry 8 --retry-delay 2 --http1.1 "$@"
}

echo "==> tools dir: $TOOLS (linux/${bin_arch})"

if [[ ! -x "$TOOLS/crane" ]]; then
  echo "==> download crane"
  ver="${CRANE_VERSION:-v0.20.3}"
  curl_retry -o /tmp/crane.tgz \
    "https://github.com/google/go-containerregistry/releases/download/${ver}/go-containerregistry_Linux_${bin_arch}.tar.gz"
  tar -xzf /tmp/crane.tgz -C /tmp crane
  cp /tmp/crane "$TOOLS/crane"
  chmod +x "$TOOLS/crane"
else
  echo "OK  $TOOLS/crane"
fi

# buildkit 静态包：bin/buildctl + buildkitd 等
if [[ ! -x "$TOOLS/buildkit/bin/buildctl" ]]; then
  echo "==> download buildkit"
  ver="${BUILDKIT_VERSION:-v0.18.2}"
  curl_retry -o /tmp/buildkit.tgz \
    "https://github.com/moby/buildkit/releases/download/${ver}/buildkit-${ver}.linux-${bin_arch}.tar.gz"
  rm -rf "$TOOLS/buildkit"
  mkdir -p "$TOOLS/buildkit"
  tar -xzf /tmp/buildkit.tgz -C "$TOOLS/buildkit"
  chmod +x "$TOOLS/buildkit/bin/"* || true
else
  echo "OK  $TOOLS/buildkit/bin/buildctl"
fi

echo "==> ensure-tools done"
ls -lah "$TOOLS" "$TOOLS/buildkit/bin" 2>/dev/null | head -40
