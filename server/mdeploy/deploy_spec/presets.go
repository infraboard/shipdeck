package deployspec

import "fmt"

// PresetMeta 预置元数据（catalog 下发）；含成本体感字段便于选型控本。
type PresetMeta struct {
	DeployMode  DEPLOY_MODE `json:"deploy_mode" description:"部署模式"`
	Profile     PROFILE     `json:"profile" description:"资源画像"`
	Size        SIZE        `json:"size" description:"规格档"`
	Title       string      `json:"title" description:"标题"`
	Description string      `json:"description" description:"描述"`
	Default     bool        `json:"default,omitempty" description:"default"` // 该 profile 推荐默认（通常各类型 medium）
	// 成本感知（相对指数，非账单金额；同 mode 内可比）
	CostIndex int            `json:"cost_index" description:"cost index"` // 中档≈4；超小1 … 超大16
	CostLabel string         `json:"cost_label" description:"cost label"` // 如「约 1×」「约 4×（基准）」
	CostHint  string         `json:"cost_hint" description:"cost hint"`   // 选型说明
	Spec      map[string]any `json:"spec" description:"规格内容"`
}

type PresetDetail struct {
	PresetMeta
}

func sizeTitle(size SIZE) string {
	switch size {
	case SIZE_TINY:
		return "超小"
	case SIZE_SMALL:
		return "小"
	case SIZE_MEDIUM:
		return "中"
	case SIZE_LARGE:
		return "大"
	case SIZE_XLARGE:
		return "超大"
	default:
		return string(size)
	}
}

func costLabel(size SIZE) string {
	idx := CostIndexBySize(size)
	if size == SIZE_MEDIUM {
		return fmt.Sprintf("约 %d×（成本基准）", idx)
	}
	return fmt.Sprintf("约 %d×", idx)
}

func AllPresets() []PresetMeta {
	out := make([]PresetMeta, 0, 80)
	out = append(out, buildModePresets(MODE_K8S, k8sSpecAt)...)
	out = append(out, buildModePresets(MODE_VM, vmSpecAt)...)
	out = append(out, buildModePresets(MODE_LAMBDA, lambdaSpecAt)...)
	out = append(out, buildModePresets(MODE_AWS_STACK, awsStackSpecAt)...)
	return out
}

func buildModePresets(mode DEPLOY_MODE, specFn func(PROFILE, SIZE) map[string]any) []PresetMeta {
	out := make([]PresetMeta, 0, 20)
	for _, profile := range BuiltinProfiles() {
		for _, size := range BuiltinSizes() {
			p := PresetMeta{
				DeployMode:  mode,
				Profile:     profile,
				Size:        size,
				Title:       fmt.Sprintf("%s · %s", profileTitle(profile), sizeTitle(size)),
				Description: profileSizeDesc(mode, profile, size),
				Default:     size == SIZE_MEDIUM,
				CostIndex:   CostIndexBySize(size),
				CostLabel:   costLabel(size),
				CostHint:    costHint(profile, size),
				Spec:        withCost(specFn(profile, size), size),
			}
			out = append(out, p)
		}
	}
	return out
}

func withCost(spec map[string]any, size SIZE) map[string]any {
	if spec == nil {
		spec = map[string]any{}
	}
	spec["cost_index"] = CostIndexBySize(size)
	spec["cost_label"] = costLabel(size)
	return spec
}

func profileTitle(p PROFILE) string {
	switch p {
	case PROFILE_GENERAL:
		return "通用"
	case PROFILE_CPU:
		return "CPU 型"
	case PROFILE_MEMORY:
		return "内存型"
	case PROFILE_IO:
		return "IO 型"
	default:
		return string(p)
	}
}

func profileSizeDesc(mode DEPLOY_MODE, profile PROFILE, size SIZE) string {
	base := ""
	switch profile {
	case PROFILE_GENERAL:
		base = "CPU/内存均衡"
	case PROFILE_CPU:
		base = "偏算力（CPU 占比更高）"
	case PROFILE_MEMORY:
		base = "偏内存"
	case PROFILE_IO:
		base = "偏本地盘/吞吐"
	}
	return fmt.Sprintf("%s · %s档；用于感知相对成本并控本。", base, sizeTitle(size))
}

func costHint(profile PROFILE, size SIZE) string {
	switch size {
	case SIZE_TINY:
		return "优先用于边车、探针、极低流量；控本首选。"
	case SIZE_SMALL:
		return "轻量服务常用；流量升高前勿盲目升档。"
	case SIZE_MEDIUM:
		return "常规业务默认推荐；对比其他档位的成本锚点。"
	case SIZE_LARGE:
		return "中高负载；升档前先确认利用率，避免闲置浪费。"
	case SIZE_XLARGE:
		return "核心高峰容量；成本最高，需有明确容量依据。"
	default:
		return ""
	}
}

