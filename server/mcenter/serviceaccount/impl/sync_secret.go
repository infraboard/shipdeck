package impl

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/serviceaccount"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/user"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/tools/diff"
)

// syncAPIKeyToSecret 将 API Key 明文同步为指定域 Secret（delivery 或 ops）。
func (i *ServiceAccountServiceImpl) syncAPIKeyToSecret(
	ctx context.Context,
	u *user.User,
	tk *token.Token,
	plain string,
	operator string,
	domain secret.DOMAIN,
) (secretID, secretName, warn string) {
	if tk == nil || u == nil || strings.TrimSpace(plain) == "" {
		return "", "", "同步参数无效"
	}
	domain = secret.NormalizeDomain(domain)
	if !secret.IsValidDomain(domain) {
		domain = secret.DOMAIN_DELIVERY
	}
	secSvc := secret.GetService()
	ns := strings.TrimSpace(u.PrimaryNamespace)
	baseName := buildLinkedSecretName(u, tk.CredentialName(), domain)
	secName := baseName
	domainLabel := "交付"
	if domain == secret.DOMAIN_OPS {
		domainLabel = "运维"
	}
	var created *secret.Secret
	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		if attempt > 0 {
			secName = fmt.Sprintf("%s_%s", baseName, shortSuffix(tk.Id, attempt))
		}
		spec := secret.NewCreateSecretSpec()
		spec.Namespace = ns
		spec.SecretName = secName
		spec.CreateBy = operator
		spec.Domain = domain
		spec.Status = secret.STATUS_ACTIVE
		spec.SecretKind = secret.KindToken
		spec.SecurityLevel = secret.SECURITY_L3
		spec.SecretValue = plain
		spec.SecretDesc = fmt.Sprintf(
			"由 API Key「%s」同步为%s密钥（SA %s）；吊销 Key 将停用本密钥",
			tk.CredentialName(),
			domainLabel,
			firstNonEmpty(u.NickName, u.UserName),
		)
		spec.OwnerServiceAccountId = u.Id
		spec.SecretLabel = map[string]string{
			secret.LabelKeyKind: secret.KindToken,
			"source":            "api_key_sync",
			"domain":            string(domain),
		}
		spec.MetaData = map[string]string{
			"credential_kind": "api_key",
			"token_id":        fmt.Sprintf("%d", tk.Id),
			"sa_id":           fmt.Sprintf("%d", u.Id),
			"scopes":          strings.Join(tk.Scopes(), ","),
			"synced_at":       time.Now().UTC().Format(time.RFC3339),
			"source":          "api_key_sync",
			"sync_domain":     string(domain),
		}
		created, lastErr = secSvc.CreateSecret(ctx, spec)
		if lastErr == nil {
			break
		}
		if exception.IsConflictError(lastErr) {
			continue
		}
		break
	}
	if lastErr != nil || created == nil {
		msg := fmt.Sprintf("同步%s密钥失败", domainLabel)
		if lastErr != nil {
			msg = lastErr.Error()
		}
		event.Record(ctx, event.NewEventSpec().
			SetNamespace(ns).
			SetType(event.TypeAPIKeySyncFailed).
			SetLevel(diff.LevelWarn).
			SetResourceKind(event.ResourceKindAPIKey).
			SetResourceName(tk.CredentialName()).
			SetMessage(msg).
			SetOperator(operator).
			SetLabel(event.LabelTokenID, fmt.Sprintf("%d", tk.Id)).
			SetLabel("sa_id", fmt.Sprintf("%d", u.Id)).
			SetLabel("sync_domain", string(domain)))
		return "", "", msg
	}
	if err := i.patchTokenLinkedSecret(ctx, tk.Id, created.Id, created.SecretName, domain); err != nil {
		event.Record(ctx, event.NewEventSpec().
			SetNamespace(ns).
			SetType(event.TypeAPIKeySyncFailed).
			SetLevel(diff.LevelWarn).
			SetResourceKind(event.ResourceKindAPIKey).
			SetResourceName(tk.CredentialName()).
			SetMessage("Secret 已创建但回写关联失败: " + err.Error()).
			SetOperator(operator).
			SetLabel(event.LabelTokenID, fmt.Sprintf("%d", tk.Id)).
			SetLabel(event.LabelSecretID, created.Id).
			SetLabel("sync_domain", string(domain)))
		return created.Id, created.SecretName, "Secret 已创建但回写关联失败: " + err.Error()
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ns).
		SetType(event.TypeAPIKeySyncedSecret).
		SetResourceKind(event.ResourceKindAPIKey).
		SetResourceName(tk.CredentialName()).
		SetMessage(fmt.Sprintf("API Key 已同步为%s密钥 %s", domainLabel, created.SecretName)).
		SetOperator(operator).
		SetLabel(event.LabelTokenID, fmt.Sprintf("%d", tk.Id)).
		SetLabel("sa_id", fmt.Sprintf("%d", u.Id)).
		SetLabel(event.LabelSecretID, created.Id).
		SetLabel("sync_domain", string(domain)))
	return created.Id, created.SecretName, ""
}

