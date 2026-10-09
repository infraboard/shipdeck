package apprelease

import "strings"

// ApplyTrackReadProjection 详情响应的验证轨读投影（**唯一应用点** ✓，只读 ✓ 不改库 ✓）。
//
// 规则见 `ProjectTrackReads`：只有焦点阶段带验证轨、且每条轨只留「每个主体最新一条未作废运行」。
// focusStageKey 为空时回落到发版单自己的 `current_stage_key`（= 前端默认焦点 ✓）；
// 传入的阶段不存在时同样回落（陈旧 URL 不该把整页请求打成 400 ✗），并把**真正生效**的阶段回显在
// `tracks_stage_key` 里让前端自证 ✓。
func ApplyTrackReadProjection(out *ApplicationReleaseDetail, focusStageKey string) *ApplicationReleaseDetail {
	if out == nil || out.ApplicationRelease == nil {
		return out
	}
	rel := out.ApplicationRelease
	key := strings.TrimSpace(focusStageKey)
	if key == "" || !stageExists(rel, key) {
		key = strings.TrimSpace(rel.CurrentStageKey)
	}
	proj := ProjectTrackReads(rel.Stages, key)
	// 换壳：只把投影后的 Stages 放进响应副本，**不改写 rel**（写路径随后还要存它 ✓）。
	shell := *rel
	shell.Stages = proj.Stages
	out.ApplicationRelease = &shell
	out.TracksStageKey = proj.FocusStageKey
	out.TracksFolded = proj.Folded
	return out
}

func stageExists(rel *ApplicationRelease, stageKey string) bool {
	for i := range rel.Stages {
		if rel.Stages[i].StageKey == stageKey {
			return true
		}
	}
	return false
}

// ApplicationReleaseDetail 详情（含水合执行面 / 准入 Ticket）
type ApplicationReleaseDetail struct {
	*ApplicationRelease
	Executions       []StageExecutionView  `json:"executions,omitempty" description:"阶段执行面水合"`
	MemberExecutions []MemberExecutionView `json:"member_executions,omitempty" description:"成员执行面水合（按阶段×服务）"`
	Admissions       []StageAdmissionView  `json:"admissions,omitempty" description:"阶段准入 Ticket 水合"`
	Remediations     []*ReleaseRemediation `json:"remediations,omitempty" description:"本单补救单（新→旧）"`
	// TracksStageKey 本次响应里带验证轨的阶段。其余阶段的 tracks 不下发，
	// 前端切焦点时才走只读历史接口按需取（见 ProjectTrackReads）。
	TracksStageKey string `json:"tracks_stage_key,omitempty" description:"本次下发验证轨的阶段"`
	// TracksFolded 该阶段的验证轨是否被折叠过（只留每个主体最新一条未作废运行）。
	// true ⇒ 库里有更多运行可供回看，前端才给「历次运行」入口。
	TracksFolded bool `json:"tracks_folded,omitempty" description:"验证轨是否已折叠为每主体最新一条"`
}

// StageTracksView 某阶段的验证轨读结果。
// Folded=true 表示库里有更多运行未下发（供前端给出「历次运行」入口 ✓）。
type StageTracksView struct {
	StageKey string              `json:"stage_key"`
	Tracks   []ReleaseStageTrack `json:"tracks"`
	// Phases 已废弃的 `phases[].tracks` 载体：切焦点时一并回填，避免老单的
	// `phaseOpenBlock` 判断因为「只补了 tracks」而失据 ✓（新单为空）。
	Phases []ReleasePhase `json:"phases,omitempty"`
	Folded bool           `json:"folded,omitempty"`
}

// StageAdmissionView 单阶段准入 Ticket 摘要（不落库）
type StageAdmissionView struct {
	StageKey  string                 `json:"stage_key"`
	TicketId  string                 `json:"ticket_id,omitempty"`
	Status    APPROVAL_TICKET_STATUS `json:"status,omitempty"`
	Provider  APPROVAL_PROVIDER      `json:"provider,omitempty"`
	CreateBy  string                 `json:"create_by,omitempty"`
	DecidedBy string                 `json:"decided_by,omitempty"`
	Remark    string                 `json:"remark,omitempty"`
}

