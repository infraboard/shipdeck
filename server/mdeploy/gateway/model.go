package gateway

import (
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/facility"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
)

// Gateway 网关管理视图。身份仍是 Facility，{id}=facility_id。
type Gateway struct {
	FacilityId         string         `json:"facility_id" description:"设施 Id"`
	EnvironmentId      string         `json:"environment_id" description:"环境 Id"`
	Namespace          string         `json:"namespace,omitempty" description:"所属空间 code"`
	Name               string         `json:"name" description:"名称"`
	Engine             string         `json:"engine" description:"引擎"`
	ShareMode          string         `json:"share_mode" description:"共享模式"`
	Address            string         `json:"address" description:"地址"`
	Host               string         `json:"host,omitempty" description:"主机"`
	Port               int            `json:"port,omitempty" description:"端口"`
	Protocol           string         `json:"protocol,omitempty" description:"协议"`
	ConsoleURL         string         `json:"console_url,omitempty" description:"控制台 URL"`
	DataplaneURL       string         `json:"dataplane_url,omitempty" description:"数据面 URL"`
	MetricsURL         string         `json:"metrics_url,omitempty" description:"指标 URL"`
	AuthType           string         `json:"auth_type,omitempty" description:"认证类型"`
	CredentialSecretId string         `json:"credential_secret_id,omitempty" description:"凭证 Secret Id"`
	Status             string         `json:"status" description:"状态"`
	Enabled            bool           `json:"enabled" description:"是否启用"`
	Version            string         `json:"version,omitempty" description:"版本"`
	Note               string         `json:"note,omitempty" description:"备注"`
	HealthcheckURL     string         `json:"healthcheck_url,omitempty" description:"健康检查 URL"`
	LastProbeOK        *bool          `json:"last_probe_ok,omitempty" description:"最近一次探测是否连通（来自 Facility labels）"`
	LastProbeAt        string         `json:"last_probe_at,omitempty" description:"最近一次探测时间 RFC3339"`
	CreateAt           string         `json:"create_at,omitempty" description:"创建时间"`
	UpdateAt           string         `json:"update_at,omitempty" description:"更新时间"`
	Probe              *GatewayProbe  `json:"probe,omitempty" description:"连通性探测结果"`
	Summary            GatewaySummary `json:"summary" description:"摘要"`
}

type GatewaySummary struct {
	RouteCount     int `json:"route_count" description:"路由数"`
	UpstreamCount  int `json:"upstream_count" description:"上游数"`
	ManagedRoutes  int `json:"managed_routes" description:"纳管路由数"`
	BoundLaneCount int `json:"bound_lane_count" description:"绑定泳道数"`
	BoundAppCount  int `json:"bound_app_count" description:"绑定应用数"`
	BoundUnitCount int `json:"bound_unit_count" description:"绑定部署单元数"`
}

type GatewayProbe struct {
	Connected bool   `json:"connected" description:"是否连通"`
	Message   string `json:"message,omitempty" description:"说明信息"`
	Version   string `json:"version,omitempty" description:"版本"`
	ProbedAt  string `json:"probed_at,omitempty" description:"探测时间 RFC3339"`
	Written   bool   `json:"written,omitempty" description:"是否已回写 Facility.version/labels"`
}

type GatewayRoute struct {
	Id         string            `json:"id" description:"资源 Id"`
	Name       string            `json:"name,omitempty" description:"名称"`
	URI        string            `json:"uri" description:"URI"`
	Hosts      []string          `json:"hosts" description:"Host 列表"`
	UpstreamId string            `json:"upstream_id,omitempty" description:"上游 Id"`
	Priority   int               `json:"priority" description:"优先级"`
	Status     int               `json:"status,omitempty" description:"状态"`
	Labels     map[string]string `json:"labels,omitempty" description:"标签"`
	Managed    bool              `json:"managed" description:"是否纳管"`
	LaneId     string            `json:"lane_id,omitempty" description:"泳道 Id"`
	ServiceId  string            `json:"service_id,omitempty" description:"服务 Id"`
	Orphan     bool              `json:"orphan" description:"是否孤儿资源"`
	// DnsStatus 来自 cmdb/domain.CheckGatewayHosts；无 hosts 或对账失败时可空。
	DnsStatus *RouteDnsStatus `json:"dns_status,omitempty" description:"DNS 对账摘要（最差 Host）"`
}