func (i *ServiceAccountServiceImpl) updateLinkedSecretValue(
	ctx context.Context,
	ns, secretID, plain, operator string,
	tk *token.Token,
) string {
	if strings.TrimSpace(secretID) == "" || strings.TrimSpace(plain) == "" {
		return ""
	}
	secSvc := secret.GetService()
	existing, err := secSvc.GetSecret(ctx, secret.NewGetSecretRequest(secretID))
	if err != nil {
		msg := "轮换后更新关联 Secret 失败: " + err.Error()
		i.recordSyncFailed(ctx, ns, tk, operator, msg)
		return msg
	}
	ureq := secret.NewUpdateSecretRequest()
	ureq.SecretId = secretID
	ureq.UpdateBy = operator
	ureq.UpdateSecretSpec = copyUpdateSpecFromSecret(existing)
	ureq.SecretValue = plain
	if existing.MetaData == nil {
		ureq.MetaData = map[string]string{}
	} else {
		ureq.MetaData = cloneStringMap(existing.MetaData)
	}
	ureq.MetaData["synced_at"] = time.Now().UTC().Format(time.RFC3339)
	if tk != nil {
		ureq.MetaData["scopes"] = strings.Join(tk.Scopes(), ",")
		ureq.MetaData["token_id"] = fmt.Sprintf("%d", tk.Id)
	}
	if _, err := secSvc.UpdateSecret(ctx, ureq); err != nil {
		msg := "轮换后更新关联 Secret 失败: " + err.Error()
		i.recordSyncFailed(ctx, ns, tk, operator, msg)
		return msg
	}
	return ""
}

func (i *ServiceAccountServiceImpl) deactivateLinkedSecret(
	ctx context.Context,
	ns, secretID, operator string,
	tk *token.Token,
) {
	if strings.TrimSpace(secretID) == "" {
		return
	}
	secSvc := secret.GetService()
	existing, err := secSvc.GetSecret(ctx, secret.NewGetSecretRequest(secretID))
	if err != nil {
		i.recordSyncFailed(ctx, ns, tk, operator, "吊销后停用关联 Secret 失败: "+err.Error())
		return
	}
	ureq := secret.NewUpdateSecretRequest()
	ureq.SecretId = secretID
	ureq.UpdateBy = operator
	ureq.Status = secret.STATUS_INACTIVE
	ureq.UpdateSecretSpec = copyUpdateSpecFromSecret(existing)
	ureq.SecretValue = secret.MaskedValue
	if _, err := secSvc.UpdateSecret(ctx, ureq); err != nil {
		i.recordSyncFailed(ctx, ns, tk, operator, "吊销后停用关联 Secret 失败: "+err.Error())
	}
}

