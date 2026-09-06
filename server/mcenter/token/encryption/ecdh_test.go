package encryption_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"testing"

	"github.com/infraboard/shipdeck/server/mcenter/token/encryption"

	"github.com/go-jose/go-jose/v4"
)

func TestECDHSealRoundTrip(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	jwk := jose.JSONWebKey{
		Key:       &priv.PublicKey,
		Algorithm: encryption.AlgECDHESA256KW,
		Use:       "enc",
		KeyID:     "ek_ec_v1",
	}
	raw, err := jwk.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	norm, pub, err := encryption.ValidateAndNormalizePublicJWK(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	if norm == "" || pub == nil {
		t.Fatal("empty key")
	}
	if encryption.AlgForKey(pub) != encryption.AlgECDHESA256KW {
		t.Fatalf("alg %s", encryption.AlgForKey(pub))
	}
	sealed, meta, err := encryption.SealString("ec-secret", "secret_value", "ek_ec_v1", pub)
	if err != nil {
		t.Fatal(err)
	}
	if meta.Alg != encryption.AlgECDHESA256KW {
		t.Fatalf("meta alg %s", meta.Alg)
	}
	plain, err := encryption.UnsealString(sealed.JWE, priv)
	if err != nil || plain != "ec-secret" {
		t.Fatalf("unseal: %v %q", err, plain)
	}
}