// StageExecutionView 单阶段执行面摘要（不落库）
type StageExecutionView struct {
	StageKey              string `json:"stage_key"`
	ReleaseSessionId      string `json:"release_session_id,omitempty"`
	SessionStatus         string `json:"session_status,omitempty"`
	SessionVerified       bool   `json:"session_verified,omitempty"`
	ReleaseProgramId      string `json:"release_program_id,omitempty"`
	ProgramStatus         string `json:"program_status,omitempty"`
	ProgramSessionType    string `json:"program_session_type,omitempty"`
	DyeMode               string `json:"dye_mode,omitempty"`
	DyeRule               string `json:"dye_rule,omitempty"`
	DyeCount              int    `json:"dye_count,omitempty"`
	AdmitKey              string `json:"admit_key,omitempty"`
	AdmitValueCount       int    `json:"admit_value_count,omitempty"`
	EntryGatewaySynced    bool   `json:"entry_gateway_synced,omitempty"`
	TrafficText           string `json:"traffic_text,omitempty"`
	PipelineTaskId        string `json:"pipeline_task_id,omitempty"`
	PipelineStatus        string `json:"pipeline_status,omitempty"`
	PromotePipelineTaskId string `json:"promote_pipeline_task_id,omitempty"`
}

// MemberExecutionView 某阶段某成员的发布进展（不落库）。
// 有会话 ≠ 已发完；status=completed 才算该服务在本环境发完。
type MemberExecutionView struct {
	StageKey           string   `json:"stage_key"`
	ServiceId          string   `json:"service_id"`
	ReleasePhase       string   `json:"release_phase,omitempty"`
	SessionId          string   `json:"session_id,omitempty"`
	SessionType        string   `json:"session_type,omitempty"`
	FormalSessionType  string   `json:"formal_session_type,omitempty"`
	SessionStatus      string   `json:"session_status,omitempty"`
	SessionVerified    bool     `json:"session_verified,omitempty"`
	PhaseHint          string   `json:"phase_hint,omitempty"`
	FinishedPhases     []string `json:"finished_phases,omitempty"`
	WhitelistApplied   bool     `json:"whitelist_applied,omitempty"`
	PhaseDeployCount   int      `json:"phase_deploy_count,omitempty"`
	CanaryWeight       int      `json:"canary_weight,omitempty"`
	ActiveSlotRole     string   `json:"active_slot_role,omitempty"`
	ProgramId          string   `json:"program_id,omitempty"`
	ProgramStatus      string   `json:"program_status,omitempty"`
	ProgramSessionType string   `json:"program_session_type,omitempty"`
	RemediationStatus  string   `json:"remediation_status,omitempty"`
	RollbackDeployId   string   `json:"rollback_deploy_id,omitempty"`
	// ServingUnits 本环境正式槽部署单元与是否接流（读时水合，对账用）
	ServingUnits []ServingUnitView `json:"serving_units,omitempty"`
	// PhaseDeploys 绑定制品在本环境 required_phases 各槽是否已落地（读时水合）
	PhaseDeploys []PhaseDeployView `json:"phase_deploys,omitempty"`
}

// PhaseDeployView 某一会话阶段槽上，本单制品有没有部署。
type PhaseDeployView struct {
	Phase          string `json:"phase"`
	Aligned        bool   `json:"aligned"`
	Unknown        bool   `json:"unknown,omitempty"`
	MissingSlot    bool   `json:"missing_slot,omitempty"`
	LiveArtifactId string `json:"live_artifact_id,omitempty"`
}

