package template

import (
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/exception"
)

// SyncForkFromSourceRequest 同步升级 Fork 副本到平台源新版本（只升不降，§5.6）。
type SyncForkFromSourceRequest struct {
	Id        string `json:"id" description:"本空间 Fork 模板 Id"`
	Namespace string `json:"namespace" description:"当前业务空间"`
	Creator   string `json:"creator,omitempty"`
	// DryRun 仅返回 Diff，不落库
	DryRun bool `json:"dry_run,omitempty" description:"预览 Diff，不落库"`
	// RestoreDeletedSteps 恢复用户已删的冻结步（默认 false）
	RestoreDeletedSteps bool `json:"restore_deleted_steps,omitempty"`
	// SkipAddedSteps 跳过平台新增步（默认 false=加入为新冻结步）
	SkipAddedSteps bool `json:"skip_added_steps,omitempty"`
}

func (r *SyncForkFromSourceRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.Id) == "" {
		return exception.NewBadRequest("id required")
	}
	return nil
}

// SyncForkDiff 同步预览/结果摘要。
type SyncForkDiff struct {
	SourceTemplateID      string   `json:"source_template_id"`
	OldSourceVersion      string   `json:"old_source_version"`
	NewSourceVersion      string   `json:"new_source_version"`
	AddedSteps            []string `json:"added_steps,omitempty"`
	UpdatedSteps          []string `json:"updated_steps,omitempty"`
	RemovedFrozenStillGone []string `json:"removed_frozen_still_gone,omitempty"` // 用户已删，不同步恢复
	SkippedDowngrade      bool     `json:"skipped_downgrade"`
	Applied               bool     `json:"applied"`
	Message               string   `json:"message,omitempty"`
}

// BuildSyncForkDiff 对比源平台模板与当前 Fork 副本（不落库）。
func BuildSyncForkDiff(local *Template, source *Template) (*SyncForkDiff, error) {
	if local == nil || local.ForkMeta == nil {
		return nil, exception.NewBadRequest("template is not a fork")
	}
	if source == nil {
		return nil, exception.NewNotFound("source template not found")
	}
	diff := &SyncForkDiff{
		SourceTemplateID: source.ID,
		OldSourceVersion: local.ForkMeta.SourceTemplateVersion,
		NewSourceVersion: TemplateSourceVersion(source),
	}
	if versionLess(diff.NewSourceVersion, diff.OldSourceVersion) {
		return nil, exception.NewBadRequest(
			"禁止降级：源模板版本 %s 低于 Fork 钉死版本 %s",
			diff.NewSourceVersion, diff.OldSourceVersion,
		)
	}
	runParams := RunParamNameSet(source.Params)
	localByKey := map[string]*task.Task{}
	for _, t := range local.Tasks {
		if t == nil {
			continue
		}
		localByKey[t.DAGNodeName()] = t
	}
	frozenKeys := ForkMetaFrozenKeySet(local.ForkMeta)
	for _, st := range source.Tasks {
		if st == nil {
			continue
		}
		key := st.DAGNodeName()
		lt, exists := localByKey[key]
		if !exists {
			if _, wasFrozen := frozenKeys[key]; wasFrozen {
				// 用户删过的冻结步：默认同步不恢复
				diff.RemovedFrozenStillGone = append(diff.RemovedFrozenStillGone, key)
				continue
			}
			diff.AddedSteps = append(diff.AddedSteps, key)
			continue
		}
		// 仍存在：若仍是冻结键且指纹相对源会变 → 更新
		srcClone := *st
		ForcePlatformRunnerEnv(&srcClone, local.ForkMeta.PlatformRunnerEnv)
		want := ComputeStepFingerprint(&srcClone, runParams)
		got := ComputeStepFingerprint(lt, runParams)
		if want != got {
			diff.UpdatedSteps = append(diff.UpdatedSteps, key)
		}
	}
	return diff, nil
}

// FormatSyncMessage 人类可读摘要。
func FormatSyncMessage(d *SyncForkDiff) string {
	if d == nil {
		return ""
	}
	if d.SkippedDowngrade {
		return d.Message
	}
	return fmt.Sprintf("add=%d update=%d keep_deleted=%d",
		len(d.AddedSteps), len(d.UpdatedSteps), len(d.RemovedFrozenStillGone))
}

// Note: SkippedDowngrade 保留字段兼容旧客户端；服务端 Sync 降级已改为 400。

