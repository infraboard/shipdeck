package facility

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/flow/secret"

	"github.com/infraboard/mcube/v2/exception"
)

// EffectiveAPIEndpoint 取设施控制面入口（优先 address，否则 host:port）。
func EffectiveAPIEndpoint(f *Facility) string {
	if f == nil {
		return ""
	}
	if ep := strings.TrimSpace(f.Address); ep != "" {
		return ep
	}
	host := strings.TrimSpace(f.Host)
	if host == "" {
		return ""
	}
	if f.Port > 0 {
		return fmt.Sprintf("%s:%d", host, f.Port)
	}
	return host
}

func loadFacilityCredential(ctx context.Context, f *Facility) (endpoint string, cred []byte, err error) {
	if f == nil {
		return "", nil, nil
	}
	endpoint = EffectiveAPIEndpoint(f)
	sec, err := loadFacilitySecret(ctx, f)
	if err != nil {
		return endpoint, nil, err
	}
	if sec == nil {
		return endpoint, nil, nil
	}
	return endpoint, []byte(sec.SecretValue), nil
}

// loadFacilitySecret 取设施凭证引用的 **Secret 全文** ✓（含 metadata ✓）。
//
// 为什么需要全文而不只是明文：设施现在直接引用**组件声明的密钥** ✓ ——
// 对象存储这类"一对凭证"的组件，主值（secret_key）在 `secret_value`、
// 另一半（access_key）在 `metadata` ✓（见 system_component 的 CredentialMetadata ✓）。
// 只取 `secret_value` 会丢掉 access_key ⇒ S3 取不到凭证 ✗。
func loadFacilitySecret(ctx context.Context, f *Facility) (*secret.Secret, error) {
	if f == nil {
		return nil, nil
	}
	sid := strings.TrimSpace(f.CredentialSecretId)
	if sid == "" {
		return nil, nil
	}
	req := secret.NewGetSecretForResourceRequest(sid, secret.RESOURCE_FACILITY, f.Id, f.Name)
	req.ExpectedDomain = secret.DOMAIN_OPS
	sec, err := secret.GetService().GetSecretForResource(ctx, req)
	if err != nil {
		return nil, err
	}
	return sec, nil
}

// PickFacility 在环境内按 kind 挑选一套公共设施。
// preferRef 钉死某设施 Id；pool 过滤同构调度池；否则取环境内第一套可用设施。
// kind=kubernetes 时兼容存量 Environment.api_endpoint + credential_secret_id（只读，勿新写）。
func PickFacility(ctx context.Context, environmentID string, kind KIND, preferRef, pool string) (*Facility, error) {
	environmentID = strings.TrimSpace(environmentID)
	preferRef = strings.TrimSpace(preferRef)
	pool = strings.TrimSpace(pool)
	kind = KIND(strings.ToLower(strings.TrimSpace(string(kind))))
	if environmentID == "" {
		return nil, exception.NewBadRequest("environment_id is required")
	}
	if kind == "" {
		return nil, exception.NewBadRequest("facility kind is required")
	}

	if preferRef != "" {
		ins, err := GetService().DescribeFacility(ctx, NewDescribeFacilityRequest(preferRef))
		if err != nil {
			return nil, err
		}
		if ins.EnvironmentId != environmentID {
			return nil, exception.NewBadRequest("facility %s 不属于环境 %s", preferRef, environmentID)
		}
		if ins.Kind != kind {
			return nil, exception.NewBadRequest("facility %s 类型为 %s，期望 %s", preferRef, ins.Kind, kind)
		}
		if !ins.Enabled || ins.Status == STATUS_DEPRECATED {
			return nil, exception.NewBadRequest("设施 %s 不可用 (enabled=%v status=%s)", preferRef, ins.Enabled, ins.Status)
		}
		if pool != "" && ins.Pool != "" && ins.Pool != pool {
			return nil, exception.NewBadRequest("facility %s 不属于调度池 %s", preferRef, pool)
		}
		return ins, nil
	}

	q := NewQueryFacilityRequest()
	q.EnvironmentId = environmentID
	q.Kind = kind
	q.PageSize = 200
	enabled := true
	q.Enabled = &enabled
	if pool != "" {
		q.Pool = pool
	}
	set, err := GetService().QueryFacility(ctx, q)
	if err != nil {
		return nil, err
	}
	for _, item := range set.Items {
		if item == nil || item.Status == STATUS_DEPRECATED || item.Status == STATUS_MAINTENANCE {
			continue
		}
		if pool != "" && item.Pool != pool {
			continue
		}
		return item, nil
	}
	for _, item := range set.Items {
		if item == nil || item.Status == STATUS_DEPRECATED {
			continue
		}
		if pool != "" && item.Pool != pool {
			continue
		}
		return item, nil
	}

	if kind == KIND_KUBERNETES {
		env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(environmentID))
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(env.APIEndpoint) != "" || strings.TrimSpace(env.CredentialSecretId) != "" {
			return &Facility{
				Id: "legacy-env:" + environmentID,
				CreateFacilitySpec: CreateFacilitySpec{
					EnvironmentId: environmentID,
					Namespace:     env.Namespace,
					Name:          "legacy-environment",
					UpdateFacilitySpec: UpdateFacilitySpec{
						Kind:               KIND_KUBERNETES,
						Status:             STATUS_ACTIVE,
						Enabled:            true,
						Address:            env.APIEndpoint,
						CredentialSecretId: env.CredentialSecretId,
						AuthType:           AUTH_TOKEN,
						Pool:               pool,
					},
				},
			}, nil
		}
	}

	return nil, exception.NewBadRequest(
		"环境 %s 未配置可用的 %s 公共设施；请在「公共设施」中添加（可被部署/同步显式引用）",
		environmentID, kind,
	)
}

