package systemcomponent

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// 组件内容摘要（version identity）。
//
// 为什么用"渲染后内容"的摘要、而不是拍一个版本号：
// 组件装出来的东西 = 清单 + 配置文件（其中**包含平台内嵌的插件 lua 源码**）。
// 只要这些东西有任何变化，摘要就变 —— 于是
//
//	"平台已经升级、网关还在跑旧插件"
//
// 这种静默不一致就变成了**可检测**的差异（历史真实踩过：容器里跑旧版 shipdeck-admit.lua，
// 表现为灰度名单同步失败、worker 莫名离线）。
//
// 摘要刻意覆盖：清单（按 kind 排序）+ 配置文件（按挂载路径排序），
// 并包含镜像与关键参数 —— 任何会影响实际运行内容的东西都参与。
func ContentDigest(comp *Component, params Params) (string, error) {
	if comp == nil {
		return "", fmt.Errorf("component is nil")
	}
	specs, err := comp.UnitSpecs(params)
	if err != nil {
		return "", err
	}
	return ContentDigestOf(specs)
}

// ContentDigestOf 按**实际渲染结果**算摘要。
//
// 单独提供这一层是为了让"正常安装"与"按快照回滚"走同一套摘要计算：
// 否则回滚后的记录会拿到一个与内容不符的摘要，漂移判断就失真了。
func ContentDigestOf(specs []UnitSpec) (string, error) {
	h := sha256.New()

	fmt.Fprintf(h, "steps=%d\n", len(specs))
	for _, s := range specs {
		// 组件 Id 不参与：同一份内容换组件名不该改变摘要语义；
		// 步骤名 + 镜像 + 清单 + 配置才是内容的全部。
		fmt.Fprintf(h, "step=%s image=%s order=%d\n", s.Name, s.Image, s.Order)

		kinds := make([]string, 0, len(s.Manifests))
		byKind := map[string]string{}
		for _, d := range s.Manifests {
			kinds = append(kinds, d.Kind)
			byKind[d.Kind] = d.YAML
		}
		sort.Strings(kinds)
		for _, k := range kinds {
			fmt.Fprintf(h, "manifest[%s]\n%s\n", k, byKind[k])
		}

		paths := make([]string, 0, len(s.ConfigFiles))
		byPath := map[string]ConfigFileSpec{}
		for _, f := range s.ConfigFiles {
			paths = append(paths, f.MountPath)
			byPath[f.MountPath] = f
		}
		sort.Strings(paths)
		for _, p := range paths {
			f := byPath[p]
			// 内容参与摘要：插件 lua 变了、config.yaml 变了，摘要就必须变
			fmt.Fprintf(h, "config[%s] mode=%s secret=%t\n%s\n", p, f.FileMode, f.Secret, f.Content)
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// DriftStatus 安装记录里的内容摘要与"平台当前会装出来的摘要"是否一致。
type DriftStatus struct {
	// Installed 安装时记录的内容摘要（空表示该记录没有摘要，属早期记录）
	Installed string `json:"installed_digest,omitempty"`
	// Current 平台当前会渲染出来的内容摘要
	Current string `json:"current_digest,omitempty"`
	// Drifted true 表示网关上的内容已落后于平台（典型：平台升级了插件）
	Drifted bool   `json:"drifted"`
	Message string `json:"message,omitempty"`
}

// EvaluateDrift 判断某个已安装组件是否落后于平台当前版本（纯函数，便于单测）。
func EvaluateDrift(installedDigest, currentDigest string) DriftStatus {
	in := strings.TrimSpace(installedDigest)
	cur := strings.TrimSpace(currentDigest)
	st := DriftStatus{Installed: in, Current: cur}
	switch {
	case cur == "":
		st.Message = "无法计算平台当前版本（参数不完整）"
		return st
	case in == "":
		// 早期记录没有摘要：不能断定是否落后，明确说清而不是误报
		st.Message = "该安装记录没有内容摘要（早期记录），无法判断是否落后"
		return st
	case in != cur:
		st.Drifted = true
		st.Message = "已安装内容与平台当前版本不一致（平台可能已升级插件/配置），建议重新安装以刷新"
		return st
	}
	st.Message = "与平台当前版本一致"
	return st
}
