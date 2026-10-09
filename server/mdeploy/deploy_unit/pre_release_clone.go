package deployunit

import (
	"encoding/json"
	"strings"
)

// IsPreReleaseUnit 预发槽（独立验证集群），不能拿正式槽顶替。
func IsPreReleaseUnit(u *DeployUnit) bool {
	if u == nil {
		return false
	}
	return u.ReleaseShape == SHAPE_PRE_RELEASE || u.SlotRole == SLOT_PRE_RELEASE
}

const LabelEphemeralGray = "mdeploy.ephemeral_gray"

// IsGrayUnit 灰度验证槽（持久或会话临时）。
func IsGrayUnit(u *DeployUnit) bool {
	if u == nil {
		return false
	}
	return u.ReleaseShape == SHAPE_GRAY || u.SlotRole == SLOT_GRAY
}

func IsEphemeralGrayUnit(u *DeployUnit) bool {
	if !IsGrayUnit(u) || u.Labels == nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(u.Labels[LabelEphemeralGray]), "true")
}

// WaveDisplayRank 会话工作台卡片顺序：预发 → 灰度 → 正式。
func WaveDisplayRank(u *DeployUnit) int {
	if IsPreReleaseUnit(u) {
		return 0
	}
	if IsGrayUnit(u) {
		return 1
	}
	return 2
}

// PickServingUnit 挑一个正式槽当克隆源：优先正在接流的，跳过预发/灰度。
func PickServingUnit(units []*DeployUnit) *DeployUnit {
	var first *DeployUnit
	for _, u := range units {
		if u == nil || u.Status != UNIT_STATUS_ACTIVE {
			continue
		}
		if IsPreReleaseUnit(u) || IsGrayUnit(u) {
			continue
		}
		if u.TrafficBinding != nil && u.TrafficBinding.IsActive {
			return u
		}
		if first == nil {
			first = u
		}
	}
	return first
}

func FindPreReleaseUnit(units []*DeployUnit) *DeployUnit {
	for _, u := range units {
		if IsPreReleaseUnit(u) && u.Status == UNIT_STATUS_ACTIVE {
			return u
		}
	}
	return nil
}

func FindGrayUnit(units []*DeployUnit) *DeployUnit {
	for _, u := range units {
		if IsGrayUnit(u) && u.Status == UNIT_STATUS_ACTIVE && !IsEphemeralGrayUnit(u) {
			return u
		}
	}
	return nil
}

// ServingLaneID 正式接流泳道（PickServingUnit 所在泳道）。
//
// 会话可以在预发阶段建单（direct：钉部署单元、不带泳道），推进到灰度/正式后才按泳道执行；
// 这时必须回到正式接流泳道，否则 promote_weight / switch_traffic / 回滚会因为拿不到 lane_id 失败。
// 取不到正式槽时返回空，由调用方决定是报错还是先放行。
func ServingLaneID(units []*DeployUnit) string {
	if u := PickServingUnit(units); u != nil {
		return strings.TrimSpace(u.LaneId)
	}
	return ""
}

// PreReleaseNameFromServing 正式槽名去掉槽位后缀，再加 -pre。
func PreReleaseNameFromServing(name string) string {
	base := strings.TrimSpace(name)
	if base == "" {
		return "pre-release"
	}
	cut := []string{"-slot-a", "-slot-b", "-slot-c", "-blue", "-green", "-stable", "-canary"}
	lower := strings.ToLower(base)
	for _, s := range cut {
		if strings.HasSuffix(lower, s) {
			base = base[:len(base)-len(s)]
			break
		}
	}
	if strings.HasSuffix(strings.ToLower(base), "-pre") || strings.HasSuffix(strings.ToLower(base), "-pre-release") {
		return base
	}
	return base + "-pre"
}

// PreReleaseLaneFromServing 预发必须用独立验证泳道，不能和正式槽同 lane（档案字段会对不齐）。
// 单槽正式没有 lane_id，按预发名补一条独立泳道，避免校验「lane_id is required」。
func PreReleaseLaneFromServing(lane, fallbackName string) string {
	lane = strings.TrimSpace(lane)
	if lane == "" {
		base := PreReleaseNameFromServing(fallbackName)
		if base == "" || base == "pre-release" {
			return "pre-release-lane"
		}
		return base + "-lane"
	}
	lower := strings.ToLower(lane)
	switch {
	case strings.HasSuffix(lower, "-serving"):
		return lane[:len(lane)-len("-serving")] + "-validate"
	case strings.HasSuffix(lower, "-validate"), strings.HasSuffix(lower, "-pre"):
		return lane
	default:
		return lane + "-pre"
	}
}

