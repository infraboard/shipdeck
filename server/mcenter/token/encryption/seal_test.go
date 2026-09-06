package encryption_test

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/encryption"
)

func TestDecideSeal_ForceSealed(t *testing.T) {
	tk := token.NewToken()
	tk.Id = 9
	tk.Extras = map[string]string{
		encryption.EXTRA_ENC_ENABLED:      "true",
		encryption.EXTRA_ENC_STATUS:       encryption.StatusActive,
		encryption.EXTRA_ENC_KID:          "ek_9_v1",
		encryption.EXTRA_ENC_FORCE_SEALED: "true",
		// 无公钥：要求密封时应报 encryption_key_required，而不是回落明文
	}
	ctx := context.WithValue(context.Background(), token.CTX_TOKEN_KEY, tk)

	_, err := encryption.DecideSeal(ctx, "")
	if err == nil {
		t.Fatal("expected sealed_required when force_sealed without Accept-Sealed")
	}

	_, err = encryption.DecideSeal(ctx, "jwe")
	if err == nil {
		t.Fatal("expected encryption_key_required when Accept-Sealed but no public key")
	}
}

func TestDecideSeal_PlainWhenNotForced(t *testing.T) {
	tk := token.NewToken()
	tk.Extras = map[string]string{
		encryption.EXTRA_ENC_STATUS: encryption.StatusNone,
	}
	ctx := context.WithValue(context.Background(), token.CTX_TOKEN_KEY, tk)
	dec, err := encryption.DecideSeal(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if dec.DoSeal {
		t.Fatal("should not seal when not requested")
	}
}
