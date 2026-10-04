package apprelease

import (
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

const (
	blockerSessionTypeAmbiguous = "session_type_ambiguous"
	blockerShapeSessionMismatch = "shape_session_mismatch"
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

// ResolveOpenSessionType 空 session_type 按档案推断；禁止静默把 gray 改成 canary。
// 仅 1:1 明确时自动定型；否则若 envType 非 prod 默认 direct，生产则要求手填。
// 灰度正式会话仍靠 release_phase=gray 打开，不在此返回 gray。
func ResolveOpenSessionType(requested string, arch OpenSessionArchive, envType string) (string, error) {
	want := strings.ToLower(strings.TrimSpace(requested))
	shape := strings.ToLower(strings.TrimSpace(arch.ReleaseShape))
	intended := strings.ToLower(strings.TrimSpace(arch.IntendedSessionType))
	envType = strings.ToLower(strings.TrimSpace(envType))

	switch shape {
	case "single", "":
		if arch.canSequential() {
			if want == "" {
				return "", exception.NewBadRequest("%s: VM 逐台须显式 sequential 或 direct", blockerSessionTypeAmbiguous)
			}
			if want != "sequential" && want != "direct" {
				return "", exception.NewBadRequest("%s: VM 单元只允许 sequential 或 direct", blockerShapeSessionMismatch)
			}
			return want, nil
		}
		return matchOrInferred(want, "direct")
	case "blue_green":
		return matchOrInferred(want, "blue_green")
	case "pre_release":
		return matchOrInferred(want, "direct")
	case "gray":
		// 灰度档案 ≠ 金丝雀；正式方式不自动定，非生产默认可直发
		if want == "" {
			return ambiguousOrNonProdDirect(envType)
		}
		if want == "direct" {
			return "direct", nil
		}
		return "", exception.NewBadRequest("%s: 灰度档案正式方式请选 direct（灰度阶段另开）", blockerShapeSessionMismatch)
	case "multi_slot":
		if intended == "canary" {
			return matchOrInferred(want, "canary")
		}
		// intended=gray 或空：不推断成 canary，交给用户（非生产默认直发）
		if want == "" {
			return ambiguousOrNonProdDirect(envType)
		}
		if want == "canary" || want == "direct" {
			return want, nil
		}
		return "", exception.NewBadRequest("%s: multi_slot 正式方式请选 canary 或 direct", blockerShapeSessionMismatch)
	default:
		if want == "" {
			return "", exception.NewBadRequest("%s: 未知 release_shape %s", blockerShapeSessionMismatch, shape)
		}
		return want, nil
	}
}

func matchOrInferred(want, inferred string) (string, error) {
	if want == "" {
		return inferred, nil
	}
	if want != inferred {
		return "", exception.NewBadRequest("%s: 请求 session_type=%s 与档案 %s 不兼容", blockerShapeSessionMismatch, want, inferred)
	}
	return inferred, nil
}

func ambiguousOrNonProdDirect(envType string) (string, error) {
	if envType != "" && envType != "prod" {
		return "direct", nil
	}
	return "", exception.NewBadRequest("%s: 正式方式不明确，请在去发布时选择（非生产默认直发）", blockerSessionTypeAmbiguous)
}
