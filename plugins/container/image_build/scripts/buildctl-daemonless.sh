#!/bin/sh
# buildctl-daemonless.sh — spawn ephemeral buildkitd for buildctl.
# Upstream: https://github.com/moby/buildkit/blob/master/examples/buildctl-daemonless/buildctl-daemonless.sh
# Compatible with BusyBox / Alpine ash.
set -eu

: "${BUILDCTL:=buildctl}"
: "${BUILDCTL_CONNECT_RETRIES_MAX:=10}"
: "${BUILDKITD:=buildkitd}"
: "${BUILDKITD_FLAGS:=}"
: "${ROOTLESSKIT:=rootlesskit}"

tmp=$(mktemp -d /tmp/buildctl-daemonless.XXXXXX)
trap 'kill "$(cat "$tmp/pid")" 2>/dev/null || true; wait "$(cat "$tmp/pid")" 2>/dev/null || true; rm -rf "$tmp"' EXIT

startBuildkitd() {
	addr=
	helper=
	if [ "$(id -u)" = 0 ]; then
		addr=unix:///run/buildkit/buildkitd.sock
		mkdir -p /run/buildkit
	else
		addr="unix://${XDG_RUNTIME_DIR:-/tmp}/buildkit/buildkitd.sock"
		mkdir -p "$(dirname "${addr#unix://}")"
		helper=$ROOTLESSKIT
	fi
	# shellcheck disable=SC2086
	$helper $BUILDKITD $BUILDKITD_FLAGS --addr="$addr" >"$tmp/log" 2>&1 &
	pid=$!
	echo "$pid" >"$tmp/pid"
	echo "$addr" >"$tmp/addr"
}

waitForBuildkitd() {
	addr=$(cat "$tmp/addr")
	try=0
	max=$BUILDCTL_CONNECT_RETRIES_MAX
	until $BUILDCTL --addr="$addr" debug workers >/dev/null 2>&1; do
		if [ "$try" -gt "$max" ]; then
			echo >&2 "could not connect to $addr after $max trials"
			echo >&2 "========== log =========="
			cat >&2 "$tmp/log"
			exit 1
		fi
		sleep 0.2
		try=$((try + 1))
	done
}

startBuildkitd
waitForBuildkitd
$BUILDCTL --addr="$(cat "$tmp/addr")" "$@"
