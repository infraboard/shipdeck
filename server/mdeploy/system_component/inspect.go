package systemcomponent

import (
	"sort"
	"strings"
)

// DriftFinding 一条"已安装内容落后于平台当前版本"的发现。
//
// 巡检只关心**每个目标的最新一次成功安装**：更早的记录天然会显示"落后"
// （它们是被后来者取代的历史版本），把它们也报出来只会变成噪音。
type DriftFinding struct {
	ComponentId   string `json:"component_id"`
	Namespace     string `json:"namespace"`
	EnvironmentId string `json:"environment_id"`
	InstallId     string `json:"install_id"`
	InstalledAt   string `json:"installed_at,omitempty"`
	Installed     string `json:"installed_digest,omitempty"`
	Current       string `json:"current_digest,omitempty"`
	Message       string `json:"message"`
}

// DriftKey 去重键：同一个目标 + 同一对摘要只报一次，
// 否则每个巡检周期都会重复上报同一条落后，把告警刷成噪音。
func (f DriftFinding) DriftKey() string {
	return strings.Join([]string{
		f.ComponentId, f.Namespace, f.EnvironmentId, f.Installed, f.Current,
	}, "|")
}

// LatestSuccessfulPerTarget 从一堆安装记录里挑出**每个目标的最新一次成功安装**。
//
// 目标 = 组件 + 空间 + 环境。只取成功的记录：
// 失败的/进行中的记录不代表网关上现在跑的内容。
// 纯函数，便于单测（"会不会把历史版本当成落后而误报"就靠它兜住）。
func LatestSuccessfulPerTarget(records []*InstallRecord) []*InstallRecord {
	best := map[string]*InstallRecord{}
	for _, rec := range records {
		if rec == nil || rec.Status != INSTALL_STATUS_SUCCESS {
			continue
		}
		key := strings.Join([]string{
			strings.TrimSpace(rec.ComponentId),
			strings.TrimSpace(rec.Namespace),
			strings.TrimSpace(rec.EnvironmentId),
		}, "|")
		cur, ok := best[key]
		if !ok || isNewer(rec, cur) {
			best[key] = rec
		}
	}
	out := make([]*InstallRecord, 0, len(best))
	for _, rec := range best {
		out = append(out, rec)
	}
	// 稳定输出，便于日志与测试比对
	sort.Slice(out, func(i, j int) bool { return out[i].Id < out[j].Id })
	return out
}

// isNewer 判断 a 是否比 b 更新（先比创建时间，再退化到 Id，保证确定性）。
//
// CreateAt 是值类型：零值视为"没有时间"，此时用 Id 兜底比较，
// 避免同一批记录顺序不同导致"最新"抖动。
func isNewer(a, b *InstallRecord) bool {
	if b == nil {
		return true
	}
	if a == nil {
		return false
	}
	aZero, bZero := a.CreateAt.IsZero(), b.CreateAt.IsZero()
	switch {
	case !aZero && !bZero && !a.CreateAt.Equal(b.CreateAt):
		return a.CreateAt.After(b.CreateAt)
	case aZero && !bZero:
		return false
	case !aZero && bZero:
		return true
	}
	return a.Id > b.Id
}

// EvaluateDriftFindings 对"每个目标的最新成功安装"逐个判定是否落后（纯函数）。
//
// currentOf 返回该记录对应的"平台当前会装出来的摘要"；返回空表示算不出来（跳过，不误报）。
func EvaluateDriftFindings(records []*InstallRecord, currentOf func(*InstallRecord) string) []*DriftFinding {
	findings := []*DriftFinding{}
	for _, rec := range LatestSuccessfulPerTarget(records) {
		current := strings.TrimSpace(currentOf(rec))
		st := EvaluateDrift(rec.ContentDigest, current)
		if !st.Drifted {
			// 一致 / 早期记录无摘要 / 当前算不出 —— 都不是"落后"，不上报
			continue
		}
		f := DriftFinding{
			ComponentId:   rec.ComponentId,
			Namespace:     rec.Namespace,
			EnvironmentId: rec.EnvironmentId,
			InstallId:     rec.Id,
			Installed:     st.Installed,
			Current:       st.Current,
			Message:       st.Message,
		}
		if !rec.CreateAt.IsZero() {
			f.InstalledAt = rec.CreateAt.Format("2006-01-02 15:04:05")
		}
		findings = append(findings, &f)
	}
	sort.Slice(findings, func(i, j int) bool {
		if findings[i].ComponentId != findings[j].ComponentId {
			return findings[i].ComponentId < findings[j].ComponentId
		}
		if findings[i].Namespace != findings[j].Namespace {
			return findings[i].Namespace < findings[j].Namespace
		}
		return findings[i].InstallId < findings[j].InstallId
	})
	return findings
}

// InstallsNeedingInitReconcile 从安装记录里挑出"需要对账初始化状态"的目标。
//
// 判定标准：该记录的组件**声明了初始化步骤**（例如 Vault 的 init/unseal）。
// 因为初始化步骤是幂等的，周期性重跑它们就等于"未初始化则初始化、已解封则跳过"，
// 于是 **Vault 每次进程重启后重新 sealed 的问题会被自动收敛** ——
// 不需要额外写一套"解封巡检"逻辑（真实需求：Pod 一换 Vault 就回到 sealed，
// 而平台只在安装时解封，之后一直不可用）。
func InstallsNeedingInitReconcile(records []*InstallRecord) []*InstallRecord {
	out := []*InstallRecord{}
	for _, rec := range LatestSuccessfulPerTarget(records) {
		comp, err := Describe(rec.ComponentId)
		if err != nil || comp == nil {
			continue
		}
		if len(comp.InitSteps) == 0 {
			continue
		}
		out = append(out, rec)
	}
	return out
}
