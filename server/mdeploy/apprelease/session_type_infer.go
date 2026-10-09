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
		// 灰度档案（release_shape=gray，灰度**白名单验证**槽）≠ 金丝雀；正式方式不自动定，非生产默认可直发
		if want == "" {
			return ambiguousOrNonProdDirect(envType)
		}
		if want == "direct" {
			return "direct", nil
		}
		return "", exception.NewBadRequest("%s: 灰度白名单验证档案的正式方式请选 direct（灰度白名单验证阶段另开）", blockerShapeSessionMismatch)
	case "multi_slot":
		// multi_slot 的两个子形态由 intended_session_type 区分，槽位角色已语义化：
		//   金丝雀 canary：stable（主版本池）+ canary（金丝雀验证槽）；
		//   灰度滚动 slot_rollout：slot_a + slot_b（对等可交替）。
		// 正式方式在开会话时就定型，默认「灰度滚动」（比金丝雀稳：新槽先整体就绪再放量）。
		switch intended {
		case "canary":
			return matchOrInferred(want, "canary")
		case "slot_rollout":
			return matchOrInferred(want, "slot_rollout")
		}
		// intended 为空（或历史 gray）：默认灰度滚动；用户显式选金丝雀也允许。
		if want == "" {
			return "slot_rollout", nil
		}
		if want == "slot_rollout" || want == "canary" {
			return want, nil
		}
		return "", exception.NewBadRequest("%s: multi_slot 正式方式请选 slot_rollout（灰度滚动）或 canary（金丝雀）", blockerShapeSessionMismatch)
	default:
		if want == "" {
			return "", exception.NewBadRequest("%s: 未知 release_shape %s", blockerShapeSessionMismatch, shape)
		}
		return want, nil
	}
}

// InferFormalSessionType 按部署单元档案推断「正式方式」。
//
// 正式方式在**开会话那一刻**就由正式槽的部署单元档案决定 ✓，不是等进入正式才让用户选 ✗。
// 档案能 1:1 定型时返回 ok=true；档案本身不明确（生产上的 gray 档案、multi_slot 未声明放量方式）
// 返回 ok=false，这时才需要用户显式选一次（见 assignUnsetFormalMode）。
//
// 写入路径（开会话 / 推进会话）与读时自愈共用这一个入口，避免同一条推断写两遍。
func InferFormalSessionType(arch OpenSessionArchive, envType string) (string, bool) {
	got, err := ResolveOpenSessionType("", arch, envType)
	if err != nil {
		return "", false
	}
	got = strings.ToLower(strings.TrimSpace(got))
	if got == "" {
		return "", false
	}
	return got, true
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
