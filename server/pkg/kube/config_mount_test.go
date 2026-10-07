package kube

import (
	"context"
	"reflect"
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func mustBuildPlan(t *testing.T, unitName, namespace string, files []ConfigMountFile) *ConfigMountPlan {
	t.Helper()
	plan, err := BuildConfigMountPlan(unitName, namespace, files)
	if err != nil {
		t.Fatalf("build plan: %v", err)
	}
	if plan == nil {
		t.Fatal("expected non-nil plan")
	}
	return plan
}

func mountByPath(t *testing.T, plan *ConfigMountPlan, path string) corev1.VolumeMount {
	t.Helper()
	for _, m := range plan.VolumeMounts {
		if m.MountPath == path {
			return m
		}
	}
	t.Fatalf("no volume mount for %q, got %+v", path, plan.VolumeMounts)
	return corev1.VolumeMount{}
}

func volumeByName(t *testing.T, plan *ConfigMountPlan, name string) corev1.Volume {
	t.Helper()
	for _, v := range plan.Volumes {
		if v.Name == name {
			return v
		}
	}
	t.Fatalf("no volume named %q, got %+v", name, plan.Volumes)
	return corev1.Volume{}
}

func TestBuildConfigMountPlan_ConfigMapOnly(t *testing.T) {
	files := []ConfigMountFile{
		{MountPath: "/etc/app/a.conf", Content: "a-content"},
		{MountPath: "/etc/app/b.conf", Content: "b-content"},
	}
	plan := mustBuildPlan(t, "demo", "prod", files)

	if plan.Secret != nil {
		t.Fatalf("expected no secret, got %+v", plan.Secret)
	}
	if plan.ConfigMap == nil {
		t.Fatal("expected a configmap")
	}
	if plan.ConfigMap.Name != "demo-config" || plan.ConfigMap.Namespace != "prod" {
		t.Fatalf("unexpected configmap meta: %s/%s", plan.ConfigMap.Namespace, plan.ConfigMap.Name)
	}
	if len(plan.ConfigMap.Data) != 2 {
		t.Fatalf("expected 2 keys, got %+v", plan.ConfigMap.Data)
	}
	if plan.ConfigMap.Data["etc_app_a.conf"] != "a-content" {
		t.Fatalf("unexpected a key: %+v", plan.ConfigMap.Data)
	}
	if plan.ConfigMap.Data["etc_app_b.conf"] != "b-content" {
		t.Fatalf("unexpected b key: %+v", plan.ConfigMap.Data)
	}
	if len(plan.Volumes) != 1 {
		t.Fatalf("expected exactly 1 volume, got %+v", plan.Volumes)
	}
	vol := plan.Volumes[0]
	if vol.Name != "demo-config" {
		t.Fatalf("unexpected volume name: %s", vol.Name)
	}
	if vol.ConfigMap == nil || vol.ConfigMap.Name != "demo-config" {
		t.Fatalf("unexpected volume source: %+v", vol.VolumeSource)
	}
	if vol.Secret != nil {
		t.Fatalf("unexpected secret volume source: %+v", vol.VolumeSource)
	}

	if len(plan.VolumeMounts) != 2 {
		t.Fatalf("expected 2 volume mounts, got %+v", plan.VolumeMounts)
	}
	// 顺序按 MountPath 排序。
	if plan.VolumeMounts[0].MountPath != "/etc/app/a.conf" || plan.VolumeMounts[1].MountPath != "/etc/app/b.conf" {
		t.Fatalf("volume mounts are not sorted by mount path: %+v", plan.VolumeMounts)
	}
	for _, path := range []string{"/etc/app/a.conf", "/etc/app/b.conf"} {
		m := mountByPath(t, plan, path)
		if m.Name != "demo-config" {
			t.Fatalf("%s: unexpected volume name %s", path, m.Name)
		}
		if m.SubPath == "" || plan.ConfigMap.Data[m.SubPath] == "" {
			t.Fatalf("%s: subPath %q does not point at configmap data", path, m.SubPath)
		}
		if !m.ReadOnly {
			t.Fatalf("%s: expected read-only mount", path)
		}
	}
}

func TestBuildConfigMountPlan_SameFileNameDifferentDirs(t *testing.T) {
	files := []ConfigMountFile{
		{MountPath: "/etc/a/app.conf", Content: "from-a"},
		{MountPath: "/etc/b/app.conf", Content: "from-b"},
	}
	plan := mustBuildPlan(t, "demo", "", files)

	if plan.ConfigMap.Namespace != "default" {
		t.Fatalf("expected default namespace, got %s", plan.ConfigMap.Namespace)
	}
	if len(plan.ConfigMap.Data) != 2 {
		t.Fatalf("expected 2 distinct keys, got %+v", plan.ConfigMap.Data)
	}
	if plan.ConfigMap.Data["etc_a_app.conf"] != "from-a" || plan.ConfigMap.Data["etc_b_app.conf"] != "from-b" {
		t.Fatalf("files overwrote each other: %+v", plan.ConfigMap.Data)
	}

	// key 冲突（字符替换后同名）时必须追加后缀，不能互相覆盖。
	colliding := []ConfigMountFile{
		{MountPath: "/etc/a/my_app.conf", Content: "under"},
		{MountPath: "/etc/a/my app.conf", Content: "space"},
	}
	cplan := mustBuildPlan(t, "demo", "", colliding)
	if len(cplan.ConfigMap.Data) != 2 {
		t.Fatalf("expected 2 keys for colliding names, got %+v", cplan.ConfigMap.Data)
	}
	keys := map[string]string{}
	for k, v := range cplan.ConfigMap.Data {
		keys[k] = v
	}
	if keys["etc_a_my_app.conf"] != "space" || keys["etc_a_my_app.conf_2"] != "under" {
		t.Fatalf("unexpected colliding keys: %+v", keys)
	}
	m1 := mountByPath(t, cplan, "/etc/a/my_app.conf")
	m2 := mountByPath(t, cplan, "/etc/a/my app.conf")
	if m1.SubPath == m2.SubPath {
		t.Fatalf("colliding files share subPath %q", m1.SubPath)
	}
}

func TestBuildConfigMountPlan_MixedSecretAndConfigMap(t *testing.T) {
	files := []ConfigMountFile{
		{MountPath: "/etc/app/plain.conf", Content: "plain"},
		{MountPath: "/etc/app/db.conf", Content: "s3cr3t", Secret: true},
	}
	plan := mustBuildPlan(t, "demo", "prod", files)

	if plan.ConfigMap == nil || plan.Secret == nil {
		t.Fatalf("expected both objects, got cm=%v secret=%v", plan.ConfigMap, plan.Secret)
	}
	if plan.Secret.Name != "demo-secret" || plan.Secret.Namespace != "prod" {
		t.Fatalf("unexpected secret meta: %s/%s", plan.Secret.Namespace, plan.Secret.Name)
	}
	if plan.ConfigMap.Name != "demo-config" {
		t.Fatalf("unexpected configmap name: %s", plan.ConfigMap.Name)
	}
	if len(plan.ConfigMap.Data) != 1 || plan.ConfigMap.Data["etc_app_plain.conf"] != "plain" {
		t.Fatalf("unexpected configmap data: %+v", plan.ConfigMap.Data)
	}
	if len(plan.Secret.StringData) != 1 || plan.Secret.StringData["etc_app_db.conf"] != "s3cr3t" {
		t.Fatalf("unexpected secret stringData: %+v", plan.Secret.StringData)
	}
	if len(plan.Secret.Data) != 0 {
		t.Fatalf("secret should use stringData, not base64 data: %+v", plan.Secret.Data)
	}

	if len(plan.Volumes) != 2 {
		t.Fatalf("expected 2 volumes, got %+v", plan.Volumes)
	}
	cmVol := volumeByName(t, plan, "demo-config")
	if cmVol.ConfigMap == nil || cmVol.ConfigMap.Name != "demo-config" {
		t.Fatalf("unexpected configmap volume: %+v", cmVol.VolumeSource)
	}
	secVol := volumeByName(t, plan, "demo-secret")
	if secVol.Secret == nil || secVol.Secret.SecretName != "demo-secret" {
		t.Fatalf("unexpected secret volume: %+v", secVol.VolumeSource)
	}

	if len(plan.VolumeMounts) != 2 {
		t.Fatalf("expected 2 mounts, got %+v", plan.VolumeMounts)
	}
	if m := mountByPath(t, plan, "/etc/app/db.conf"); m.Name != "demo-secret" || m.SubPath != "etc_app_db.conf" {
		t.Fatalf("unexpected secret mount: %+v", m)
	}
	if m := mountByPath(t, plan, "/etc/app/plain.conf"); m.Name != "demo-config" || m.SubPath != "etc_app_plain.conf" {
		t.Fatalf("unexpected configmap mount: %+v", m)
	}
}

func TestBuildConfigMountPlan_InvalidMountPath(t *testing.T) {
	cases := []struct {
		name string
		path string
	}{
		{name: "relative", path: "etc/app/a.conf"},
		{name: "empty", path: ""},
		{name: "blank", path: "   "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plan, err := BuildConfigMountPlan("demo", "default", []ConfigMountFile{{MountPath: tc.path, Content: "x"}})
			if err == nil {
				t.Fatalf("expected error for mount path %q, got plan %+v", tc.path, plan)
			}
			if plan != nil {
				t.Fatalf("expected nil plan on error, got %+v", plan)
			}
		})
	}
}