// ServingUnitView 成员行「部署单元 / 接流」摘要。
type ServingUnitView struct {
	DeployUnitId  string `json:"deploy_unit_id"`
	Name          string `json:"name,omitempty"`
	SlotRole      string `json:"slot_role,omitempty"`
	IsActive      bool   `json:"is_active"`
	ReadyReplicas int    `json:"ready_replicas,omitempty"`
	WeightPercent int    `json:"weight_percent,omitempty"`
}

// SessionExecSnap Describe 会话后抽出的成员行字段。
type SessionExecSnap struct {
	Type             string
	FormalType       string
	Status           string
	Verified         bool
	PhaseHint        string
	FinishedPhases   []string
	WhitelistApplied bool
	DeployCount      int
	CanaryWeight     int
	ActiveSlotRole   string
	ProgramId        string
	// CurrentPhase 会话当前阶段。新模型没有环境内 phases 时，成员行用它。
	CurrentPhase string
}

// ProgramExecSnap Describe Program 后抽出的阶段摘要。
type ProgramExecSnap struct {
	Status             string
	SessionType        string
	DyeMode            string
	DyeRule            string
	DyeCount           int
	AdmitKey           string
	AdmitValueCount    int
	EntryGatewaySynced bool
}

// BuildMemberExecutions 按阶段×发版成员生成发布进展；sessions/programs 缺省则只带 session_id。
func BuildMemberExecutions(
	rel *ApplicationRelease,
	sessions map[string]SessionExecSnap,
	programs map[string]ProgramExecSnap,
) []MemberExecutionView {
	if rel == nil {
		return nil
	}
	out := make([]MemberExecutionView, 0, len(rel.Stages)*len(rel.Members))
	for _, st := range rel.Stages {
		if len(st.Phases) > 0 {
			for _, ph := range st.Phases {
				programID := ""
				if ph.ExecutionRef != nil {
					programID = strings.TrimSpace(ph.ExecutionRef.ReleaseProgramId)
				}
				for _, member := range ph.Members {
					svc := strings.TrimSpace(member.ServiceId)
					if svc == "" {
						continue
					}
					view := MemberExecutionView{
						StageKey:     st.StageKey,
						ServiceId:    svc,
						ReleasePhase: ph.Phase,
						SessionId:    strings.TrimSpace(member.SessionId),
						ProgramId:    programID,
					}
					fillMemberExecution(&view, sessions, programs)
					out = append(out, view)
				}
			}
			continue
		}
		bindBySvc := map[string]ServiceBinding{}
		for _, b := range st.Bindings {
			bindBySvc[strings.TrimSpace(b.ServiceId)] = b
		}
		for _, m := range rel.Members {
			svc := strings.TrimSpace(m.ServiceId)
			if svc == "" {
				continue
			}
			view := MemberExecutionView{StageKey: st.StageKey, ServiceId: svc}
			if b, ok := bindBySvc[svc]; ok {
				view.SessionId = strings.TrimSpace(b.SessionId)
			}
			fillMemberExecution(&view, sessions, programs)
			out = append(out, view)
		}
	}
	return OverlayMemberRemediations(out, nil)
}

func fillMemberExecution(view *MemberExecutionView, sessions map[string]SessionExecSnap, programs map[string]ProgramExecSnap) {
	if view == nil {
		return
	}
	if view.SessionId != "" {
		if snap, ok := sessions[view.SessionId]; ok {
			view.SessionType = snap.Type
			view.FormalSessionType = snap.FormalType
			view.SessionStatus = snap.Status
			view.SessionVerified = snap.Verified
			view.PhaseHint = snap.PhaseHint
			view.FinishedPhases = append([]string(nil), snap.FinishedPhases...)
			view.WhitelistApplied = snap.WhitelistApplied
			view.PhaseDeployCount = snap.DeployCount
			view.CanaryWeight = snap.CanaryWeight
			view.ActiveSlotRole = snap.ActiveSlotRole
			if view.ReleasePhase == "" {
				view.ReleasePhase = strings.TrimSpace(snap.CurrentPhase)
			}
			if id := strings.TrimSpace(snap.ProgramId); id != "" {
				view.ProgramId = id
			}
		}
	}
	if view.ProgramId != "" {
		if prog, ok := programs[view.ProgramId]; ok {
			view.ProgramStatus = prog.Status
			view.ProgramSessionType = prog.SessionType
		}
	}
}

