package releaseprogram

// LinkTemplateMember 链路模板成员槽位（创建页实例化时再选 service_id / lane_id）。
type LinkTemplateMember struct {
	Order     int    `json:"order,omitempty" description:"order"`
	Phase     string `json:"phase,omitempty" description:"phase"`
	RoleLabel string `json:"role_label,omitempty" description:"role label"`
}

// LinkTemplate 全链路发布链路模板（租户模板库，创建页一键填充 order/phase）。
type LinkTemplate struct {
	ID                 string               `json:"id" description:"资源 Id"`
	Name               string               `json:"name" description:"名称"`
	Description        string               `json:"description,omitempty" description:"描述"`
	DefaultSessionType string               `json:"default_session_type,omitempty" description:"默认会话类型"`
	Members            []LinkTemplateMember `json:"members" description:"成员列表"`
	EntryPhase         string               `json:"entry_phase,omitempty" description:"入口阶段"`
}
