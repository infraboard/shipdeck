package impl

import (
	"fmt"
	"strings"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/pkg/reqcache"
)

// 下面是「读请求级缓存键」的纯函数 ✓：键必须覆盖请求里**所有会影响结果的过滤字段**，
// 否则会把不同查询当成同一个键、返回错误结果 ✗。改动过滤条件时同步改这里 + 用例 ✓。
//
// 用途：发版单详情一次请求会把同一个 (namespace, service, environment, lane, slot) 的
// 部署单元列表反复查（实测 lane 维度 130 次 / 去重后仅个位数 ✗）。

// queryDeployUnitCacheKey 由过滤条件 + 分页拼装缓存键（见 QueryDeployUnit 的 Where 子句）。
func queryDeployUnitCacheKey(in *deployunit.QueryDeployUnitRequest) string {
	if in == nil {
		return ""
	}
	offset, pageSize := int64(0), uint64(0)
	if in.PageRequest != nil {
		offset = in.ComputeOffset()
		pageSize = in.PageSize
	}
	return reqcache.Join(
		"deployunit.Query",
		strings.TrimSpace(in.Namespace),
		strings.TrimSpace(in.Keywords),
		strings.TrimSpace(in.AppId),
		strings.TrimSpace(in.ServiceId),
		strings.TrimSpace(in.GatewayRef),
		strings.TrimSpace(in.EnvironmentId),
		string(in.Platform),
		string(in.Kind),
		string(in.Status),
		string(in.Phase),
		strings.TrimSpace(in.LaneId),
		string(in.CapacityClass),
		string(in.ReleaseShape),
		string(in.SlotRole),
		fmt.Sprintf("%t", in.Unhealthy),
		fmt.Sprintf("%d/%d", offset, pageSize),
	)
}

// describeDeployUnitCacheKey 按 (id, namespace) 拼装缓存键。
func describeDeployUnitCacheKey(in *deployunit.DescribeDeployUnitRequest) string {
	if in == nil {
		return ""
	}
	return reqcache.Join("deployunit.Describe",
		strings.TrimSpace(in.DeployUnitId), strings.TrimSpace(in.Namespace))
}

// laneUnitsCacheKey 按 (ns, svc, env, lane) 拼装泳道单元列表缓存键。
func laneUnitsCacheKey(spec *deployunit.CreateDeployUnitSpec) string {
	if spec == nil {
		return ""
	}
	return reqcache.Join("deployunit.Lane",
		strings.TrimSpace(spec.Namespace), strings.TrimSpace(spec.ServiceId),
		strings.TrimSpace(spec.EnvironmentId), strings.TrimSpace(spec.LaneId))
}

// serviceHealthCacheKey 按服务 id 拼装健康检查探针缓存键。
func serviceHealthCacheKey(serviceID string) string {
	return reqcache.Join("mflow.service.HealthCheck", strings.TrimSpace(serviceID))
}