// RouteDnsStatus 路由级 DNS 摘要（不嵌入整表 RR）。
type RouteDnsStatus struct {
	Status  string   `json:"status" description:"ok|missing|drift|no_zone|unknown|mixed"`
	Message string   `json:"message,omitempty" description:"说明"`
	Hosts   []string `json:"hosts,omitempty" description:"有问题的 Host"`
}

type GatewayUpstream struct {
	Id     string            `json:"id" description:"资源 Id"`
	Name   string            `json:"name,omitempty" description:"名称"`
	Type   string            `json:"type,omitempty" description:"类型"`
	Scheme string            `json:"scheme,omitempty" description:"协议方案"`
	Nodes  map[string]int    `json:"nodes,omitempty" description:"节点与权重"`
	Labels map[string]string `json:"labels,omitempty" description:"标签"`
}

type GatewayBinding struct {
	DeployUnitId       string `json:"deploy_unit_id" description:"部署单元 Id"`
	Name               string `json:"name" description:"名称"`
	AppId              string `json:"app_id,omitempty" description:"应用 Id"`
	ServiceId          string `json:"service_id,omitempty" description:"服务 Id"`
	LaneId             string `json:"lane_id,omitempty" description:"泳道 Id"`
	SlotRole           string `json:"slot_role,omitempty" description:"槽位角色"`
	Explicit           bool   `json:"explicit" description:"是否显式绑定"`
	GatewayFacilityRef string `json:"gateway_facility_ref,omitempty" description:"网关设施引用"`
	IsActive           bool   `json:"is_active" description:"是否激活"`
}

// GatewayUsage 网关**引用态势** —— 「退役 / 删除前先查引用」的唯一入口 ✓
//（`APISIX_K8S_MIGRATION.md` §5.1 ✓，文档此前写的 `GET /facility/{id}/usage` **并不存在** ✗ 属文档漂移 ✓）。
//
// 为什么必须先查 ✗：删掉一个还被引用的网关 ⇒ 单元的 `gateway_facility_ref` 指向不存在的设施 ✗
// ⇒ 会话走到 `ensureServing` 一律 400 ✗，而**集群侧无法自动恢复** ✗（只能逐个改记录 ✓）。
type GatewayUsage struct {
	GatewayId     string `json:"gateway_id" description:"网关设施 Id"`
	EnvironmentId string `json:"environment_id" description:"环境 Id"`
	Name          string `json:"name" description:"名称"`
	ShareMode     string `json:"share_mode" description:"共享模式"`
	// ExplicitCount 显式引用：单元自己钉了本设施 ✓
	ExplicitCount int `json:"explicit_count" description:"显式引用数（单元自己钉了 gateway_facility_ref）"`
	// ImplicitCount 隐式依赖：单元没钉，但环境内唯一 shared 网关就是本设施 ✓（删了照样被牵连 ✓）
	ImplicitCount int `json:"implicit_count" description:"隐式依赖数（未钉引用，但落到了本设施）"`
	TotalCount    int `json:"total_count" description:"引用总数"`
	// Deletable 引用数为 0 才可安全删除（与 `DeleteGateway` 的拦截**同源** ✓）。
	Deletable    bool             `json:"deletable" description:"是否可安全删除（引用数为 0）"`
	BlockMessage string           `json:"block_message,omitempty" description:"不可删除的原因（人话；为空即可删）"`
	Units        []GatewayBinding `json:"units" description:"引用明细（哪个单元、显式还是隐式）"`
}

// DataPlaneReconcileRequest 数据面对账请求（`POST /gateway/{id}/reconcile` ✓）。
type DataPlaneReconcileRequest struct {
	FacilityId string `json:"facility_id" description:"网关设施 Id（路径参数，服务端回填）"`
	// LaneId 非空时只对账这一条泳道 ✓（修完一条先看结果，再放开全部 ✓）。
	LaneId    string `json:"lane_id" description:"只对账指定泳道；留空=该网关下全部泳道"`
	Namespace string `json:"-" description:"工作空间（服务端回填）"`
	Operator  string `json:"-" description:"操作人（服务端回填）"`
}

