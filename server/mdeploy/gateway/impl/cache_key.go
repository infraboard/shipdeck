package impl

import (
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	"github.com/infraboard/shipdeck/server/pkg/reqcache"
)

// 读请求级缓存键（纯函数 ✓，见 server/pkg/reqcache）：必须覆盖请求里**全部过滤字段**，
// 否则会把不同查询算成同一个键、返回错误结果 ✗。改过滤条件时同步改这里 + 用例 ✓。

// queryGatewayCacheKey 由过滤条件 + 分页拼装（见 QueryGateway 的两个分支与 applyGatewayListFilters）。
func queryGatewayCacheKey(in *gateway.QueryGatewayRequest) string {
	if in == nil {
		return ""
	}
	offset, pageSize := int64(0), uint64(0)
	if in.PageRequest != nil {
		offset = in.ComputeOffset()
		pageSize = in.PageSize
	}
	enabled := ""
	if in.Enabled != nil {
		enabled = fmt.Sprintf("%t", *in.Enabled)
	}
	return reqcache.Join(
		"gateway.Query",
		strings.TrimSpace(in.Namespace),
		strings.TrimSpace(in.EnvironmentId),
		strings.TrimSpace(in.Keywords),
		strings.TrimSpace(in.ShareMode),
		strings.TrimSpace(in.Status),
		enabled,
		fmt.Sprintf("%d/%d", offset, pageSize),
	)
}

// describeAdmitCacheKey 按 (gateway_id, namespace) 拼装；两者都是 DescribeAdmit 的输入。
func describeAdmitCacheKey(gatewayID, namespace string) string {
	return reqcache.Join("gateway.DescribeAdmit", strings.TrimSpace(gatewayID), strings.TrimSpace(namespace))
}
