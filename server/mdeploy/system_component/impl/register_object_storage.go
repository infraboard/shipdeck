package impl

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
	"github.com/infraboard/shipdeck/server/flow/secret"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

// RegisterComponentFacility 按组件声明的 facility_kind 分派登记驱动。
//
// 这样"组件产出什么设施"由**目录声明**决定，而不是在安装流程里写死某一种组件：
// 新增组件只要声明 facility_kind 并实现对应驱动，安装流程不需要改。
func RegisterComponentFacility(ctx context.Context, installId string) (*RegisterResult, error) {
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
	switch strings.TrimSpace(comp.FacilityKind) {
	case "":
		// 该组件不产出设施（例如消息队列）：不是错误，安装照常算成功
		return nil, nil
	case string(facility.KIND_GATEWAY):
		return RegisterGatewayFacility(ctx, installId)
	case string(facility.KIND_OBJECT_STORAGE):
		return RegisterObjectStorageFacility(ctx, installId)
	case string(facility.KIND_DATABASE):
		return RegisterDatabaseFacility(ctx, installId)
	case string(facility.KIND_AGENT):
		// agent 是**外拨**组件：不探活、地址取集群内 Service DNS ✓（见 RegisterAgentFacility ✓）
		return RegisterAgentFacility(ctx, installId)
	case string(facility.KIND_CACHE), string(facility.KIND_MQ),
		string(facility.KIND_SERVICE_REGISTRY), string(facility.KIND_SECRET_STORE),
		string(facility.KIND_OTHER):
		// 这几类都是"一个地址 + 一个可选凭证 + 一种探活"，
		// 由组件**声明**探活方式与凭证参数，驱动不需要为每个组件写分支
		return RegisterSimpleFacility(ctx, installId)
	default:
		return nil, fmt.Errorf("组件 %s 声明了设施类型 %q，但没有对应的登记驱动", comp.Id, comp.FacilityKind)
	}
}

// RegisterObjectStorageFacility 登记对象存储设施（S3 兼容，如 MinIO）。
//
// 骨架刻意与网关驱动保持一致：**先探活再登记**、登记到环境归属空间、
// 托管标签与接管语义、更新走"先继承再覆盖"—— 只把端口语义与凭证形态换掉。
// 两条驱动共享同一套纪律，才不会出现"网关那边修过的坑、这边又踩一次"。
func RegisterObjectStorageFacility(ctx context.Context, installId string) (*RegisterResult, error) {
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
	if comp.FacilityKind != string(facility.KIND_OBJECT_STORAGE) {
		return nil, nil
	}
	params := systemcomponent.Params(rec.Params)

	spec, err := resolveGatewayAddress(ctx, rec, params)
	if err != nil {
		return nil, err
	}
	// 主端口即 S3 API（组件把 s3_port 映射到了 admin_port 语义上）
	s3URL, err := spec.AdminURL()
	if err != nil {
		return nil, err
	}
	consoleURL, err := spec.DataplaneURL()
	if err != nil {
		return nil, err
	}
	host, port, err := spec.HostPort()
	if err != nil {
		return nil, err
	}

	// 先探活：探不通就不登记（MinIO 自带 /minio/health/live）
	probeURL := strings.TrimRight(s3URL, "/") + systemcomponent.MinioS3URLPath
	if err := probeHTTP(ctx, probeURL); err != nil {
		return nil, fmt.Errorf("对象存储探活失败（%s），暂不登记设施：%w", probeURL, err)
	}

	facilityNS, err := resolveFacilityNamespace(ctx, rec)
	if err != nil {
		return nil, err
	}
	name := componentFacilityName(comp.Id, rec)
	out := &RegisterResult{Name: name, Address: s3URL, DataplaneURL: consoleURL, Namespace: facilityNS, Managed: true}

	// 凭证：root 访问密钥与密钥（对象存储的"密钥对"）
	//
	// **从组件声明的密钥取密** ✓（唯一入口，见 credential.go ✓）：
	// secret_key 是主值（secret_value ✓）、access_key 是附加字段（metadata ✓）。
	cred, err := loadComponentCredential(ctx, rec, comp, params)
	if err != nil {
		return nil, err
	}
	if cred == nil {
		return nil, fmt.Errorf("组件 %s 没有可用对象存储凭证，无法登记", comp.Id)
	}
	// 声明了密钥 ⇒ 直接引用**同一个密钥 Id** ✓（轮换自动跟随 ✓、零明文 ✓）；
	// 读取侧（BuildObjectStorageAccess ✓）已支持"主值 + metadata.access_key"的组件密钥形态 ✓。
	secretID := cred.facilityCredentialSecretId()
	if secretID == "" {
		if strings.TrimSpace(cred.Value) == "" {
			return nil, fmt.Errorf("组件 %s 的对象存储凭证为空，无法登记", comp.Id)
		}
		credValue, err := json.Marshal(map[string]string{
			"access_key": cred.fieldOf("access_key", "root_user", params),
			"secret_key": strings.TrimSpace(cred.Value),
		})
		if err != nil {
			return nil, err
		}
		secretID, err = ensureFacilityCredential(ctx, rec, facilityNS, name, string(credValue),
			map[string]string{"kind": "object_storage", "component_id": comp.Id})
		if err != nil {
			return nil, err
		}
	}

	existing, err := findFacilityByName(ctx, facilityNS, rec.EnvironmentId, name)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		out.FacilityId = existing.Id
		req := facility.NewUpdateFacilityRequest(existing.Id)
		req.Namespace = facilityNS
		req.UpdateBy = operatorOr(rec.CreateBy)
		// 先原样继承，再覆盖要改的字段（UpdateFacility 是整行 Save，漏字段会被清空）
		req.UpdateFacilitySpec = existing.CreateFacilitySpec.UpdateFacilitySpec
		req.Kind = facility.KIND_OBJECT_STORAGE
		req.Host = host
		req.Port = port
		req.Address = s3URL
		req.DataplaneURL = consoleURL
		req.CredentialSecretId = secretID
		req.Labels = mergeLabels(existing.Labels, map[string]string{
			LabelManagedComponent: comp.Id,
			LabelManagedByInstall: rec.Id,
		})
		req.Status = facility.STATUS_ACTIVE
		if _, err := facility.GetService().UpdateFacility(ctx, req); err != nil {
			return nil, fmt.Errorf("更新对象存储设施 %s: %w", existing.Id, err)
		}
		out.Message = "设施已存在且由本组件管理：已同步地址与凭证"
		return out, nil
	}

	spec2 := facility.NewCreateFacilityRequest()
	spec2.Namespace = facilityNS
	spec2.Name = name
	spec2.Kind = facility.KIND_OBJECT_STORAGE
	spec2.Provider = comp.AppName
	spec2.Host = host
	spec2.Port = port
	spec2.Address = s3URL
	spec2.DataplaneURL = consoleURL
	spec2.CredentialSecretId = secretID
	spec2.EnvironmentId = rec.EnvironmentId
	spec2.CreateBy = operatorOr(rec.CreateBy)
	spec2.Note = comp.Description
	spec2.Labels = map[string]string{
		LabelManagedComponent: comp.Id,
		LabelManagedByInstall: rec.Id,
	}
	created, err := facility.GetService().CreateFacility(ctx, spec2)
	if err != nil {
		return nil, fmt.Errorf("创建对象存储设施 %s: %w", name, err)
	}
	out.FacilityId = created.Id
	out.Message = "已自动登记对象存储设施"
	return out, nil
}