func (r *DataPlaneReconcileRequest) Normalize() {
	if r == nil {
		return
	}
	r.FacilityId = strings.TrimSpace(r.FacilityId)
	r.LaneId = strings.TrimSpace(r.LaneId)
	r.Namespace = strings.TrimSpace(r.Namespace)
}

// ReconcileLaneRef 对账所需的最小单元视图（避免 gateway 包依赖 deploy_unit 全量模型 ✓，
// 与 `LiveUnitRef` 同法 ✓ —— 纯函数好测 ✓）。
type ReconcileLaneRef struct {
	ServiceId string
	LaneId    string
	// Serving / PreRelease 由调用方按 slot_role 判定后传入（本包不认识 deploy_unit 的枚举 ✓）。
	Serving    bool
	PreRelease bool
}

// ReconcileLane 一条待对账泳道（同一 service + lane 的单元归并 ✓）。
type ReconcileLane struct {
	ServiceId        string `json:"service_id" description:"服务 Id"`
	LaneId           string `json:"lane_id" description:"泳道 Id（可能为空：单槽正式单元）"`
	EnsureServing    bool   `json:"ensure_serving" description:"是否需要按账本重渲染正式数据面"`
	EnsurePreRelease bool   `json:"ensure_pre_release" description:"是否需要按账本重渲染预发数据面"`
	// PreUnitCount 本泳道预发单元数。>1 时**不自动收敛**（见 SkipReason ✓）。
	PreUnitCount int `json:"pre_unit_count,omitempty" description:"本泳道预发单元数"`
	// SkipReason 非空表示该泳道被**安全跳过**（人话原因 ✓）。
	SkipReason string `json:"skip_reason,omitempty" description:"跳过原因（为空表示会执行）"`
}

// PreLaneAmbiguous 预发路由 id 只有一条（= lane_id ✓），但全链路预发泳道可能有**多个**服务的
// 预发单元共用同一个 lane_id ✓ ⇒ "这条预发路由该指向哪个服务"在**平台写路径里本身就不确定** ✗
//（`ensurePreReleaseBackendOnRead` 逐单元读 ⇒ 谁后读谁赢 ✗）。
// 这种情况**不能**由对账器"猜一个" ✗（会悄悄把预发入口从 A 服务切到 B 服务 ✗）⇒ 留给人工确认 ✓。
func PreLaneAmbiguous(preUnitCount int) bool { return preUnitCount > 1 }

// PlanReconcileLanes 由单元视图归并出对账计划（纯函数 ✓，可测 ✓）。
//
// 规则：
//   - 同 (service_id, lane_id) 归为一条泳道 ✓；
//   - 泳道里**有 serving 槽** ⇒ 重渲染正式数据面 ✓；**有 pre_release 槽** ⇒ 重渲染预发数据面 ✓；
//   - 两者都没有（只有 gray 的临时泳道）⇒ **跳过** ✓ —— 临时槽由会话生命周期管 ✓，
//     在这里重渲染会拿不到 serving 槽而报错 ✗；
//   - **同一 lane_id 上预发单元 >1**（全链路预发泳道多服务共用 lane_id ✓）⇒ 预发不自动收敛 ✓，
//     但该泳道仍**出现在结果里**并带 `SkipReason` ✓（不能静默消失 ✗）；
//   - 顺序按首次出现 ✓（结果可复现，便于对比两次对账 ✓）。
//
// ⚠️ 歧义按 **lane_id 单独**统计 ✓（不是 service+lane ✗）—— 预发路由 id 就是 lane_id ✓。
func PlanReconcileLanes(refs []ReconcileLaneRef, laneFilter string) []ReconcileLane {
	laneFilter = strings.TrimSpace(laneFilter)
	preByLane := map[string]int{}
	for _, r := range refs {
		if !r.PreRelease {
			continue
		}
		laneID := strings.TrimSpace(r.LaneId)
		if laneFilter != "" && laneID != laneFilter {
			continue
		}
		preByLane[laneID]++
	}

	out := make([]ReconcileLane, 0, len(refs))
	index := map[string]int{}
	for _, r := range refs {
		laneID := strings.TrimSpace(r.LaneId)
		if laneFilter != "" && laneID != laneFilter {
			continue
		}
		key := strings.TrimSpace(r.ServiceId) + "\x00" + laneID
		pos, ok := index[key]
		if !ok {
			out = append(out, ReconcileLane{ServiceId: strings.TrimSpace(r.ServiceId), LaneId: laneID})
			pos = len(out) - 1
			index[key] = pos
		}
		if r.Serving {
			out[pos].EnsureServing = true
		}
		if r.PreRelease {
			out[pos].EnsurePreRelease = true
		}
	}

	kept := out[:0]
	for _, l := range out {
		if l.EnsurePreRelease {
			preCount := preByLane[l.LaneId]
			l.PreUnitCount = preCount
			if PreLaneAmbiguous(preCount) {
				l.EnsurePreRelease = false
				l.SkipReason = fmt.Sprintf(
					"该预发泳道有 %d 个预发单元（多个服务共用同一 lane_id）⇒ 单条预发路由指哪个服务在平台写路径里不确定，不自动收敛，请人工确认",
					preCount)
			}
		}
		if l.EnsureServing || l.EnsurePreRelease || l.SkipReason != "" {
			kept = append(kept, l)
		}
	}
	return kept
}