func FindPreset(mode DEPLOY_MODE, profile PROFILE, size SIZE) (*PresetMeta, error) {
	if size == "" {
		size = SIZE_MEDIUM
	}
	for _, p := range AllPresets() {
		if p.DeployMode == mode && p.Profile == profile && p.Size == size {
			cp := p
			return &cp, nil
		}
	}
	return nil, fmt.Errorf("preset %s/%s/%s not found", mode, profile, size)
}

// —— K8s：对齐常见 container T-shirt sizing ——

func k8sSpecAt(profile PROFILE, size SIZE) map[string]any {
	// cpu_req, cpu_lim, mem_req, mem_lim, eph, replicas
	type row struct {
		cr, cl, mr, ml, eph string
		rep                 int
	}
	table := map[PROFILE]map[SIZE]row{
		PROFILE_GENERAL: {
			SIZE_TINY:   {"50m", "100m", "64Mi", "128Mi", "512Mi", 1},
			SIZE_SMALL:  {"100m", "250m", "128Mi", "256Mi", "1Gi", 1},
			SIZE_MEDIUM: {"250m", "500m", "256Mi", "512Mi", "1Gi", 2},
			SIZE_LARGE:  {"500m", "1", "512Mi", "1Gi", "2Gi", 2},
			SIZE_XLARGE: {"1", "2", "1Gi", "2Gi", "4Gi", 3},
		},
		PROFILE_CPU: {
			SIZE_TINY:   {"100m", "250m", "64Mi", "128Mi", "512Mi", 1},
			SIZE_SMALL:  {"250m", "500m", "128Mi", "256Mi", "1Gi", 1},
			SIZE_MEDIUM: {"500m", "1", "256Mi", "512Mi", "1Gi", 2},
			SIZE_LARGE:  {"1", "2", "512Mi", "1Gi", "2Gi", 2},
			SIZE_XLARGE: {"2", "4", "1Gi", "2Gi", "4Gi", 3},
		},
		PROFILE_MEMORY: {
			SIZE_TINY:   {"50m", "100m", "256Mi", "512Mi", "512Mi", 1},
			SIZE_SMALL:  {"100m", "250m", "512Mi", "1Gi", "1Gi", 1},
			SIZE_MEDIUM: {"250m", "500m", "1Gi", "2Gi", "2Gi", 2},
			SIZE_LARGE:  {"500m", "1", "2Gi", "4Gi", "4Gi", 2},
			SIZE_XLARGE: {"1", "2", "4Gi", "8Gi", "8Gi", 3},
		},
		PROFILE_IO: {
			SIZE_TINY:   {"50m", "100m", "64Mi", "128Mi", "2Gi", 1},
			SIZE_SMALL:  {"100m", "250m", "128Mi", "256Mi", "4Gi", 1},
			SIZE_MEDIUM: {"250m", "500m", "256Mi", "512Mi", "8Gi", 2},
			SIZE_LARGE:  {"500m", "1", "512Mi", "1Gi", "16Gi", 2},
			SIZE_XLARGE: {"1", "2", "1Gi", "2Gi", "32Gi", 3},
		},
	}
	r := table[profile][size]
	return map[string]any{
		"cpu_request": r.cr, "cpu_limit": r.cl,
		"memory_request": r.mr, "memory_limit": r.ml,
		"ephemeral_storage_limit": r.eph, "recommended_replicas": r.rep,
	}
}