// BuildPreReleaseSpec 按正式槽克隆预发槽：同集群/工作负载，独立名字、泳道、验证容量；独立 Host 入口，不接主流量。
// gatewayInCluster 决定预发 Service 暴露方式（网关在集群内 ⇒ ClusterIP + Service DNS ✓）。
func BuildPreReleaseSpec(serving *DeployUnit, gatewayInCluster bool) CreateDeployUnitSpec {
	if serving == nil {
		return CreateDeployUnitSpec{}
	}
	spec := cloneCreateSpec(serving.CreateDeployUnitSpec)
	spec.Name = PreReleaseNameFromServing(serving.Name)
	spec.LaneId = PreReleaseLaneFromServing(serving.LaneId, serving.Name)
	spec.CapacityClass = CAPACITY_VALIDATION
	spec.ReleaseShape = SHAPE_PRE_RELEASE
	spec.SlotRole = SLOT_PRE_RELEASE
	spec.IntendedSessionType = "direct"
	one := 1
	spec.WorkloadSpec.Replicas = &one
	if spec.WorkloadSpec.KindSpec == nil {
		spec.WorkloadSpec.KindSpec = map[string]any{}
	}
	spec.WorkloadSpec.KindSpec[KindSpecDeploymentName] = spec.Name
	patchKindSpecManifestReplicas(&spec.WorkloadSpec, 1)
	tb := DefaultTrafficBinding(CAPACITY_VALIDATION, SHAPE_PRE_RELEASE, SLOT_PRE_RELEASE)
	if serving.TrafficBinding != nil {
		tb.GatewayFacilityRef = serving.TrafficBinding.GatewayFacilityRef
	}
	tb.GatewayRef = ""
	tb.BackendRef = ""
	spec.TrafficBinding = &tb
	applyPreReleaseExposure(&spec, serving, gatewayInCluster)
	if spec.Labels == nil {
		spec.Labels = map[string]string{}
	}
	if id := strings.TrimSpace(serving.Id); id != "" {
		spec.Labels["shipdeck.pre_from"] = id
	}
	ApplyReleaseDefaults(&spec)
	return spec
}

func GrayNameFromServing(name string) string {
	base := PreReleaseNameFromServing(name)
	base = strings.TrimSuffix(base, "-pre-release")
	base = strings.TrimSuffix(base, "-pre")
	if base == "" || base == "pre-release" {
		return "gray"
	}
	if strings.HasSuffix(strings.ToLower(base), "-gray") {
		return base
	}
	return base + "-gray"
}

func GrayLaneFromServing(lane, fallbackName string) string {
	lane = strings.TrimSpace(lane)
	if lane == "" {
		base := GrayNameFromServing(fallbackName)
		if base == "" || base == "gray" {
			return "gray-lane"
		}
		return base + "-lane"
	}
	lower := strings.ToLower(lane)
	switch {
	case strings.HasSuffix(lower, "-serving"):
		return lane[:len(lane)-len("-serving")] + "-gray"
	case strings.HasSuffix(lower, "-gray"):
		return lane
	default:
		return lane + "-gray"
	}
}

// BuildGraySpec 按正式槽克隆持久灰度槽：独立名字和泳道，不接公网；会话只写白名单。
// gatewayInCluster 决定灰度 Service 暴露方式（网关在集群内 ⇒ ClusterIP + Service DNS ✓）。
func BuildGraySpec(serving *DeployUnit, gatewayInCluster bool) CreateDeployUnitSpec {
	if serving == nil {
		return CreateDeployUnitSpec{}
	}
	spec := cloneCreateSpec(serving.CreateDeployUnitSpec)
	spec.Name = GrayNameFromServing(serving.Name)
	spec.LaneId = GrayLaneFromServing(serving.LaneId, serving.Name)
	spec.CapacityClass = CAPACITY_VALIDATION
	spec.ReleaseShape = SHAPE_GRAY
	spec.SlotRole = SLOT_GRAY
	spec.IntendedSessionType = "gray"
	one := 1
	spec.WorkloadSpec.Replicas = &one
	if spec.WorkloadSpec.KindSpec == nil {
		spec.WorkloadSpec.KindSpec = map[string]any{}
	}
	spec.WorkloadSpec.KindSpec[KindSpecDeploymentName] = spec.Name
	patchKindSpecManifestReplicas(&spec.WorkloadSpec, 1)
	tb := DefaultTrafficBinding(CAPACITY_VALIDATION, SHAPE_GRAY, SLOT_GRAY)
	if serving.TrafficBinding != nil {
		tb.Provider = serving.TrafficBinding.Provider
		tb.GatewayFacilityRef = serving.TrafficBinding.GatewayFacilityRef
		tb.GatewayRef = serving.TrafficBinding.GatewayRef
		tb.BackendRef = serving.TrafficBinding.BackendRef
	}
	tb.IsActive = false
	if strings.TrimSpace(tb.BackendRef) == "" {
		tb.Provider = TRAFFIC_PROVIDER_MANUAL
	}
	spec.TrafficBinding = &tb
	// 暴露方式由**网关位置**决定 ✓（不再无条件继承 serving 的 node_port ✗）。
	spec.Exposure.Type = expectedExposureType(gatewayInCluster)
	spec.Exposure.ExternalURL = ""
	spec.Exposure.Hosts = nil
	if spec.Labels == nil {
		spec.Labels = map[string]string{}
	}
	delete(spec.Labels, LabelEphemeralGray)
	if id := strings.TrimSpace(serving.Id); id != "" {
		spec.Labels["shipdeck.gray_from"] = id
	}
	ApplyReleaseDefaults(&spec)
	return spec
}

func cloneCreateSpec(src CreateDeployUnitSpec) CreateDeployUnitSpec {
	raw, err := json.Marshal(src)
	if err != nil {
		return src
	}
	var out CreateDeployUnitSpec
	if err := json.Unmarshal(raw, &out); err != nil {
		return src
	}
	return out
}