func TestBuildConfigMountPlan_EmptyInput(t *testing.T) {
	for name, files := range map[string][]ConfigMountFile{"nil": nil, "empty": {}} {
		plan, err := BuildConfigMountPlan("demo", "default", files)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", name, err)
		}
		if plan == nil {
			t.Fatalf("%s: expected non-nil empty plan", name)
		}
		if plan.ConfigMap != nil || plan.Secret != nil || len(plan.Volumes) != 0 || len(plan.VolumeMounts) != 0 {
			t.Fatalf("%s: expected empty plan, got %+v", name, plan)
		}
	}
}

func TestBuildConfigMountPlan_FileMode(t *testing.T) {
	plan := mustBuildPlan(t, "demo", "default", []ConfigMountFile{
		{MountPath: "/etc/app/a.conf", Content: "a", FileMode: "0640"},
	})
	vol := volumeByName(t, plan, "demo-config")
	if vol.ConfigMap == nil || vol.ConfigMap.DefaultMode == nil {
		t.Fatalf("expected DefaultMode to be set: %+v", vol.VolumeSource)
	}
	if *vol.ConfigMap.DefaultMode != 0o640 {
		t.Fatalf("expected mode 0640, got %#o", *vol.ConfigMap.DefaultMode)
	}

	// 非法/空 mode 不报错、不设置。
	bad := mustBuildPlan(t, "demo", "default", []ConfigMountFile{
		{MountPath: "/etc/app/b.conf", Content: "b", FileMode: "not-octal"},
		{MountPath: "/etc/app/c.conf", Content: "c"},
	})
	if bad.Volumes[0].ConfigMap.DefaultMode != nil {
		t.Fatalf("expected no DefaultMode for invalid mode, got %#o", *bad.Volumes[0].ConfigMap.DefaultMode)
	}

	// Secret 分组同样支持 FileMode。
	sec := mustBuildPlan(t, "demo", "default", []ConfigMountFile{
		{MountPath: "/etc/app/secret.conf", Content: "s", Secret: true, FileMode: "0600"},
	})
	secVol := volumeByName(t, sec, "demo-secret")
	if secVol.Secret == nil || secVol.Secret.DefaultMode == nil || *secVol.Secret.DefaultMode != 0o600 {
		t.Fatalf("expected secret DefaultMode 0600, got %+v", secVol.VolumeSource)
	}
}

