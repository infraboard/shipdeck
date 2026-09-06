package agent

const (
	HEADER_AGENT_ID       = "x-agent-id"
	HEADER_AGENT_KEY      = "x-agent-key"
	HEADER_AGENT_HOSTNAME = "x-agent-hostname"
	HEADER_AGENT_ADDRESS  = "x-agent-address"

	HEADER_AGENT_GIT_TAG    = "x-agent-git-tag"
	HEADER_AGENT_GIT_COMMIT = "x-agent-git-commit"
	HEADER_AGENT_GIT_BRANCH = "x-agent-git-branch"
	HEADER_AGENT_BUILD_TIME = "x-agent-build-time"
	// 应用层加密能力上报（可选）
	HEADER_AGENT_ENC_KID   = "x-agent-enc-kid"
	HEADER_AGENT_ENC_READY = "x-agent-enc-ready"
	HEADER_AGENT_PROTO_VER = "x-agent-proto-ver"
)
