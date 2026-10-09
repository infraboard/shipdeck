package impl

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/cmdb/facility"
	"github.com/infraboard/shipdeck/server/flow/secret"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
	"github.com/infraboard/shipdeck/server/mdeploy/instance_ops/k8sops"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
	"github.com/infraboard/shipdeck/server/pkg/kube"
)

// gatewayAdminRoutesPath APISIX Admin API 的 routes 端点，用作默认探活路径。
//
// 必须显式给路径：gateway.ResolveHealthcheckURL 在 healthcheck 为空时返回空串，
// 而 HTTPHealthcheck 对空 URL 直接报错 —— 那样登记会永远失败（本模块真实踩过）。
const gatewayAdminRoutesPath = "/apisix/admin/routes"

// gatewayProbeURL 组装探活地址（纯函数，便于单测）。
func gatewayProbeURL(adminURL, healthcheckPath string) string {
	p := strings.TrimSpace(healthcheckPath)
	if p == "" {
		p = gatewayAdminRoutesPath
	}
	return gateway.ResolveHealthcheckURL(adminURL, p)
}

// listAllPageSize 列表查询的分页大小。
//
// 不能用默认值（mcube DefaultPageSize=20）：配置块/设施数量超过 20 时会**漏掉自己那一条**，
// 于是被误判为"不存在" → 走创建 → 撞唯一键报错（本模块真实踩过这个坑）。
const listAllPageSize = 500

// 系统组件「受管设施」标签：**值定义在 facility 包** ✓（单一来源）。
// 这里保留同包别名，既让本模块内的调用与用例不必改 ✓，又与
// `deployunit.GatewayPlacementInCluster`（判"网关是否在集群内"也读它 ✓）**同源** ✓
// —— 值一旦漂移，"受管"识别会静默失效 ✗（见 facility/managed.go ✓）。
const (
	LabelManagedComponent     = facility.LabelManagedComponent
	LabelManagedByInstall     = facility.LabelManagedByInstall
	LabelManagedAddressDigest = facility.LabelManagedAddressDigest
)

// RegisterResult 设施登记结果。
type RegisterResult struct {
	FacilityId string `json:"facility_id,omitempty"`
	Name       string `json:"name,omitempty"`
	Namespace  string `json:"namespace,omitempty"`
	// FacilityKind 产出设施的 kind（gateway / object_storage / database …）
	FacilityKind string `json:"facility_kind,omitempty"`
	Address      string `json:"address,omitempty"`
	DataplaneURL string `json:"dataplane_url,omitempty"`
	// Managed 是否由平台管理（false 表示检测到人工接管，未覆盖）
	Managed bool   `json:"managed"`
	Message string `json:"message,omitempty"`
}

// entryWorkload 声明了 Service 的那一步：入口工作负载 + 它的 Service 名。
type entryWorkload struct {
	Unit        *deployunit.DeployUnit
	ServiceName string
}

