package impl

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
	"github.com/infraboard/shipdeck/server/pkg/clusterproxy"
)

// genericFacilitySpec 非网关类设施的登记参数。
//
// 网关有专门的 CreateGateway 服务；对象存储/数据库/密钥库这些走通用设施接口，
// 它们的差别只有：**地址怎么来、怎么探活、凭证长什么样**。
// 把骨架抽出来共用，避免"网关那边修过的坑，第三个驱动又踩一次"。
type genericFacilitySpec struct {
	Kind         facility.KIND
	SecretKind   string
	Address      string // 主地址（登记到设施上的那个）
	DataplaneURL string // 副地址（可空）
	Host         string
	Port         int
	// CredentialSecretId 凭证**引用的密钥 Id** ✓（组件声明的凭证密钥 ✓）。
	//
	// 优先于 Credential：登记时直接写这个 Id ⇒ 轮换密钥自动跟随 ✓、平台零明文 ✓。
	CredentialSecretId string
	// Credential 凭证内容（JSON 字符串）—— **兼容路径** ✓：
	// 组件只声明了 CredentialParam（凭证仍在安装参数里）时，才由登记流程物化成设施密钥。
	Credential string
}

// RegisterGenericFacility 登记（或更新）一个非网关类公共设施。
//
// 纪律与网关驱动一致：**先探活再登记**、登记到环境归属空间、
// 托管标签与接管语义、更新走"先继承再覆盖"（UpdateFacility 是整行 Save）。
func RegisterGenericFacility(
	ctx context.Context,
	rec *systemcomponent.InstallRecord,
	comp *systemcomponent.Component,
	spec genericFacilitySpec,
	probe func(ctx context.Context) error,
) (*RegisterResult, error) {
	if rec == nil || comp == nil {
		return nil, fmt.Errorf("install record and component are required")
	}
	if strings.TrimSpace(spec.Address) == "" {
		return nil, fmt.Errorf("设施地址为空，无法登记")
	}

	// 先探活：探不通就不登记（地址登记了却连不上，比不登记更糟）
	if probe != nil {
		if err := probe(ctx); err != nil {
			return nil, fmt.Errorf("设施探活失败（%s），暂不登记：%w", spec.Address, err)
		}
	}

	facilityNS, err := resolveFacilityNamespace(ctx, rec)
	if err != nil {
		return nil, err
	}
	name := componentFacilityName(comp.Id, rec)
	out := &RegisterResult{
		Name:         name,
		Address:      spec.Address,
		DataplaneURL: spec.DataplaneURL,
		Namespace:    facilityNS,
		Managed:      true,
		FacilityKind: string(spec.Kind),
	}

	// 凭证：**组件声明了密钥就直引用同一个密钥 Id** ✓（轮换自动跟随 ✓、平台零明文 ✓）；
	// 只有早期"凭证仍在安装参数里"的组件才物化成设施密钥（兼容路径 ✓）。
	secretID := strings.TrimSpace(spec.CredentialSecretId)
	if secretID == "" {
		var err error
		secretID, err = ensureFacilityCredential(ctx, rec, facilityNS, name, spec.Credential,
			map[string]string{"kind": strings.ToLower(string(spec.Kind)), "component_id": comp.Id})
		if err != nil {
			return nil, err
		}
	}

	existing, err := findFacilityByName(ctx, facilityNS, rec.EnvironmentId, name)
	if err != nil {
		return nil, err
	}
	labels := map[string]string{
		LabelManagedComponent: comp.Id,
		LabelManagedByInstall: rec.Id,
	}
	if existing != nil {
		out.FacilityId = existing.Id
		req := facility.NewUpdateFacilityRequest(existing.Id)
		req.Namespace = facilityNS
		req.UpdateBy = operatorOr(rec.CreateBy)
		// 先原样继承，再覆盖要改的字段（整行 Save，漏字段会被清空）
		req.UpdateFacilitySpec = existing.CreateFacilitySpec.UpdateFacilitySpec
		req.Kind = spec.Kind
		req.Host = spec.Host
		req.Port = spec.Port
		req.Address = spec.Address
		req.DataplaneURL = spec.DataplaneURL
		req.CredentialSecretId = secretID
		req.Labels = mergeLabels(existing.Labels, labels)
		req.Status = facility.STATUS_ACTIVE
		if _, err := facility.GetService().UpdateFacility(ctx, req); err != nil {
			return nil, fmt.Errorf("更新设施 %s: %w", existing.Id, err)
		}
		out.Message = "设施已存在且由本组件管理：已同步地址与凭证"
		return out, nil
	}

	spec2 := facility.NewCreateFacilityRequest()
	spec2.Namespace = facilityNS
	spec2.Name = name
	spec2.Kind = spec.Kind
	spec2.Provider = comp.AppName
	spec2.Host = spec.Host
	spec2.Port = spec.Port
	spec2.Address = spec.Address
	spec2.DataplaneURL = spec.DataplaneURL
	spec2.CredentialSecretId = secretID
	spec2.EnvironmentId = rec.EnvironmentId
	spec2.CreateBy = operatorOr(rec.CreateBy)
	spec2.Note = comp.Description
	spec2.Labels = labels
	created, err := facility.GetService().CreateFacility(ctx, spec2)
	if err != nil {
		return nil, fmt.Errorf("创建设施 %s: %w", name, err)
	}
	out.FacilityId = created.Id
	out.Message = "已自动登记设施"
	return out, nil
}

