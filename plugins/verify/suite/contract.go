package main

import (
	"fmt"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// TrackContract 仓库契约里的一条。平台不保存这里的命令，也不解析报告正文。
type TrackContract struct {
	Command  string   `yaml:"command"`
	NeedsURL bool     `yaml:"needs_url"`
	Secrets  []string `yaml:"secrets"`
	// Report 套件自己的报告文件，相对套件目录。空则只认 report.html / report.md / report.txt。
	Report string `yaml:"report"`
}

type verifyFile struct {
	Version  int                      `yaml:"version"`
	Tracks   map[string]TrackContract `yaml:"tracks"`
	Services yaml.Node                `yaml:"services"`
}

var secretNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

// ParseContract 只接受 kind → command。嵌套 services、密码、凭证引用都拒绝。
func ParseContract(raw []byte) (map[string]TrackContract, error) {
	var doc verifyFile
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("verify.yaml: %w", err)
	}
	if !doc.Services.IsZero() {
		return nil, fmt.Errorf("verify.yaml must not nest services")
	}
	if doc.Version != 0 && doc.Version != 1 {
		return nil, fmt.Errorf("verify.yaml version %d is not supported", doc.Version)
	}
	out := map[string]TrackContract{}
	for kind, item := range doc.Tracks {
		kind = strings.ToLower(strings.TrimSpace(kind))
		if kind == "" {
			return nil, fmt.Errorf("empty track key")
		}
		item.Command = strings.TrimSpace(item.Command)
		if strings.Contains(item.Command, "\n") {
			return nil, fmt.Errorf("track %s command must be one line", kind)
		}
		item.Report = strings.TrimSpace(item.Report)
		if item.Report != "" {
			if strings.HasPrefix(item.Report, "/") || strings.Contains(item.Report, "..") || strings.Contains(item.Report, "\\") {
				return nil, fmt.Errorf("track %s report must be a relative file inside the suite directory", kind)
			}
		}
		names := make([]string, 0, len(item.Secrets))
		seen := map[string]struct{}{}
		for _, name := range item.Secrets {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			if strings.Contains(name, "://") || strings.Contains(name, "${") || strings.ContainsAny(name, " \t") {
				return nil, fmt.Errorf("track %s secret must be a name, not a value", kind)
			}
			if !secretNamePattern.MatchString(name) {
				return nil, fmt.Errorf("track %s secret name %q is invalid", kind, name)
			}
			if _, ok := seen[name]; ok {
				continue
			}
			seen[name] = struct{}{}
			names = append(names, name)
		}
		item.Secrets = names
		out[kind] = item
	}
	return out, nil
}

// LookupTrack 契约没有这个 kind，或 command 为空，返回 false。调用方不得改用入参里的命令。
func LookupTrack(doc map[string]TrackContract, kind string) (TrackContract, bool) {
	item, ok := doc[strings.ToLower(strings.TrimSpace(kind))]
	if !ok || strings.TrimSpace(item.Command) == "" {
		return TrackContract{}, false
	}
	return item, true
}