// ResolveFacilityAccess 挑选设施并解析 address + Secret 明文。
func ResolveFacilityAccess(ctx context.Context, environmentID string, kind KIND, preferRef, pool string) (endpoint string, cred []byte, facilityID string, err error) {
	ins, err := PickFacility(ctx, environmentID, kind, preferRef, pool)
	if err != nil {
		return "", nil, "", err
	}
	endpoint, cred, err = loadFacilityCredential(ctx, ins)
	if err != nil {
		return "", nil, "", err
	}
	return endpoint, cred, ins.Id, nil
}

// PickK8sForEnvironment 兼容旧名，等价 PickFacility(..., KIND_KUBERNETES, ...)。
func PickK8sForEnvironment(ctx context.Context, environmentID, preferRef, pool string) (*Facility, error) {
	return PickFacility(ctx, environmentID, KIND_KUBERNETES, preferRef, pool)
}

// ResolveAccessForEnvironment 兼容旧名，等价 ResolveFacilityAccess(..., KIND_KUBERNETES, ...)。
func ResolveAccessForEnvironment(ctx context.Context, environmentID, preferRef, pool string) (endpoint string, cred []byte, facilityID string, err error) {
	return ResolveFacilityAccess(ctx, environmentID, KIND_KUBERNETES, preferRef, pool)
}

// PickGateway 挑选环境网关：显式 ref 优先；否则仅自动挑选 enabled 的 shared 网关。
// 0 套 shared → 提示去登记；≥2 套 shared → 必须显式指定。空间独占不会被默认 Pick。
func PickGateway(ctx context.Context, environmentID, preferRef string) (*Facility, error) {
	environmentID = strings.TrimSpace(environmentID)
	preferRef = strings.TrimSpace(preferRef)
	if environmentID == "" {
		return nil, exception.NewBadRequest("environment_id is required")
	}

	if preferRef != "" {
		ins, err := PickFacility(ctx, environmentID, KIND_GATEWAY, preferRef, "")
		if err != nil {
			return nil, err
		}
		return ins, nil
	}

	q := NewQueryFacilityRequest()
	q.EnvironmentId = environmentID
	q.Kind = KIND_GATEWAY
	q.PageSize = 200
	enabled := true
	q.Enabled = &enabled
	q.ShareMode = SHARE_SHARED
	set, err := GetService().QueryFacility(ctx, q)
	if err != nil {
		return nil, err
	}
	var items []*Facility
	if set != nil {
		items = set.Items
	}
	return PickSharedGateway(environmentID, FilterUsableSharedGateways(items))
}

// FilterUsableSharedGateways 筛出可自动 Pick 的公共网关（enabled 已由查询保证）。
func FilterUsableSharedGateways(items []*Facility) []*Facility {
	usable := make([]*Facility, 0, len(items))
	for _, item := range items {
		if item == nil || item.Status == STATUS_DEPRECATED || item.Status == STATUS_MAINTENANCE {
			continue
		}
		if item.EffectiveShareMode() != SHARE_SHARED {
			continue
		}
		usable = append(usable, item)
	}
	return usable
}

// PickSharedGateway 在已过滤的 shared 候选上做 0/1/≥2 语义选择。
func PickSharedGateway(environmentID string, usable []*Facility) (*Facility, error) {
	environmentID = strings.TrimSpace(environmentID)
	switch len(usable) {
	case 1:
		return usable[0], nil
	case 0:
		return nil, exception.NewBadRequest(
			"环境 %s 未登记可用的公共网关；请到「网关管理」登记一套 share_mode=shared 的 APISIX",
			environmentID,
		)
	default:
		return nil, exception.NewBadRequest(
			"环境 %s 存在 %d 套公共网关，请在部署单元填写 gateway_facility_ref 指定其中一套",
			environmentID, len(usable),
		)
	}
}

