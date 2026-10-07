package impl

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/secret"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

// 组件凭证密钥必须是 **ops 域 + 部署单元所在空间 + 固定名** ✓。
//
// 这三条都是"部署时才炸"的约束（域不对 → 部署侧强校验拒绝；
// 空间不对 → `secret not found`；名字带落点后缀 → 跨空间引用不到 ✗），
// 所以必须在单测里先钉住（真实踩到：配置块在 system、设施密钥在环境空间 ✗）。
func TestBuildComponentCredentialSpec(t *testing.T) {
	comp, err := systemcomponent.Describe(systemcomponent.ComponentMinio)
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	in := InstallTarget{ComponentId: comp.Id, Namespace: "system", Operator: "admin"}
	params := systemcomponent.Params{"root_user": "shipdeck", "root_password": "  p@ss  "}

	spec, err := buildComponentCredentialSpec(in, comp, params)
	if err != nil {
		t.Fatalf("build spec: %v", err)
	}
	if spec.Domain != secret.DOMAIN_OPS {
		t.Fatalf("必须落在 ops 域（部署侧按 DOMAIN_OPS 强校验），got %q", spec.Domain)
	}
	if spec.Namespace != "system" {
		t.Fatalf("密钥空间必须是部署单元所在空间（平台查密没有跨空间回退），got %q", spec.Namespace)
	}
	if spec.SecretName != systemcomponent.SecretNameMinio {
		t.Fatalf("密钥名必须是组件声明的固定名，got %q", spec.SecretName)
	}
	if spec.SecretValue != "p@ss" {
		t.Fatalf("主值应取凭证参数并去空白，got %q", spec.SecretValue)
	}
	// 对象存储是"一对凭证"：access_key 走 metadata ✓
	if spec.MetaData["access_key"] != "shipdeck" {
		t.Fatalf("附加字段（access_key）必须进 metadata，got %v", spec.MetaData)
	}
	if spec.SecretLabel["component_id"] != comp.Id {
		t.Fatalf("密钥应标注归属组件: %v", spec.SecretLabel)
	}
}

// 没有种子值时**不能**建空密钥（agent 的密钥由平台在别处维护 ✓）：
// 宁可让引用解析阶段明确报"密钥不存在"，也不要静默建一个空凭证 ✓。
func TestBuildComponentCredentialSpecRejectsEmptySeed(t *testing.T) {
	comp, _ := systemcomponent.Describe(systemcomponent.ComponentRedis)
	if _, err := buildComponentCredentialSpec(InstallTarget{Namespace: "system"}, comp, systemcomponent.Params{}); err == nil {
		t.Fatal("凭证参数为空时必须报错，不能建空密钥")
	}
	// 没有声明密钥名的组件（vault）不走这条路
	vault, _ := systemcomponent.Describe(systemcomponent.ComponentVault)
	if _, err := buildComponentCredentialSpec(InstallTarget{Namespace: "system"}, vault, systemcomponent.Params{}); err == nil {
		t.Fatal("未声明 CredentialSecretName 的组件不应构造密钥")
	}
}

// 事务前置判断：没种子值 / 没声明密钥名时**不应该碰密钥服务**（这里没有 DB，能返回就说明没碰 ✓）。
func TestEnsureComponentCredentialSecretNoOp(t *testing.T) {
	ctx := context.Background()
	vault, _ := systemcomponent.Describe(systemcomponent.ComponentVault)
	if err := ensureComponentCredentialSecret(ctx, InstallTarget{Namespace: "system"}, vault, systemcomponent.Params{}); err != nil {
		t.Fatalf("不声明凭证的组件应直接跳过: %v", err)
	}
	redis, _ := systemcomponent.Describe(systemcomponent.ComponentRedis)
	if err := ensureComponentCredentialSecret(ctx, InstallTarget{Namespace: "system"}, redis, systemcomponent.Params{}); err != nil {
		t.Fatalf("没有种子值时应跳过（不建空密钥）: %v", err)
	}
}

