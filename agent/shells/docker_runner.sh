#!/bin/bash
#
# Docker runner: optional git clone into shared dir, then docker run with mounts and job --env-file.
# Host-side configuration comes from env. Job env file: SCRIPT_WORKSPACE_ENV_FILE → intput.env for docker --env-file.

set -euo pipefail

source "${SCRIPT_DIR:-.}/lib.sh"

require_cmd() {
	if ! command -v "$1" &>/dev/null; then
		log_error "required command not found: $1"
		exit 127
	fi
}

git_clone_into_shared() {
	# 无仓库地址则不 clone、不依赖 git
	if [ -z "${DOCKER_RUNNER_GIT_URL:-}" ]; then
		return 0
	fi
	require_cmd git
	local url="$DOCKER_RUNNER_GIT_URL"
	local branch="${DOCKER_RUNNER_GIT_BRANCH:-main}"
	local shared_root="${SHARED_DIR_ABS:?}"
	local repo="${DOCKER_RUNNER_GIT_REPO_NAME:?}"
	local target="${shared_root}/${repo}"
	mkdir -p "$(dirname "$target")"

	log_info "git clone into ${target} (branch=${branch}, repo=${repo})"
	if [ -d "${target}/.git" ]; then
		log_info "repository exists, fetching and checking out ${branch}"
		git -C "$target" fetch --depth 1 origin "$branch" || true
		git -C "$target" checkout "$branch" || git -C "$target" checkout -B "$branch" "origin/${branch}" || true
		git -C "$target" pull --ff-only || true
		return 0
	fi

	if [ -n "$(ls -A "$target" 2>/dev/null || true)" ] && [ ! -d "${target}/.git" ]; then
		log_error "clone target is not empty and not a git repo: ${target}"
		return 1
	fi

	local clone_args=(clone --depth 1)
	if [ -n "$branch" ]; then
		clone_args+=(-b "$branch")
	fi
	clone_args+=("$url" "$target")
	git "${clone_args[@]}"
}

run_docker() {
	require_cmd docker
	if ! docker info &>/dev/null; then
		log_error "docker daemon is not reachable"
		return 1
	fi

	local image="${DOCKER_RUNNER_IMAGE:?}"
	local cwork="${DOCKER_RUNNER_CONTAINER_WORKDIR:-/workspace}"
	local out_host="${OUTPUT_ENV_ABS:?}"
	local out_in="${DOCKER_RUNNER_OUTPUT_MOUNT_PATH:-/tmp/output.env}"
	local mount_shared="${DOCKER_RUNNER_MOUNT_SHARED:-1}"
	local shared_in="${DOCKER_RUNNER_SHARED_MOUNT_PATH:-/workspace/shared}"

	local -a args=(run)
	local name="${DOCKER_RUNNER_CONTAINER_NAME:-}"
	local task_id="${DEVOPS_TASK_ID:-}"
	local agent_id="${DEVOPS_AGENT_ID:-}"
	local grace="${TERMINATION_GRACE_SEC:-30}"

	if [ -n "$name" ]; then
		docker rm -f "$name" >/dev/null 2>&1 || true
		args+=(--name "$name")
	fi
	if [ -n "$task_id" ]; then
		args+=(--label "devops.task_id=${task_id}")
	fi
	if [ -n "$agent_id" ]; then
		args+=(--label "devops.agent_id=${agent_id}")
	fi
	args+=(--init)

	stop_container() {
		if [ -n "$name" ]; then
			log_info "SIGTERM: docker stop -t ${grace} ${name}"
			docker stop -t "$grace" "$name" >/dev/null 2>&1 || true
		fi
	}
	trap stop_container SIGTERM SIGINT
	if [ "${DOCKER_RUNNER_REMOVE:-1}" = "1" ]; then
		args+=(--rm)
	fi
	if [ -n "${DOCKER_RUNNER_PLATFORM:-}" ]; then
		args+=(--platform "$DOCKER_RUNNER_PLATFORM")
	fi
	if [ -n "${DOCKER_RUNNER_NETWORK:-}" ]; then
		args+=(--network "$DOCKER_RUNNER_NETWORK")
	fi
	if [ "${DOCKER_RUNNER_PRIVILEGED:-0}" = "1" ]; then
		args+=(--privileged)
	fi

	# docker -v 挂载文件时，宿主机路径必须已是文件；缺失时 Docker 会建成目录导致插件写失败
	mkdir -p "$(dirname "$out_host")"
	if [ -d "$out_host" ]; then
		log_error "OUTPUT_ENV_ABS is a directory (expected file): ${out_host}"
		return 1
	fi
	if [ ! -f "$out_host" ]; then
		: >"$out_host"
	fi

	args+=(-w "$cwork")
	args+=(-v "${out_host}:${out_in}")

	if [ "$mount_shared" = "1" ] && [ -n "${SHARED_DIR_ABS:-}" ]; then
		args+=(-v "${SHARED_DIR_ABS}:${shared_in}")
	fi

	if [ -n "${SCRIPT_WORKSPACE_ENV_FILE:-}" ] && [ -s "$SCRIPT_WORKSPACE_ENV_FILE" ]; then
		args+=(--env-file "$SCRIPT_WORKSPACE_ENV_FILE")
	fi
	# env-file 里的 OUTPUT_ENV_* 是宿主机路径，容器内应写挂载点
	args+=(-e "OUTPUT_ENV_FILE=${out_in}" -e "OUTPUT_ENV_ABS=${out_in}")

	args+=("$image")

	# 容器内要执行的命令：单行字符串，等价于 docker run ... image sh -c "..."
	if [ -n "${DOCKER_RUNNER_CONTAINER_CMD:-}" ]; then
		args+=(sh -c "$DOCKER_RUNNER_CONTAINER_CMD")
	fi

	log_highlight "docker ${args[*]}"
	docker "${args[@]}"
}

main() {
	if [ -z "${DOCKER_RUNNER_IMAGE:-}" ]; then
		log_error "DOCKER_RUNNER_IMAGE is not set"
		exit 1
	fi

	# 仅当配置了 git 地址时才 clone；未配置则直接进入 docker run
	if [ -n "${DOCKER_RUNNER_GIT_URL:-}" ]; then
		if [ -z "${SHARED_DIR_ABS:-}" ]; then
			log_error "git_url is set but SHARED_DIR_ABS is empty"
			exit 1
		fi
		git_clone_into_shared
	fi

	run_docker
	log_success "docker_runner finished"
}

main "$@"
