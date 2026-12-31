package impl

import (
	"fmt"
	"sort"
	"strings"

	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
	"github.com/infraboard/shipdeck/server/pkg/reqcache"
)

// 读请求级缓存键（纯函数 ✓，见 server/pkg/reqcache）：必须覆盖请求里**全部过滤字段**，
// 否则会把不同查询算成同一个键、返回错误结果 ✗。改过滤条件时同步改这里 + 用例 ✓。

// queryServiceDeployCacheKey 由过滤条件 + 分页拼装（见 QueryServiceDeploy 的 Where 子句）。
func queryServiceDeployCacheKey(in *servicedeploy.QueryServiceDeployRequest) string {
	if in == nil {
		return ""
	}
	offset, pageSize := int64(0), uint64(0)
	if in.PageRequest != nil {
		offset = in.ComputeOffset()
		pageSize = in.PageSize
	}
	return reqcache.Join(
		"servicedeploy.Query",
		strings.TrimSpace(in.Namespace),
		strings.TrimSpace(in.DeployUnitId),
		canonicalDeployUnitIDs(in.DeployUnitIds),
		strings.TrimSpace(in.ReleaseSessionId),
		string(in.Status),
		string(in.Strategy),
		strings.TrimSpace(in.CreateBy),
		strings.TrimSpace(in.Keywords),
		fmt.Sprintf("%d/%d", offset, pageSize),
	)
}

// describeServiceDeployCacheKey 按 (id, namespace, 是否同步流水线) 拼装。
// SyncPipeline 会带入流水线最新状态（并有写副作用 ✓）⇒ 必须进键，否则会串味 ✗。
func describeServiceDeployCacheKey(in *servicedeploy.DescribeServiceDeployRequest) string {
	if in == nil {
		return ""
	}
	return reqcache.Join("servicedeploy.Describe",
		strings.TrimSpace(in.ServiceDeployId), strings.TrimSpace(in.Namespace),
		fmt.Sprintf("%t", in.SyncPipeline))
}

// canonicalDeployUnitIDs 让同一组单元、不同顺序的批量查询命中同一个请求缓存键。
func canonicalDeployUnitIDs(ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	cleaned := make([]string, 0, len(ids))
	seen := map[string]struct{}{}
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		cleaned = append(cleaned, id)
	}
	sort.Strings(cleaned)
	return strings.Join(cleaned, ",")
}