// DataPlaneReconcileItem 单条泳道的对账结果。
type DataPlaneReconcileItem struct {
	ServiceId string `json:"service_id" description:"服务 Id"`
	LaneId    string `json:"lane_id" description:"泳道 Id"`
	RouteId   string `json:"route_id,omitempty" description:"解析出的入口路由 Id"`
	// Action 取值：ensure_serving | ensure_pre_release。
	Action  string `json:"action" description:"对账动作"`
	OK      bool   `json:"ok" description:"该动作是否成功"`
	Message string `json:"message,omitempty" description:"失败或跳过原因（人话）"`
}

// DataPlaneReconcileResult 对账汇总。
type DataPlaneReconcileResult struct {
	GatewayId     string                   `json:"gateway_id" description:"网关设施 Id"`
	EnvironmentId string                   `json:"environment_id" description:"环境 Id"`
	LaneFilter    string                   `json:"lane_filter,omitempty" description:"本次限定的泳道"`
	Total         int                      `json:"total" description:"条目数"`
	Succeeded     int                      `json:"succeeded" description:"成功数"`
	Failed        int                      `json:"failed" description:"失败数"`
	Skipped       int                      `json:"skipped" description:"安全跳过数（原因见 message）"`
	Items         []DataPlaneReconcileItem `json:"items" description:"明细"`
}

// OrphanResourceKind 清理对象类型。
const (
	OrphanKindRoute    = "route"
	OrphanKindUpstream = "upstream"
)

// PruneOrphansRequest 孤儿资源清理请求（`POST /gateway/{id}/prune` ✓）。
//
// **只删真孤儿** ✓：判据是"账本里左连不上**且**不在账本能推出的任何在用路由 id 里" ✓。
// 绝不按 `routes?orphan=true` 字段盲删 ✗ —— 那个字段曾把**线上正式入口**
//（`demo-shop-web-prod` / `demo-worker-prod`）误标成孤儿 ✗（真实代价，见 `APISIX_K8S_MIGRATION.md` §4.10③ ✓）。
type PruneOrphansRequest struct {
	FacilityId string `json:"facility_id" description:"网关设施 Id（路径参数，服务端回填）"`
	// LaneId 非空时只清理该泳道的孤儿（先小范围试 ✓）。
	LaneId    string `json:"lane_id" description:"只清理指定泳道的孤儿；留空=全网关"`
	Namespace string `json:"-" description:"工作空间（服务端回填）"`
	Operator  string `json:"-" description:"操作人（服务端回填）"`
	// DryRun **默认 true** ✓（安全默认：先看清单 ✓）；必须显式传 false 才真删 ✓。
	DryRun *bool `json:"dry_run,omitempty" description:"只出清单不删；缺省 true"`
}

