package kube

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	// configMountConfigSuffix ConfigMap 对象名 / volume 名后缀。
	configMountConfigSuffix = "-config"
	// configMountSecretSuffix Secret 对象名 / volume 名后缀。
	configMountSecretSuffix = "-secret"
	// configMountDefaultNamespace namespace 缺省值。
	configMountDefaultNamespace = "default"
)

// ConfigMountFile 一个要落到容器里的配置文件（来自部署单元关联的应用配置）。
type ConfigMountFile struct {
	MountPath string // 容器内绝对路径，如 /usr/local/apisix/conf/config.yaml
	Content   string
	FileMode  string // 可选，"0644" 这类八进制字符串
	Secret    bool   // true 走 Secret，false 走 ConfigMap
	// AsEnv 非空时**不作为文件挂载**，而是注入成同名环境变量。
	//
	// 为什么必须有这条通路：绝大多数现成组件（MinIO / Vault / 各类数据库 / Redis）
	// 都只认环境变量或启动参数传凭证，"只能挂文件"会把它们挡在门外 ——
	// 而把凭证写进 args 又等于明文进 Deployment，更糟。
	// 实现走 valueFrom.secretKeyRef/configMapKeyRef，凭证不出现在 Pod spec 里。
	AsEnv string
}

// ConfigMountPlan 由一组配置文件推导出的挂载方案。
//
// ConfigMap / Secret 只在对应分组非空时才有值；每个分组只产生一个 Volume，
// 通过 VolumeMount 的 SubPath 把单个文件挂到各自的绝对路径上。
type ConfigMountPlan struct {
	ConfigMap    *corev1.ConfigMap
	Secret       *corev1.Secret
	Volumes      []corev1.Volume
	VolumeMounts []corev1.VolumeMount
	// Envs 以环境变量形式下发的配置项（valueFrom 引用上面的 ConfigMap/Secret key）
	Envs []corev1.EnvVar
}

