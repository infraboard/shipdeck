package impl

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/secret"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

// 组件凭证的**唯一入口** ✓。
//
// 为什么必须有这一层（真实缺口 ✓）：组件凭证原来有**四处**各自从安装参数里取 ✗
// （网关 / 数据库 / 对象存储 / 简单设施），于是"敏感值改走密钥管理"要在四处分别改，
// 漏一处就会出现"配置文件已经引用密钥、设施登记却还在读参数"✗ ——
// 而参数一旦不再承载明文，那一处就静默拿到空串（登记被跳过或登记成空凭证 ✗）。
//
// 现在的分工是**一处定义、两处消费** ✓：
//   - `ensureComponentCredentialSecret`：安装时把凭证**落成密钥** ✓（配置块与设施登记共用同一个 ✓）；
//   - `loadComponentCredential`：登记时**从密钥取密** ✓（不再看安装参数 ✓）。
//
// 安装参数只是**首次创建密钥的种子** ✓：密钥已存在就复用 ⇒ 轮换在密钥管理里做 ✓，
// 改安装参数不会悄悄改掉线上凭证 ✓。

// componentCredential 一个组件生效的凭证。
type componentCredential struct {
	// SecretName 来源密钥名（来自密钥管理时非空）
	SecretName string
	// SecretId 来源密钥 Id ✓（登记设施时作为 credential_secret_id 直接引用 ✓）
	//
	// 为什么必须带 Id：设施不该**再复制一份**凭证到自己的密钥里 ✗ ——
	// 复制品不会跟着轮换走（轮换组件密钥后设施仍是旧值 ✗）。
	// 直接引用同一个密钥 Id ⇒ 轮换自动跟随 ✓，平台记录里也只有引用、没有明文 ✓。
	SecretId string
	// Value 主凭证值（口令 / token / Admin Key / 对象存储的 secret_key）
	Value string
	// Metadata 附加字段（如对象存储的 access_key ✓）
	Metadata map[string]string
	// FromSecret true 表示取自密钥管理（而不是安装参数）
	FromSecret bool
}

// ensureComponentCredentialSecret 幂等地把组件凭证落成**与部署单元同空间**的密钥 ✓。
//
// 空间必须一致（真实踩到 ✓）：平台只在**部署单元所在空间**里解析配置里的
// `${secret:name}`（`getSecretByName` 是 `WHERE namespace = ?`，没有跨空间回退 ✗），
// 而设施凭证原来建在**环境归属空间**（default ✗）、单元却在 system ✓
// ⇒ 配置块引用它必然解析失败 ✗。所以这里按 `in.Namespace`（平台空间）建 ✓。
//
// 已存在则**复用**：密钥是凭证的真相来源 ✓，轮换走密钥管理 ✓；
// 安装参数只在首次创建时生效 ✓（避免"重装时改个参数就把线上凭证悄悄换掉" ✗）。
//
// 没有种子值（如 agent：密钥由平台在别处维护 ✓）时**什么都不做** ✓ ——
// 不建空密钥；真缺密钥时由引用解析阶段明确报错（比静默建一个空凭证安全 ✓）。
func ensureComponentCredentialSecret(
	ctx context.Context,
	in InstallTarget,
	comp *systemcomponent.Component,
	params systemcomponent.Params,
) error {
	if comp == nil {
		return nil
	}
	name := strings.TrimSpace(comp.CredentialSecretName)
	if name == "" {
		return nil
	}
	value := strings.TrimSpace(params[strings.TrimSpace(comp.CredentialParam)])
	if value == "" {
		return nil
	}
	ns := strings.TrimSpace(in.Namespace)
	if ns == "" {
		return fmt.Errorf("空间为空，无法创建组件 %s 的凭证密钥 %s", comp.Id, name)
	}

	// 已存在 ⇒ 复用（幂等：重装是常态，不能每次新建一个密钥）
	if existing, err := findSecretByName(ctx, ns, name); err != nil {
		return err
	} else if existing != nil {
		return nil
	}

	spec, err := buildComponentCredentialSpec(in, comp, params)
	if err != nil {
		return err
	}
	if _, err := secret.GetService().CreateSecret(ctx, spec); err != nil {
		// 并发安装可能撞唯一键：已存在就仍算成功（与网关凭证同一处理 ✓）
		if existing, qerr := findSecretByName(ctx, ns, name); qerr == nil && existing != nil {
			return nil
		}
		return fmt.Errorf("创建组件凭证密钥 %s（空间 %s）: %w", name, ns, err)
	}
	return nil
}