// ResolveGatewayAccess 挑选网关并解析 Admin API 地址 + API Key。
func ResolveGatewayAccess(ctx context.Context, environmentID, preferRef string) (endpoint string, apiKey []byte, facilityID string, err error) {
	ins, err := PickGateway(ctx, environmentID, preferRef)
	if err != nil {
		return "", nil, "", err
	}
	endpoint, apiKey, err = loadFacilityCredential(ctx, ins)
	if err != nil {
		return "", nil, "", err
	}
	return endpoint, apiKey, ins.Id, nil
}

// AssertGatewayAllowsNamespace 空间独占网关仅登记空间可绑；公共网关不限制。
// 空间独占必须显式 gateway_facility_ref（由调用方保证 Pick 传了 preferRef）。
func AssertGatewayAllowsNamespace(f *Facility, namespace string) error {
	if f == nil {
		return exception.NewBadRequest("gateway facility is required")
	}
	if f.EffectiveShareMode() != SHARE_NAMESPACE {
		return nil
	}
	namespace = strings.TrimSpace(namespace)
	owner := strings.TrimSpace(f.Namespace)
	if owner == "" {
		return exception.NewBadRequest("空间独占网关 %s 未绑定登记空间", f.Name)
	}
	if namespace == "" {
		return exception.NewBadRequest("空间独占网关 %s 需要当前工作空间", f.Name)
	}
	if namespace != owner {
		return exception.NewBadRequest(
			"空间独占网关 %s 仅空间 %s 可绑，当前为 %s",
			f.Name, owner, namespace,
		)
	}
	return nil
}

// AssertGatewayAllowsApp 已废弃：请改用 AssertGatewayAllowsNamespace。
func AssertGatewayAllowsApp(f *Facility, _ string) error {
	if f == nil {
		return exception.NewBadRequest("gateway facility is required")
	}
	if f.EffectiveShareMode() != SHARE_NAMESPACE {
		return nil
	}
	return exception.NewBadRequest("空间独占网关请使用 AssertGatewayAllowsNamespace 校验")
}

// IsNoSharedGateway 环境内 0 套可用 shared 网关（可走本地 yaml fallback）。
func IsNoSharedGateway(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "未登记可用的公共网关")
}

// IsMultipleSharedGateways 环境内 ≥2 套 shared，必须显式 gateway_facility_ref。
func IsMultipleSharedGateways(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "请在部署单元填写 gateway_facility_ref")
}

// ProductionK8sAdvisory 生产环境 Kubernetes 设施建议（非阻断，仅用于提示）。
type ProductionK8sAdvisory struct {
	Level   string `json:"level,omitempty"` // warn
	Message string `json:"message,omitempty"`
}

func usableKubernetesFacilities(items []*Facility) []*Facility {
	usable := make([]*Facility, 0, len(items))
	for _, item := range items {
		if item == nil || item.Status == STATUS_DEPRECATED {
			continue
		}
		usable = append(usable, item)
	}
	return usable
}

// AssessProductionKubernetes 评估生产环境 Kubernetes 设施覆盖（建议 ≥2 套同 pool，不阻断操作）。
func AssessProductionKubernetes(ctx context.Context, environmentID string) (*ProductionK8sAdvisory, error) {
	environmentID = strings.TrimSpace(environmentID)
	if environmentID == "" {
		return nil, exception.NewBadRequest("environment_id is required")
	}
	q := NewQueryFacilityRequest()
	q.EnvironmentId = environmentID
	q.Kind = KIND_KUBERNETES
	q.PageSize = 200
	enabled := true
	q.Enabled = &enabled
	set, err := GetService().QueryFacility(ctx, q)
	if err != nil {
		return nil, err
	}
	usable := usableKubernetesFacilities(set.Items)
	if len(usable) == 0 {
		return &ProductionK8sAdvisory{
			Level:   "warn",
			Message: "生产环境建议登记至少 1 套可用的 Kubernetes 公共设施；成熟后可补充第二套同构集群以支持蓝绿与容灾。",
		}, nil
	}
	if len(usable) < 2 {
		return &ProductionK8sAdvisory{
			Level: "warn",
			Message: fmt.Sprintf(
				"生产环境当前仅登记 %d 套 Kubernetes（建议 ≥2 套同构并填相同调度池 pool，以支持蓝绿与容灾；可随业务成熟再补充）",
				len(usable),
			),
		}, nil
	}
	byPool := map[string]int{}
	for _, item := range usable {
		pool := strings.TrimSpace(item.Pool)
		if pool == "" {
			pool = "(未填 pool)"
		}
		byPool[pool]++
	}
	for _, n := range byPool {
		if n >= 2 {
			return &ProductionK8sAdvisory{}, nil
		}
	}
	return &ProductionK8sAdvisory{
		Level:   "warn",
		Message: "生产环境已登记多套 Kubernetes，但尚无同构调度池覆盖 ≥2 套；建议为可互换调度的集群填写相同 pool（如 prod-default）。",
	}, nil
}
