package impl

import (
	"fmt"
	"strings"

	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"
	"github.com/infraboard/shipdeck/server/pkg/reqcache"
)

// 读请求级缓存键（纯函数 ✓，见 server/pkg/reqcache）：必须覆盖请求里**全部过滤字段**，
// 否则会把不同查询算成同一个键、返回错误结果 ✗。改过滤条件时同步改这里 + 用例 ✓。

// queryReleaseSessionCacheKey 由过滤条件 + 分页拼装（见 QueryReleaseSession 的 Where 子句）。
func queryReleaseSessionCacheKey(in *releasesession.QueryReleaseSessionRequest) string {
	if in == nil {
		return ""
	}
	offset, pageSize := int64(0), uint64(0)
	if in.PageRequest != nil {
		offset = in.ComputeOffset()
		pageSize = in.PageSize
	}
	return reqcache.Join(
		"releasesession.Query",
		strings.TrimSpace(in.Namespace),
		strings.TrimSpace(in.ServiceId),
		strings.TrimSpace(in.EnvironmentId),
		strings.TrimSpace(in.LaneId),
		strings.TrimSpace(in.DeployUnitId),
		strings.TrimSpace(in.PipelineTaskId),
		string(in.SessionType),
		string(in.Status),
		fmt.Sprintf("%t", in.ActiveOnly),
		strings.TrimSpace(in.Keywords),
		fmt.Sprintf("%d/%d", offset, pageSize),
	)
}

// describeReleaseSessionCacheKey 按 (id, namespace) 拼装。
func describeReleaseSessionCacheKey(in *releasesession.DescribeReleaseSessionRequest) string {
	if in == nil {
		return ""
	}
	return reqcache.Join("releasesession.Describe",
		strings.TrimSpace(in.ReleaseSessionId), strings.TrimSpace(in.Namespace))
}

// sessionReleaseForBaselineCacheKey 按 (发版单 id, namespace) 拼装，供 session 水合共享基线查询。
func sessionReleaseForBaselineCacheKey(id, namespace string) string {
	return reqcache.Join("releasesession.release_for_baseline", strings.TrimSpace(id), strings.TrimSpace(namespace))
}