func (r *PruneOrphansRequest) Normalize() {
	if r == nil {
		return
	}
	r.FacilityId = strings.TrimSpace(r.FacilityId)
	r.LaneId = strings.TrimSpace(r.LaneId)
	r.Namespace = strings.TrimSpace(r.Namespace)
}

// EffectiveDryRun 缺省 true（安全默认 ✓）。
func (r *PruneOrphansRequest) EffectiveDryRun() bool {
	if r == nil || r.DryRun == nil {
		return true
	}
	return *r.DryRun
}

// OrphanItem 单个清理对象。
type OrphanItem struct {
	Kind string `json:"kind" description:"route | upstream"`
	Id   string `json:"id" description:"资源 Id"`
	Name string `json:"name,omitempty" description:"资源名"`
	// Reason 为什么判为孤儿（人话 ✓，便于人工复核 ✓）
	Reason  string `json:"reason" description:"判为孤儿的依据"`
	Deleted bool   `json:"deleted" description:"本次是否已删除"`
	Message string `json:"message,omitempty" description:"失败原因（人话）"`
}

// PruneOrphansResult 清理汇总。
type PruneOrphansResult struct {
	GatewayId     string       `json:"gateway_id" description:"网关设施 Id"`
	EnvironmentId string       `json:"environment_id" description:"环境 Id"`
	DryRun        bool         `json:"dry_run" description:"是否为演练（true 时只出清单）"`
	Total         int          `json:"total" description:"识别到的孤儿数"`
	Deleted       int          `json:"deleted" description:"实际删除数"`
	Failed        int          `json:"failed" description:"删除失败数"`
	Items         []OrphanItem `json:"items" description:"明细"`
}

// GatewayMetrics 网关指标。
type GatewayMetrics struct {
	Available bool                   `json:"available" description:"是否可用"`
	Message   string                 `json:"message,omitempty" description:"不可用时的说明"`
	Source    string                 `json:"source,omitempty" description:"指标来源（prometheus / apisix_scrape）"` // prometheus | apisix_scrape
	Window    string                 `json:"window,omitempty" description:"统计时间窗口"`
	Summary   *GatewayMetricsSummary `json:"summary,omitempty" description:"网关级汇总指标"`
	Routes    []GatewayRouteMetrics  `json:"routes,omitempty" description:"按路由拆分的指标"`
}

type GatewayMetricsSummary struct {
	// IsRate=true 时 RequestRate / Error*Rate 为 req/s；否则 RequestTotal / Error*Total 为累计值。
	IsRate        bool    `json:"is_rate" description:"IsRate=true 时 RequestRate / Error*Rate 为 req/s；否则 RequestTotal / Error*Total 为累计值"`
	RequestRate   float64 `json:"request_rate,omitempty" description:"请求速率"`
	RequestTotal  float64 `json:"request_total,omitempty" description:"请求总数"`
	Error4xxRate  float64 `json:"error_4xx_rate,omitempty" description:"4xx 错误速率"`
	Error5xxRate  float64 `json:"error_5xx_rate,omitempty" description:"5xx 错误速率"`
	Error4xxTotal float64 `json:"error_4xx_total,omitempty" description:"4xx 错误总数"`
	Error5xxTotal float64 `json:"error_5xx_total,omitempty" description:"5xx 错误总数"`
	Error4xxRatio float64 `json:"error_4xx_ratio,omitempty" description:"4xx 错误占比"`
	Error5xxRatio float64 `json:"error_5xx_ratio,omitempty" description:"5xx 错误占比"`
}

type GatewayRouteMetrics struct {
	RouteId      string  `json:"route_id" description:"route Id"`
	LaneId       string  `json:"lane_id,omitempty" description:"泳道 Id"`
	Managed      bool    `json:"managed,omitempty" description:"是否纳管"`
	RequestRate  float64 `json:"request_rate,omitempty" description:"请求速率"`
	RequestTotal float64 `json:"request_total,omitempty" description:"请求总数"`
}

