package deployconfig

import (
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// FileEntry 文件块内单文件条目（同一块可含多个挂载路径）
type FileEntry struct {
	MountPath string `json:"mount_path" description:"挂载路径"`
	FileMode  string `json:"file_mode" description:"文件模式"`
	Content   string `json:"content" description:"正文内容"`
	// AsEnv 非空表示这条内容**不作为文件挂载**，而是注入成同名环境变量。
	//
	// 用途：绝大多数现成组件（MinIO / Vault / 数据库 / Redis）只认环境变量传配置，
	// "只能挂文件"会把它们挡在门外；写进 args 又等于明文进 Deployment。
	// 落地时走 valueFrom.secretKeyRef/configMapKeyRef，凭证不出现在 Pod spec 里。
	AsEnv string `json:"as_env,omitempty" description:"作为环境变量下发（非空时不做文件挂载）"`
	// Secret 标记该文件内容敏感：下发时走 Secret 而不是 ConfigMap。
	// 例如网关的 config.yaml 里含 admin_key —— 放 ConfigMap 等于明文暴露。
	Secret bool `json:"secret,omitempty" description:"内容敏感，走 Secret 下发"`
}

func (e *FileEntry) Normalize() {
	if e == nil {
		return
	}
	e.MountPath = strings.TrimSpace(e.MountPath)
	e.FileMode = normalizeFileMode(e.FileMode)
	e.AsEnv = strings.TrimSpace(e.AsEnv)
	// 只声明了环境变量名时自动补合成路径：调用方不必知道这个约定
	if e.AsEnv != "" && e.MountPath == "" {
		e.MountPath = EnvEntryPath(e.AsEnv)
	}
}

func validateFileEntries(format FILE_FORMAT, entries []FileEntry) error {
	if len(entries) == 0 {
		return exception.NewBadRequest("file block requires at least one file entry")
	}
	seen := map[string]struct{}{}
	for i := range entries {
		entries[i].Normalize()
		mp := entries[i].MountPath
		if mp == "" {
			return exception.NewBadRequest("file_entries[%d].mount_path is required", i)
		}
		if !strings.HasPrefix(mp, "/") {
			return exception.NewBadRequest("file_entries[%d].mount_path must be absolute path", i)
		}
		if _, dup := seen[mp]; dup {
			return exception.NewBadRequest("duplicate mount_path in file block: %s", mp)
		}
		seen[mp] = struct{}{}
		if err := validateFileMode(entries[i].FileMode); err != nil {
			return err
		}
		if format == FILE_FORMAT_NGINX {
			if err := ValidateNginxConfig(entries[i].Content); err != nil {
				return exception.NewBadRequest("file_entries[%d] nginx syntax: %s", i, err)
			}
		}
		if format == FILE_FORMAT_LUA {
			if err := ValidateLuaConfig(entries[i].Content); err != nil {
				return exception.NewBadRequest("file_entries[%d] lua syntax: %s", i, err)
			}
		}
	}
	return nil
}

// ValidateFileBlockEntries 校验文件块条目（创建/更新共用）
func ValidateFileBlockEntries(format FILE_FORMAT, entries []FileEntry) error {
	return validateFileEntries(format, entries)
}

// FileEntryChange 单文件版本差异
type FileEntryChange struct {
	MountPath string    `json:"mount_path" description:"挂载路径"`
	From      FileEntry `json:"from" description:"起始版本"`
	To        FileEntry `json:"to" description:"目标版本"`
}

// FileEntriesRevisionDiff 多文件版本差异
type FileEntriesRevisionDiff struct {
	Added    []FileEntry       `json:"added,omitempty"`
	Removed  []FileEntry       `json:"removed,omitempty"`
	Modified []FileEntryChange `json:"modified,omitempty"`
}

func fileEntryIndexKey(entry FileEntry, index int) string {
	if mp := strings.TrimSpace(entry.MountPath); mp != "" {
		return mp
	}
	return "__legacy__"
}

func indexFileEntriesByPath(c BlockContentSnapshot) map[string]FileEntry {
	entries := c.EffectiveFileEntries()
	out := make(map[string]FileEntry, len(entries))
	for i, e := range entries {
		out[fileEntryIndexKey(e, i)] = e
	}
	return out
}

func fileEntryEqual(a, b FileEntry) bool {
	a.Normalize()
	b.Normalize()
	return a.MountPath == b.MountPath && a.FileMode == b.FileMode &&
		a.Content == b.Content && a.AsEnv == b.AsEnv
}

// DiffFileEntrySnapshots 对比两版文件块内容（按挂载路径）
func DiffFileEntrySnapshots(from, to BlockContentSnapshot) (FileEntriesRevisionDiff, bool) {
	fromMap := indexFileEntriesByPath(from)
	toMap := indexFileEntriesByPath(to)
	diff := FileEntriesRevisionDiff{}
	changed := false

	for key, entry := range toMap {
		if old, ok := fromMap[key]; !ok {
			diff.Added = append(diff.Added, entry)
			changed = true
		} else if !fileEntryEqual(old, entry) {
			diff.Modified = append(diff.Modified, FileEntryChange{
				MountPath: entryKeyToMountPath(key, entry),
				From:      old,
				To:        entry,
			})
			changed = true
		}
	}
	for key, entry := range fromMap {
		if _, ok := toMap[key]; !ok {
			diff.Removed = append(diff.Removed, entry)
			changed = true
		}
	}
	return diff, changed
}

func entryKeyToMountPath(key string, entry FileEntry) string {
	if key != "__legacy__" {
		return key
	}
	return entry.MountPath
}

// NormalizeFileBlockFields 归一化文件块：legacy 单文件 ↔ file_entries 互相同步
func NormalizeFileBlockFields(spec *CreateConfigBlockSpec) {
	if spec == nil || spec.Kind != BLOCK_KIND_FILE {
		return
	}
	spec.DefaultMountPath = strings.TrimSpace(spec.DefaultMountPath)
	spec.FileMode = normalizeFileMode(spec.FileMode)

	if len(spec.FileEntries) == 0 && strings.TrimSpace(spec.FileContent) != "" {
		spec.FileEntries = []FileEntry{{
			MountPath: spec.DefaultMountPath,
			FileMode:  spec.FileMode,
			Content:   spec.FileContent,
		}}
	}
	for i := range spec.FileEntries {
		spec.FileEntries[i].Normalize()
	}
	if len(spec.FileEntries) > 0 {
		spec.DefaultMountPath = spec.FileEntries[0].MountPath
		spec.FileMode = spec.FileEntries[0].FileMode
		spec.FileContent = spec.FileEntries[0].Content
	}
}

// EffectiveFileEntries 返回有效文件列表（含 legacy 单文件回退）
func (c BlockContentSnapshot) EffectiveFileEntries() []FileEntry {
	if len(c.FileEntries) > 0 {
		out := make([]FileEntry, len(c.FileEntries))
		copy(out, c.FileEntries)
		for i := range out {
			out[i].Normalize()
		}
		return out
	}
	if strings.TrimSpace(c.FileContent) == "" {
		return nil
	}
	return []FileEntry{{
		MountPath: "", // 由 attachment mount_path 决定
		FileMode:  "0644",
		Content:   c.FileContent,
	}}
}

// IsMultiFileBlock 是否含多个文件条目
func (c BlockContentSnapshot) IsMultiFileBlock() bool {
	return len(c.FileEntries) > 1
}

// SnapshotFileEntryMeta 发布快照用：文件条目数与挂载路径列表
func SnapshotFileEntryMeta(c BlockContentSnapshot) (count int, paths []string) {
	entries := c.EffectiveFileEntries()
	count = len(entries)
	paths = make([]string, 0, count)
	for _, e := range entries {
		if p := strings.TrimSpace(e.MountPath); p != "" {
			paths = append(paths, p)
		}
	}
	return count, paths
}

// EnvEntryPathPrefix 环境变量型配置条目的**合成路径前缀**。
//
// 为什么用合成路径：配置子系统的键、版本 diff、内容摘要全都建立在"挂载路径"之上。
// 与其为环境变量再造一套并行的键体系（会牵动合并/预览/摘要多处），
// 不如约定一个不会被真正挂载的路径前缀 —— 一处定义、一处解析、有测试兜底。
const EnvEntryPathPrefix = "/env/"

// EnvEntryPath 生成环境变量条目的合成路径。
func EnvEntryPath(envName string) string {
	return EnvEntryPathPrefix + strings.TrimSpace(envName)
}

// ParseEnvEntryPath 解析合成路径；不是环境变量条目时返回 ("", false)。
func ParseEnvEntryPath(path string) (string, bool) {
	p := strings.TrimSpace(path)
	if !strings.HasPrefix(p, EnvEntryPathPrefix) {
		return "", false
	}
	name := strings.TrimSpace(strings.TrimPrefix(p, EnvEntryPathPrefix))
	if name == "" {
		return "", false
	}
	return name, true
}