// RegisterGatewayFacility 安装成功后自动登记网关设施。
//
// **只接受 installId**：参数快照、目标命名空间、单元列表、操作人全部从安装记录读 ——
// 记录才是这次安装的唯一真相；多传参数只会带来"调用方传的与记录不一致"的漂移。
//
// 顺序刻意是**先探活、再登记**：登记成功必须等于组件可用。
// 否则网关页会出现一个 active 但连不上的设施 —— 那比没有设施更糟，因为它会被当作可用入口。
//
// 接管语义（D2）：设施带 LabelManagedComponent=组件 id 且地址未被外部改过，才允许更新。
func RegisterGatewayFacility(ctx context.Context, installId string) (*RegisterResult, error) {
	if strings.TrimSpace(installId) == "" {
		return nil, fmt.Errorf("install id is required")
	}
	rec, err := DescribeInstall(ctx, installId)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, fmt.Errorf("安装记录 %s 不存在", installId)
	}
	comp, err := systemcomponent.Describe(rec.ComponentId)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(comp.FacilityKind) == "" {
		return nil, nil // 该组件不产出设施
	}
	params := systemcomponent.Params(rec.Params)

	spec, err := resolveGatewayAddress(ctx, rec, params)
	if err != nil {
		return nil, err
	}
	adminURL, err := spec.AdminURL()
	if err != nil {
		return nil, err
	}
	dataURL, err := spec.DataplaneURL()
	if err != nil {
		return nil, err
	}
	metricsURL, err := spec.MetricsURL()
	if err != nil {
		return nil, err
	}
	host, port, err := spec.HostPort()
	if err != nil {
		return nil, err
	}

	// 对外入口必须与该环境的网关归属一致 ✓（§10.0 ✓）：被接入环境**不许**登记环境内地址 ✗。
	// 在**派生地址之后、探活之前**判 ✓ —— 早于任何写入 ✓，且和"设施地址从哪来"同一处 ✓（不另开一处 ✗）。
	// 这里能拿到**声明的暴露方式** ✓ ⇒ 连 ClusterIP 那种形态也能精确拦住 ✓（不靠嗅探 ✗）。
	if reason := gateway.EntryProblemForEnv(
		ctx, rec.EnvironmentId, dataURL,
		systemcomponent.EXPOSURE_MODE(strings.TrimSpace(params["exposure_mode"])) == systemcomponent.EXPOSURE_CLUSTER_IP,
	); reason != "" {
		return nil, fmt.Errorf("网关对外入口不可用：%s", reason)
	}

	// 凭证：**统一从组件声明的密钥取密** ✓（唯一入口，见 credential.go ✓）。
	// 探活与设施凭证必须用**同一个值**，否则会出现"探活了但平台拿到的凭证是空的"✗。
	cred, err := loadComponentCredential(ctx, rec, comp, params)
	if err != nil {
		return nil, err
	}
	adminKey := ""
	if cred != nil {
		adminKey = strings.TrimSpace(cred.Value)
	} else {
		// 兼容：没声明密钥的组件仍按安装参数取 ✓
		adminKey = strings.TrimSpace(params["admin_key"])
	}
	// 声明了密钥 ⇒ 设施直接引用**同一个密钥 Id** ✓（轮换自动跟随 ✓、平台零明文 ✓）。
	// 未声明时才退回"物化设施密钥"（兼容旧组件 ✓）。
	declaredSecretID := cred.facilityCredentialSecretId()

	// 先探活：探不通就不登记（附上原因，便于定位暴露方式/端口/密钥问题）
	// **谁在观测由 `gateway.AdminProbe` 统一决定** ✓（集群内地址经集群 agent ✓，见 §10 ✓）
	probeURL := gatewayProbeURL(adminURL, params["healthcheck_path"])
	if err := gateway.AdminProbe(ctx, rec.EnvironmentId, probeURL, adminKey); err != nil {
		return nil, fmt.Errorf("网关 Admin API 探活失败（%s），暂不登记设施：%w", probeURL, err)
	}

	name := gatewayFacilityName(comp.Id, rec)
	out := &RegisterResult{Name: name, Address: adminURL, DataplaneURL: dataURL, Managed: true}

	// 设施必须登记在**环境归属空间**下：平台授权规则是"仅环境归属空间可管理公共设施"，
	// 而系统组件的单元落在平台空间（system），两者不是一回事（真实踩到）。
	facilityNS, err := resolveFacilityNamespace(ctx, rec)
	if err != nil {
		return nil, err
	}
	out.Namespace = facilityNS

	existing, err := findGatewayFacility(ctx, facilityNS, rec.EnvironmentId, name)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		fac, err := facility.GetService().DescribeFacility(ctx, facility.NewDescribeFacilityRequest(existing.FacilityId))
		if err != nil {
			return nil, err
		}
		out.FacilityId = existing.FacilityId
		if facilityAddressTakenOver(fac) {
			out.Managed = false
			out.Message = fmt.Sprintf("设施 %s 的地址已被平台之外修改，按人工接管处理，未覆盖（当前 %s）", name, fac.Address)
			return out, nil
		}
		if !facilityManagedByComponent(fac, comp.Id) {
			out.Managed = false
			out.Message = fmt.Sprintf("设施 %s 已存在但不由本组件管理（缺少标签 %s=%s），按人工接管处理，未覆盖其地址",
				name, LabelManagedComponent, comp.Id)
			return out, nil
		}
		// 凭证也要同步：声明了密钥却仍未绑定（历史遗留的 credential_secret_id 为空 ✗）
		// 或需要换绑时，这里把它补上 ✓（否则网关页永远拿不到 Admin Key ✗）。
		updateSecretID, serr := resolveGatewayFacilitySecretID(ctx, rec, facilityNS, name, declaredSecretID, adminKey)
		if serr != nil {
			return nil, serr
		}
		if err := updateGatewayFacility(ctx, fac, comp, rec, facilityNS, host, port, adminURL, dataURL, metricsURL, updateSecretID); err != nil {
			return nil, err
		}
		out.Message = "设施已存在且由本组件管理：已同步地址与凭证"
		return out, nil
	}

	// 设施凭证（Admin API Key）必须先落成密钥：CreateGateway 强制要求 credential_secret_id，
	// 且平台后续访问网关（探活/下发路由）都靠它取用。
	secretID, err := resolveGatewayFacilitySecretID(ctx, rec, facilityNS, name, declaredSecretID, adminKey)
	if err != nil {
		return nil, err
	}
	created, err := gateway.GetService().CreateGateway(ctx, buildCreateGatewayRequest(comp, rec, facilityNS, host, port, adminURL, dataURL, metricsURL, secretID))
	if err != nil {
		return nil, fmt.Errorf("创建网关设施 %s: %w", name, err)
	}
	out.FacilityId = created.FacilityId
	out.Message = "已自动登记网关设施"
	return out, nil
}

