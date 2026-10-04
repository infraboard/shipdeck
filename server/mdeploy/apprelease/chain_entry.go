package apprelease

import "strings"

// ResolvePreEntryServiceID 预发入口：成员 role=entry；否则名单里第一个有 HTTP 入口的服务。
func ResolvePreEntryServiceID(members []ReleaseMember, hasHTTP map[string]bool) string {
	for _, m := range members {
		id := strings.TrimSpace(m.ServiceId)
		if id == "" {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(m.Role), "entry") {
			return id
		}
	}
	for _, m := range members {
		id := strings.TrimSpace(m.ServiceId)
		if id != "" && hasHTTP[id] {
			return id
		}
	}
	for _, m := range members {
		if id := strings.TrimSpace(m.ServiceId); id != "" {
			return id
		}
	}
	return ""
}

func FormatMissingPreMembers(names []string) string {
	if len(names) == 0 {
		return ""
	}
	return "应用级预发验证要等名单成员预发槽都是本场版本（还缺：" + strings.Join(names, "、") + "）"
}
