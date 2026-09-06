package kube

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"
)

func TestNewClient_ClientCertificate(t *testing.T) {
	certB64, keyB64 := mustTestClientCertPair(t)
	kc := `
apiVersion: v1
kind: Config
current-context: dd
clusters:
- name: dd
  cluster:
    server: https://127.0.0.1:6443
    insecure-skip-tls-verify: true
users:
- name: dd
  user:
    client-certificate-data: ` + certB64 + `
    client-key-data: ` + keyB64 + `
contexts:
- name: dd
  context:
    cluster: dd
    user: dd
`
	cli, err := NewClient(kc)
	if err != nil {
		t.Fatalf("expected cert auth client: %v", err)
	}
	if cli.Clientset() == nil || cli.RESTConfig() == nil {
		t.Fatal("expected clientset and rest config")
	}
	cli.Close()
}

func TestNewClientFromCredential_BearerToken(t *testing.T) {
	cli, err := NewClientFromCredential("https://127.0.0.1:6443", []byte("test-token"))
	if err != nil {
		t.Fatal(err)
	}
	if cli.RESTConfig() == nil || cli.RESTConfig().BearerToken != "test-token" {
		t.Fatalf("unexpected rest config: %+v", cli.RESTConfig())
	}
	cli.Close()
}

func TestNewClient_InvalidYAML(t *testing.T) {
	_, err := NewClient("not-a-kubeconfig")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "load kubeconfig") && !strings.Contains(err.Error(), "couldn't get") {
		// clientcmd may return various parse errors
		if err.Error() == "" {
			t.Fatal("empty error")
		}
	}
}

func mustTestClientCertPair(t *testing.T) (certB64, keyB64 string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test-client"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	return base64.StdEncoding.EncodeToString(certPEM), base64.StdEncoding.EncodeToString(keyPEM)
}