// BuildConfigMountPlan 纯函数，不访问集群，便于单测。
// unitName 用于生成对象名，namespace 落到对象上。files 为空时返回空 plan（不报错）。
//
// 顺序确定性：始终按 MountPath 字典序处理，因此 key 分配、Volumes、VolumeMounts
// 的顺序与入参顺序无关。
func BuildConfigMountPlan(unitName, namespace string, files []ConfigMountFile) (*ConfigMountPlan, error) {
	plan := &ConfigMountPlan{}
	if len(files) == 0 {
		return plan, nil
	}

	// 拷贝后排序，避免修改调用方切片。
	sorted := make([]ConfigMountFile, len(files))
	copy(sorted, files)
	sort.SliceStable(sorted, func(i, j int) bool {
		return configEntryOrderKey(sorted[i]) < configEntryOrderKey(sorted[j])
	})

	// 先整体校验，保证出错时不返回半成品 plan。
	for i := range sorted {
		f := sorted[i]
		if strings.TrimSpace(f.AsEnv) != "" {
			if !configEnvNamePattern.MatchString(f.AsEnv) {
				return nil, fmt.Errorf("config env name %q is invalid", f.AsEnv)
			}
			continue
		}
		if strings.TrimSpace(f.MountPath) == "" || !strings.HasPrefix(f.MountPath, "/") {
			return nil, fmt.Errorf("config mount path %q must be a non-empty absolute path", f.MountPath)
		}
	}

	ns := strings.TrimSpace(namespace)
	if ns == "" {
		ns = configMountDefaultNamespace
	}
	unitName = strings.TrimSpace(unitName)

	cmName := unitName + configMountConfigSuffix
	secretName := unitName + configMountSecretSuffix
	cmVolumeName := configMountVolumeName(unitName, configMountConfigSuffix)
	secretVolumeName := configMountVolumeName(unitName, configMountSecretSuffix)

	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{Name: cmName, Namespace: ns},
		Data:       map[string]string{},
	}
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: secretName, Namespace: ns},
		StringData: map[string]string{},
	}

	cmKeys := map[string]bool{}
	secretKeys := map[string]bool{}
	// 一个分组只有一个 VolumeSource，只能有一个 DefaultMode；
	// 取组内（按 MountPath 排序后）第一个可解析的 FileMode，保证结果确定。
	var cmMode, secretMode *int32
	hasConfigMap, hasSecret := false, false

	for i := range sorted {
		f := sorted[i]

		// 环境变量形式：仍然落到同一个 ConfigMap/Secret，但引用方式是 valueFrom，
		// 而不是挂载 —— 凭证不会出现在 Pod spec 里。
		if env := strings.TrimSpace(f.AsEnv); env != "" {
			if f.Secret {
				hasSecret = true
				key := nextConfigMountKey(secretKeys, env)
				secret.StringData[key] = f.Content
				plan.Envs = append(plan.Envs, corev1.EnvVar{
					Name: env,
					ValueFrom: &corev1.EnvVarSource{
						SecretKeyRef: &corev1.SecretKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{Name: secretName},
							Key:                  key,
						},
					},
				})
				continue
			}
			hasConfigMap = true
			key := nextConfigMountKey(cmKeys, env)
			cm.Data[key] = f.Content
			plan.Envs = append(plan.Envs, corev1.EnvVar{
				Name: env,
				ValueFrom: &corev1.EnvVarSource{
					ConfigMapKeyRef: &corev1.ConfigMapKeySelector{
						LocalObjectReference: corev1.LocalObjectReference{Name: cmName},
						Key:                  key,
					},
				},
			})
			continue
		}

		if f.Secret {
			hasSecret = true
			key := nextConfigMountKey(secretKeys, f.MountPath)
			secret.StringData[key] = f.Content
			if secretMode == nil {
				secretMode = parseConfigMountFileMode(f.FileMode)
			}
			plan.VolumeMounts = append(plan.VolumeMounts, corev1.VolumeMount{
				Name:      secretVolumeName,
				MountPath: f.MountPath,
				SubPath:   key,
				ReadOnly:  true,
			})
			continue
		}

		hasConfigMap = true
		key := nextConfigMountKey(cmKeys, f.MountPath)
		cm.Data[key] = f.Content
		if cmMode == nil {
			cmMode = parseConfigMountFileMode(f.FileMode)
		}
		plan.VolumeMounts = append(plan.VolumeMounts, corev1.VolumeMount{
			Name:      cmVolumeName,
			MountPath: f.MountPath,
			SubPath:   key,
			ReadOnly:  true,
		})
	}

	if hasConfigMap {
		plan.ConfigMap = cm
		plan.Volumes = append(plan.Volumes, corev1.Volume{
			Name: cmVolumeName,
			VolumeSource: corev1.VolumeSource{
				ConfigMap: &corev1.ConfigMapVolumeSource{
					LocalObjectReference: corev1.LocalObjectReference{Name: cmName},
					DefaultMode:          cmMode,
				},
			},
		})
	}
	if hasSecret {
		plan.Secret = secret
		plan.Volumes = append(plan.Volumes, corev1.Volume{
			Name: secretVolumeName,
			VolumeSource: corev1.VolumeSource{
				Secret: &corev1.SecretVolumeSource{
					SecretName:  secretName,
					DefaultMode: secretMode,
				},
			},
		})
	}

	return plan, nil
}

// nextConfigMountKey 由 MountPath 推导 ConfigMap/Secret 的 key：
// 去掉前导 "/"，把不属于 [A-Za-z0-9._-] 的字符替换成 "_"；
// 若 key 已被占用（例如不同目录下的同名文件），追加 _2、_3… 保证组内唯一。
func nextConfigMountKey(used map[string]bool, mountPath string) string {
	base := configMountKeyBase(mountPath)
	if base == "" {
		base = "_"
	}
	key := base
	for n := 2; used[key]; n++ {
		key = fmt.Sprintf("%s_%d", base, n)
	}
	used[key] = true
	return key
}

