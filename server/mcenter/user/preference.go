package user

import "strings"

// ExtraKeyLastNamespace 用户上次工作空间（空间编码）；登录发新 Token 时恢复。
const ExtraKeyLastNamespace = "last_namespace"

// LastNamespace 读取偏好空间；空表示未记忆。
func (u *User) LastNamespace() string {
	if u == nil {
		return ""
	}
	if u.Extras == nil {
		return ""
	}
	return strings.TrimSpace(u.Extras[ExtraKeyLastNamespace])
}

// SetLastNamespace 写入偏好空间（跟账号走，跨会话）。
func (u *User) SetLastNamespace(nsCode string) {
	if u == nil {
		return
	}
	if u.Extras == nil {
		u.Extras = map[string]string{}
	}
	nsCode = strings.TrimSpace(nsCode)
	if nsCode == "" {
		delete(u.Extras, ExtraKeyLastNamespace)
		return
	}
	u.Extras[ExtraKeyLastNamespace] = nsCode
}
