package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/mcenter/serviceaccount"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/encryption"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *ServiceAccountServiceImpl) loadAPIKeyToken(ctx context.Context, saID uint64, ns string, keyID uint64, requireActive bool) (*token.Token, error) {
	u, err := i.loadSA(ctx, saID, ns)
	if err != nil {
		return nil, err
	}
	tk := token.NewToken()
	err = datasource.DBFromCtx(ctx).
		Where("id = ? AND user_id = ? AND source = ?", keyID, u.Id, token.SOURCE_API).
		First(tk).Error
	if err != nil {
		return nil, exception.NewNotFound("api key %d not found", keyID)
	}
	if tk.CredentialKind() != token.CREDENTIAL_KIND_API_TOKEN {
		return nil, exception.NewNotFound("api key %d not found", keyID)
	}
	if requireActive && tk.Status != nil && tk.Status.LockAt != nil {
		return nil, exception.NewBadRequest("api key 已吊销")
	}
	return tk, nil
}

func (i *ServiceAccountServiceImpl) patchTokenEncryptionExtras(ctx context.Context, tokenID uint64, mutate func(map[string]string) error) error {
	tk := token.NewToken()
	db := datasource.DBFromCtx(ctx)
	if err := db.Where("id = ?", tokenID).First(tk).Error; err != nil {
		return exception.NewNotFound("api key %d not found", tokenID)
	}
	if tk.Extras == nil {
		tk.Extras = map[string]string{}
	}
	if err := mutate(tk.Extras); err != nil {
		return err
	}
	return db.Model(tk).Where("id = ?", tokenID).Select("Extras").Updates(tk).Error
}

func encryptionViewFromToken(tk *token.Token, includeJWK bool) (*serviceaccount.APIKeyEncryptionView, error) {
	p, err := encryption.ProfileFromToken(tk)
	if err != nil {
		return nil, err
	}
	v := p.ToView(includeJWK)
	return &serviceaccount.APIKeyEncryptionView{
		Enabled:      v.Enabled,
		Kid:          v.Kid,
		Alg:          v.Alg,
		Enc:          v.Enc,
		Fingerprint:  v.Fingerprint,
		RegisteredAt: v.RegisteredAt,
		RotatedAt:    v.RotatedAt,
		Status:       v.Status,
		ForcedSeal:   v.ForcedSeal,
		PublicJWK:    v.PublicJWK,
	}, nil
}

func (i *ServiceAccountServiceImpl) GetAPIKeyEncryption(ctx context.Context, in *serviceaccount.DescribeAPIKeyRequest) (*serviceaccount.APIKeyEncryptionView, error) {
	tk, err := i.loadAPIKeyToken(ctx, in.ServiceAccountId, in.Namespace, in.CredentialId, false)
	if err != nil {
		return nil, err
	}
	return encryptionViewFromToken(tk, true)
}

func (i *ServiceAccountServiceImpl) PutAPIKeyEncryption(ctx context.Context, in *serviceaccount.PutAPIKeyEncryptionRequest) (*serviceaccount.APIKeyEncryptionView, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if !in.AckPrivateKeyOffline {
		return nil, exception.NewBadRequest("ack_private_key_offline must be true：确认私钥仅客户端保存且服务端不托管")
	}
	norm, pub, err := encryption.ValidateAndNormalizePublicJWK(in.PublicJWK)
	if err != nil {
		return nil, err
	}
	tk, err := i.loadAPIKeyToken(ctx, in.ServiceAccountId, in.Namespace, in.CredentialId, true)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	ver := encryption.NextVersion(tk.Extras)
	kid := encryption.NewKid(tk.Id, ver)
	fp := encryption.FingerprintKey(pub)
	alg := encryption.AlgForKey(pub)

	err = i.patchTokenEncryptionExtras(ctx, tk.Id, func(ex map[string]string) error {
		registered := firstNonEmpty(ex[encryption.EXTRA_ENC_REGISTERED_AT], now)
		p := &encryption.Profile{
			Enabled:      true,
			Kid:          kid,
			Alg:          alg,
			Enc:          encryption.EncA256GCM,
			PublicJWK:    norm,
			Fingerprint:  fp,
			RegisteredAt: registered,
			RotatedAt:    now,
			Status:       encryption.StatusActive,
			ForceSealed:  in.ForceSealedSensitive,
		}
		encryption.ApplyExtras(ex, p)
		encryption.SetVersion(ex, ver)
		return nil
	})
	if err != nil {
		return nil, err
	}
	u, _ := i.loadSA(ctx, in.ServiceAccountId, in.Namespace)
	ns := in.Namespace
	if u != nil {
		ns = u.PrimaryNamespace
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ns).
		SetType(event.TypeAPIKeyEncryptionUpdated).
		SetResourceKind(event.ResourceKindAPIKey).
		SetResourceName(tk.CredentialName()).
		SetMessage("注册/更新 API Key 应用层加密公钥").
		SetOperator(operatorLabel(ctx, in.OperatorId)).
		SetLabel(event.LabelTokenID, fmt.Sprintf("%d", tk.Id)).
		SetLabel("enc_kid", kid))

	return i.GetAPIKeyEncryption(ctx, &serviceaccount.DescribeAPIKeyRequest{
		ServiceAccountId: in.ServiceAccountId,
		CredentialId:     in.CredentialId,
		Namespace:        in.Namespace,
	})
}

func (i *ServiceAccountServiceImpl) RotateAPIKeyEncryption(ctx context.Context, in *serviceaccount.PutAPIKeyEncryptionRequest) (*serviceaccount.APIKeyEncryptionView, error) {
	// 与 Put 相同路径：新公钥 + 新 kid（version++）
	return i.PutAPIKeyEncryption(ctx, in)
}

func (i *ServiceAccountServiceImpl) DeleteAPIKeyEncryption(ctx context.Context, in *serviceaccount.DescribeAPIKeyRequest) error {
	tk, err := i.loadAPIKeyToken(ctx, in.ServiceAccountId, in.Namespace, in.CredentialId, true)
	if err != nil {
		return err
	}
	return i.patchTokenEncryptionExtras(ctx, tk.Id, func(ex map[string]string) error {
		encryption.ClearExtras(ex)
		ex[encryption.EXTRA_ENC_STATUS] = encryption.StatusRevoked
		ex[encryption.EXTRA_ENC_ENABLED] = "false"
		return nil
	})
}

func (i *ServiceAccountServiceImpl) TestAPIKeyEncryption(ctx context.Context, in *serviceaccount.TestAPIKeyEncryptionRequest) (*serviceaccount.TestAPIKeyEncryptionResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	tk, err := i.loadAPIKeyToken(ctx, in.ServiceAccountId, in.Namespace, in.CredentialId, true)
	if err != nil {
		return nil, err
	}
	p, err := encryption.ProfileFromToken(tk)
	if err != nil {
		return nil, err
	}
	if !p.Enabled || p.PublicKey == nil {
		return nil, encryption.ErrEncryptionKeyRequired()
	}
	pt := strings.TrimSpace(in.Plaintext)
	if pt == "" {
		pt = encryption.RandomPing()
	}
	if len(pt) > 256 {
		return nil, exception.NewBadRequest("plaintext too long (max 256)")
	}
	sealed, meta, err := encryption.SealString(pt, "encryption_test", p.Kid, p.PublicKey)
	if err != nil {
		return nil, err
	}
	return &serviceaccount.TestAPIKeyEncryptionResult{
		Kid:       sealed.Kid,
		JWE:       sealed.JWE,
		Alg:       meta.Alg,
		Enc:       meta.Enc,
		Plaintext: pt,
	}, nil
}