func configMountKeyBase(mountPath string) string {
	p := strings.TrimPrefix(mountPath, "/")
	var b strings.Builder
	b.Grow(len(p))
	for _, r := range p {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '.', r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	return b.String()
}

// parseConfigMountFileMode 解析八进制文件权限；为空或解析失败返回 nil（不报错）。
func parseConfigMountFileMode(mode string) *int32 {
	mode = strings.TrimSpace(mode)
	if mode == "" {
		return nil
	}
	v, err := strconv.ParseInt(mode, 8, 32)
	if err != nil || v < 0 || v > 0o7777 {
		return nil
	}
	m := int32(v)
	return &m
}

// configMountVolumeName 生成合法 DNS-1123 label 的 volume 名：
// unitName 里的非法字符清理为 "-"，整体小写，超长时截断，再拼上后缀。
// 后缀单独拼接可保证同一 unitName 的 config/secret volume 名不会因截断而重复。
func configMountVolumeName(unitName, suffix string) string {
	base := sanitizeDNS1123Label(unitName)
	if base == "" {
		base = "unit"
	}
	if max := 63 - len(suffix); max > 0 && len(base) > max {
		base = strings.Trim(base[:max], "-")
	}
	if base == "" {
		base = "unit"
	}
	return base + suffix
}

func sanitizeDNS1123Label(in string) string {
	in = strings.ToLower(strings.TrimSpace(in))
	var b strings.Builder
	b.Grow(len(in))
	for _, r := range in {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

// ApplyConfigMountPlan 把 plan 里的 ConfigMap/Secret 幂等地落到集群（存在则 Update，不存在则 Create）。
// plan 为 nil 或两个对象都为 nil 时是 no-op。
func (c *Client) ApplyConfigMountPlan(ctx context.Context, namespace string, plan *ConfigMountPlan) error {
	if plan == nil || (plan.ConfigMap == nil && plan.Secret == nil) {
		return nil
	}
	if c == nil || c.client == nil {
		return fmt.Errorf("kubernetes client is nil")
	}

	ns := strings.TrimSpace(namespace)
	if ns == "" && plan.ConfigMap != nil {
		ns = strings.TrimSpace(plan.ConfigMap.Namespace)
	}
	if ns == "" && plan.Secret != nil {
		ns = strings.TrimSpace(plan.Secret.Namespace)
	}
	if ns == "" {
		ns = configMountDefaultNamespace
	}

	if plan.ConfigMap != nil {
		if err := c.applyConfigMap(ctx, ns, plan.ConfigMap); err != nil {
			return err
		}
	}
	if plan.Secret != nil {
		if err := c.applySecret(ctx, ns, plan.Secret); err != nil {
			return err
		}
	}
	return nil
}

func (c *Client) applyConfigMap(ctx context.Context, ns string, cm *corev1.ConfigMap) error {
	name := strings.TrimSpace(cm.Name)
	if name == "" {
		return fmt.Errorf("configmap name is required")
	}
	desired := cm.DeepCopy()
	desired.Namespace = ns

	existing, err := c.client.CoreV1().ConfigMaps(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		if !apierrors.IsNotFound(err) {
			return fmt.Errorf("get configmap %s/%s: %w", ns, name, err)
		}
		if _, cerr := c.client.CoreV1().ConfigMaps(ns).Create(ctx, desired, metav1.CreateOptions{}); cerr != nil {
			return fmt.Errorf("create configmap %s/%s: %w", ns, name, cerr)
		}
		return nil
	}

	existing.Data = desired.Data
	existing.BinaryData = desired.BinaryData
	if _, uerr := c.client.CoreV1().ConfigMaps(ns).Update(ctx, existing, metav1.UpdateOptions{}); uerr != nil {
		return fmt.Errorf("update configmap %s/%s: %w", ns, name, uerr)
	}
	return nil
}

func (c *Client) applySecret(ctx context.Context, ns string, secret *corev1.Secret) error {
	name := strings.TrimSpace(secret.Name)
	if name == "" {
		return fmt.Errorf("secret name is required")
	}
	desired := secret.DeepCopy()
	desired.Namespace = ns

	// plan 用 StringData 表达明文内容；这里把它折叠进 Data，
	// 避免依赖 apiserver 对 StringData 的服务端合并（create/update 行为一致）。
	if len(desired.StringData) > 0 {
		if desired.Data == nil {
			desired.Data = make(map[string][]byte, len(desired.StringData))
		}
		for k, v := range desired.StringData {
			desired.Data[k] = []byte(v)
		}
		desired.StringData = nil
	}

	existing, err := c.client.CoreV1().Secrets(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		if !apierrors.IsNotFound(err) {
			return fmt.Errorf("get secret %s/%s: %w", ns, name, err)
		}
		if _, cerr := c.client.CoreV1().Secrets(ns).Create(ctx, desired, metav1.CreateOptions{}); cerr != nil {
			return fmt.Errorf("create secret %s/%s: %w", ns, name, cerr)
		}
		return nil
	}

	existing.Data = desired.Data
	existing.StringData = nil
	if desired.Type != "" {
		existing.Type = desired.Type
	}
	if _, uerr := c.client.CoreV1().Secrets(ns).Update(ctx, existing, metav1.UpdateOptions{}); uerr != nil {
		return fmt.Errorf("update secret %s/%s: %w", ns, name, uerr)
	}
	return nil
}

// configEnvNamePattern 环境变量名规则（POSIX 风格）。
var configEnvNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// configEntryOrderKey 排序键：env 项按变量名、挂载项按路径 ——
// 保证输出与入参顺序无关（与既有约定一致）。
func configEntryOrderKey(f ConfigMountFile) string {
	if env := strings.TrimSpace(f.AsEnv); env != "" {
		return "env:" + env
	}
	return "file:" + f.MountPath
}