// resolveGatewayAddress 由安装参数 + 集群实际入口推导设施地址。
func resolveGatewayAddress(
	ctx context.Context,
	rec *systemcomponent.InstallRecord,
	params systemcomponent.Params,
) (systemcomponent.AddressSpec, error) {
	mode := systemcomponent.EXPOSURE_MODE(strings.TrimSpace(params["exposure_mode"]))
	targetNS := strings.TrimSpace(rec.TargetNamespace)
	if targetNS == "" {
		targetNS = strings.TrimSpace(params["namespace"])
	}

	entry, err := findEntryWorkload(ctx, rec, mode)
	if err != nil {
		return systemcomponent.AddressSpec{}, err
	}
	in := systemcomponent.ExposureInput{
		Mode:        mode,
		Host:        strings.TrimSpace(params["exposure_host"]),
		Namespace:   targetNS,
		ServiceName: entry.ServiceName,
	}
	// 端口语义**随模式不同** ✓（别再混用 ✗，真实缺陷 ✓）：
	//   cluster_ip ⇒ Admin/Data/Metrics 用**容器/Service 端口**（admin_port ✓）；
	//   其余（port_forward 等）⇒ 用**宿主机本地端口**（local_admin_port ✓）。
	// 混用的后果（真实踩到 ✓）：`cluster_ip` 下地址被拼成
	// `http://apisix.shipdeck-gateway.svc:29180` ✗（29180 是宿主机本地端口，集群内没有它 ✗）
	// ⇒ 探活/后续访问全部失败 ✗。
	if mode == systemcomponent.EXPOSURE_CLUSTER_IP {
		in.AdminPort = atoiOr(params["admin_port"], 0)
		in.DataPort = atoiOr(params["data_port"], 0)
		in.MetricsPort = atoiOr(params["metrics_port"], 0)
	} else {
		in.AdminPort = atoiOr(params["local_admin_port"], 0)
		in.DataPort = atoiOr(params["local_data_port"], 0)
		in.MetricsPort = atoiOr(params["local_metrics_port"], 0)
	}

	var ep systemcomponent.EndpointPorts
	if mode == systemcomponent.EXPOSURE_NODE_PORT || mode == systemcomponent.EXPOSURE_LOAD_BALANCER {
		ep, err = readServiceEndpoints(ctx, entry, targetNS)
		if err != nil {
			return systemcomponent.AddressSpec{}, err
		}
	}
	return systemcomponent.BuildAddressSpec(in, ep)
}