func TestBuildConfigMountPlan_Deterministic(t *testing.T) {
	ordered := []ConfigMountFile{
		{MountPath: "/etc/a/app.conf", Content: "from-a"},
		{MountPath: "/etc/b/app.conf", Content: "from-b"},
		{MountPath: "/etc/b/db.conf", Content: "db", Secret: true},
		{MountPath: "/etc/c/secret.conf", Content: "sec", Secret: true},
	}
	base := mustBuildPlan(t, "demo", "prod", ordered)

	shuffled := [][]ConfigMountFile{
		{ordered[3], ordered[1], ordered[2], ordered[0]},
		{ordered[2], ordered[0], ordered[3], ordered[1]},
		{ordered[1], ordered[3], ordered[0], ordered[2]},
	}
	for i, files := range shuffled {
		got := mustBuildPlan(t, "demo", "prod", files)
		if !reflect.DeepEqual(base, got) {
			t.Fatalf("permutation %d produced a different plan:\nbase=%+v\ngot =%+v", i, base, got)
		}
	}

	// key 追加后缀也必须与输入顺序无关。
	a := mustBuildPlan(t, "demo", "default", []ConfigMountFile{
		{MountPath: "/etc/a/my_app.conf", Content: "under"},
		{MountPath: "/etc/a/my app.conf", Content: "space"},
	})
	b := mustBuildPlan(t, "demo", "default", []ConfigMountFile{
		{MountPath: "/etc/a/my app.conf", Content: "space"},
		{MountPath: "/etc/a/my_app.conf", Content: "under"},
	})
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("collision key assignment depends on input order:\na=%+v\nb=%+v", a, b)
	}
}