// OverlayMemberRemediations 用各阶段最新**活跃**补救单覆盖成员行（已回滚 ≠ 正向已办结）。
// 仅 rem.status ∈ {pending, in_progress} 时盖脸；办结/中止/失败终态只留审计，不算当前发布脸。
// 补救是阶段级动作，预发/灰度/正式行都要盖，不能只盖 formal。
func OverlayMemberRemediations(views []MemberExecutionView, rems []*ReleaseRemediation) []MemberExecutionView {
	if len(views) == 0 || len(rems) == 0 {
		return views
	}
	latest := PickLatestRemediationPerStage(rems)
	bySvc := map[string]map[string]RemediationMember{}
	for stageKey, rem := range latest {
		if rem == nil || !remediationOverlaysMemberFace(rem.Status) {
			continue
		}
		m := map[string]RemediationMember{}
		for _, mem := range rem.Members {
			svc := strings.TrimSpace(mem.ServiceId)
			if svc == "" {
				continue
			}
			m[svc] = mem
		}
		bySvc[stageKey] = m
	}
	for i := range views {
		stageMap, ok := bySvc[views[i].StageKey]
		if !ok {
			continue
		}
		mem, ok := stageMap[views[i].ServiceId]
		if !ok {
			continue
		}
		views[i].RemediationStatus = string(mem.Status)
		views[i].RollbackDeployId = MergeRollbackDeployID(
			rems, views[i].StageKey, views[i].ServiceId, mem.ServiceDeployId,
		)
		if sid := strings.TrimSpace(mem.SessionId); sid != "" {
			views[i].SessionId = sid
		}
		switch mem.Status {
		case MEMBER_REMEDIATION_DONE, MEMBER_REMEDIATION_VERIFIED:
			views[i].PhaseHint = "已按基线回滚"
		case MEMBER_REMEDIATION_ROLLING:
			views[i].PhaseHint = "正在按基线回滚"
		case MEMBER_REMEDIATION_FAILED:
			views[i].PhaseHint = "基线回滚失败"
		case MEMBER_REMEDIATION_PENDING:
			views[i].PhaseHint = "待按基线回滚"
		case MEMBER_REMEDIATION_SKIPPED:
			views[i].PhaseHint = "已与基线一致，已跳过"
		}
	}
	return views
}

func remediationOverlaysMemberFace(st REMEDIATION_STATUS) bool {
	return st == REMEDIATION_STATUS_PENDING || st == REMEDIATION_STATUS_IN_PROGRESS
}

// RemediationsEligibleForMemberOverlay 仅阶段仍处于 rolling_back 且补救活跃时盖成员脸。
// 打回后阶段已 ready 但补救单未终止时，不得继续粘「已回滚」。
func RemediationsEligibleForMemberOverlay(rel *ApplicationRelease, rems []*ReleaseRemediation) []*ReleaseRemediation {
	if rel == nil || len(rems) == 0 {
		return nil
	}
	rolling := map[string]struct{}{}
	for _, st := range rel.Stages {
		if st.Status == STAGE_STATUS_ROLLING_BACK {
			rolling[strings.TrimSpace(st.StageKey)] = struct{}{}
		}
	}
	if len(rolling) == 0 {
		return nil
	}
	out := make([]*ReleaseRemediation, 0, len(rems))
	for _, rem := range rems {
		if rem == nil || !remediationOverlaysMemberFace(rem.Status) {
			continue
		}
		if _, ok := rolling[strings.TrimSpace(rem.StageKey)]; !ok {
			continue
		}
		out = append(out, rem)
	}
	return out
}