type CreateGatewayRequest struct {
	EnvironmentId      string `json:"environment_id" description:"环境 Id"`
	Namespace          string `json:"-" form:"-"`
	CreateBy           string `json:"-"`
	Name               string `json:"name" description:"名称"`
	Engine             string `json:"engine" description:"引擎"`
	ShareMode          string `json:"share_mode" description:"共享模式"`
	Protocol           string `json:"protocol" description:"protocol"`
	Host               string `json:"host" description:"host"`
	Port               int    `json:"port" description:"port"`
	Address            string `json:"address" description:"地址"`
	ConsoleURL         string `json:"console_url" description:"控制台 URL"`
	DataplaneURL       string `json:"dataplane_url" description:"数据面 URL"`
	MetricsURL         string `json:"metrics_url" description:"metrics URL"`
	AuthType           string `json:"auth_type" description:"认证类型"`
	CredentialSecretId string `json:"credential_secret_id" description:"凭证 Secret Id"`
	Status             string `json:"status" description:"状态"`
	Enabled            *bool  `json:"enabled" description:"是否启用"`
	Note               string `json:"note" description:"备注"`
	Version            string `json:"version" description:"版本"`
	HealthcheckURL     string `json:"healthcheck_url" description:"健康检查 URL"`
	// Labels 设施标签。系统组件安装用它记录「由哪个安装创建」（shipdeck.io/managed-by-install），
	// 从而在重新安装时区分「平台管理的设施」与「人工接管过的设施」。
	Labels map[string]string `json:"labels,omitempty" description:"标签"`
}

func (r *CreateGatewayRequest) Normalize() {
	if r == nil {
		return
	}
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Name = strings.TrimSpace(r.Name)
	r.Engine = strings.ToLower(strings.TrimSpace(r.Engine))
	if r.Engine == "" {
		r.Engine = EngineAPISIX
	}
	r.ShareMode = strings.ToLower(strings.TrimSpace(r.ShareMode))
	if r.ShareMode == "" {
		r.ShareMode = ShareShared
	}
	if r.ShareMode == ShareDedicated {
		r.ShareMode = ShareNamespace
	}
	r.Protocol = strings.ToLower(strings.TrimSpace(r.Protocol))
	if r.Protocol == "" {
		r.Protocol = string(facility.PROTOCOL_HTTP)
	}
	r.Host = strings.TrimSpace(r.Host)
	r.Address = strings.TrimSpace(r.Address)
	r.ConsoleURL = strings.TrimSpace(r.ConsoleURL)
	r.DataplaneURL = strings.TrimSpace(r.DataplaneURL)
	r.MetricsURL = strings.TrimSpace(r.MetricsURL)
	r.AuthType = strings.ToLower(strings.TrimSpace(r.AuthType))
	if r.AuthType == "" {
		r.AuthType = string(facility.AUTH_TOKEN)
	}
	r.CredentialSecretId = strings.TrimSpace(r.CredentialSecretId)
	r.Status = strings.ToLower(strings.TrimSpace(r.Status))
	r.Note = strings.TrimSpace(r.Note)
	r.Version = strings.TrimSpace(r.Version)
	r.HealthcheckURL = strings.TrimSpace(r.HealthcheckURL)
}

func (r *CreateGatewayRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Normalize()
	if r.EnvironmentId == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if r.Name == "" {
		return exception.NewBadRequest("name is required")
	}
	if r.Address == "" && r.Host == "" {
		return exception.NewBadRequest("address 或 host 必填（Admin API）")
	}
	if r.CredentialSecretId == "" {
		return exception.NewBadRequest("credential_secret_id is required")
	}
	if r.Engine != EngineAPISIX {
		return exception.NewBadRequest("第一期仅支持 engine=apisix")
	}
	if r.ShareMode != ShareShared && r.ShareMode != ShareNamespace {
		return exception.NewBadRequest("share_mode 无效，可选: shared/namespace")
	}
	if r.ShareMode == ShareNamespace && r.Namespace == "" {
		return exception.NewBadRequest("空间独占网关需要当前工作空间")
	}
	return nil
}