func TestBuildConfigMountPlan_VolumeNameSanitized(t *testing.T) {
	files := []ConfigMountFile{
		{MountPath: "/etc/app/a.conf", Content: "a"},
		{MountPath: "/etc/app/s.conf", Content: "s", Secret: true},
	}
	plan := mustBuildPlan(t, "Demo_App.Upper", "default", files)

	for _, v := range plan.Volumes {
		for _, r := range v.Name {
			if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '-' {
				t.Fatalf("volume name %q is not a DNS-1123 label", v.Name)
			}
		}
	}
	if plan.Volumes[0].Name != "demo-app-upper-config" || plan.Volumes[1].Name != "demo-app-upper-secret" {
		t.Fatalf("unexpected volume names: %s, %s", plan.Volumes[0].Name, plan.Volumes[1].Name)
	}
}

func TestApplyConfigMountPlan_Noop(t *testing.T) {
	ctx := context.Background()

	if err := (&Client{}).ApplyConfigMountPlan(ctx, "default", nil); err != nil {
		t.Fatalf("nil plan should be a no-op: %v", err)
	}
	if err := (&Client{}).ApplyConfigMountPlan(ctx, "default", &ConfigMountPlan{}); err != nil {
		t.Fatalf("empty plan should be a no-op: %v", err)
	}
	// nil receiver + nil plan 同样是 no-op。
	var nilClient *Client
	if err := nilClient.ApplyConfigMountPlan(ctx, "default", nil); err != nil {
		t.Fatalf("nil client + nil plan should be a no-op: %v", err)
	}

	// 有内容但客户端不可用时必须报错，而不是静默成功。
	plan := mustBuildPlan(t, "demo", "default", []ConfigMountFile{{MountPath: "/etc/app/a.conf", Content: "a"}})
	if err := (&Client{}).ApplyConfigMountPlan(ctx, "default", plan); err == nil {
		t.Fatal("expected error when kubernetes client is nil")
	}
}

func TestConfigMountKeyBase(t *testing.T) {
	cases := map[string]string{
		"/usr/local/apisix/conf/config.yaml": "usr_local_apisix_conf_config.yaml",
		"/etc/a/b-c_d.e":                     "etc_a_b-c_d.e",
		"/":                                  "",
	}
	for in, want := range cases {
		if got := configMountKeyBase(in); got != want {
			t.Fatalf("configMountKeyBase(%q) = %q, want %q", in, got, want)
		}
	}
}