// findEntryWorkload 找出**声明了 Service 的那一步**。
//
// 判据优先级（**顺序很重要** ✓）：
//  1. 组件**显式声明**的入口步骤（`StepSpec.Entry` ✓）—— 唯一可靠判据 ✓；
//  2. 兜底：按 Service 类型匹配暴露方式 ✓（单 Service 组件 ✓ / 未声明入口的存量组件 ✓）。
//
// 为什么不能只靠 2（真实缺陷 ✓）：网关有 etcd 与 apisix 两个 Service ✓，
// 而 `cluster_ip` 下**两者类型都是 ClusterIP** ✗ ⇒ 类型不再是"入口"的身份 ✗
// ⇒ 会把 **etcd** 当入口 ✗ ⇒ 设施地址登记成 `http://etcd.<ns>.svc:<port>` ✗
// （`port_forward` 模式看不出来 ✗：地址里不含 Service 名 ✓）。
//
// 数据驱动，不做两个假设：① "最后一步就是入口" ② "Service 一定叫某个固定名字"。
func findEntryWorkload(ctx context.Context, rec *systemcomponent.InstallRecord, mode systemcomponent.EXPOSURE_MODE) (*entryWorkload, error) {
	if rec == nil || len(rec.UnitIds) == 0 {
		return nil, fmt.Errorf("安装记录没有部署单元，无法定位入口工作负载")
	}
	entryUnitName := declaredEntryUnitName(rec.ComponentId)
	svc := deployunit.GetService()
	wantType := systemcomponent.ServiceTypeForExposure(mode)
	var fallback *entryWorkload
	for _, id := range rec.UnitIds {
		unit, err := svc.DescribeDeployUnit(ctx, deployunit.NewDescribeDeployUnitRequest(id))
		if err != nil {
			return nil, fmt.Errorf("读取部署单元 %s: %w", id, err)
		}
		docs := deployunit.DesiredKubeDocs(unit)
		names, err := kube.ServiceNames(docs)
		if err != nil {
			return nil, err
		}
		if len(names) == 0 {
			continue
		}
		cur := &entryWorkload{Unit: unit, ServiceName: names[0]}
		if entryUnitName != "" {
			// 组件声明了入口 ⇒ **只认它** ✓（类型相同不再是判据 ✓）
			if strings.EqualFold(strings.TrimSpace(unit.Name), entryUnitName) {
				return cur, nil
			}
			continue
		}
		// 未声明入口：一个组件可能有多个 Service（网关有 etcd 与 apisix）⇒ 类型匹配的那个才是入口
		// （历史坑：不按类型挑会挑到 ClusterIP 的 etcd，然后报"Service 还没有分配 NodePort" ✗）。
		if t, ok, terr := kube.ServiceType(docs); terr == nil && ok && t == wantType {
			return cur, nil
		}
		fallback = cur
	}
	if entryUnitName != "" {
		return nil, fmt.Errorf("组件 %s 声明了入口步骤 %q，但安装记录里没有对应的部署单元/Service", rec.ComponentId, entryUnitName)
	}
	if fallback != nil {
		return fallback, nil
	}
	return nil, fmt.Errorf("安装记录 %s 的单元里没有声明 Service 的入口工作负载", rec.Id)
}

// declaredEntryUnitName 取组件**显式声明**的入口步骤的单元名（未声明 ⇒ 空 ✓）。
func declaredEntryUnitName(componentID string) string {
	comp, err := systemcomponent.Describe(strings.TrimSpace(componentID))
	if err != nil || comp == nil {
		return ""
	}
	for _, st := range comp.Steps {
		if st.Entry {
			return strings.TrimSpace(st.Name)
		}
	}
	return ""
}

// readServiceEndpoints 从集群读 Service 的实际端口/回填地址
// （NodePort 是 k8s 分配的、LB 地址是控制器回填的，都不能猜）。
func readServiceEndpoints(ctx context.Context, entry *entryWorkload, targetNS string) (systemcomponent.EndpointPorts, error) {
	cli, err := k8sops.ResolveClient(ctx, entry.Unit)
	if err != nil {
		return systemcomponent.EndpointPorts{}, fmt.Errorf("解析集群凭证: %w", err)
	}
	defer cli.Close()

	svc, err := cli.DescribeServiceEndpoint(ctx, targetNS, entry.ServiceName)
	if err != nil {
		return systemcomponent.EndpointPorts{}, fmt.Errorf("读取 Service %s/%s 入口信息: %w", targetNS, entry.ServiceName, err)
	}
	out := systemcomponent.EndpointPorts{LBHost: svc.LoadBalancerHost}
	if p, ok := svc.Port("admin"); ok {
		out.AdminNodePort, out.AdminPort = int(p.NodePort), int(p.Port)
	}
	if p, ok := svc.Port("dataplane"); ok {
		out.DataNodePort, out.DataPort = int(p.NodePort), int(p.Port)
	}
	if p, ok := svc.Port("metrics"); ok {
		out.MetricsNodePort, out.MetricsPort = int(p.NodePort), int(p.Port)
	}
	return out, nil
}