func (i *ServiceAccountServiceImpl) patchTokenLinkedSecret(
	ctx context.Context,
	tokenID uint64,
	secretID, secretName string,
	domain secret.DOMAIN,
) error {
	tk := token.NewToken()
	db := datasource.DBFromCtx(ctx)
	if err := db.Where("id = ?", tokenID).First(tk).Error; err != nil {
		return err
	}
	if tk.Extras == nil {
		tk.Extras = map[string]string{}
	}
	domain = secret.NormalizeDomain(domain)
	if domain == secret.DOMAIN_OPS {
		tk.Extras[token.EXTRA_LINKED_OPS_SECRET_ID] = secretID
		tk.Extras[token.EXTRA_LINKED_OPS_SECRET_NAME] = secretName
	} else {
		tk.Extras[token.EXTRA_LINKED_SECRET_ID] = secretID
		tk.Extras[token.EXTRA_LINKED_SECRET_NAME] = secretName
	}
	// 仅更新 extras，避免把内存中的明文 AccessToken 写回库
	return db.Model(tk).Where("id = ?", tokenID).Select("Extras").Updates(tk).Error
}

func (i *ServiceAccountServiceImpl) recordSyncFailed(ctx context.Context, ns string, tk *token.Token, operator, msg string) {
	name := ""
	tokenID := ""
	if tk != nil {
		name = tk.CredentialName()
		tokenID = fmt.Sprintf("%d", tk.Id)
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ns).
		SetType(event.TypeAPIKeySyncFailed).
		SetLevel(diff.LevelWarn).
		SetResourceKind(event.ResourceKindAPIKey).
		SetResourceName(name).
		SetMessage(msg).
		SetOperator(operator).
		SetLabel(event.LabelTokenID, tokenID))
}

func copyUpdateSpecFromSecret(sec *secret.Secret) secret.UpdateSecretSpec {
	if sec == nil {
		return secret.UpdateSecretSpec{}
	}
	return secret.UpdateSecretSpec{
		EncryptType:           sec.EncryptType,
		SecretValue:           secret.MaskedValue,
		SecretDesc:            sec.SecretDesc,
		SecretKind:            sec.SecretKind,
		SecurityLevel:         sec.SecurityLevel,
		RefSecretId:           sec.RefSecretId,
		OwnerServiceAccountId: sec.OwnerServiceAccountId,
		SecretLabel:           cloneStringMap(sec.SecretLabel),
		AccessPolicy:          sec.AccessPolicy,
		SharePolicy:           sec.SharePolicy,
		StoragePolicy:         sec.StoragePolicy,
		RotationPolicy:        sec.RotationPolicy,
		CurrentVersion:        sec.CurrentVersion,
		SecretExtension:       cloneStringMap(sec.SecretExtension),
		MetaData:              cloneStringMap(sec.MetaData),
	}
}