func vmSpecAt(profile PROFILE, size SIZE) map[string]any {
	type row struct {
		vcpu, mem, disk int
		diskType        string
		n               int
	}
	table := map[PROFILE]map[SIZE]row{
		PROFILE_GENERAL: {
			SIZE_TINY:   {1, 1024, 20, "ssd", 1},
			SIZE_SMALL:  {2, 4096, 40, "ssd", 1},
			SIZE_MEDIUM: {4, 8192, 80, "ssd", 2},
			SIZE_LARGE:  {8, 16384, 160, "ssd", 2},
			SIZE_XLARGE: {16, 32768, 320, "ssd", 3},
		},
		PROFILE_CPU: {
			SIZE_TINY:   {2, 2048, 20, "ssd", 1},
			SIZE_SMALL:  {4, 4096, 40, "ssd", 1},
			SIZE_MEDIUM: {8, 8192, 80, "ssd", 2},
			SIZE_LARGE:  {16, 16384, 160, "ssd", 2},
			SIZE_XLARGE: {32, 32768, 320, "ssd", 3},
		},
		PROFILE_MEMORY: {
			SIZE_TINY:   {1, 4096, 20, "ssd", 1},
			SIZE_SMALL:  {2, 8192, 40, "ssd", 1},
			SIZE_MEDIUM: {4, 16384, 80, "ssd", 2},
			SIZE_LARGE:  {8, 32768, 160, "ssd", 2},
			SIZE_XLARGE: {16, 65536, 320, "ssd", 3},
		},
		PROFILE_IO: {
			SIZE_TINY:   {1, 2048, 100, "ssd", 1},
			SIZE_SMALL:  {2, 4096, 250, "ssd", 1},
			SIZE_MEDIUM: {4, 8192, 500, "ssd", 2},
			SIZE_LARGE:  {8, 16384, 1000, "ssd", 2},
			SIZE_XLARGE: {16, 32768, 2000, "ssd", 3},
		},
	}
	r := table[profile][size]
	return map[string]any{
		"vcpu": r.vcpu, "memory_mb": r.mem, "disk_gb": r.disk, "disk_type": r.diskType,
		"recommended_instances": r.n,
	}
}

func lambdaSpecAt(profile PROFILE, size SIZE) map[string]any {
	// Lambda 计费强绑定内存；尺码≈内存档
	type row struct{ mem, timeout, eph int }
	table := map[PROFILE]map[SIZE]row{
		PROFILE_GENERAL: {
			SIZE_TINY: {128, 15, 512}, SIZE_SMALL: {256, 30, 512}, SIZE_MEDIUM: {512, 30, 512},
			SIZE_LARGE: {1024, 60, 1024}, SIZE_XLARGE: {2048, 60, 2048},
		},
		PROFILE_CPU: {
			SIZE_TINY: {256, 15, 512}, SIZE_SMALL: {512, 30, 512}, SIZE_MEDIUM: {1024, 60, 512},
			SIZE_LARGE: {3008, 60, 1024}, SIZE_XLARGE: {6144, 120, 2048},
		},
		PROFILE_MEMORY: {
			SIZE_TINY: {512, 15, 512}, SIZE_SMALL: {1024, 30, 1024}, SIZE_MEDIUM: {2048, 60, 2048},
			SIZE_LARGE: {4096, 120, 4096}, SIZE_XLARGE: {10240, 120, 10240},
		},
		PROFILE_IO: {
			SIZE_TINY: {256, 15, 2048}, SIZE_SMALL: {512, 30, 4096}, SIZE_MEDIUM: {1024, 60, 10240},
			SIZE_LARGE: {2048, 60, 20480}, SIZE_XLARGE: {4096, 120, 10240},
		},
	}
	r := table[profile][size]
	return map[string]any{"memory_mb": r.mem, "timeout_sec": r.timeout, "ephemeral_storage_mb": r.eph}
}

func awsStackSpecAt(profile PROFILE, size SIZE) map[string]any {
	type row struct {
		cls     string
		storage int
	}
	table := map[PROFILE]map[SIZE]row{
		PROFILE_GENERAL: {
			SIZE_TINY: {"t3.micro", 20}, SIZE_SMALL: {"t3.small", 40}, SIZE_MEDIUM: {"m5.large", 80},
			SIZE_LARGE: {"m5.xlarge", 160}, SIZE_XLARGE: {"m5.2xlarge", 320},
		},
		PROFILE_CPU: {
			SIZE_TINY: {"c5.large", 20}, SIZE_SMALL: {"c5.xlarge", 40}, SIZE_MEDIUM: {"c5.2xlarge", 80},
			SIZE_LARGE: {"c5.4xlarge", 160}, SIZE_XLARGE: {"c5.9xlarge", 320},
		},
		PROFILE_MEMORY: {
			SIZE_TINY: {"r5.large", 20}, SIZE_SMALL: {"r5.xlarge", 40}, SIZE_MEDIUM: {"r5.2xlarge", 80},
			SIZE_LARGE: {"r5.4xlarge", 160}, SIZE_XLARGE: {"r5.8xlarge", 320},
		},
		PROFILE_IO: {
			SIZE_TINY: {"m5.large", 100}, SIZE_SMALL: {"m5.xlarge", 250}, SIZE_MEDIUM: {"m5.2xlarge", 500},
			SIZE_LARGE: {"m5.4xlarge", 1000}, SIZE_XLARGE: {"m5.8xlarge", 2000},
		},
	}
	r := table[profile][size]
	return map[string]any{"hint_instance_class": r.cls, "hint_storage_gb": r.storage}
}