func gatewayFacilityName(componentId string, rec *systemcomponent.InstallRecord) string {
	return fmt.Sprintf("shipdeck-%s-%s", strings.TrimSpace(componentId), placementSuffix(rec))
}

// placementSuffix 设施名里的**落点后缀**。
//
// k8s：命名空间；主机落点：**主机池**。
// 真实踩到：主机落点没有 namespace，后缀退化成空串，设施名变成 `shipdeck-nats-`（结尾空）——
// 多主机池之间既难辨认，也没法按名字表达"这个名字属于哪个落点"。
func placementSuffix(rec *systemcomponent.InstallRecord) string {
	if rec == nil {
		return ""
	}
	if rec.Placement().Kind == systemcomponent.PLACEMENT_HOST {
		return facilityNameChars(rec.Placement().HostPool)
	}
	ns := strings.TrimSpace(rec.TargetNamespace)
	if ns == "" {
		ns = strings.TrimSpace(rec.Params["namespace"])
	}
	return facilityNameChars(ns)
}

// facilityNameChars 设施名允许的字符（与密钥名同源的保守集合）。
func facilityNameChars(in string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(in)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			// 主机池常写成 IP/域名：点号等一律折成下划线，避免名字不合法
			b.WriteRune('_')
		}
	}
	return b.String()
}

func facilityManagedByComponent(fac *facility.Facility, componentId string) bool {
	if fac == nil {
		return false
	}
	return strings.TrimSpace(fac.Labels[LabelManagedComponent]) == strings.TrimSpace(componentId)
}

// facilityAddressTakenOver 判断设施地址是否被平台之外改过。
// 判据：标签里记录的"平台上次写入的摘要"与当前实际地址对不上。
func facilityAddressTakenOver(fac *facility.Facility) bool {
	if fac == nil {
		return false
	}
	want := strings.TrimSpace(fac.Labels[LabelManagedAddressDigest])
	if want == "" {
		return false // 没有摘要说明是早期/人工登记的设施，交由 LabelManagedComponent 判断
	}
	return want != addressDigest(fac.Address)
}

func addressDigest(address string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(address)))
	return hex.EncodeToString(sum[:])[:16]
}

func gatewayLabels(componentId, installId, address string) map[string]string {
	return map[string]string{
		LabelManagedComponent:     componentId,
		LabelManagedByInstall:     installId,
		LabelManagedAddressDigest: addressDigest(address),
	}
}

// mergeLabels 合并标签：**不能整表替换** —— 网关探测会把连通性结果写进 facility labels，
// 整表替换会把探测历史抹掉。
func mergeLabels(existing map[string]string, updates map[string]string) map[string]string {
	out := make(map[string]string, len(existing)+len(updates))
	for k, v := range existing {
		out[k] = v
	}
	for k, v := range updates {
		out[k] = v
	}
	return out
}

func buildCreateGatewayRequest(
	comp *systemcomponent.Component,
	rec *systemcomponent.InstallRecord,
	facilityNS, host string,
	port int,
	adminURL, dataURL, metricsURL, credentialSecretId string,
) *gateway.CreateGatewayRequest {
	enabled := true
	return &gateway.CreateGatewayRequest{
		EnvironmentId: rec.EnvironmentId,
		Namespace:     facilityNS,
		CreateBy:      operatorOr(rec.CreateBy),
		Name:          gatewayFacilityName(comp.Id, rec),
		Engine:        "apisix",
		ShareMode:     "shared",
		Protocol:      "http",
		Host:          host,
		Port:          port,
		Address:       adminURL,
		DataplaneURL:  dataURL,
		MetricsURL:    metricsURL,
		// 必须是 facility.AUTH_TYPE 的合法枚举值（none/password/token/cert/sso/other）；
		// APISIX 用的是 Admin API Key，归到 token。
		AuthType:           string(facility.AUTH_TOKEN),
		CredentialSecretId: credentialSecretId,
		Status:             "active",
		Enabled:            &enabled,
		Note:               fmt.Sprintf("由系统组件安装自动登记（install=%s, target_ns=%s）", rec.Id, rec.TargetNamespace),
		Labels:             gatewayLabels(comp.Id, rec.Id, adminURL),
	}
}

