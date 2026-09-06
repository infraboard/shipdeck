package kube

import (
	"context"
	"testing"
)

func TestStaticDryRunManifests_Deployment(t *testing.T) {
	yaml := `apiVersion: apps/v1
kind: Deployment
metadata:
  name: demo
  namespace: default
spec:
  replicas: 1
  selector:
    matchLabels:
      app: demo
  template:
    metadata:
      labels:
        app: demo
    spec:
      containers:
        - name: demo
          image: demo:latest
`
	res, err := StaticDryRunManifests("default", []WorkloadManifestDoc{{Kind: "Deployment", YAML: yaml}})
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK {
		t.Fatalf("expected ok, errors=%v", res.Errors)
	}
	if res.DryRunLevel != "static" {
		t.Fatalf("dry run level=%s", res.DryRunLevel)
	}
}

func TestDryRunManifests_EmptyDoc(t *testing.T) {
	res, err := (&Client{}).DryRunManifests(context.Background(), "default", nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.OK {
		t.Fatal("expected not ok")
	}
}
