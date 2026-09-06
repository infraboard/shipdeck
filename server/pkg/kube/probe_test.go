package kube

import (
	"testing"
)

const sampleKubeconfig = `
apiVersion: v1
kind: Config
current-context: prod-cluster
clusters:
- name: prod-cluster
  cluster:
    server: https://192.168.1.10:6443
    insecure-skip-tls-verify: true
users:
- name: admin
  user:
    token: test-token
contexts:
- name: prod-cluster
  context:
    cluster: prod-cluster
    user: admin
`

func TestParseKubeconfig(t *testing.T) {
	info, err := ParseKubeconfig([]byte(sampleKubeconfig))
	if err != nil {
		t.Fatal(err)
	}
	if info.Server != "https://192.168.1.10:6443" {
		t.Fatalf("server = %q", info.Server)
	}
	if info.Host != "192.168.1.10" {
		t.Fatalf("host = %q", info.Host)
	}
	if info.Port != 6443 {
		t.Fatalf("port = %d", info.Port)
	}
	if info.Protocol != "https" {
		t.Fatalf("protocol = %q", info.Protocol)
	}
	if info.ClusterName != "prod-cluster" {
		t.Fatalf("cluster = %q", info.ClusterName)
	}
	if info.CurrentContext != "prod-cluster" {
		t.Fatalf("context = %q", info.CurrentContext)
	}
}

func TestProbeCredential_InvalidYAML(t *testing.T) {
	_, err := ProbeCredential(t.Context(), []byte("not-a-kubeconfig"))
	if err == nil {
		t.Fatal("expected error")
	}
}
