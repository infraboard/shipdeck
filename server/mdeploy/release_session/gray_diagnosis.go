package releasesession

// GrayLinkDiagnosis 灰度链路的诊断结论（领域视图）。
//
// 存在的原因（真实事故）：灰度链路断了以后，真实原因散落在
// `progress.phase_hint`、网关的 `last_sync_error`、APISIX 资源、Vault 路径四处，
// 而用户只看到「白名单还没生效。先保存规则…」一句 ✗ —— 连续三次追问
// "是不是没重启 / 你自己验证下"。这个视图把**判据与阻塞项**收成一处，供界面直接展示。
type GrayLinkDiagnosis struct {
	SessionId string `json:"session_id"`
	// Ready 与「确认验证」用的是**同一个判据**（避免界面与后端各说各话）。
	Ready bool `json:"ready"`
	// DataplaneEffective 数据面（插件/规则）是否已生效。
	DataplaneEffective bool `json:"dataplane_effective"`
	// PlatformApplied 平台侧是否已确认白名单生效 —— **必须与数据面分开显示**。
	PlatformApplied bool   `json:"platform_applied"`
	AdmitStatus     string `json:"admit_status,omitempty"`
	ReleaseTag      string `json:"release_tag,omitempty"`
	// Blockers 人类可读的阻塞项（空 = 链路可测）。
	Blockers []string `json:"blockers"`
	// SyncMessage 平台侧同步的最近错误（例如 vault 路径不存在、资源不属于 mdeploy）。
	SyncMessage string `json:"sync_message,omitempty"`
	SyncFailed  bool   `json:"sync_failed"`
	// Hints 排障提示（每条都指向"点哪里 / 查什么"）。
	Hints []string `json:"hints,omitempty"`
}
