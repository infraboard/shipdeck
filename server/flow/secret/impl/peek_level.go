package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
)

// PeekSecretSecurityLevel 管理面只读等级；引用看目标。未找到 ("", nil)。
func (i *SecretServiceImpl) PeekSecretSecurityLevel(ctx context.Context, ns, secretName string) (secret.SECURITY_LEVEL, error) {
	ns = strings.TrimSpace(ns)
	name := strings.TrimSpace(secretName)
	if name == "" {
		return "", exception.NewBadRequest("secret_name is required")
	}
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	ins, err := i.getSecretByName(ctx, ns, name)
	if err != nil {
		if exception.IsNotFoundError(err) {
			return "", nil
		}
		return "", err
	}
	level := secret.NormalizeSecurityLevel(ins.SecurityLevel)
	if secret.IsReferenceKind(ins.SecretKind) && strings.TrimSpace(ins.RefSecretId) != "" {
		target, err := i.getSecret(ctx, ins.RefSecretId)
		if err == nil && target != nil {
			level = secret.NormalizeSecurityLevel(target.SecurityLevel)
		}
	}
	return level, nil
}