func (r *CreateGatewayRequest) ToFacility() *facility.CreateFacilityRequest {
	enabled := true
	if r.Enabled != nil {
		enabled = *r.Enabled
	}
	req := facility.NewCreateFacilityRequest()
	req.EnvironmentId = r.EnvironmentId
	req.Namespace = r.Namespace
	req.CreateBy = r.CreateBy
	req.Name = r.Name
	req.Kind = facility.KIND_GATEWAY
	req.Provider = r.Engine
	req.ShareMode = facility.SHARE_MODE(r.ShareMode)
	req.AllowedAppIds = nil
	req.Protocol = facility.PROTOCOL(r.Protocol)
	req.Host = r.Host
	req.Port = r.Port
	req.Address = r.Address
	req.ConsoleURL = r.ConsoleURL
	req.DataplaneURL = r.DataplaneURL
	req.MetricsURL = r.MetricsURL
	req.AuthType = facility.AUTH_TYPE(r.AuthType)
	req.CredentialSecretId = r.CredentialSecretId
	if r.Status != "" {
		req.Status = facility.STATUS(r.Status)
	}
	req.Enabled = enabled
	req.Note = r.Note
	req.Version = r.Version
	req.HealthcheckURL = r.HealthcheckURL
	if len(r.Labels) > 0 {
		req.Labels = r.Labels
	}
	req.Criticality = facility.CRITICALITY_HIGH
	return req
}

type UpdateGatewayRequest struct {
	FacilityId         string `json:"facility_id" description:"设施 Id"`
	Namespace          string `json:"-" form:"-"`
	UpdateBy           string `json:"-"`
	Name               string `json:"name" description:"名称"`
	Engine             string `json:"engine" description:"引擎"`
	ShareMode          string `json:"share_mode" description:"共享模式"`
	Protocol           string `json:"protocol" description:"protocol"`
	Host               string `json:"host" description:"host"`
	Port               int    `json:"port" description:"port"`
	Address            string `json:"address" description:"地址"`
	ConsoleURL         string `json:"console_url" description:"控制台 URL"`
	DataplaneURL       string `json:"dataplane_url" description:"数据面 URL"`
	MetricsURL         string `json:"metrics_url" description:"metrics URL"`
	AuthType           string `json:"auth_type" description:"认证类型"`
	CredentialSecretId string `json:"credential_secret_id" description:"凭证 Secret Id"`
	Status             string `json:"status" description:"状态"`
	Enabled            *bool  `json:"enabled" description:"是否启用"`
	Note               string `json:"note" description:"备注"`
	Version            string `json:"version" description:"版本"`
	HealthcheckURL     string `json:"healthcheck_url" description:"健康检查 URL"`
}

