package apprelease

import (
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

const (
	blockerSessionTypeAmbiguous  = "session_type_ambiguous"
	blockerShapeSessionMismatch   = "shape_session_mismatch"
)

// OpenSessionArchive 开执行用的单元档案（不依赖 DeployUnit 避免循环）。
type OpenSessionArchive struct {
	ReleaseShape        string
	Platform            string
	Kind                string
	IntendedSessionType string
}

func (a OpenSessionArchive) canSequential() bool {
	p := strings.ToLower(strings.TrimSpace(a.Platform))
	k := strings.ToLower(strings.TrimSpace(a.Kind))
	return p == "vm" && (k == "instance_group" || k == "single_host")
}

// ResolveOpenSessionType 空 session_type 按档案推断；禁止 multi_slot 静默 direct。
func ResolveOpenSessionType(requested string, arch OpenSessionArchive) (string, error) {
	want := strings.ToLower(strings.TrimSpace(requested))
	shape := strings.ToLower(strings.TrimSpace(arch.ReleaseShape))
	intended := strings.ToLower(strings.TrimSpace(arch.IntendedSessionType))

	inferred := ""
	switch shape {
	case "single", "":
		if arch.canSequential() {
			if want == "" {
				return "", exception.NewBadRequest("session_type_ambiguous: VM 逐台须显式 sequential")
			}
			if want != "sequential" && want != "direct" {
				return "", exception.NewBadRequest("%s: VM 单元只允许 sequential 或 direct", blockerShapeSessionMismatch)
			}
			return want, nil
		}
		inferred = "direct"
	case "blue_green":
		inferred = "blue_green"
	case "gray":
		inferred = "gray"
	case "multi_slot":
		if intended != "canary" && intended != "gray" {
			return "", exception.NewBadRequest("%s: multi_slot 须在部署单元钉死 intended_session_type", blockerSessionTypeAmbiguous)
		}
		inferred = intended
	case "pre_release":
		inferred = "direct"
	default:
		if want == "" {
			return "", exception.NewBadRequest("%s: 未知 release_shape %s", blockerShapeSessionMismatch, shape)
		}
		return want, nil
	}

	if want == "" {
		return inferred, nil
	}
	if want != inferred {
		return "", exception.NewBadRequest("%s: 请求 session_type=%s 与档案 %s 不兼容", blockerShapeSessionMismatch, want, inferred)
	}
	return inferred, nil
}
