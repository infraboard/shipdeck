#!/usr/bin/env bash
# 逐个构建并推送插件镜像；单项失败不中断，最后汇总。
#   cd plugins && ./push-all.sh
set -u

DOCKER="${DOCKER:-docker}"
REGISTRY="${REGISTRY:-registry.cn-hangzhou.aliyuncs.com/infraboard}"
TAG="${TAG:-latest}"
# 默认跟本机架构（Apple Silicon=arm64）。生产 amd64 Agent 请：PLATFORM=linux/amd64 ./push-all.sh
PLATFORM="${PLATFORM:-}"
# BuildKit 在 Hub 不可达时仍会打 auth.docker.io；legacy builder 只用本地已有基础镜像。
export DOCKER_BUILDKIT="${DOCKER_BUILDKIT:-0}"
ROOT="$(cd "$(dirname "$0")" && pwd)"

img() { echo "${REGISTRY}/plugin_${1}:${TAG}"; }

ensure_tools() {
  local tools="$ROOT/artifact_evidence/_tools"
  mkdir -p "$tools"
  local arch trivy_arch cosign_arch
  arch="$(uname -m)"
  case "$arch" in
    arm64|aarch64) trivy_arch=ARM64; cosign_arch=arm64 ;;
    x86_64|amd64) trivy_arch=64bit; cosign_arch=amd64 ;;
    *) echo "unsupported host arch $arch"; exit 1 ;;
  esac
  if [[ ! -x "$tools/trivy" ]]; then
    echo "==> download trivy"
    curl -fL --retry 8 --retry-delay 2 --http1.1 -o /tmp/trivy.tgz \
      "https://github.com/aquasecurity/trivy/releases/download/v0.74.0/trivy_0.74.0_Linux-${trivy_arch}.tar.gz"
    tar -xzf /tmp/trivy.tgz -C "$tools" trivy
    chmod +x "$tools/trivy"
  fi
  if [[ ! -x "$tools/cosign" ]]; then
    echo "==> download cosign"
    curl -fL --retry 8 --retry-delay 2 --http1.1 -o "$tools/cosign" \
      "https://github.com/sigstore/cosign/releases/download/v2.4.1/cosign-linux-${cosign_arch}"
    chmod +x "$tools/cosign"
  fi
  local bin_arch
  case "$arch" in
    arm64|aarch64) bin_arch=arm64 ;;
    x86_64|amd64) bin_arch=amd64 ;;
  esac
  if [[ ! -x "$tools/golangci-lint" ]]; then
    echo "==> download golangci-lint"
    curl -fL --retry 8 --retry-delay 2 --http1.1 -o /tmp/golangci.tgz \
      "https://github.com/golangci/golangci-lint/releases/download/v1.64.8/golangci-lint-1.64.8-linux-${bin_arch}.tar.gz"
    tar -xzf /tmp/golangci.tgz -C /tmp
    cp "/tmp/golangci-lint-1.64.8-linux-${bin_arch}/golangci-lint" "$tools/golangci-lint"
    chmod +x "$tools/golangci-lint"
  fi
  if [[ ! -x "$tools/gosec" ]]; then
    echo "==> download gosec"
    curl -fL --retry 8 --retry-delay 2 --http1.1 -o /tmp/gosec.tgz \
      "https://github.com/securego/gosec/releases/download/v2.22.3/gosec_2.22.3_linux_${bin_arch}.tar.gz" \
      || curl -fL --retry 8 --retry-delay 2 --http1.1 -o /tmp/gosec.tgz \
      "https://ghproxy.net/https://github.com/securego/gosec/releases/download/v2.22.3/gosec_2.22.3_linux_${bin_arch}.tar.gz"
    tar -xzf /tmp/gosec.tgz -C /tmp gosec
    cp /tmp/gosec "$tools/gosec"
    chmod +x "$tools/gosec"
  fi
  if [[ ! -x "$tools/govulncheck" ]]; then
    echo "==> build govulncheck (linux/${bin_arch})"
    local goarch="$bin_arch"
    [[ "$bin_arch" == "amd64" ]] || true
    unset GOBIN
    GOPROXY="${GOPROXY:-https://goproxy.cn,direct}" GOOS=linux GOARCH="$goarch" CGO_ENABLED=0 \
      go install golang.org/x/vuln/cmd/govulncheck@v1.1.4
    local gopath
    gopath="$(go env GOPATH)"
    cp "${gopath}/bin/linux_${goarch}/govulncheck" "$tools/govulncheck"
    chmod +x "$tools/govulncheck"
  fi
}



build_flags=(--pull=false)
if [[ -n "${PLATFORM}" ]]; then
  build_flags+=(--platform "${PLATFORM}")
fi

build_push() {
  local name="$1" dockerfile="$2" context="$3"
  local target
  target="$(img "$name")"
  echo ""
  echo "======== build ${name} ${PLATFORM:-native} ========"
  if ! ${DOCKER} build "${build_flags[@]}" -f "${dockerfile}" -t "${target}" "${context}"; then
    echo "FAIL build ${name}"
    FAILS+=("build:${name}")
    return 1
  fi
  echo "======== push ${name} ========"
  local i=1
  while [[ $i -le 5 ]]; do
    if ${DOCKER} push "${target}"; then
      echo "OK   ${target}"
      OKS+=("${name}")
      return 0
    fi
    echo "retry push ${name} ($i/3)..."
    i=$((i + 1))
    sleep 2
  done
  echo "FAIL push ${name}"
  FAILS+=("push:${name}")
  return 1
}

OKS=()
FAILS=()

ensure_tools

cd "$ROOT/artifact_evidence"
build_push register_artifact register/Dockerfile .
build_push image_scan image_scan/Dockerfile .
build_push sbom sbom/Dockerfile .
build_push signature signature/Dockerfile .

for n in go_unit_test go_coverage go_code_quality go_sast go_sca; do
  build_push "$n" "go/${n}/Dockerfile" .
done
for n in java_unit_test java_coverage java_code_quality java_sast java_sca; do
  build_push "$n" "java/${n}/Dockerfile" .
done
for n in node_unit_test node_coverage node_code_quality node_sast node_sca; do
  build_push "$n" "node/${n}/Dockerfile" .
done
for n in python_unit_test python_coverage python_code_quality python_sast python_sca; do
  build_push "$n" "python/${n}/Dockerfile" .
done

cd "$ROOT"
build_push debug_task debug_task/Dockerfile debug_task
build_push stateful_demo stateful_demo/Dockerfile stateful_demo
build_push git_clone git/git_clone/Dockerfile git
build_push image_build container/image_build/Dockerfile container
build_push image_push container/image_push/Dockerfile container
build_push release_session_open mdeploy/release_session_open/Dockerfile mdeploy
build_push release_program_open mdeploy/release_program_open/Dockerfile mdeploy
build_push service_deploy_roll mdeploy/service_deploy_roll/Dockerfile mdeploy
build_push tencent_lighthouse_sync tencent_sync/lighthouse/Dockerfile tencent_sync/lighthouse

echo ""
echo "==== SUMMARY ===="
echo "OK=${#OKS[@]} FAIL=${#FAILS[@]}"
printf '  ok   %s\n' "${OKS[@]:-}"
if [[ ${#FAILS[@]} -gt 0 ]]; then
  printf '  fail %s\n' "${FAILS[@]}"
  exit 1
fi
