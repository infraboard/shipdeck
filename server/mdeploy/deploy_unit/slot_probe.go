package deployunit

import (
	"strconv"
	"strings"
)

// SlotProbeRequest 预发槽探活。不经正式网关。
type SlotProbeRequest struct {
	DeployUnitId string `json:"deploy_unit_id" description:"部署单元 Id"`
	Namespace    string `json:"namespace" description:"所属空间 code"`
}

// SlotProbePort 容器端口：暴露声明优先，没有则让 kube proxy 用 Pod 第一个端口。
func SlotProbePort(unit *DeployUnit) string {
	if unit == nil {
		return ""
	}
	if len(unit.Exposure.Ports) > 0 {
		p := unit.Exposure.Ports[0]
		if p.TargetPort > 0 {
			return strconv.Itoa(p.TargetPort)
		}
		if p.Port > 0 {
			return strconv.Itoa(p.Port)
		}
	}
	return ""
}

func SlotProbePath(acc *AccessView) string {
	if acc != nil {
		if p := strings.TrimSpace(acc.ProbePath); p != "" {
			return p
		}
	}
	return DefaultProbePath
}