// buildComponentCredentialSpec 构造组件凭证密钥（**纯函数**，便于单测 ✓）。
//
// 三条硬约束（都是真实踩到的 ✓）：
//  1. domain 必须是 **ops** —— 部署侧解析 `${secret:…}` 时按 DOMAIN_OPS 强校验，
//     域不对会在部署时才报错（而不是安装时）✗；
//  2. 名字必须是组件声明的**固定名** ✓（带落点后缀的名字跨不了空间 ✗，见 component.go ✓）；
//  3. 空间必须是**部署单元所在空间** ✓（平台按 `WHERE namespace = ?` 查，没有跨空间回退 ✗）。
func buildComponentCredentialSpec(
	in InstallTarget,
	comp *systemcomponent.Component,
	params systemcomponent.Params,
) (*secret.CreateSecretSpec, error) {
	if comp == nil {
		return nil, fmt.Errorf("component is nil")
	}
	name := strings.TrimSpace(comp.CredentialSecretName)
	if name == "" {
		return nil, fmt.Errorf("组件 %s 没有声明 CredentialSecretName", comp.Id)
	}
	value := strings.TrimSpace(params[strings.TrimSpace(comp.CredentialParam)])
	if value == "" {
		return nil, fmt.Errorf("组件 %s 缺少凭证参数 %s 的值，无法创建密钥 %s", comp.Id, comp.CredentialParam, name)
	}
	spec := secret.NewCreateSecretSpec()
	spec.Namespace = strings.TrimSpace(in.Namespace)
	spec.SecretName = name
	spec.CreateBy = operatorOr(in.Operator)
	spec.Domain = secret.DOMAIN_OPS
	spec.SecretKind = "general"
	spec.SecretValue = value
	spec.SecretDesc = fmt.Sprintf("系统组件 %s 的凭证（由安装流程自动创建；配置文件按 ${secret:%s} 引用）", comp.Id, name)
	spec.SecretLabel = map[string]string{"kind": "system_component", "component_id": comp.Id}
	if md := credentialMetadata(comp, params); len(md) > 0 {
		spec.MetaData = md
	}
	return spec, nil
}

