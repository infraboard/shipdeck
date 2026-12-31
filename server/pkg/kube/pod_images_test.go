package kube

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// containerStatuses 才是 kubelet 实际观测；Pod spec 只是期望声明。
func TestMapPodContainerImagesFromStatus(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "demo-pod", Namespace: "default"},
		Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: "registry/demo:spec-tag"}}},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{{
				Name:    "app",
				Image:   "registry/demo@sha256:1111111111111111111111111111111111111111111111111111111111111111",
				ImageID: "docker-pullable://registry/demo@sha256:1111111111111111111111111111111111111111111111111111111111111111",
				Ready:   true,
			}},
		},
	}
	got := mapPod(pod)
	if len(got.ContainerImages) != 1 {
		t.Fatalf("ContainerImages = %+v, want 1", got.ContainerImages)
	}
	img := got.ContainerImages[0]
	if img.Kind != "app" || img.Image != pod.Status.ContainerStatuses[0].Image || img.ImageID != pod.Status.ContainerStatuses[0].ImageID || !img.Ready {
		t.Fatalf("unexpected observed image: %+v", img)
	}
	if got.Image != "registry/demo:spec-tag" {
		t.Fatalf("legacy Image = %q, want spec image kept for compatibility", got.Image)
	}
}

func TestMapPodContainerImagesIncludeAllContainerKinds(t *testing.T) {
	pod := &corev1.Pod{
		Spec: corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: "registry/app:spec"}}},
		Status: corev1.PodStatus{
			ContainerStatuses:          []corev1.ContainerStatus{{Name: "app", Image: "registry/app@sha256:1", ImageID: "id-1"}},
			InitContainerStatuses:      []corev1.ContainerStatus{{Name: "init", Image: "registry/init:1", ImageID: "id-init"}},
			EphemeralContainerStatuses: []corev1.ContainerStatus{{Name: "debug", Image: "registry/debug:1", ImageID: "id-debug"}},
		},
	}
	got := mapPod(pod)
	if len(got.ContainerImages) != 3 {
		t.Fatalf("ContainerImages = %+v, want app+init+ephemeral", got.ContainerImages)
	}
	byName := map[string]PodContainerImage{}
	for _, img := range got.ContainerImages {
		byName[img.Name] = img
	}
	for name, kind := range map[string]string{"app": "app", "init": "init", "debug": "ephemeral"} {
		if byName[name].Kind != kind {
			t.Errorf("%s kind = %q, want %q", name, byName[name].Kind, kind)
		}
	}
}

func TestMapPodWithoutContainerStatusesHasNoObservedImages(t *testing.T) {
	pod := &corev1.Pod{Spec: corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: "registry/app:tag"}}}}
	got := mapPod(pod)
	if len(got.ContainerImages) != 0 {
		t.Fatalf("ContainerImages = %+v, want none", got.ContainerImages)
	}
}

func TestMapPodRunningTestdataHasObservedImageID(t *testing.T) {
	got := mapPod(func() *corev1.Pod { p := loadPod(t, "pod_running_ready.json"); return &p }())
	if len(got.ContainerImages) != 1 {
		t.Fatalf("testdata ContainerImages = %+v, want 1", got.ContainerImages)
	}
	if got.ContainerImages[0].ImageID == "" || got.ContainerImages[0].Image == "" {
		t.Fatalf("testdata should carry observed image/imageID: %+v", got.ContainerImages[0])
	}
}
