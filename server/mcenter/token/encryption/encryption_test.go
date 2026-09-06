package encryption_test

import (
	"crypto/rand"
	"crypto/rsa"
	"testing"

	"github.com/infraboard/shipdeck/server/mcenter/token/encryption"

	"github.com/go-jose/go-jose/v4"
)

func TestSealRoundTrip(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	jwk := jose.JSONWebKey{Key: &priv.PublicKey, Algorithm: encryption.AlgRSAOAEP256, Use: "enc"}
	raw, err := jwk.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	norm, pub, err := encryption.ValidateAndNormalizePublicJWK(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	if norm == "" || pub == nil {
		t.Fatal("empty normalized jwk")
	}
	// reject private
	privJWK := jose.JSONWebKey{Key: priv, Algorithm: encryption.AlgRSAOAEP256, Use: "enc"}
	privRaw, _ := privJWK.MarshalJSON()
	if _, _, err := encryption.ValidateAndNormalizePublicJWK(string(privRaw)); err == nil {
		t.Fatal("expected reject private key")
	}

	sealed, meta, err := encryption.SealString(`{"pw":"s3cret"}`, "secret_value", "ek_1_v1", pub)
	if err != nil {
		t.Fatal(err)
	}
	if sealed == nil || sealed.JWE == "" || meta.Alg != encryption.AlgRSAOAEP256 {
		t.Fatalf("bad seal %#v %#v", sealed, meta)
	}
	data, err := encryption.UnsealString(sealed.JWE, priv)
	if err != nil {
		t.Fatal(err)
	}
	if data != `{"pw":"s3cret"}` {
		t.Fatalf("UnsealString got %q", data)
	}
}