// credentialMetadata 凭证密钥的附加 metadata（metadata key → 安装参数值）。
func credentialMetadata(comp *systemcomponent.Component, params systemcomponent.Params) map[string]string {
	if comp == nil || len(comp.CredentialMetadata) == 0 {
		return nil
	}
	out := make(map[string]string, len(comp.CredentialMetadata))
	for key, param := range comp.CredentialMetadata {
		k := strings.TrimSpace(key)
		if k == "" {
			continue
		}
		v := strings.TrimSpace(params[strings.TrimSpace(param)])
		if v == "" {
			continue // 空值不写进 metadata：留着会让 `${secret:x.metadata.k}` 解析出空串
		}
		out[k] = v
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// revealSecretInstanceForResource 取密钥实例（正文 + metadata ✓）。
//
// **取密的唯一入口** ✓：所有"要拿组件凭证"的地方都走这里 ——
// 走的是 AccessPolicy 强制的取密接口（`WithValue=true` 才返回明文 ✓），
// 资源维度用设施语义（与平台自身用法一致 ✓）。
func revealSecretInstanceForResource(
	ctx context.Context,
	rec *systemcomponent.InstallRecord,
	secretName string,
) (*secret.Secret, error) {
	if rec == nil {
		return nil, fmt.Errorf("安装记录为空，无法取密")
	}
	// 照平台自身用法构造 ✓（请求是结构体字面量 ✓）：WithValue=true 才返回明文 ✓
	ins, err := secret.GetService().GetSecretForResourceByName(ctx, &secret.GetSecretForResourceByNameRequest{
		Namespace:    rec.Namespace,
		SecretName:   strings.TrimSpace(secretName),
		ResourceKind: secret.RESOURCE_FACILITY,
		ResourceName: rec.ComponentId,
		WithValue:    true,
	})
	if err != nil {
		return nil, err
	}
	if ins == nil {
		return nil, fmt.Errorf("密钥 %s 不存在", secretName)
	}
	return ins, nil
}

// loadComponentCredential 取组件生效的凭证 ✓（**优先密钥管理** ✓，不再直接读安装参数 ✓）。
func loadComponentCredential(
	ctx context.Context,
	rec *systemcomponent.InstallRecord,
	comp *systemcomponent.Component,
	params systemcomponent.Params,
) (*componentCredential, error) {
	if comp == nil {
		return nil, nil
	}
	if name := strings.TrimSpace(comp.CredentialSecretName); name != "" {
		ins, err := revealSecretInstanceForResource(ctx, rec, name)
		if err != nil {
			return nil, fmt.Errorf("组件 %s 的凭证密钥 %s 取值失败: %w", comp.Id, name, err)
		}
		cred := &componentCredential{
			SecretName: name,
			SecretId:   strings.TrimSpace(ins.Id),
			Value:      strings.TrimSpace(ins.SecretValue),
			Metadata:   ins.MetaData,
			FromSecret: true,
		}
		if cred.Value == "" {
			return nil, fmt.Errorf("密钥 %s 没有密文（请到密钥管理补值并启用）", name)
		}
		return cred, nil
	}
	if key := strings.TrimSpace(comp.CredentialParam); key != "" {
		return &componentCredential{Value: strings.TrimSpace(params[key])}, nil
	}
	return nil, nil
}

// fieldOf 取凭证的附加字段（metadata），没有则回退到安装参数。
//
// 用途：对象存储这种**一对凭证**的组件 —— 主值在 secret_value ✓、
// 另一半（access_key）在 metadata ✓（见 Component.CredentialMetadata ✓）。
//
// 回退到安装参数是**兼容**考虑 ✓：早期创建的密钥没有 metadata，
// 此时按参数取，不至于让登记直接失败 ✓（密钥补齐 metadata 后自动以密钥为准 ✓）。
func (c *componentCredential) fieldOf(key, paramFallback string, params systemcomponent.Params) string {
	if c != nil && c.Metadata != nil {
		if v := strings.TrimSpace(c.Metadata[strings.TrimSpace(key)]); v != "" {
			return v
		}
	}
	return strings.TrimSpace(params[strings.TrimSpace(paramFallback)])
}

// facilityCredentialSecretId 登记设施时要写的 `credential_secret_id` ✓（**唯一入口** ✓）。
//
// 规则：组件声明了 `CredentialSecretName`（凭证在密钥管理里 ✓）⇒ 直接引用**同一个密钥 Id** ✓ ——
// 平台不再复制明文、也不再复制密钥，轮换组件密钥时设施自动跟随 ✓。
//
// 只声明 `CredentialParam`（早期组件，凭证还在安装参数里）⇒ 返回 ""，
// 由调用方按旧路径把值物化成设施密钥（兼容 ✓，待该组件补 `CredentialSecretName` 后自动切换 ✓）。
func (c *componentCredential) facilityCredentialSecretId() string {
	if c == nil || !c.FromSecret {
		return ""
	}
	return strings.TrimSpace(c.SecretId)
}