// probeTCP 非 HTTP 设施的探活（数据库、消息队列、密钥库的控制端口…）。
//
// 不能一律用 HTTP 探活：数据库的"可用"是**端口能建连**，
// 拿 HTTP 去探只会永远失败（真实需求来自 MySQL 组件）。
func probeTCP(host string, port int) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		addr := net.JoinHostPort(strings.TrimSpace(host), fmt.Sprintf("%d", port))
		d := net.Dialer{Timeout: 8 * time.Second}
		conn, err := d.DialContext(ctx, "tcp", addr)
		if err != nil {
			return fmt.Errorf("TCP 连接 %s 失败: %w", addr, err)
		}
		_ = conn.Close()
		return nil
	}
}

// componentProbe 组件登记前的探活 ✓ —— **"谁在观测"只在这一处表达** ✓。
//
// 与 `traffic/backend_probe.go` 同一条规则 ✓（见 docs/CLUSTER_AGENT_ARCHITECTURE.md §9/§10 ✓）：
//   - 集群内地址（`<svc>.<ns>` / `<svc>.<ns>.svc` / ClusterIP ✓）⇒ 由**集群内 agent** 判定 ✓；
//     平台本机探测对这类地址**必然误判** ✗ —— 真实踩到（2026-10-07 ✓）：
//     给网关登记 `cluster_ip` 设施时报
//     `dial tcp: lookup etcd.shipdeck-gateway.svc: no such host` ✗ ⇒ **设施登记不上** ✗
//     （而地址本身是对的 ✓ —— 是"谁在观测"选错了 ✗）。
//   - 其余（本机 / 域名 / 公网 ✓）⇒ 平台本机探测 ✓。
func componentProbe(ctx context.Context, environmentID, address, protocol, path string) func(context.Context) error {
	if kind, err := clusterproxy.ClassifyAddress(address); err == nil && kind == clusterproxy.AddressClusterInternal {
		return func(pctx context.Context) error {
			clusterID, err := clusterproxy.ResolveClusterID(pctx, environmentID)
			if err != nil {
				return fmt.Errorf("集群内地址 %s 需要集群内视角判定，但环境 %s 解析不到集群身份: %w", address, environmentID, err)
			}
			res, err := clusterproxy.Get().Probe(pctx, clusterID, clusterproxy.Target{
				Address:  address,
				Protocol: protocol,
				Path:     path,
			})
			if err != nil {
				// 无法判定 ≠ 不可达 ✓：如实报"取不到集群内结论" ✓，不要假装连不上 ✗。
				return err
			}
			if res == nil || !res.Reachable {
				reason := "集群内判定不可达"
				if res != nil && strings.TrimSpace(res.Reason) != "" {
					reason = res.Reason
				}
				return fmt.Errorf("集群内探测 %s 不可达: %s", address, reason)
			}
			return nil
		}
	}
	if strings.EqualFold(strings.TrimSpace(protocol), "http") {
		url := address
		if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
			url = "http://" + url
		}
		if p := strings.TrimSpace(path); p != "" && p != "/" {
			url = strings.TrimRight(url, "/") + "/" + strings.TrimLeft(p, "/")
		}
		return func(pctx context.Context) error { return probeHTTP(pctx, url) }
	}
	host, port, err := clusterproxy.SplitHostPort(address)
	if err != nil {
		return func(context.Context) error { return fmt.Errorf("地址不完整: %s", address) }
	}
	p, _ := strconv.Atoi(port)
	return probeTCP(host, p)
}

