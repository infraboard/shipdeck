package deployspec

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var k8sCPUKeys = map[string]bool{
	"cpu_request": true, "cpu_limit": true,
}
var k8sMemKeys = map[string]bool{
	"memory_request": true, "memory_limit": true,
}
var vmCPUKeys = map[string]bool{"vcpu": true}
var vmMemKeys = map[string]bool{"memory_mb": true}
var lambdaMemKeys = map[string]bool{"memory_mb": true}

// ApplyScale 对草稿 spec 应用 CPU/内存倍率（导入前辅助；不改磁盘/副本等）。
func ApplyScale(mode DEPLOY_MODE, spec map[string]any, cpuScale, memScale float64) (map[string]any, error) {
	if spec == nil {
		return map[string]any{}, nil
	}
	if cpuScale <= 0 {
		cpuScale = 1
	}
	if memScale <= 0 {
		memScale = 1
	}
	out := cloneMap(spec)
	switch mode {
	case MODE_K8S:
		for k := range out {
			if k8sCPUKeys[k] {
				v, err := scaleK8sQuantity(fmt.Sprint(out[k]), cpuScale, true)
				if err != nil {
					return nil, err
				}
				out[k] = v
			}
			if k8sMemKeys[k] {
				v, err := scaleK8sQuantity(fmt.Sprint(out[k]), memScale, false)
				if err != nil {
					return nil, err
				}
				out[k] = v
			}
		}
	case MODE_VM:
		for k := range out {
			if vmCPUKeys[k] {
				out[k] = scaleNumber(out[k], cpuScale, true)
			}
			if vmMemKeys[k] {
				out[k] = scaleNumber(out[k], memScale, true)
			}
		}
	case MODE_LAMBDA:
		for k := range out {
			if lambdaMemKeys[k] {
				out[k] = scaleNumber(out[k], memScale, true)
			}
		}
		// Lambda 无独立 CPU 字段；cpu_scale 同步作用到 memory（文档约定）
		if cpuScale != 1 && cpuScale != memScale {
			if v, ok := out["memory_mb"]; ok {
				out["memory_mb"] = scaleNumber(v, cpuScale/memScale, true)
			}
		}
	case MODE_AWS_STACK:
		// 提示型字段不自动缩放
	}
	return out, nil
}

func cloneMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func scaleNumber(v any, scale float64, ceil bool) any {
	f := toFloat(v) * scale
	if ceil {
		return int(math.Ceil(f))
	}
	return int(math.Round(f))
}

func toFloat(v any) float64 {
	switch t := v.(type) {
	case float64:
		return t
	case float32:
		return float64(t)
	case int:
		return float64(t)
	case int64:
		return float64(t)
	case int32:
		return float64(t)
	default:
		f, _ := strconv.ParseFloat(fmt.Sprint(v), 64)
		return f
	}
}

var qtyRe = regexp.MustCompile(`^\s*([0-9]*\.?[0-9]+)\s*([a-zA-Z]*)\s*$`)

func scaleK8sQuantity(raw string, scale float64, isCPU bool) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return raw, nil
	}
	m := qtyRe.FindStringSubmatch(raw)
	if m == nil {
		return "", fmt.Errorf("invalid quantity: %s", raw)
	}
	num, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return "", err
	}
	unit := m[2]
	scaled := num * scale
	if isCPU && unit == "m" {
		return fmt.Sprintf("%dm", int(math.Ceil(scaled))), nil
	}
	if isCPU && unit == "" {
		// cores
		if scaled < 1 {
			return fmt.Sprintf("%dm", int(math.Ceil(scaled*1000))), nil
		}
		if scaled == math.Trunc(scaled) {
			return fmt.Sprintf("%d", int(scaled)), nil
		}
		return strconv.FormatFloat(scaled, 'f', 2, 64), nil
	}
	// memory
	if unit == "" {
		unit = "Mi"
	}
	return fmt.Sprintf("%d%s", int(math.Ceil(scaled)), unit), nil
}