func updateGatewayFacility(
	ctx context.Context,
	fac *facility.Facility,
	comp *systemcomponent.Component,
	rec *systemcomponent.InstallRecord,
	facilityNS, host string,
	port int,
	adminURL, dataURL, metricsURL, credentialSecretId string,
) error {
	req := buildFacilityUpdateRequest(fac, comp, rec, facilityNS, host, port, adminURL, dataURL, metricsURL, credentialSecretId)
	if _, err := facility.GetService().UpdateFacility(ctx, req); err != nil {
		return fmt.Errorf("更新网关设施 %s: %w", fac.Id, err)
	}
	return nil
}

// buildFacilityUpdateRequest 构造设施更新请求（纯函数，便于单测）。
//
// **必须"先继承、再覆盖"**：UpdateFacility 的实现是整行 `Save(ins)`，
// 未带上的字段会被清空。真实踩到（后果是连锁的）：
//
//	kind 被清成 other   → 设施不再是网关 → 网关查询找不到它 → 重装时重复创建（"已存在"）
//	enabled 被清成 false → 设施被停用
func buildFacilityUpdateRequest(
	fac *facility.Facility,
	comp *systemcomponent.Component,
	rec *systemcomponent.InstallRecord,
	facilityNS, host string,
	port int,
	adminURL, dataURL, metricsURL, credentialSecretId string,
) *facility.UpdateFacilityRequest {
	req := facility.NewUpdateFacilityRequest(fac.Id)
	req.Namespace = facilityNS
	req.UpdateBy = operatorOr(rec.CreateBy)
	// 先原样继承已有规格
	req.UpdateFacilitySpec = fac.CreateFacilitySpec.UpdateFacilitySpec
	// 再只覆盖本次要改的地址字段与托管标签
	req.Host = host
	req.Port = port
	req.Address = adminURL
	req.DataplaneURL = dataURL
	req.MetricsURL = metricsURL
	// 凭证：有新引用才覆盖（否则保持继承 ✓，避免误清空人工绑定的凭证 ✗）
	if sid := strings.TrimSpace(credentialSecretId); sid != "" {
		req.CredentialSecretId = sid
	}
	req.Labels = mergeLabels(fac.Labels, gatewayLabels(comp.Id, rec.Id, adminURL))
	return req
}

func findGatewayFacility(ctx context.Context, namespace, environmentId, name string) (*gateway.Gateway, error) {
	q := gateway.NewQueryGatewayRequest()
	q.Namespace = namespace
	q.EnvironmentId = environmentId
	q.PageSize = listAllPageSize
	set, err := gateway.GetService().QueryGateway(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("查询网关设施: %w", err)
	}
	for _, g := range set.Items {
		if g != nil && g.Name == name {
			return g, nil
		}
	}
	return nil, nil
}

func atoiOr(v string, def int) int {
	if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n > 0 {
		return n
	}
	return def
}

