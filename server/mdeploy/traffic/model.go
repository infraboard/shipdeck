package traffic

import (
	"net/http"
	"strings"
	"time"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/traffic/dye"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

type TrafficOp struct {
	Id       string    `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	CreateAt time.Time `json:"create_at" gorm:"column:create_at" description:"创建时间"`

	Namespace        string                    `json:"namespace" gorm:"column:namespace;type:varchar(100);index" description:"所属空间 code"`
	ReleaseSessionId string                    `json:"release_session_id,omitempty" gorm:"column:release_session_id;type:varchar(64);index" description:"release session id（Id）"`
	ServiceId        string                    `json:"service_id" gorm:"column:service_id;type:varchar(64);index" description:"服务 Id"`
	EnvironmentId    string                    `json:"environment_id" gorm:"column:environment_id;type:varchar(64);index" description:"环境 Id"`
	LaneId           string                    `json:"lane_id" gorm:"column:lane_id;type:varchar(128);index" description:"泳道 Id"`
	Kind             OP_KIND                   `json:"kind" gorm:"column:kind;type:varchar(32);index" description:"类型/形态"`
	FromSlotRole     deployunit.SLOT_ROLE      `json:"from_slot_role,omitempty" gorm:"column:from_slot_role;type:varchar(32)" description:"from slot role"`
	ToSlotRole       deployunit.SLOT_ROLE      `json:"to_slot_role,omitempty" gorm:"column:to_slot_role;type:varchar(32)" description:"to slot role"`
	WeightPercent    int                       `json:"weight_percent" gorm:"column:weight_percent" description:"weight percent"`
	Policy           *deployunit.TrafficPolicy `json:"policy,omitempty" gorm:"column:policy;serializer:json;type:json" description:"策略"`
	ReleaseTag       string                    `json:"release_tag,omitempty" gorm:"column:release_tag;type:varchar(128)" description:"release tag"`
	Message          string                    `json:"message,omitempty" gorm:"column:message;type:varchar(512)" description:"说明信息"`
	Executed         bool                      `json:"executed,omitempty" gorm:"column:executed" description:"executed"`
	CreateBy         string                    `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`
}

func (t *TrafficOp) TableName() string { return "mdeploy_traffic_ops" }
func (t *TrafficOp) String() string    { return pretty.ToJSON(t) }

type SwitchTrafficRequest struct {
	Namespace        string               `json:"namespace" description:"所属空间 code"`
	ServiceId        string               `json:"service_id" validate:"required" description:"服务 Id"`
	EnvironmentId    string               `json:"environment_id" validate:"required" description:"环境 Id"`
	LaneId           string               `json:"lane_id" validate:"required" description:"泳道 Id"`
	ToSlotRole       deployunit.SLOT_ROLE `json:"to_slot_role" validate:"required" description:"to slot role"`
	ReleaseSessionId string               `json:"release_session_id,omitempty" description:"release session id（Id）"`
	Operator         string               `json:"-"`
	Remark           string               `json:"remark,omitempty" description:"备注"`
}

func (r *SwitchTrafficRequest) Validate() error {
	if strings.TrimSpace(r.ServiceId) == "" {
		return exception.NewBadRequest("service_id is required")
	}
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if strings.TrimSpace(r.LaneId) == "" {
		return exception.NewBadRequest("lane_id is required")
	}
	if strings.TrimSpace(string(r.ToSlotRole)) == "" {
		return exception.NewBadRequest("to_slot_role is required")
	}
	return nil
}

func (r *SwitchTrafficRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.LaneId = strings.TrimSpace(r.LaneId)
	r.ReleaseSessionId = strings.TrimSpace(r.ReleaseSessionId)
	r.Operator = strings.TrimSpace(r.Operator)
	r.Remark = strings.TrimSpace(r.Remark)
}

type PromoteWeightRequest struct {
	Namespace        string `json:"namespace" description:"所属空间 code"`
	ServiceId        string `json:"service_id" validate:"required" description:"服务 Id"`
	EnvironmentId    string `json:"environment_id" validate:"required" description:"环境 Id"`
	LaneId           string `json:"lane_id" validate:"required" description:"泳道 Id"`
	WeightPercent    int    `json:"weight_percent" validate:"required" description:"weight percent"`
	// CandidateSlotRole 灰度滚动（A/B 对等双槽）里承接新版本的候选槽；A/B 会交替，不能假定 slot_b。
	// 金丝雀/蓝绿可留空（按语义角色 / is_active 推断）。
	CandidateSlotRole string `json:"candidate_slot_role,omitempty" description:"灰度滚动候选（新版本）槽 role"`
	ReleaseSessionId  string `json:"release_session_id,omitempty" description:"release session id（Id）"`
	Operator          string `json:"-"`
	Remark            string `json:"remark,omitempty" description:"备注"`
}

func (r *PromoteWeightRequest) Validate() error {
	if strings.TrimSpace(r.ServiceId) == "" {
		return exception.NewBadRequest("service_id is required")
	}
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if strings.TrimSpace(r.LaneId) == "" {
		return exception.NewBadRequest("lane_id is required")
	}
	if r.WeightPercent < 0 || r.WeightPercent > 100 {
		return exception.NewBadRequest("weight_percent must be 0..100")
	}
	return nil
}

func (r *PromoteWeightRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.LaneId = strings.TrimSpace(r.LaneId)
	r.CandidateSlotRole = strings.TrimSpace(r.CandidateSlotRole)
	r.ReleaseSessionId = strings.TrimSpace(r.ReleaseSessionId)
	r.Operator = strings.TrimSpace(r.Operator)
	r.Remark = strings.TrimSpace(r.Remark)
}

// SyncBlueGreenFromReadyRequest 按泳道两侧 Ready 副本自动同步 Upstream 权重。
type SyncBlueGreenFromReadyRequest struct {
	Namespace        string `json:"namespace" description:"所属空间 code"`
	ServiceId        string `json:"service_id" validate:"required" description:"服务 Id"`
	EnvironmentId    string `json:"environment_id" validate:"required" description:"环境 Id"`
	LaneId           string `json:"lane_id" validate:"required" description:"泳道 Id"`
	PrimarySlotRole  string `json:"primary_slot_role,omitempty" description:"主版本侧 slot_role；空则取当前 is_active"`
	OppositeSlotRole string `json:"opposite_slot_role,omitempty" description:"对侧 slot_role；空则自动推断"`
	ReleaseSessionId string `json:"release_session_id,omitempty" description:"release session id"`
	Operator         string `json:"-"`
	Remark           string `json:"remark,omitempty" description:"备注"`
}

func (r *SyncBlueGreenFromReadyRequest) Validate() error {
	if strings.TrimSpace(r.ServiceId) == "" {
		return exception.NewBadRequest("service_id is required")
	}
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if strings.TrimSpace(r.LaneId) == "" {
		return exception.NewBadRequest("lane_id is required")
	}
	return nil
}

func (r *SyncBlueGreenFromReadyRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.LaneId = strings.TrimSpace(r.LaneId)
	r.PrimarySlotRole = strings.TrimSpace(r.PrimarySlotRole)
	r.OppositeSlotRole = strings.TrimSpace(r.OppositeSlotRole)
	r.ReleaseSessionId = strings.TrimSpace(r.ReleaseSessionId)
	r.Operator = strings.TrimSpace(r.Operator)
	r.Remark = strings.TrimSpace(r.Remark)
}

type RestoreServingKind string

const (
	RestoreNone        RestoreServingKind = ""
	RestorePromoteZero RestoreServingKind = "promote_weight_zero"
	RestoreSwitchSlot  RestoreServingKind = "switch_slot"
)

// RestoreServingPlan 按基线收回入口流量（纯函数，供补救编排）。
type RestoreServingPlan struct {
	Kind       RestoreServingKind
	LaneId     string
	ToSlotRole deployunit.SLOT_ROLE
}

type RestoreServingRequest struct {
	Namespace        string               `json:"namespace"`
	ServiceId        string               `json:"service_id"`
	EnvironmentId    string               `json:"environment_id"`
	LaneId           string               `json:"lane_id,omitempty"`
	BaselineSlotRole deployunit.SLOT_ROLE `json:"baseline_slot_role,omitempty"`
	// PreferSwitchToBaseline 灰度/蓝绿：multi_slot 上也切到基线槽，而不是金丝雀式 weight=0。
	PreferSwitchToBaseline bool   `json:"prefer_switch_to_baseline,omitempty"`
	ReleaseSessionId       string `json:"release_session_id,omitempty"`
	Operator               string `json:"-"`
	Remark                 string `json:"remark,omitempty"`
}

func (r *RestoreServingRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.LaneId = strings.TrimSpace(r.LaneId)
	r.ReleaseSessionId = strings.TrimSpace(r.ReleaseSessionId)
	r.Operator = strings.TrimSpace(r.Operator)
	r.Remark = strings.TrimSpace(r.Remark)
}

func (r *RestoreServingRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if strings.TrimSpace(r.ServiceId) == "" {
		return exception.NewBadRequest("service_id is required")
	}
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	return nil
}

type ApplyWhitelistRequest struct {
	Namespace        string                    `json:"namespace" description:"所属空间 code"`
	ServiceId        string                    `json:"service_id" validate:"required" description:"服务 Id"`
	EnvironmentId    string                    `json:"environment_id" validate:"required" description:"环境 Id"`
	LaneId           string                    `json:"lane_id" validate:"required" description:"泳道 Id"`
	Whitelist        *deployunit.TrafficPolicy `json:"whitelist" description:"whitelist"`
	GrayDeployUnitId string                    `json:"gray_deploy_unit_id,omitempty" description:"gray deploy unit id（Id）"`
	ReleaseSessionId string                    `json:"release_session_id,omitempty" description:"release session id（Id）"`
	Operator         string                    `json:"-"`
	Remark           string                    `json:"remark,omitempty" description:"备注"`
}

func (r *ApplyWhitelistRequest) Validate() error {
	if strings.TrimSpace(r.ServiceId) == "" {
		return exception.NewBadRequest("service_id is required")
	}
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if strings.TrimSpace(r.LaneId) == "" {
		return exception.NewBadRequest("lane_id is required")
	}
	if r.Whitelist == nil {
		r.Whitelist = &deployunit.TrafficPolicy{}
	}
	n := len(r.Whitelist.Uids) + len(r.Whitelist.Accounts) + len(r.Whitelist.Headers)
	if n > maxWhitelistEntries {
		return exception.NewBadRequest("whitelist too large (%d > %d)", n, maxWhitelistEntries)
	}
	return nil
}

func (r *ApplyWhitelistRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.LaneId = strings.TrimSpace(r.LaneId)
	r.GrayDeployUnitId = strings.TrimSpace(r.GrayDeployUnitId)
	r.ReleaseSessionId = strings.TrimSpace(r.ReleaseSessionId)
	r.Operator = strings.TrimSpace(r.Operator)
	r.Remark = strings.TrimSpace(r.Remark)
}

type SyncGatewayReleaseTagRequest struct {
	Namespace        string      `json:"namespace" description:"所属空间 code"`
	ServiceId        string      `json:"service_id" description:"服务 Id"`
	EnvironmentId    string      `json:"environment_id" description:"环境 Id"`
	LaneId           string      `json:"lane_id" description:"泳道 Id"`
	ReleaseTag       string      `json:"release_tag" description:"发布标签"`
	Clear            bool        `json:"clear,omitempty"`
	ReleaseSessionId string      `json:"release_session_id,omitempty"`
	Operator         string      `json:"-"`
	Remark           string      `json:"remark,omitempty" description:"备注"`
	Dye              *dye.Policy `json:"dye,omitempty" description:"入口准入；空则给经过路由的请求都盖标"`
}

func (r *SyncGatewayReleaseTagRequest) Validate() error {
	if strings.TrimSpace(r.ServiceId) == "" {
		return exception.NewBadRequest("service_id is required")
	}
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if strings.TrimSpace(r.LaneId) == "" {
		return exception.NewBadRequest("lane_id is required")
	}
	if r.Clear {
		return nil
	}
	if strings.TrimSpace(r.ReleaseTag) == "" {
		return exception.NewBadRequest("release_tag is required unless clear=true")
	}
	return nil
}

func (r *SyncGatewayReleaseTagRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.LaneId = strings.TrimSpace(r.LaneId)
	r.ReleaseTag = strings.TrimSpace(r.ReleaseTag)
	r.ReleaseSessionId = strings.TrimSpace(r.ReleaseSessionId)
	r.Operator = strings.TrimSpace(r.Operator)
	r.Remark = strings.TrimSpace(r.Remark)
}

type ObserveTrafficRequest struct {
	Namespace     string `json:"namespace" description:"所属空间 code"`
	ServiceId     string `json:"service_id" description:"服务 Id"`
	EnvironmentId string `json:"environment_id" description:"环境 Id"`
	LaneId        string `json:"lane_id" description:"泳道 Id"`
}

func (r *ObserveTrafficRequest) Validate() error {
	if strings.TrimSpace(r.ServiceId) == "" {
		return exception.NewBadRequest("service_id is required")
	}
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if strings.TrimSpace(r.LaneId) == "" {
		return exception.NewBadRequest("lane_id is required")
	}
	return nil
}

func (r *ObserveTrafficRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.LaneId = strings.TrimSpace(r.LaneId)
}

type ObserveResult struct {
	Provider           string         `json:"provider" description:"provider"`
	RouteId            string         `json:"route_id,omitempty" description:"route id（Id）"`
	GatewayFacilityRef string         `json:"gateway_facility_ref,omitempty" description:"gateway facility ref"`
	Weights            map[string]int `json:"weights" description:"weights"`
	Executed           bool           `json:"executed" description:"executed"`
	Message            string         `json:"message,omitempty" description:"说明信息"`
}

// InstallAdmitPluginRequest 把白名单插件挂到这条泳道的入口路由上。
type InstallAdmitPluginRequest struct {
	// DeployUnitId 直接钉住入口单元。无泳道的正式入口（lane_id 为空、route id 来自 gateway_ref）必须用它，
	// 否则按泳道解析不到节点，插件挂不上。
	DeployUnitId  string         `json:"deploy_unit_id,omitempty"`
	Namespace     string         `json:"namespace"`
	ServiceId     string         `json:"service_id"`
	EnvironmentId string         `json:"environment_id"`
	LaneId        string         `json:"lane_id"`
	Plugin        map[string]any `json:"plugin"`
}

type SelectReleaseTagSlotRequest struct {
	Namespace        string `json:"namespace"`
	ServiceId        string `json:"service_id"`
	EnvironmentId    string `json:"environment_id"`
	LaneId           string `json:"lane_id"`
	GrayDeployUnitId string `json:"gray_deploy_unit_id,omitempty"`
	ReleaseTag       string `json:"release_tag,omitempty"`
}

type ReleaseGrayRequest struct {
	Namespace        string `json:"namespace" description:"所属空间 code"`
	ServiceId        string `json:"service_id" description:"服务 Id"`
	EnvironmentId    string `json:"environment_id" description:"环境 Id"`
	LaneId           string `json:"lane_id" description:"泳道 Id"`
	GrayDeployUnitId string `json:"gray_deploy_unit_id,omitempty"`
}

func (r *ReleaseGrayRequest) Validate() error {
	if strings.TrimSpace(r.ServiceId) == "" {
		return exception.NewBadRequest("service_id is required")
	}
	if strings.TrimSpace(r.EnvironmentId) == "" {
		return exception.NewBadRequest("environment_id is required")
	}
	if strings.TrimSpace(r.LaneId) == "" {
		return exception.NewBadRequest("lane_id is required")
	}
	return nil
}

func (r *ReleaseGrayRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.LaneId = strings.TrimSpace(r.LaneId)
	r.GrayDeployUnitId = strings.TrimSpace(r.GrayDeployUnitId)
}

type QueryTrafficOpRequest struct {
	Namespace        string `json:"namespace"`
	ReleaseSessionId string `json:"release_session_id"`
	ServiceId        string `json:"service_id"`
	EnvironmentId    string `json:"environment_id"`
	LaneId           string `json:"lane_id"`
	Page             *request.PageRequest
}

func NewQueryTrafficOpRequestFromHTTP(r *http.Request) *QueryTrafficOpRequest {
	qs := r.URL.Query()
	out := &QueryTrafficOpRequest{
		ReleaseSessionId: qs.Get("release_session_id"),
		ServiceId:        qs.Get("service_id"),
		EnvironmentId:    qs.Get("environment_id"),
		LaneId:           qs.Get("lane_id"),
		Page:             request.NewPageRequestFromHTTP(r),
	}
	out.Normalize()
	return out
}

func (r *QueryTrafficOpRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ReleaseSessionId = strings.TrimSpace(r.ReleaseSessionId)
	r.ServiceId = strings.TrimSpace(r.ServiceId)
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.LaneId = strings.TrimSpace(r.LaneId)
	if r.Page == nil {
		r.Page = request.NewPageRequest(50, 1)
	}
}

type DescribeTrafficOpRequest struct {
	TrafficOpId string `json:"id"`
	Namespace   string `json:"namespace"`
}

func (r *DescribeTrafficOpRequest) Normalize() {
	if r == nil {
		return
	}
	r.TrafficOpId = strings.TrimSpace(r.TrafficOpId)
	r.Namespace = strings.TrimSpace(r.Namespace)
}

func NewTrafficOpFromSwitch(in SwitchTrafficRequest, kind OP_KIND) *TrafficOp {
	return &TrafficOp{
		Id:               uuid.NewString(),
		CreateAt:         time.Now(),
		Namespace:        in.Namespace,
		ReleaseSessionId: in.ReleaseSessionId,
		ServiceId:        in.ServiceId,
		EnvironmentId:    in.EnvironmentId,
		LaneId:           in.LaneId,
		Kind:             kind,
		CreateBy:         in.Operator,
	}
}
