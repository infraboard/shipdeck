package apprelease

// ApplicationReleaseDetail 详情（含水合执行面 / 准入 Ticket）
type ApplicationReleaseDetail struct {
	*ApplicationRelease
	Executions []StageExecutionView  `json:"executions,omitempty" description:"阶段执行面水合"`
	Admissions []StageAdmissionView  `json:"admissions,omitempty" description:"阶段准入 Ticket 水合"`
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
	StageKey             string `json:"stage_key"`
	ReleaseSessionId     string `json:"release_session_id,omitempty"`
	SessionStatus        string `json:"session_status,omitempty"`
	SessionVerified      bool   `json:"session_verified,omitempty"`
	ReleaseProgramId     string `json:"release_program_id,omitempty"`
	ProgramStatus        string `json:"program_status,omitempty"`
	PipelineTaskId       string `json:"pipeline_task_id,omitempty"`
	PipelineStatus       string `json:"pipeline_status,omitempty"`
	PromotePipelineTaskId string `json:"promote_pipeline_task_id,omitempty"`
}