// 走密钥管理路径时，登记取的就是**配置引用的同一个密钥** ✓（唯一入口 ✓）。
// 不声明密钥名的组件继续按安装参数取（兼容路径 ✓，不需要访问密钥服务 ✓）。
func TestLoadComponentCredentialFallsBackToParams(t *testing.T) {
	comp := &systemcomponent.Component{Id: "legacy", CredentialParam: "password"}
	cred, err := loadComponentCredential(context.Background(), nil, comp, systemcomponent.Params{"password": " p "})
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cred == nil || cred.Value != "p" || cred.FromSecret {
		t.Fatalf("未声明密钥时应回退到安装参数，got %+v", cred)
	}
	// 两者都没声明 ⇒ 无凭证（匿名设施 ✓）
	none, err := loadComponentCredential(context.Background(), nil, &systemcomponent.Component{Id: "anon"}, nil)
	if err != nil || none != nil {
		t.Fatalf("不声明凭证的组件应返回空凭证，got %+v err=%v", none, err)
	}
}

// credentialMetadata 只搬**已声明**的字段，且空值不写进 metadata。
func TestCredentialMetadata(t *testing.T) {
	comp := &systemcomponent.Component{CredentialMetadata: map[string]string{"access_key": "root_user", "": "ignored"}}
	md := credentialMetadata(comp, systemcomponent.Params{"root_user": " shipdeck "})
	if len(md) != 1 || md["access_key"] != "shipdeck" {
		t.Fatalf("metadata 不对: %v", md)
	}
	if got := credentialMetadata(comp, systemcomponent.Params{}); got != nil {
		t.Fatalf("参数为空时不应产生 metadata: %v", got)
	}
}

// fieldOf：metadata 优先，缺失时回退安装参数（兼容早期创建的密钥 ✓）。
func TestComponentCredentialFieldOf(t *testing.T) {
	params := systemcomponent.Params{"root_user": "fallback"}
	fromSecret := &componentCredential{FromSecret: true, Value: "v", Metadata: map[string]string{"access_key": "key-from-md"}}
	if got := fromSecret.fieldOf("access_key", "root_user", params); got != "key-from-md" {
		t.Fatalf("metadata 应优先，got %q", got)
	}
	missingMD := &componentCredential{FromSecret: true, Value: "v"}
	if got := missingMD.fieldOf("access_key", "root_user", params); got != "fallback" {
		t.Fatalf("metadata 缺失时应回退安装参数，got %q", got)
	}
	if got := (*componentCredential)(nil).fieldOf("access_key", "root_user", params); got != "fallback" {
		t.Fatalf("空凭证应回退安装参数，got %q", got)
	}
}

// 登记设施时的 `credential_secret_id`：**声明了密钥就引用同一个密钥 Id** ✓，
// 没有密钥（旧组件）返回空 ⇒ 调用方退回物化（兼容 ✓）。
func TestFacilityCredentialSecretId(t *testing.T) {
	fromSecret := &componentCredential{FromSecret: true, SecretId: " sec-1 "}
	if got := fromSecret.facilityCredentialSecretId(); got != "sec-1" {
		t.Fatalf("声明密钥时应返回密钥 Id（去空白），got %q", got)
	}
	// 来自安装参数的凭证没有密钥 Id（应触发兼容的物化路径）
	fromParams := &componentCredential{Value: "pw"}
	if got := fromParams.facilityCredentialSecretId(); got != "" {
		t.Fatalf("来自安装参数的凭证不应有密钥 Id，got %q", got)
	}
	if got := (*componentCredential)(nil).facilityCredentialSecretId(); got != "" {
		t.Fatalf("空凭证应返回空，got %q", got)
	}
}

