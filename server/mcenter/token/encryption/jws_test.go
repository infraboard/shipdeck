package encryption_test

import (
	"crypto/rand"
	"crypto/rsa"
	"testing"

	"github.com/infraboard/shipdeck/server/mcenter/token/encryption"
)

func TestSignVerifyJWSRoundTrip(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	if err := encryption.SetPlatformPrivateKeyForTest(priv, "pk_jws_v1"); err != nil {
		t.Fatal(err)
	}
	jwe := "eyJhbGciOiJSU0EtT0FFUC0yNTYifQ.fake.jwe"
	jws, err := encryption.SignSealedJWE(jwe)
	if err != nil {
		t.Fatal(err)
	}
	if jws == "" {
		t.Fatal("empty jws")
	}
	view, err := encryption.PlatformPublicView()
	if err != nil {
		t.Fatal(err)
	}
	payload, err := encryption.VerifyJWSWithPublicJWK(jws, view.PublicJWK)
	if err != nil {
		t.Fatal(err)
	}
	if string(payload) != jwe {
		t.Fatalf("payload mismatch %q", payload)
	}
	if view.SigAlg != encryption.AlgRS256 {
		t.Fatalf("sig_alg %q", view.SigAlg)
	}
}
