package deployconfig_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"testing"

	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/encryption"
	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"

	"github.com/go-jose/go-jose/v4"
)

func TestSealSensitiveEffectiveFields(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	jwk := jose.JSONWebKey{Key: &priv.PublicKey, KeyID: "ek_42_v1", Algorithm: encryption.AlgRSAOAEP256, Use: "enc"}
	raw, err := jwk.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	norm, _, err := encryption.ValidateAndNormalizePublicJWK(string(raw))
	if err != nil {
		t.Fatal(err)
	}

	tk := token.NewToken()
	tk.Id = 42
	tk.Extras = map[string]string{
		encryption.EXTRA_ENC_ENABLED:    "true",
		encryption.EXTRA_ENC_KID:        "ek_42_v1",
		encryption.EXTRA_ENC_STATUS:     encryption.StatusActive,
		encryption.EXTRA_ENC_PUBLIC_JWK: norm,
	}
	ctx := context.WithValue(context.Background(), token.CTX_TOKEN_KEY, tk)

	eff := &deployconfig.EffectiveConfig{
		Env: map[string]string{
			"DB_PASS": "s3cret",
			"APP_ENV": "prod",
		},
		SecretEnvKeys: []string{"DB_PASS"},
		Files: map[string]*deployconfig.FileBlob{
			"/etc/app.conf": {ContentText: "password=s3cret\n"},
		},
		SecretRefs: []string{"db"},
	}
	if err := deployconfig.SealSensitiveEffectiveFields(ctx, "jwe", eff); err != nil {
		t.Fatal(err)
	}
	if eff.Env["DB_PASS"] != "" {
		t.Fatal("plaintext env must be cleared")
	}
	if eff.Env["APP_ENV"] != "prod" {
		t.Fatal("non-secret env should remain")
	}
	if eff.EnvSealed["DB_PASS"] == nil || eff.EnvSealed["DB_PASS"].JWE == "" {
		t.Fatal("expected env_sealed")
	}
	plain, err := encryption.UnsealString(eff.EnvSealed["DB_PASS"].JWE, priv)
	if err != nil || plain != "s3cret" {
		t.Fatalf("unseal env: %v %q", err, plain)
	}
	if eff.Files["/etc/app.conf"].ContentText != "" {
		t.Fatal("file plaintext must be cleared")
	}
	if eff.FilesContentSealed["/etc/app.conf"] == nil {
		t.Fatal("expected files_content_sealed")
	}
}