// probeHTTP 轻量探活：2xx/3xx 视为可达。
func probeHTTP(ctx context.Context, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return nil
	}
	return fmt.Errorf("healthcheck HTTP %d", resp.StatusCode)
}

// findFacilityByName 按「环境归属空间 + 环境 + 名字」找已有设施（非网关类型用）。
func findFacilityByName(ctx context.Context, namespace, environmentId, name string) (*facility.Facility, error) {
	q := facility.NewQueryFacilityRequest()
	q.Namespace = namespace
	q.EnvironmentId = environmentId
	q.PageSize = listAllPageSize
	set, err := facility.GetService().QueryFacility(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("查询设施: %w", err)
	}
	for _, f := range set.Items {
		if f != nil && f.Name == name {
			return f, nil
		}
	}
	return nil, nil
}

// componentFacilityName 组件产出的设施名（环境内按组件 + 落点唯一）。
func componentFacilityName(componentId string, rec *systemcomponent.InstallRecord) string {
	return gatewayFacilityName(componentId, rec)
}

// ensureFacilityCredential 幂等地把设施凭证落成密钥，返回其 Id。
//
// 与网关凭证同源：设施凭证属**运维域**（平台按 DOMAIN_OPS 读取），
// 名字受字符集限制，已存在则复用而不是每次新建。
func ensureFacilityCredential(
	ctx context.Context,
	rec *systemcomponent.InstallRecord,
	facilityNS, facilityName, value string,
	labels map[string]string,
) (string, error) {
	if strings.TrimSpace(value) == "" {
		// 允许无凭证设施（例如内网消息队列）：登记但 credential_secret_id 留空。
		// 不在这里报错 —— 是否允许匿名访问由组件目录声明决定。
		return "", nil
	}
	name := gatewayCredentialSecretName(facilityName)
	svc := secret.GetService()

	spec := secret.NewCreateSecretSpec()
	spec.Namespace = strings.TrimSpace(facilityNS)
	spec.SecretName = name
	spec.CreateBy = operatorOr(rec.CreateBy)
	spec.Domain = secret.DOMAIN_OPS
	spec.SecretKind = "general"
	spec.SecretValue = value
	spec.SecretDesc = "系统组件安装自动创建的设施凭证"
	spec.SecretLabel = labels
	created, err := svc.CreateSecret(ctx, spec)
	if err == nil && created != nil {
		return created.Id, nil
	}
	if existing, qerr := findSecretByName(ctx, facilityNS, name); qerr == nil && existing != nil {
		return existing.Id, nil
	}
	return "", fmt.Errorf("创建设施凭证密钥 %s: %w", name, err)
}