// RegisterDatabaseFacility 登记数据库设施（MySQL 等）。
func RegisterDatabaseFacility(ctx context.Context, installId string) (*RegisterResult, error) {
	rec, comp, params, err := loadComponentInstall(ctx, installId, facility.KIND_DATABASE)
	if err != nil || rec == nil {
		return nil, err
	}

	spec, err := resolveGatewayAddress(ctx, rec, params)
	if err != nil {
		return nil, err
	}
	host, port, err := spec.HostPort()
	if err != nil {
		return nil, err
	}
	// 数据库地址是 **host:port**，不是 URL：
	// AddressSpec.AdminURL 给的是 http://… —— 对数据库是错的语义
	// （客户端拿这个地址连不上，人看到也会误解）。
	addr := net.JoinHostPort(host, fmt.Sprintf("%d", port))

	// 凭证：root 口令（用户名固定 root，数据库组件的约定）
	// **从组件声明的密钥取密** ✓（唯一入口，见 credential.go ✓）
	cred, err := loadComponentCredential(ctx, rec, comp, params)
	if err != nil {
		return nil, err
	}
	if cred == nil {
		return nil, fmt.Errorf("组件 %s 没有可用的数据库凭证，无法登记", comp.Id)
	}
	spec2 := genericFacilitySpec{Kind: facility.KIND_DATABASE, Address: addr, Host: host, Port: port}
	// 声明了密钥 ⇒ 直接引用密钥 Id ✓；否则物化（兼容旧组件 ✓）
	if sid := cred.facilityCredentialSecretId(); sid != "" {
		spec2.CredentialSecretId = sid
	} else {
		if strings.TrimSpace(cred.Value) == "" {
			return nil, fmt.Errorf("组件 %s 的数据库凭证为空，无法登记", comp.Id)
		}
		spec2.Credential = fmt.Sprintf(`{"username":"root","password":%q}`, strings.ReplaceAll(cred.Value, `"`, `\"`))
	}

	return RegisterGenericFacility(ctx, rec, comp, spec2, probeTCP(host, port))
}

// loadComponentInstall 载入安装记录与组件，并校验设施类型。
// 返回 (nil, nil, ...) 表示该组件不产出这类设施（调用方直接返回）。
func loadComponentInstall(
	ctx context.Context,
	installId string,
	wantKind facility.KIND,
) (*systemcomponent.InstallRecord, *systemcomponent.Component, systemcomponent.Params, error) {
	if strings.TrimSpace(installId) == "" {
		return nil, nil, nil, fmt.Errorf("install id is required")
	}
	rec, err := DescribeInstall(ctx, installId)
	if err != nil {
		return nil, nil, nil, err
	}
	if rec == nil {
		return nil, nil, nil, fmt.Errorf("安装记录 %s 不存在", installId)
	}
	comp, err := systemcomponent.Describe(rec.ComponentId)
	if err != nil {
		return nil, nil, nil, err
	}
	if comp.FacilityKind != string(wantKind) {
		return nil, comp, nil, nil
	}
	return rec, comp, systemcomponent.Params(rec.Params), nil
}