func (r *UpdateGatewayRequest) Normalize() {
	if r == nil {
		return
	}
	r.FacilityId = strings.TrimSpace(r.FacilityId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Name = strings.TrimSpace(r.Name)
	r.Engine = strings.ToLower(strings.TrimSpace(r.Engine))
	r.ShareMode = strings.ToLower(strings.TrimSpace(r.ShareMode))
	if r.ShareMode == ShareDedicated {
		r.ShareMode = ShareNamespace
	}
	r.Protocol = strings.ToLower(strings.TrimSpace(r.Protocol))
	r.Host = strings.TrimSpace(r.Host)
	r.Address = strings.TrimSpace(r.Address)
	r.ConsoleURL = strings.TrimSpace(r.ConsoleURL)
	r.DataplaneURL = strings.TrimSpace(r.DataplaneURL)
	r.MetricsURL = strings.TrimSpace(r.MetricsURL)
	r.AuthType = strings.ToLower(strings.TrimSpace(r.AuthType))
	r.CredentialSecretId = strings.TrimSpace(r.CredentialSecretId)
	r.Status = strings.ToLower(strings.TrimSpace(r.Status))
	r.Note = strings.TrimSpace(r.Note)
	r.Version = strings.TrimSpace(r.Version)
	r.HealthcheckURL = strings.TrimSpace(r.HealthcheckURL)
}

func (r *UpdateGatewayRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Normalize()
	if r.FacilityId == "" {
		return exception.NewBadRequest("facility_id is required")
	}
	if r.Engine != "" && r.Engine != EngineAPISIX {
		return exception.NewBadRequest("第一期仅支持 engine=apisix")
	}
	if r.ShareMode != "" && r.ShareMode != ShareShared && r.ShareMode != ShareNamespace {
		return exception.NewBadRequest("share_mode 无效，可选: shared/namespace")
	}
	return nil
}

type QueryGatewayRequest struct {
	*request.PageRequest
	EnvironmentId string `json:"environment_id" form:"environment_id" description:"环境 Id"`
	Namespace     string `json:"namespace" form:"namespace" description:"所属空间 code"`
	Keywords      string `json:"keywords" form:"keywords" description:"关键词"`
	ShareMode     string `json:"share_mode" form:"share_mode" description:"共享模式"`
	Status        string `json:"status" form:"status" description:"状态"`
	Enabled       *bool  `json:"enabled" form:"enabled" description:"是否启用"`
}

func NewQueryGatewayRequest() *QueryGatewayRequest {
	return &QueryGatewayRequest{PageRequest: request.NewDefaultPageRequest()}
}

func (r *QueryGatewayRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	return nil
}

type ProbeGatewayRequest struct {
	FacilityId         string `json:"facility_id" description:"设施 Id"`
	EnvironmentId      string `json:"environment_id" description:"环境 Id"`
	Address            string `json:"address" description:"地址"`
	CredentialSecretId string `json:"credential_secret_id" description:"凭证 Secret Id"`
	FacilityName       string `json:"facility_name" description:"facility name"`
	HealthcheckURL     string `json:"healthcheck_url" description:"健康检查 URL；缺省则 Ping Admin /routes"`
	Namespace          string `json:"namespace,omitempty" description:"工作空间（回写 Facility 时用）"`
	UpdateBy           string `json:"update_by,omitempty" description:"操作人（回写 Facility 时用）"`
}

func (r *ProbeGatewayRequest) Normalize() {
	if r == nil {
		return
	}
	r.FacilityId = strings.TrimSpace(r.FacilityId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Address = strings.TrimSpace(r.Address)
	r.CredentialSecretId = strings.TrimSpace(r.CredentialSecretId)
	r.FacilityName = strings.TrimSpace(r.FacilityName)
	r.HealthcheckURL = strings.TrimSpace(r.HealthcheckURL)
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
}

func (r *ProbeGatewayRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Normalize()
	if r.FacilityId == "" && (r.Address == "" || r.CredentialSecretId == "") {
		return exception.NewBadRequest("请提供 facility_id，或同时提供 address 与 credential_secret_id")
	}
	return nil
}

func FromFacility(f *facility.Facility) *Gateway {
	if f == nil {
		return nil
	}
	engine := strings.TrimSpace(f.Provider)
	if engine == "" {
		engine = EngineAPISIX
	}
	updateAt := ""
	if f.UpdateAt != nil {
		updateAt = f.UpdateAt.Format("2006-01-02T15:04:05Z07:00")
	}
	lastOK, lastAt := probeLabelsFrom(f.Labels)
	return &Gateway{
		FacilityId:         f.Id,
		EnvironmentId:      f.EnvironmentId,
		Namespace:          f.Namespace,
		Name:               f.Name,
		Engine:             engine,
		ShareMode:          string(f.EffectiveShareMode()),
		Address:            f.Address,
		Host:               f.Host,
		Port:               f.Port,
		Protocol:           string(f.Protocol),
		ConsoleURL:         f.ConsoleURL,
		DataplaneURL:       f.DataplaneURL,
		MetricsURL:         f.MetricsURL,
		AuthType:           string(f.AuthType),
		CredentialSecretId: f.CredentialSecretId,
		Status:             string(f.Status),
		Enabled:            f.Enabled,
		Version:            f.Version,
		Note:               f.Note,
		HealthcheckURL:     f.HealthcheckURL,
		LastProbeOK:        lastOK,
		LastProbeAt:        lastAt,
		CreateAt:           f.CreateAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdateAt:           updateAt,
	}
}

func probeLabelsFrom(labels map[string]string) (*bool, string) {
	if labels == nil {
		return nil, ""
	}
	at := strings.TrimSpace(labels[LabelLastProbeAt])
	raw := strings.TrimSpace(labels[LabelLastProbeOK])
	if raw == "" {
		return nil, at
	}
	ok := raw == "true" || raw == "1"
	return &ok, at
}
