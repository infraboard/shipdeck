package secret

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// ParamsContainSecretRef 判断参数 map 是否含 Secret 引用。
func ParamsContainSecretRef(params map[string]string) bool {
	for _, v := range params {
		if ContainsSecretRef(v) {
			return true
		}
	}
	return false
}

// ExpandParamMapRequest 展开 Job/Task 入参中的 Secret 引用。
type ExpandParamMapRequest struct {
	Namespace           string
	ResourceKind        RESOURCE_KIND
	ResourceId          string
	ResourceName        string
	ResourceNameAliases []string
	Params              map[string]string
	// ExpectedDomain 取密域硬边界；空则默认 delivery（Job 场景）。
	ExpectedDomain DOMAIN
	// AllowCrossDomain 显式允许跨域（默认 false）。
	AllowCrossDomain bool
}

// ResolveFieldValue 取密钥实例上某个引用字段的值（`value` / `metadata.<key>`）—— **唯一实现** ✓。
//
// 为什么必须收口到一处（真实缺口 ✓）：同一段"按字段取值"的逻辑一度在
// `ExpandParamMap`（Job 入参）与 `deploy_config.resolveSecretPlaceholder`（配置文件）
// 各写一份 ✗ ⇒ 规则/报错文案会各自漂移，第三个消费方（主机落点）只能再抄一遍 ✗。
// 现在三处都走这里 ✓（引用语法 `${secret:name[.metadata.key]}` 本身在 ref.go ✓）。
func ResolveFieldValue(sec *Secret, secretName, field string) (string, error) {
	name := strings.TrimSpace(secretName)
	if sec == nil {
		return "", exception.NewBadRequest("Secret %s 不存在", name)
	}
	f := strings.TrimSpace(field)
	if f == "" || f == "value" {
		v := strings.TrimSpace(sec.SecretValue)
		if v == "" || v == MaskedValue {
			return "", exception.NewBadRequest("Secret %s 密钥值为空", name)
		}
		return v, nil
	}
	if strings.HasPrefix(f, "metadata.") {
		key := strings.TrimPrefix(f, "metadata.")
		if key == "" {
			return "", exception.NewBadRequest("Secret %s metadata key 不能为空", name)
		}
		if sec.MetaData == nil {
			return "", exception.NewBadRequest("Secret %s 无 metadata.%s", name, key)
		}
		if v, ok := sec.MetaData[key]; ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v), nil
		}
		return "", exception.NewBadRequest("Secret %s 无 metadata.%s", name, key)
	}
	return "", exception.NewBadRequest("不支持的密钥字段 %q（只支持 value / metadata.<key>）", f)
}

// ExpandParamMap 将 params 中的标准/旧方言 Secret 引用替换为明文。
// 不修改入参 map；无引用时返回浅拷贝。
func ExpandParamMap(ctx context.Context, req *ExpandParamMapRequest) (map[string]string, error) {
	if req == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	out := make(map[string]string, len(req.Params))
	if len(req.Params) == 0 {
		return out, nil
	}
	if !ParamsContainSecretRef(req.Params) {
		for k, v := range req.Params {
			out[k] = v
		}
		return out, nil
	}

	ns := strings.TrimSpace(req.Namespace)
	kind := NormalizeResourceKind(req.ResourceKind)
	if kind == "" {
		kind = RESOURCE_JOB
	}
	expected := req.ExpectedDomain
	if expected == "" {
		expected = DOMAIN_DELIVERY
	}
	cache := map[string]*Secret{}
	svc := GetService()

	resolve := func(ref *SecretRef) (string, error) {
		if ref == nil || strings.TrimSpace(ref.Name) == "" {
			return "", fmt.Errorf("empty secret name")
		}
		secretName := strings.TrimSpace(ref.Name)
		sec, ok := cache[secretName]
		if !ok {
			loaded, err := svc.GetSecretForResourceByName(ctx, &GetSecretForResourceByNameRequest{
				Namespace:           ns,
				SecretName:          secretName,
				ResourceKind:        kind,
				ResourceId:          req.ResourceId,
				ResourceName:        req.ResourceName,
				ResourceNameAliases: req.ResourceNameAliases,
				WithValue:           true,
				ExpectedDomain:      expected,
				AllowCrossDomain:    req.AllowCrossDomain,
			})
			if err != nil {
				return "", err
			}
			sec = loaded
			cache[secretName] = sec
		}
		return ResolveFieldValue(sec, secretName, ref.FieldPath())
	}

	for k, raw := range req.Params {
		expanded, err := ExpandSecretRefsInString(raw, resolve)
		if err != nil {
			return nil, exception.NewBadRequest("展开入参 %s 失败: %s", k, err.Error())
		}
		out[k] = expanded
	}
	return out, nil
}

func truncateRef(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