// RegisterSimpleFacility 登记"简单设施"（缓存 / 消息 / 注册中心 / 其它）。
//
// 与前几个驱动的区别：它的行为**完全由组件声明驱动** ——
// 设施类型、探活方式、凭证参数都来自目录，所以新增这类组件只需加清单与目录项，
// 不必再写一份登记代码（这是把第三种差异"数据化"之后的收益）。
func RegisterSimpleFacility(ctx context.Context, installId string) (*RegisterResult, error) {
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
		return nil, nil
	}
	params := systemcomponent.Params(rec.Params)

	spec, err := resolveGatewayAddress(ctx, rec, params)
	if err != nil {
		return nil, err
	}
	host, port, err := spec.HostPort()
	if err != nil {
		return nil, err
	}

	// 探活：按组件声明选（默认 TCP —— 缓存/消息/注册中心都不是 HTTP）
	// **传输方式由 `componentProbe` 统一决定** ✓（集群内地址经集群 agent 判定 ✓，见 §10）
	protocol := "tcp"
	probePath := "/"
	if strings.EqualFold(strings.TrimSpace(comp.ProbeKind), "http") {
		probePath = pathOr(comp.ProbePath, "/")
		protocol = "http"
	}
	address := net.JoinHostPort(host, fmt.Sprintf("%d", port))
	if protocol == "http" {
		address = fmt.Sprintf("http://%s", address)
	}
	probe := componentProbe(ctx, rec.EnvironmentId, address, protocol, probePath)

	// 凭证：**统一从组件声明的密钥取密** ✓（见 credential.go ✓）。
	// 没声明凭证的组件（如内网消息队列）登记为无凭证设施 ✓。
	cred, err := loadComponentCredential(ctx, rec, comp, params)
	if err != nil {
		return nil, err
	}
	spec2 := genericFacilitySpec{
		Kind:    facility.KIND(strings.TrimSpace(comp.FacilityKind)),
		Address: address,
		Host:    host,
		Port:    port,
	}
	switch {
	case cred == nil:
		// 该组件不声明凭证：登记为无凭证设施（是否允许匿名访问由目录声明决定 ✓）
	case cred.facilityCredentialSecretId() != "":
		// 声明了密钥 ⇒ 直接引用密钥 Id ✓（轮换自动跟随 ✓、零明文 ✓）
		spec2.CredentialSecretId = cred.facilityCredentialSecretId()
	case strings.TrimSpace(cred.Value) == "":
		return nil, fmt.Errorf("组件 %s 声明了凭证但取到空值，无法登记", comp.Id)
	default:
		spec2.Credential = fmt.Sprintf("{\"password\":%q}", strings.ReplaceAll(cred.Value, "\"", "\\\""))
	}

	return RegisterGenericFacility(ctx, rec, comp, spec2, probe)
}

