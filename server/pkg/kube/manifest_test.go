package kube

import (
	"testing"

	appsv1 "k8s.io/api/apps/v1"
)

const sampleDeploymentYAML = `apiVersion: apps/v1
kind: Deployment
metadata:
  name: demo-service
  namespace: default
spec:
  replicas: 1
  selector:
    matchLabels:
      app.kubernetes.io/name: demo-service
  template:
    metadata:
      labels:
        app.kubernetes.io/name: demo-service
    spec:
      containers:
        - name: demo-service
          image: nginx:latest
`

func TestParseDeploymentManifest(t *testing.T) {
	dep, err := parseDeploymentManifest(sampleDeploymentYAML)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if dep.Name != "demo-service" {
		t.Fatalf("unexpected name: %s", dep.Name)
	}
}

func TestApplyCreateDeploymentPatches_OverrideNameAndImage(t *testing.T) {
	dep, err := parseDeploymentManifest(sampleDeploymentYAML)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	replicas := int32(3)
	opts := CreateDeploymentFromManifestOptions{
		Namespace: "staging",
		Name:      "devops-server",
		Image:     "registry.example.com/app:v2",
		Replicas:  &replicas,
		StrategyType: appsv1.RecreateDeploymentStrategyType,
	}
	applyCreateDeploymentPatches(dep, opts)
	if dep.Name != "devops-server" {
		t.Fatalf("name: %s", dep.Name)
	}
	if dep.Spec.Replicas == nil || *dep.Spec.Replicas != 3 {
		t.Fatalf("replicas: %+v", dep.Spec.Replicas)
	}
	if dep.Spec.Template.Spec.Containers[0].Image != "registry.example.com/app:v2" {
		t.Fatalf("image: %s", dep.Spec.Template.Spec.Containers[0].Image)
	}
	if dep.Spec.Selector.MatchLabels["app.kubernetes.io/name"] != "devops-server" {
		t.Fatalf("selector label: %+v", dep.Spec.Selector.MatchLabels)
	}
	if dep.Spec.Strategy.Type != appsv1.RecreateDeploymentStrategyType {
		t.Fatalf("strategy: %s", dep.Spec.Strategy.Type)
	}
}
