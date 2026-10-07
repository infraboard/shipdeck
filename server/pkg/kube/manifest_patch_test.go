package kube

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

const testDeploymentYAML = `apiVersion: apps/v1
kind: Deployment
metadata:
  name: demo
spec:
  template:
    spec:
      containers:
        - name: app
          image: nginx:1.0
      volumes:
        - name: existing
          emptyDir: {}
`

func configVolume(name string) corev1.Volume {
	return corev1.Volume{
		Name: name,
		VolumeSource: corev1.VolumeSource{
			ConfigMap: &corev1.ConfigMapVolumeSource{
				LocalObjectReference: corev1.LocalObjectReference{Name: name},
			},
		},
	}
}

// 应用配置推导出的卷/挂载必须真的落到 Pod 模板上，且不能把模板自带的卷冲掉。
func TestApplyCreateDeploymentPatchesInjectsConfigMounts(t *testing.T) {
	dep, err := parseDeploymentManifest(testDeploymentYAML)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	applyCreateDeploymentPatches(dep, DeploymentApplyOptions{
		Name:  "demo",
		Image: "nginx:2.0",
		Volumes: []corev1.Volume{
			configVolume("demo-config"),
		},
		VolumeMounts: []corev1.VolumeMount{
			{Name: "demo-config", MountPath: "/etc/apisix/config.yaml", SubPath: "etc_apisix_config.yaml", ReadOnly: true},
			{Name: "demo-config", MountPath: "/usr/local/apisix/plugins/shipdeck-admit.lua", SubPath: "usr_local_apisix_plugins_shipdeck-admit.lua", ReadOnly: true},
		},
		ConfigDigest: "digest-1",
	})

	if got := dep.Spec.Template.Spec.Containers[0].Image; got != "nginx:2.0" {
		t.Fatalf("image not patched: %s", got)
	}
	mounts := dep.Spec.Template.Spec.Containers[0].VolumeMounts
	if len(mounts) != 2 {
		t.Fatalf("want 2 volumeMounts, got %d (%+v)", len(mounts), mounts)
	}
	if mounts[0].MountPath != "/etc/apisix/config.yaml" || mounts[0].SubPath != "etc_apisix_config.yaml" || !mounts[0].ReadOnly {
		t.Fatalf("mount[0] wrong: %+v", mounts[0])
	}
	vols := dep.Spec.Template.Spec.Volumes
	if len(vols) != 2 {
		t.Fatalf("want existing + config volume, got %d (%+v)", len(vols), vols)
	}
	found := map[string]bool{}
	for _, v := range vols {
		found[v.Name] = true
	}
	if !found["existing"] || !found["demo-config"] {
		t.Fatalf("volumes lost: %+v", vols)
	}
	if got := dep.Spec.Template.Annotations[ConfigDigestAnnotation]; got != "digest-1" {
		t.Fatalf("config digest annotation = %q, want digest-1", got)
	}
}

// 重复应用同一份配置必须幂等：不能越挂越多。
func TestApplyCreateDeploymentPatchesConfigMountsIdempotent(t *testing.T) {
	mounts := []corev1.VolumeMount{
		{Name: "demo-config", MountPath: "/etc/a.yaml", SubPath: "etc_a.yaml", ReadOnly: true},
	}
	opts := DeploymentApplyOptions{
		Name:         "demo",
		Image:        "nginx:1.0",
		Volumes:      []corev1.Volume{configVolume("demo-config")},
		VolumeMounts: mounts,
		ConfigDigest: "d1",
	}
	dep, err := parseDeploymentManifest(testDeploymentYAML)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	applyCreateDeploymentPatches(dep, opts)
	applyCreateDeploymentPatches(dep, opts)

	if got := len(dep.Spec.Template.Spec.Containers[0].VolumeMounts); got != 1 {
		t.Fatalf("volumeMounts duplicated: %d", got)
	}
	if got := len(dep.Spec.Template.Spec.Volumes); got != 2 {
		t.Fatalf("volumes duplicated: %d", got)
	}
}

// 同一挂载路径内容变化时以新值为准（配置更新要真的生效）。
func TestMergeVolumeMountsSamePathOverrides(t *testing.T) {
	existing := []corev1.VolumeMount{
		{Name: "demo-config", MountPath: "/etc/a.yaml", SubPath: "old.yaml", ReadOnly: true},
	}
	incoming := []corev1.VolumeMount{
		{Name: "demo-config", MountPath: "/etc/a.yaml", SubPath: "new.yaml", ReadOnly: true},
	}
	out := mergeVolumeMounts(existing, incoming)
	if len(out) != 1 {
		t.Fatalf("want 1, got %d", len(out))
	}
	if out[0].SubPath != "new.yaml" {
		t.Fatalf("subPath not overridden: %s", out[0].SubPath)
	}
}

// 没有关联配置时不能凭空加东西（绝大多数单元走这条路）。
func TestApplyCreateDeploymentPatchesWithoutConfigIsNoop(t *testing.T) {
	dep, err := parseDeploymentManifest(testDeploymentYAML)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	applyCreateDeploymentPatches(dep, DeploymentApplyOptions{Name: "demo", Image: "nginx:1.0"})

	if got := len(dep.Spec.Template.Spec.Containers[0].VolumeMounts); got != 0 {
		t.Fatalf("unexpected volumeMounts: %d", got)
	}
	if got := len(dep.Spec.Template.Spec.Volumes); got != 1 {
		t.Fatalf("existing volume should be untouched, got %d", got)
	}
	if _, ok := dep.Spec.Template.Annotations[ConfigDigestAnnotation]; ok {
		t.Fatal("digest annotation should not be set without config")
	}
}