// RegisterAgentFacility 登记集群内 agent 设施（kind=agent ✓，每环境一条 ✓）。
//
// 与其它组件的两处本质差异，都由 agent 的定义决定（见 component.go 的 shipdeckAgent ✓）：
//  1. **外拨组件**（comp.Outbound ✓）：平台无需入向到达它 ⇒ **不探活** ✗ ——
//     拿 HTTP/TCP 去探只会永远失败，会把"装好了"误判成"登记失败" ✗；
//  2. 地址是**集群内 Service DNS** ✓（agent 的 /healthz 只对集群内开放 ✓），
//     仅作台账信息 —— 平台与 agent 真正通信走的是 **agent 主动建立的外拨通道** ✓。
//
// 凭证**直接引用组件声明的密钥** ✓（`shipdeck_agent_key`，由平台在密钥管理里维护 ✓）：
// 设施记录里只有密钥 Id、没有明文 ✓，且与 agent 实际使用的凭据**同源** ✓。
func RegisterAgentFacility(ctx context.Context, installId string) (*RegisterResult, error) {
	rec, comp, params, err := loadComponentInstall(ctx, installId, facility.KIND_AGENT)
	if err != nil || rec == nil {
		return nil, err
	}

	// 定位声明了 Service 的那一步（agent 只有一个工作负载 ✓）：
	// 不复用"暴露方式"那套推导 —— agent 没有 exposure_mode 参数 ✓，且外拨不需要暴露 ✓。
	entry, err := findEntryWorkload(ctx, rec, systemcomponent.EXPOSURE_MODE(""))
	if err != nil {
		return nil, err
	}
	targetNS := strings.TrimSpace(rec.TargetNamespace)
	if targetNS == "" {
		targetNS = strings.TrimSpace(params["namespace"])
	}
	port := atoiOr(params["http_port"], 8848)
	address := fmt.Sprintf("http://%s.%s.svc:%d", entry.ServiceName, targetNS, port)

	cred, err := loadComponentCredential(ctx, rec, comp, params)
	if err != nil {
		return nil, err
	}
	spec := genericFacilitySpec{
		Kind:    facility.KIND_AGENT,
		Address: address,
		Host:    entry.ServiceName,
		Port:    port,
	}
	switch {
	case cred == nil:
		// 未声明凭证（不应发生：agent 声明了 shipdeck_agent_key ✓）
	case cred.facilityCredentialSecretId() != "":
		// 声明了密钥 ⇒ 直接引用密钥 Id ✓（轮换自动跟随 ✓、平台零明文 ✓）
		spec.CredentialSecretId = cred.facilityCredentialSecretId()
	case strings.TrimSpace(cred.Value) != "":
		spec.Credential = fmt.Sprintf("{\"agent_key\":%q}", strings.ReplaceAll(cred.Value, "\"", "\\\""))
	default:
		return nil, fmt.Errorf("组件 %s 声明了凭证但取到空值，无法登记", comp.Id)
	}

	// 外拨组件：平台不探活（探不通不代表不能用 ✓）——登记成功 = 已被平台纳管 ✓
	out, err := RegisterGenericFacility(ctx, rec, comp, spec, nil)
	if err != nil {
		return nil, err
	}

	// **A26**：把 agent 与**本环境的集群**绑定（`label.cluster_ref = <k8s 设施 Id>` ✓）。
	//
	// 与 Probe 同一个解析 ✓（`clusterproxy.ResolveClusterID` ✓），不在这里另算一遍 ✗。
	// 失败**不推翻已完成的登记** ✓：设施确实登记好了 ✓，绑定问题如实写进登记消息 ✓
	// （安装流程把 `RegisterMessage` 原样透出 ✓ ⇒ 用户看得到 ✓，不静默 ✗）。
	bindNote, bindErr := clusterproxy.BindAgentToCluster(ctx, rec.EnvironmentId, cred.agentID())
	appendRegisterNote(out, bindNote, bindErr)
	return out, nil
}

// agentID 取凭证密钥 metadata 里的 agent 身份 ✓（唯一来源，见 BindAgentToCluster 注释 ✓）。
func (c *componentCredential) agentID() string {
	if c == nil || c.Metadata == nil {
		return ""
	}
	return strings.TrimSpace(c.Metadata["agent_id"])
}

// appendRegisterNote 把一条附加说明并入登记结果 ✓（失败**不吞** ✓，但也不推翻登记 ✓）。
//
// 为什么不让调用方直接 return err ✓：设施已经建好并关联到安装记录 ✓，
// 把整体判成"登记失败"会让 `FacilityId` 丢失 ✗（`install.go` 的 rerr 分支即如此 ✓）。
func appendRegisterNote(out *RegisterResult, note string, err error) {
	if out == nil {
		return
	}
	switch {
	case err != nil:
		note = fmt.Sprintf("集群绑定未完成：%s", err.Error())
	case strings.TrimSpace(note) == "":
		return
	}
	if strings.TrimSpace(out.Message) == "" {
		out.Message = note
		return
	}
	out.Message = out.Message + "；" + note
}

func pathOr(v, def string) string {
	if s := strings.TrimSpace(v); s != "" {
		return s
	}
	return def
}
