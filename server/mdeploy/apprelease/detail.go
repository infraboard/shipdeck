package apprelease

import "strings"

// ApplicationReleaseDetail 详情（含水合执行面 / 准入 Ticket）
type ApplicationReleaseDetail struct {
	*ApplicationRelease
	Executions       []StageExecutionView  `json:"executions,omitempty" description:"阶段执行面水合"`
	MemberExecutions []MemberExecutionView `json:"member_executions,omitempty" description:"成员执行面水合（按阶段×服务）"`
	Admissions       []StageAdmissionView  `json:"admissions,omitempty" description:"阶段准入 Ticket 水合"`
	Remediations     []*ReleaseRemediation `json:"remediations,omitempty" description:"本单补救单（新→旧）"`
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
}

// SessionExecSnap Describe 会话后抽出的成员行字段。
type SessionExecSnap struct {
	Type             string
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

// OverlayMemberRemediations 用各阶段最新补救单覆盖成员行（已回滚 ≠ 正向已办结）。
func OverlayMemberRemediations(views []MemberExecutionView, rems []*ReleaseRemediation) []MemberExecutionView {
	if len(views) == 0 || len(rems) == 0 {
		return views
	}
	latest := map[string]*ReleaseRemediation{}
	for _, rem := range rems {
		if rem == nil {
			continue
		}
		key := strings.TrimSpace(rem.StageKey)
		if key == "" {
			continue
		}
		if _, ok := latest[key]; !ok {
			latest[key] = rem
		}
	}
	bySvc := map[string]map[string]RemediationMember{}
	for stageKey, rem := range latest {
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
		if views[i].ReleasePhase != "" && views[i].ReleasePhase != string(RELEASE_PHASE_FORMAL) {
			continue
		}
		stageMap, ok := bySvc[views[i].StageKey]
		if !ok {
			continue
		}
		mem, ok := stageMap[views[i].ServiceId]
		if !ok {
			continue
		}
		views[i].RemediationStatus = string(mem.Status)
		views[i].RollbackDeployId = strings.TrimSpace(mem.ServiceDeployId)
		switch mem.Status {
		case MEMBER_REMEDIATION_DONE, MEMBER_REMEDIATION_VERIFIED:
			views[i].PhaseHint = "已按基线回滚"
		case MEMBER_REMEDIATION_ROLLING:
			views[i].PhaseHint = "正在按基线回滚"
		case MEMBER_REMEDIATION_FAILED:
			views[i].PhaseHint = "基线回滚失败"
		}
	}
	return views
}
