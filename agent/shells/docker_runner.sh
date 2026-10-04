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

git_ref_is_sha() {
	[[ "${1}" =~ ^[0-9a-fA-F]{7,40}$ ]]
}

# 制品提交不是分支名。git clone -b 对完整 SHA 会失败，改成只取这一次提交。
git_checkout_sha() {
	local url="$1"
	local target="$2"
	local sha="$3"
	mkdir -p "$(dirname "$target")"
	if [ ! -d "${target}/.git" ]; then
		git init "$target"
		git -C "$target" remote add origin "$url"
	fi
	log_info "fetch commit ${sha} into ${target}"
	if ! git -C "$target" fetch --depth 1 origin "$sha"; then
		log_error "git fetch commit failed: ${sha}"
		return 1
	fi
	git -C "$target" checkout --detach FETCH_HEAD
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

	if git_ref_is_sha "$branch"; then
		git_checkout_sha "$url" "$target" "$branch"
		return $?
	fi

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

	local clone_args=(clone --depth "${DOCKER_RUNNER_GIT_DEPTH:-50}")
	if [ -n "$branch" ]; then
		clone_args+=(-b "$branch")
	fi
	clone_args+=("$url" "$target")
	git "${clone_args[@]}"
	# 浅仓也尽量加深，便于 coverage base_ref=HEAD~N
	if [ -d "${target}/.git" ]; then
		git -C "$target" fetch --deepen=20 "origin" "$branch" 2>/dev/null || true
	fi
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
			cargo | rust)
				mkdir -p "${lang_root}/cargo/registry" "${lang_root}/cargo/git"
				# 只挂载 registry/git；勿覆盖整棵 CARGO_HOME，否则会遮住镜像内 /usr/local/cargo/bin（cargo/rustc）
				args+=(-v "${lang_root}/cargo/registry:/usr/local/cargo/registry")
				args+=(-v "${lang_root}/cargo/git:/usr/local/cargo/git")
				log_info "mounting cargo registry/git cache under /usr/local/cargo"
				;;
			composer | php)
				mkdir -p "${lang_root}/composer"
				args+=(-v "${lang_root}/composer:/tmp/composer-cache")
				args+=(-e "COMPOSER_CACHE_DIR=/tmp/composer-cache")
				log_info "mounting composer cache -> /tmp/composer-cache"
				;;
			*)
				log_error "unknown cache_langs entry: ${lang} (want go,maven,gradle,pip,npm,cargo,composer)"
				return 1
				;;
			esac
		done
	fi

	if [ -n "${SCRIPT_WORKSPACE_ENV_FILE:-}" ] && [ -s "$SCRIPT_WORKSPACE_ENV_FILE" ]; then
		args+=(--env-file "$SCRIPT_WORKSPACE_ENV_FILE")
		# Agent SetEnv 会把 key 写成大写；插件仍读 git_url / context_path 等小写名。
		# 为兼容性再注入一份小写别名（docker -e 覆盖同名 env-file 项）。
		while IFS= read -r line || [ -n "$line" ]; do
			case "$line" in
			'' | \#*) continue ;;
			esac
			k="${line%%=*}"
			v="${line#*=}"
			[ -n "$k" ] || continue
			# 去掉引号外壳，并把文件里的 \" 还原成 JSON 引号。
			# 否则 subjects 这类 JSON 进容器后解析失败，只剩第一条制品。
			v="${v#\"}"
			v="${v%\"}"
			v="${v//\\\"/\"}"
			lk=$(printf '%s' "$k" | tr '[:upper:]' '[:lower:]')
			if [ "$lk" != "$k" ]; then
				args+=(-e "${lk}=${v}")
			fi
		done <"$SCRIPT_WORKSPACE_ENV_FILE"
	fi
	# Secret 故意不写 intput.env（仅进程 env）。docker --env-file 看不到它们，需显式 -e 进容器。
	_secret_keys_raw="${DOCKER_RUNNER_SECRET_ENV_KEYS:-}"
	# 兼容旧 Agent：未下发 SECRET_ENV_KEYS 时，仍转发常见密钥变量（若进程 env 有值）。
	if [ -z "${_secret_keys_raw}" ]; then
		_secret_keys_raw="API_TOKEN,REGISTRY_PASSWORD,REGISTRY_USERNAME,COSIGN_KEY"
	fi
	if [ -n "${_secret_keys_raw}" ]; then
		IFS=',' read -r -a _secret_keys <<<"${_secret_keys_raw}"
		for k in "${_secret_keys[@]}"; do
			k=$(printf '%s' "$k" | tr -d '[:space:]')
			[ -n "$k" ] || continue
			uk=$(printf '%s' "$k" | tr '[:lower:]' '[:upper:]')
			val=
			eval "val=\${${uk}-}"
			if [ -z "$val" ]; then
				eval "val=\${${k}-}"
			fi
			[ -n "$val" ] || continue
			args+=(-e "${uk}=${val}")
			lk=$(printf '%s' "$uk" | tr '[:upper:]' '[:lower:]')
			if [ "$lk" != "$uk" ]; then
				args+=(-e "${lk}=${val}")
			fi
		done
		unset _secret_keys k uk lk val
	fi
	unset _secret_keys_raw
	# env-file 里的 OUTPUT_ENV_* 是宿主机路径，容器内应写挂载点
	args+=(-e "OUTPUT_ENV_FILE=${out_in}" -e "OUTPUT_ENV_ABS=${out_in}")
	# 插件用这个编号把证据指回本任务的运行日志。
	if [ -n "$task_id" ]; then
		args+=(-e "DEVOPS_TASK_ID=${task_id}" -e "pipeline_task_id=${task_id}")
	fi
	if [ "${DOCKER_RUNNER_MOUNT_BUILD_CACHE:-0}" = "1" ]; then
		# 覆盖 env-file 同名项，确保插件能探测到持久缓存
		args+=(-e "BUILDKIT_CACHE_MOUNTED=1" -e "BUILDKIT_ROOT=/var/lib/buildkit")
	fi

	args+=("$image")

	# 容器内要执行的命令：单行字符串，等价于 docker run ... image sh -c "..."
	if [ -n "${DOCKER_RUNNER_CONTAINER_CMD:-}" ]; then
		args+=(sh -c "$DOCKER_RUNNER_CONTAINER_CMD")
	fi

	log_highlight "docker $(redact_docker_log "${args[@]}")"
	docker "${args[@]}"
}

