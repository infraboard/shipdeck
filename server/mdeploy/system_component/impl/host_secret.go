package impl

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/secret"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
)

// 主机落点的密钥引用解析 ✓。
//
// 为什么必须在**落地之前**自己解析（真实缺口 ✓）：k8s 路径的 `${secret:…}` 由
// 「应用配置」子系统在部署时解析 ✓（见 deploy_config，解析用同一个 `flow/secret` ✓）；
// 主机落点没有那一层 ✗ ⇒ 若原样写盘，主机上的配置文件里就是字面量 `${secret:…}` ✗，
// 而设施登记却按**密钥里的真值**去连 ⇒ "容器起来了、口令是占位符"✗
//（比直接报错更难发现，所以必须在这里解析，并且解析失败要**报错**而不是放过 ✓）。

// secretLoader 按名字取密钥实例（可注入 ⇒ 便于单测 ✓）。
type secretLoader func(ctx context.Context, secretName string) (*secret.Secret, error)

// resolveSecretRefsInPlan 就地解析计划里所有配置文件的密钥引用 ✓（幂等：无引用时不动 ✓）。
func resolveSecretRefsInPlan(ctx context.Context, plan *systemcomponent.HostDeployPlan, load secretLoader) error {
	if plan == nil || len(plan.Files) == 0 {
		return nil
	}
	if load == nil {
		// 没给取密能力却出现了引用 ⇒ 必须报错，绝不能把占位符写到主机上 ✗
		for name, content := range plan.Files {
			if secret.ContainsSecretRef(content) {
				return fmt.Errorf("主机配置文件 %s 含密钥引用，但没有可用的取密能力", name)
			}
		}
		return nil
	}
	for name, content := range plan.Files {
		if !secret.ContainsSecretRef(content) {
			continue
		}
		out, err := secret.ExpandSecretRefsInString(content, func(ref *secret.SecretRef) (string, error) {
			if ref == nil || strings.TrimSpace(ref.Name) == "" {
				return "", fmt.Errorf("空的密钥名")
			}
			ins, lerr := load(ctx, strings.TrimSpace(ref.Name))
			if lerr != nil {
				return "", lerr
			}
			// 按字段取值复用**唯一实现** ✓（value / metadata.<key> ✓）
			return secret.ResolveFieldValue(ins, ref.Name, ref.FieldPath())
		})
		if err != nil {
			return fmt.Errorf("解析主机配置 %s 的密钥引用失败: %w", name, err)
		}
		plan.Files[name] = out
	}
	return nil
}

// resolvingHostRunner 落地前解析密钥引用（**装饰器** ✓）。
//
// 用装饰器而不是改 HostRunner 接口/实现：落地语义（写文件 + compose up）保持不变 ✓，
// 现有主机用例（含真实 docker 部署那条 ✓）不必改一行 ✓。
type resolvingHostRunner struct {
	inner HostRunner
	load  secretLoader
}

func (r *resolvingHostRunner) Apply(ctx context.Context, plan systemcomponent.HostDeployPlan) error {
	p := plan
	if err := resolveSecretRefsInPlan(ctx, &p, r.load); err != nil {
		return err
	}
	return r.inner.Apply(ctx, p)
}

func (r *resolvingHostRunner) Status(ctx context.Context, project string) (int, error) {
	return r.inner.Status(ctx, project)
}

func (r *resolvingHostRunner) Remove(ctx context.Context, project string) error {
	return r.inner.Remove(ctx, project)
}
