package encryption_test

import (
	"crypto/rand"
	"crypto/rsa"
	"testing"

	"github.com/infraboard/shipdeck/server/mcenter/token/encryption"
)

func TestPlatformRequestLegRoundTrip(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	if err := encryption.SetPlatformPrivateKeyForTest(priv, "pk_test_v1"); err != nil {
		t.Fatal(err)
	}
	view, err := encryption.PlatformPublicView()
	if err != nil {
		t.Fatal(err)
	}
	if view.Kid != "pk_test_v1" || view.PublicJWK == "" {
		t.Fatalf("bad view %#v", view)
	}
	_, pub, err := encryption.ValidateAndNormalizePublicJWK(view.PublicJWK)
	if err != nil {
		t.Fatal(err)
	}
	sealed, _, err := encryption.SealString("upload-secret", "secret_value", view.Kid, pub)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := encryption.UnsealRequestJWE(sealed.JWE)
	if err != nil {
		t.Fatal(err)
	}
	if plain != "upload-secret" {
		t.Fatalf("got %q", plain)
	}
	sealed2, _, err := encryption.SealWithPublicJWK("upload-2", "secret_value", view.PublicJWK)
	if err != nil {
		t.Fatal(err)
	}
	plain2, err := encryption.UnsealRequestJWE(sealed2.JWE)
	if err != nil || plain2 != "upload-2" {
		t.Fatalf("SealWithPublicJWK failed: %v %q", err, plain2)
	}
}