// gatewayCredentialSecretName 网关凭证密钥名（环境内按设施名唯一）。
//
// 密钥名有字符集限制（只允许小写字母/数字/下划线，不允许连字符），
// 而设施名是带连字符的（shipdeck-apisix-gateway-xxx），必须规范化，否则创建被拒。
func gatewayCredentialSecretName(facilityName string) string {
	raw := strings.ToLower(strings.TrimSpace(facilityName)) + "-admin-key"
	var b strings.Builder
	for _, r := range raw {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	return b.String()
}

// resolveGatewayFacilitySecretID 决定网关设施的 `credential_secret_id` ✓。
//
// 声明了密钥（组件目录的 CredentialSecretName ✓）⇒ 直接引用**同一个密钥 Id** ✓：
// 轮换 Admin Key 时网关设施自动跟随 ✓，平台记录里也没有第二份明文副本 ✓。
// 只有未声明密钥的旧组件才退回"物化设施密钥"（兼容 ✓）。
func resolveGatewayFacilitySecretID(
	ctx context.Context,
	rec *systemcomponent.InstallRecord,
	facilityNS, facilityName, declaredSecretID, adminKey string,
) (string, error) {
	if sid := strings.TrimSpace(declaredSecretID); sid != "" {
		return sid, nil
	}
	return ensureGatewayCredential(ctx, rec, facilityNS, facilityName, adminKey)
}

// ensureGatewayCredential 幂等地把 Admin API Key 落成密钥，返回其 Id。
//
// 为什么必须落成密钥：CreateGateway 强制要求 credential_secret_id；
// 平台后续访问网关（探活、下发路由）都通过密钥服务取用该凭证。
func ensureGatewayCredential(ctx context.Context, rec *systemcomponent.InstallRecord, facilityNS, facilityName, adminKey string) (string, error) {
	key := strings.TrimSpace(adminKey)
	if key == "" {
		return "", fmt.Errorf("缺少 admin_key：网关设施需要凭证，无法登记")
	}
	name := gatewayCredentialSecretName(facilityName)
	svc := secret.GetService()

	created, err := svc.CreateSecret(ctx, buildGatewayCredentialSpec(rec, facilityNS, name, key))
	if err == nil && created != nil {
		return created.Id, nil
	}

	// 已存在则复用（重装/多次安装是常态，不能每次新建一个密钥）
	if existing, qerr := findSecretByName(ctx, facilityNS, name); qerr == nil && existing != nil {
		return existing.Id, nil
	}
	return "", fmt.Errorf("创建网关凭证密钥 %s: %w", name, err)
}

func findSecretByName(ctx context.Context, namespace, name string) (*secret.Secret, error) {
	q := secret.NewQuerySecretRequest()
	q.Namespace = namespace
	q.PageSize = listAllPageSize
	set, err := secret.GetService().QuerySecret(ctx, q)
	if err != nil {
		return nil, err
	}
	for _, it := range set.Items {
		if it != nil && it.SecretName == name {
			return it, nil
		}
	}
	return nil, nil
}

// resolveFacilityNamespace 取环境归属空间：设施与其凭证必须登记在这里，
// 否则会被平台的"仅环境归属空间可管理公共设施"授权规则拒绝。
func resolveFacilityNamespace(ctx context.Context, rec *systemcomponent.InstallRecord) (string, error) {
	if rec == nil {
		return "", fmt.Errorf("install record is required")
	}
	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(rec.EnvironmentId))
	if err != nil {
		return "", fmt.Errorf("查询环境 %s: %w", rec.EnvironmentId, err)
	}
	return facilityNamespaceFor(envNamespaceOf(env), rec.Namespace), nil
}

// envNamespaceOf 取环境的归属空间（nil 安全）。
func envNamespaceOf(env *environment.Environment) string {
	if env == nil {
		return ""
	}
	return strings.TrimSpace(env.Namespace)
}

// facilityNamespaceFor 决定设施与其凭证登记到哪个空间 —— **纯函数，便于单测**。
//
// 真实踩点：设施登记在平台空间（system）时被授权规则拒绝：
//
//	访问未授权: 仅环境归属空间可管理公共设施
//
// 所以必须以**环境归属空间**为准；环境没记归属空间时才退回安装记录的空间
// （宁可登记到次优空间，也不要因为拿不到空间而阻断安装）。
func facilityNamespaceFor(envNamespace, installNamespace string) string {
	if ns := strings.TrimSpace(envNamespace); ns != "" {
		return ns
	}
	return strings.TrimSpace(installNamespace)
}

// buildGatewayCredentialSpec 构造网关凭证密钥（纯函数，便于单测）。
//
// 三条硬约束（都是真实踩过的）：
//  1. domain 必须是 ops —— 平台按 DOMAIN_OPS 读取设施凭证；
//  2. 名字必须规范化 —— 密钥名只允许小写字母/数字/下划线，设施名里的连字符会被拒；
//  3. 值必须是安装参数里的 admin_key —— 平台后续探活/下发路由都用它。
func buildGatewayCredentialSpec(
	rec *systemcomponent.InstallRecord,
	facilityNS, facilityName, adminKey string,
) *secret.CreateSecretSpec {
	spec := secret.NewCreateSecretSpec()
	spec.Namespace = strings.TrimSpace(facilityNS)
	spec.SecretName = gatewayCredentialSecretName(facilityName)
	spec.CreateBy = operatorOr(rec.CreateBy)
	spec.Domain = secret.DOMAIN_OPS
	spec.SecretKind = "general"
	spec.SecretValue = strings.TrimSpace(adminKey)
	spec.SecretDesc = "系统组件安装自动创建的网关 Admin API 密钥"
	spec.SecretLabel = map[string]string{"kind": "gateway", "component_id": rec.ComponentId}
	return spec
}