# redact_docker_log 打印 docker 命令时遮住令牌和口令。任务终端会保留这一行。
redact_docker_log() {
	local -a shown=()
	local prev="" a lk
	for a in "$@"; do
		if [ "$prev" = "-e" ]; then
			lk=$(printf '%s' "${a%%=*}" | tr '[:upper:]' '[:lower:]')
			case "$lk" in
			*token* | *password* | *secret* | *authorization* | *private_key*)
				shown+=("${a%%=*}=<redacted>")
				;;
			*)
				shown+=("$a")
				;;
			esac
		else
			shown+=("$a")
		fi
		prev=$a
	done
	printf '%s' "${shown[*]}"
}

main() {
	if [ -z "${DOCKER_RUNNER_IMAGE:-}" ]; then
		log_error "DOCKER_RUNNER_IMAGE is not set"
		exit 1
	fi

	# Job 入参常为 GIT_URL（大写）；宿主机 git 有凭证，容器内常无。
	# 仅对 git_clone 插件：未显式配置 DOCKER_RUNNER_GIT_* 时，回落用 Job 的 GIT_* 在宿主机 clone。
	case "${DOCKER_RUNNER_IMAGE}" in
	*plugin_git_clone*)
		if [ -z "${DOCKER_RUNNER_GIT_URL:-}" ] && [ -n "${GIT_URL:-}" ]; then
			DOCKER_RUNNER_GIT_URL="$GIT_URL"
			DOCKER_RUNNER_GIT_BRANCH="${GIT_REF:-${GIT_BRANCH:-main}}"
			DOCKER_RUNNER_GIT_REPO_NAME="${REPO_NAME:-${DOCKER_RUNNER_GIT_REPO_NAME:-}}"
			if [ -z "${DOCKER_RUNNER_GIT_REPO_NAME:-}" ]; then
				DOCKER_RUNNER_GIT_REPO_NAME=$(basename "${GIT_URL%.git}")
			fi
			export DOCKER_RUNNER_GIT_URL DOCKER_RUNNER_GIT_BRANCH DOCKER_RUNNER_GIT_REPO_NAME
			log_info "host clone from job GIT_URL=${DOCKER_RUNNER_GIT_URL} repo=${DOCKER_RUNNER_GIT_REPO_NAME}"
		fi
		;;
	esac

	# 仅当配置了 git 地址时才 clone；未配置则直接进入 docker run
	if [ -n "${DOCKER_RUNNER_GIT_URL:-}" ]; then
		if [ -z "${SHARED_DIR_ABS:-}" ]; then
			log_error "git_url is set but SHARED_DIR_ABS is empty"
			exit 1
		fi
		git_clone_into_shared

		# git_clone 插件镜像在容器内再 clone 常因无 GitHub 凭证失败；宿主机已 clone 则直接写 output.env。
		case "${DOCKER_RUNNER_IMAGE}" in
		*plugin_git_clone*)
			repo_dir="${SHARED_DIR_ABS}/${DOCKER_RUNNER_GIT_REPO_NAME}"
			out="${OUTPUT_ENV_ABS:-${OUTPUT_ENV_FILE:-}}"
			if [ -z "$out" ]; then
				log_error "OUTPUT_ENV_ABS is empty after host clone"
				exit 1
			fi
			{
				echo "git_url=${DOCKER_RUNNER_GIT_URL}"
				echo "repo_name=${DOCKER_RUNNER_GIT_REPO_NAME}"
				echo "git_ref=${DOCKER_RUNNER_GIT_BRANCH}"
				if [ -d "${repo_dir}/.git" ]; then
					echo "commit_sha=$(git -C "$repo_dir" rev-parse HEAD 2>/dev/null || true)"
					echo "git_branch=$(git -C "$repo_dir" rev-parse --abbrev-ref HEAD 2>/dev/null || echo "${DOCKER_RUNNER_GIT_BRANCH}")"
				fi
			} >"$out"
			log_success "host git_clone finished -> ${repo_dir} (skipped container)"
			return 0
			;;
		esac
	fi

	run_docker
	log_success "docker_runner finished"
}

main "$@"