func cloneStringMap(in map[string]string) map[string]string {
	if in == nil {
		return map[string]string{}
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func buildLinkedSecretName(u *user.User, keyName string, domain secret.DOMAIN) string {
	saPart := sanitizeSecretNamePart(firstNonEmpty(u.NickName, u.UserName, "sa"))
	saPart = strings.TrimPrefix(saPart, "sa_")
	keyPart := sanitizeSecretNamePart(keyName)
	name := fmt.Sprintf("sa_%s_key_%s", saPart, keyPart)
	if secret.NormalizeDomain(domain) == secret.DOMAIN_OPS {
		name = name + "_ops"
	}
	if len(name) > 100 {
		name = name[:100]
	}
	return name
}

func sanitizeSecretNamePart(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevUnderscore := false
	for _, r := range s {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if ok {
			b.WriteRune(r)
			prevUnderscore = false
			continue
		}
		if r == '_' || r == '-' || r == '.' || unicode.IsSpace(r) {
			if !prevUnderscore && b.Len() > 0 {
				b.WriteByte('_')
				prevUnderscore = true
			}
		}
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		return "x"
	}
	return out
}

func shortSuffix(id uint64, attempt int) string {
	return fmt.Sprintf("%x%d", id%0xffff, attempt)
}

func operatorLabel(ctx context.Context, operatorId uint64) string {
	if tk := token.GetTokenFromCtx(ctx); tk != nil {
		if name := strings.TrimSpace(tk.UserName); name != "" {
			return name
		}
	}
	if operatorId == 0 {
		return "system"
	}
	// 无会话上下文时的兜底（脚本/内部调用）；界面优先展示用户名
	return fmt.Sprintf("uid:%d", operatorId)
}

func (i *ServiceAccountServiceImpl) recordAPIKeyEvent(
	ctx context.Context,
	ns string,
	tk *token.Token,
	operator string,
	eventType string,
	message string,
	extraLabels map[string]string,
) {
	if tk == nil {
		return
	}
	spec := event.NewEventSpec().
		SetNamespace(ns).
		SetType(eventType).
		SetResourceKind(event.ResourceKindAPIKey).
		SetResourceName(tk.CredentialName()).
		SetMessage(message).
		SetOperator(operator).
		SetActorLabels("service_account", "api_key", fmt.Sprintf("%d", tk.Id)).
		SetLabel(event.LabelTokenID, fmt.Sprintf("%d", tk.Id))
	if id := resolveNamespaceID(ctx, ns); id != "" {
		spec.SetLabel(event.LabelNamespaceID, id)
	}
	for k, v := range extraLabels {
		if strings.TrimSpace(k) == "" || strings.TrimSpace(v) == "" {
			continue
		}
		spec.SetLabel(k, v)
	}
	event.Record(ctx, spec)
}

func (i *ServiceAccountServiceImpl) recordSAEvent(
	ctx context.Context,
	ns string,
	view *serviceaccount.View,
	eventType string,
	message string,
) {
	if view == nil {
		return
	}
	op := ""
	actorKind := "user"
	credKind := "session"
	credID := ""
	if tk := token.GetTokenFromCtx(ctx); tk != nil {
		op = tk.UserName
		credID = fmt.Sprintf("%d", tk.Id)
		if tk.IsPAT() {
			credKind = "pat"
		} else if tk.IsAPICredential() {
			credKind = "api_key"
			actorKind = "service_account"
		}
		if strings.HasPrefix(op, "sa.") {
			actorKind = "service_account"
		}
	}
	name := strings.TrimSpace(view.DisplayName)
	if name == "" {
		name = strings.TrimSpace(view.UserName)
	}
	spec := event.NewEventSpec().
		SetNamespace(ns).
		SetType(eventType).
		SetResourceKind(event.ResourceKindServiceAccount).
		SetResourceName(name).
		SetMessage(fmt.Sprintf("%s %s", message, name)).
		SetOperator(op).
		SetActorLabels(actorKind, credKind, credID).
		SetLabel("service_account_id", fmt.Sprintf("%d", view.Id))
	if id := resolveNamespaceID(ctx, ns); id != "" {
		spec.SetLabel(event.LabelNamespaceID, id)
	}
	event.Record(ctx, spec)
}

func resolveNamespaceID(ctx context.Context, nsCode string) string {
	nsCode = strings.TrimSpace(nsCode)
	if nsCode == "" {
		return ""
	}
	svc := namespace.GetService()
	if svc == nil {
		return ""
	}
	q := namespace.NewQueryNamespaceRequest()
	q.PageSize = 1
	q.PageNumber = 1
	q.AddCodes(nsCode)
	set, err := svc.QueryNamespace(ctx, q)
	if err != nil || set == nil || len(set.Items) == 0 || set.Items[0] == nil {
		return ""
	}
	return fmt.Sprintf("%d", set.Items[0].Id)
}

func joinWarnings(parts ...string) string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, "；")
}