// 环境变量型配置：不能挂载，必须走 valueFrom 引用 Secret/ConfigMap。
//
// 这条通路是 MinIO / Vault / 数据库这类组件能否安装的前提 ——
// 它们只认环境变量传凭证，而写进 args 等于明文进 Deployment。
func TestBuildConfigMountPlanEnvEntries(t *testing.T) {
	plan, err := BuildConfigMountPlan("minio", "ns", []ConfigMountFile{
		{MountPath: "/etc/minio/config.json", Content: "{}"},
		{AsEnv: "MINIO_ROOT_USER", Content: "shipdeck", Secret: true},
		{AsEnv: "MINIO_ROOT_PASSWORD", Content: "s3cr3t", Secret: true},
		{AsEnv: "MINIO_REGION", Content: "us-east-1"},
	})
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if len(plan.Envs) != 3 {
		t.Fatalf("应有 3 个环境变量，got %d", len(plan.Envs))
	}
	// 文件条目仍然挂载，环境变量条目**绝不能**产生 VolumeMount
	if len(plan.VolumeMounts) != 1 {
		t.Fatalf("只应有 1 个挂载（env 条目不该挂载），got %d: %+v", len(plan.VolumeMounts), plan.VolumeMounts)
	}
	if plan.VolumeMounts[0].MountPath != "/etc/minio/config.json" {
		t.Fatalf("挂载项不对: %+v", plan.VolumeMounts[0])
	}

	byName := map[string]corev1.EnvVar{}
	for _, e := range plan.Envs {
		byName[e.Name] = e
	}
	// 敏感项走 Secret，非敏感项走 ConfigMap
	for _, name := range []string{"MINIO_ROOT_USER", "MINIO_ROOT_PASSWORD"} {
		e, ok := byName[name]
		if !ok {
			t.Fatalf("缺少环境变量 %s", name)
		}
		if e.ValueFrom == nil || e.ValueFrom.SecretKeyRef == nil {
			t.Fatalf("%s 必须走 secretKeyRef（凭证不能明文进 Pod spec）: %+v", name, e)
		}
		if e.Value != "" {
			t.Fatalf("%s 不应直接携带明文值", name)
		}
	}
	if e := byName["MINIO_REGION"]; e.ValueFrom == nil || e.ValueFrom.ConfigMapKeyRef == nil {
		t.Fatalf("非敏感项应走 configMapKeyRef: %+v", e)
	}

	// key 必须真的存在于对象里，否则 valueFrom 解析不到、容器起不来
	if plan.Secret == nil || len(plan.Secret.StringData) != 2 {
		t.Fatalf("Secret 应含 2 个 key，got %+v", plan.Secret)
	}
	if plan.ConfigMap == nil || len(plan.ConfigMap.Data) != 2 {
		t.Fatalf("ConfigMap 应含 2 个 key（config.json + MINIO_REGION），got %+v", plan.ConfigMap)
	}
	for _, e := range plan.Envs {
		ref := e.ValueFrom.SecretKeyRef
		if ref == nil {
			ref = nil
		}
		if ref != nil {
			if _, ok := plan.Secret.StringData[ref.Key]; !ok {
				t.Fatalf("Secret 里没有 key %q（valueFrom 会解析失败）", ref.Key)
			}
			continue
		}
		if cm := e.ValueFrom.ConfigMapKeyRef; cm != nil {
			if _, ok := plan.ConfigMap.Data[cm.Key]; !ok {
				t.Fatalf("ConfigMap 里没有 key %q", cm.Key)
			}
		}
	}
}

// 非法环境变量名要在计划阶段就拦下（否则 k8s 会拒绝整个 Pod）。
func TestBuildConfigMountPlanRejectsBadEnvName(t *testing.T) {
	if _, err := BuildConfigMountPlan("u", "ns", []ConfigMountFile{{AsEnv: "1BAD-NAME", Content: "x"}}); err == nil {
		t.Fatal("非法环境变量名应当报错")
	}
}

// 合并语义：同名覆盖、其余保留（不能把清单里已有的 env 抹掉）。
func TestMergeConfigEnvs(t *testing.T) {
	existing := []corev1.EnvVar{{Name: "A", Value: "1"}, {Name: "B", Value: "2"}}
	incoming := []corev1.EnvVar{{Name: "B", Value: "22"}, {Name: "C", Value: "3"}}
	got := mergeConfigEnvs(existing, incoming)
	if len(got) != 3 {
		t.Fatalf("应得到 3 个（同名覆盖不新增），got %d: %+v", len(got), got)
	}
	byName := map[string]string{}
	for _, e := range got {
		byName[e.Name] = e.Value
	}
	if byName["A"] != "1" || byName["B"] != "22" || byName["C"] != "3" {
		t.Fatalf("合并结果不对: %+v", byName)
	}
}
