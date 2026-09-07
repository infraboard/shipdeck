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

	# 本地 docker push / docker tag 等需要访问宿主机 daemon
	if [ "${DOCKER_RUNNER_MOUNT_DOCKER_SOCK:-0}" = "1" ]; then
		if [ -S /var/run/docker.sock ]; then
			args+=(-v /var/run/docker.sock:/var/run/docker.sock)
			log_info "mounting host docker.sock into container"
		else
			log_error "mount_docker_sock=true but /var/run/docker.sock is missing on agent host"
			return 1
		fi
	fi

	# Agent 持久 BuildKit 根：按 namespace 隔离（cache/ns/<ns>/buildkit），跨 Job 保留层与 cache mount
	if [ "${DOCKER_RUNNER_MOUNT_BUILD_CACHE:-0}" = "1" ]; then
		if [ -z "${CACHE_DIR_ABS:-}" ]; then
			log_error "mount_build_cache=true but CACHE_DIR_ABS is empty"
			return 1
		fi
		local ns_safe
		ns_safe="$(printf '%s' "${DEVOPS_NAMESPACE:-}" | tr -c 'A-Za-z0-9._-' '_' | sed 's/^[._-]*//;s/[._-]*$//')"
		if [ -z "$ns_safe" ] || [ "$ns_safe" = "." ] || [ "$ns_safe" = ".." ]; then
			ns_safe="_default"
		fi
		local bk_host="${CACHE_DIR_ABS}/ns/${ns_safe}/buildkit"
		mkdir -p "$bk_host"
		args+=(-v "${bk_host}:/var/lib/buildkit")
		log_info "mounting build cache ${bk_host} -> /var/lib/buildkit (ns=${ns_safe})"
	fi

	# 语言包缓存（shell Job）；路径 cache/ns/<ns>/lang/*
	if [ -n "${DOCKER_RUNNER_CACHE_LANGS:-}" ]; then
		if [ -z "${CACHE_DIR_ABS:-}" ]; then
			log_error "cache_langs set but CACHE_DIR_ABS is empty"
			return 1
		fi
		local ns_safe
		ns_safe="$(printf '%s' "${DEVOPS_NAMESPACE:-}" | tr -c 'A-Za-z0-9._-' '_' | sed 's/^[._-]*//;s/[._-]*$//')"
		if [ -z "$ns_safe" ] || [ "$ns_safe" = "." ] || [ "$ns_safe" = ".." ]; then
			ns_safe="_default"
		fi
		local lang_root="${CACHE_DIR_ABS}/ns/${ns_safe}/lang"
		local IFS=','
		local -a langs
		read -r -a langs <<< "${DOCKER_RUNNER_CACHE_LANGS}"
		local lang
		for lang in "${langs[@]}"; do
			lang="$(echo "$lang" | tr '[:upper:]' '[:lower:]' | tr -d '[:space:]')"
			[ -z "$lang" ] && continue
			case "$lang" in
			go)
				mkdir -p "${lang_root}/go/mod" "${lang_root}/go/build"
				args+=(-v "${lang_root}/go/mod:/go/pkg/mod")
				args+=(-v "${lang_root}/go/build:/root/.cache/go-build")
				args+=(-e "GOMODCACHE=/go/pkg/mod" -e "GOCACHE=/root/.cache/go-build")
				log_info "mounting go module/build cache"
				;;
			maven | mvn)
				mkdir -p "${lang_root}/maven"
				args+=(-v "${lang_root}/maven:/root/.m2")
				log_info "mounting maven cache -> /root/.m2"
				;;
			gradle)
				mkdir -p "${lang_root}/gradle"
				args+=(-v "${lang_root}/gradle:/root/.gradle")
				log_info "mounting gradle cache -> /root/.gradle"
				;;
			pip | python | pypi)
				mkdir -p "${lang_root}/pip"
				args+=(-v "${lang_root}/pip:/root/.cache/pip")
				log_info "mounting pip cache -> /root/.cache/pip"
				;;
			npm)
				mkdir -p "${lang_root}/npm"
				args+=(-v "${lang_root}/npm:/root/.npm")
				log_info "mounting npm cache -> /root/.npm"
				;;
			*)
				log_error "unknown cache_langs entry: ${lang} (want go,maven,gradle,pip,npm)"
				return 1
				;;
			esac
		done
	fi

	if [ -n "${SCRIPT_WORKSPACE_ENV_FILE:-}" ] && [ -s "$SCRIPT_WORKSPACE_ENV_FILE" ]; then
		args+=(--env-file "$SCRIPT_WORKSPACE_ENV_FILE")
	fi
	# env-file 里的 OUTPUT_ENV_* 是宿主机路径，容器内应写挂载点
	args+=(-e "OUTPUT_ENV_FILE=${out_in}" -e "OUTPUT_ENV_ABS=${out_in}")
	if [ "${DOCKER_RUNNER_MOUNT_BUILD_CACHE:-0}" = "1" ]; then
		# 覆盖 env-file 同名项，确保插件能探测到持久缓存
		args+=(-e "BUILDKIT_CACHE_MOUNTED=1" -e "BUILDKIT_ROOT=/var/lib/buildkit")
	fi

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
