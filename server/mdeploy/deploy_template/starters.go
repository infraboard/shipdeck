package deploytemplate

import (
	"embed"
	"fmt"
	"io/fs"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

//go:embed builtin/starters/*
var starterFS embed.FS

type StarterMeta struct {
	Platform    PLATFORM  `json:"platform" yaml:"platform" description:"平台"`
	Kind        UNIT_KIND `json:"kind" yaml:"kind" description:"类型/形态"`
	ID          string    `json:"id" yaml:"id" description:"资源 Id"`
	Title       string    `json:"title" yaml:"title" description:"标题"`
	Description string    `json:"description" yaml:"description" description:"描述"`
	Default     bool      `json:"default" yaml:"default" description:"是否默认"`
	File        string    `json:"file" yaml:"file" description:"文件"`
}

type starterManifestFile struct {
	Starters []StarterMeta `yaml:"starters"`
}

var (
	starterOnce sync.Once
	starterList []StarterMeta
	starterErr  error
)

func loadStarters() ([]StarterMeta, error) {
	starterOnce.Do(func() {
		raw, err := starterFS.ReadFile("builtin/starters/manifest.yaml")
		if err != nil {
			starterErr = err
			return
		}
		var mf starterManifestFile
		if err := yaml.Unmarshal(raw, &mf); err != nil {
			starterErr = err
			return
		}
		starterList = mf.Starters
	})
	return starterList, starterErr
}

func ListStarters(platform PLATFORM, kind UNIT_KIND) ([]StarterMeta, error) {
	all, err := loadStarters()
	if err != nil {
		return nil, err
	}
	out := make([]StarterMeta, 0)
	for _, s := range all {
		if platform != "" && s.Platform != platform {
			continue
		}
		if kind != "" && s.Kind != kind {
			continue
		}
		out = append(out, s)
	}
	return out, nil
}

func DefaultStarter(platform PLATFORM, kind UNIT_KIND) (*StarterMeta, error) {
	list, err := ListStarters(platform, kind)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].Default {
			return &list[i], nil
		}
	}
	if len(list) > 0 {
		return &list[0], nil
	}
	return nil, fmt.Errorf("no starter for %s/%s", platform, kind)
}

func ReadStarterContent(meta *StarterMeta) (string, error) {
	if meta == nil || strings.TrimSpace(meta.File) == "" {
		return "", fmt.Errorf("starter file empty")
	}
	path := "builtin/starters/" + strings.TrimPrefix(meta.File, "/")
	raw, err := starterFS.ReadFile(path)
	if err != nil {
		// 兼容 embed 路径
		raw, err = fs.ReadFile(starterFS, path)
		if err != nil {
			return "", err
		}
	}
	return string(raw), nil
}

func FindStarter(platform PLATFORM, kind UNIT_KIND, starterID string) (*StarterMeta, error) {
	starterID = strings.TrimSpace(starterID)
	list, err := ListStarters(platform, kind)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].ID == starterID {
			return &list[i], nil
		}
	}
	return nil, fmt.Errorf("starter %s/%s/%s not found", platform, kind, starterID)
}
