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
		field := ref.FieldPath()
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
		if field == "value" {
			v := strings.TrimSpace(sec.SecretValue)
			if v == "" || v == MaskedValue {
				return "", exception.NewBadRequest("Secret %s 密钥值为空", secretName)
			}
			return v, nil
		}
		if strings.HasPrefix(field, "metadata.") {
			key := strings.TrimPrefix(field, "metadata.")
			if sec.MetaData == nil {
				return "", exception.NewBadRequest("Secret %s 无元数据 %s", secretName, key)
			}
			v := strings.TrimSpace(sec.MetaData[key])
			if v == "" {
				return "", exception.NewBadRequest("Secret %s 元数据 %s 为空或不存在", secretName, key)
			}
			return v, nil
		}
		return "", fmt.Errorf("unsupported secret field %q", field)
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
