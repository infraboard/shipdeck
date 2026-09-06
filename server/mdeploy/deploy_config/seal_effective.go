package deployconfig

import (
	"context"

	"github.com/infraboard/shipdeck/server/mcenter/token/encryption"

	"github.com/infraboard/mcube/v2/exception"
)

// SealSensitiveEffectiveFields 将已解析的敏感 Env / 文件内容改为 JWE 字段（不回落明文）。
// 要求调用方已 DecideSeal 且 DoSeal=true；本函数直接用 Profile 密封。
func SealSensitiveEffectiveFields(ctx context.Context, acceptSealedHeader string, eff *EffectiveConfig) error {
	if eff == nil {
		return nil
	}
	dec, err := encryption.DecideSeal(ctx, acceptSealedHeader)
	if err != nil {
		return err
	}
	if !dec.DoSeal {
		return exception.NewBadRequest("sealed_required: 解开生效配置中的 Secret 须带 Accept-Sealed: jwe")
	}
	p := dec.Profile
	if p == nil || p.PublicKey == nil {
		return encryption.ErrEncryptionKeyRequired()
	}

	var meta *encryption.SealMeta
	if len(eff.SecretEnvKeys) > 0 {
		if eff.EnvSealed == nil {
			eff.EnvSealed = map[string]*SealedValue{}
		}
		if eff.Env == nil {
			eff.Env = map[string]string{}
		}
		for _, k := range eff.SecretEnvKeys {
			pt := eff.Env[k]
			if pt == "" || pt == "***" {
				continue
			}
			sv, m, err := encryption.SealString(pt, "effective_env", p.Kid, p.PublicKey)
			if err != nil {
				return exception.NewInternalServerError("seal_failed: env %s", k)
			}
			eff.EnvSealed[k] = &SealedValue{Kid: sv.Kid, JWE: sv.JWE}
			eff.Env[k] = ""
			meta = m
		}
	}

	if len(eff.SecretRefs) > 0 && len(eff.Files) > 0 {
		if eff.FilesContentSealed == nil {
			eff.FilesContentSealed = map[string]*SealedValue{}
		}
		for path, blob := range eff.Files {
			if blob == nil || blob.ContentText == "" {
				continue
			}
			sv, m, err := encryption.SealString(blob.ContentText, "effective_file", p.Kid, p.PublicKey)
			if err != nil {
				return exception.NewInternalServerError("seal_failed: file %s", path)
			}
			eff.FilesContentSealed[path] = &SealedValue{Kid: sv.Kid, JWE: sv.JWE}
			blob.ContentText = ""
			blob.Content = nil
			meta = m
		}
	}

	if meta != nil {
		eff.Seal = &SealMeta{Alg: meta.Alg, Enc: meta.Enc}
	}
	return nil
}