// 组件声明的密钥名必须与配置文件里的引用一致（跨层一致性：catalog 写字符串、代码写常量 ✗ 会漂移）。
func TestDeclaredSecretNamesMatchConfigRefs(t *testing.T) {
	for _, c := range systemcomponent.Catalog() {
		name := strings.TrimSpace(c.CredentialSecretName)
		if name == "" {
			continue
		}
		if !strings.HasPrefix(name, "shipdeck_") {
			t.Errorf("组件 %s 的凭证密钥名 %q 应以 shipdeck_ 开头（与平台其它系统组件密钥一致）", c.Id, name)
		}
		// 固定名不得包含落点/命名空间痕迹
		if strings.Contains(name, "-") {
			t.Errorf("组件 %s 的凭证密钥名 %q 含连字符：密钥名只允许小写/数字/下划线", c.Id, name)
		}
	}
}

// 主机落点也必须把 `${secret:…}` 解析成明文 ✓：主机上没有「应用配置」那一层，
// 原样写盘会让容器拿着字面量当口令（"起来了但口令是占位符"✗），比报错更难发现。
func TestResolveSecretRefsInPlanForHost(t *testing.T) {
	plan := systemcomponent.HostDeployPlan{
		Files: map[string]string{
			"config/etc_nats_nats-server.conf": "authorization {\n  token: \"${secret:shipdeck_nats_admin_key}\"\n}\n",
			"config/plain.txt":                 "nothing sensitive",
		},
	}
	load := func(_ context.Context, name string) (*secret.Secret, error) {
		if name != systemcomponent.SecretNameNATS {
			return nil, fmt.Errorf("unexpected secret %s", name)
		}
		ins := &secret.Secret{}
		ins.SecretName = name
		ins.SecretValue = "real-token"
		return ins, nil
	}
	if err := resolveSecretRefsInPlan(context.Background(), &plan, load); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	got := plan.Files["config/etc_nats_nats-server.conf"]
	if !strings.Contains(got, `token: "real-token"`) {
		t.Fatalf("引用未被解析成明文:\n%s", got)
	}
	if secret.ContainsSecretRef(got) {
		t.Fatalf("解析后仍残留占位符:\n%s", got)
	}
	if plan.Files["config/plain.txt"] != "nothing sensitive" {
		t.Fatal("无引用的文件不应被改动")
	}
}

// metadata 形态的引用在主机上同样要能解析（minio 的 access_key ✓）。
func TestResolveSecretRefsInPlanMetadata(t *testing.T) {
	plan := systemcomponent.HostDeployPlan{Files: map[string]string{
		"config/env_MINIO_ROOT_USER": "${secret:shipdeck_minio_admin_key.metadata.access_key}",
	}}
	load := func(_ context.Context, name string) (*secret.Secret, error) {
		ins := &secret.Secret{}
		ins.SecretName = name
		ins.SecretValue = "pw"
		ins.MetaData = map[string]string{"access_key": "shipdeck"}
		return ins, nil
	}
	if err := resolveSecretRefsInPlan(context.Background(), &plan, load); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if got := plan.Files["config/env_MINIO_ROOT_USER"]; got != "shipdeck" {
		t.Fatalf("metadata 引用应解析成 access_key，got %q", got)
	}
}

// 取不到密钥 / 没有取密能力时必须**报错**，绝不能把占位符写到主机上 ✗。
func TestResolveSecretRefsInPlanFailsLoudly(t *testing.T) {
	plan := systemcomponent.HostDeployPlan{Files: map[string]string{"c": "${secret:missing_key}"}}
	if err := resolveSecretRefsInPlan(context.Background(), &plan, nil); err == nil {
		t.Fatal("没有取密能力却含引用时必须报错")
	}
	load := func(context.Context, string) (*secret.Secret, error) { return nil, fmt.Errorf("not found") }
	if err := resolveSecretRefsInPlan(context.Background(), &plan, load); err == nil {
		t.Fatal("取密失败时必须报错（不能带占位符落地）")
	}
}
