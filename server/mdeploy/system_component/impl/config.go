package impl

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	systemcomponent "github.com/infraboard/shipdeck/server/mdeploy/system_component"
	"path"
)

// ensureComponentConfig 把步骤声明的配置文件落成「应用配置」块，并挂到部署单元上。
//
// 为什么必须有这一步：组件清单里**刻意不写 ConfigMap/volumes** —— 配置走配置系统
// （有版本、能发布、能回滚，执行器会在起负载前先落配置再注入挂载）。
// 这一步不做，Pod 起来时既没有 config.yaml 也没有插件源码，网关根本起不来。
//
// **一格式一块** ✓：块级格式表达不了混合（网关的 config.yaml 是 yaml、插件是 lua ✗），
// 因此按 `ConfigFileSpec.BlockName` 分组，每组一个块 ✓（见 ConfigFileSpec.BlockName ✓）。
func ensureComponentConfig(
	ctx context.Context,
	in InstallTarget,
	comp *systemcomponent.Component,
	spec systemcomponent.UnitSpec,
	unit *deployunit.DeployUnit,
) ([]*deployconfig.ConfigBlock, error) {
	if len(spec.ConfigFiles) == 0 {
		return nil, nil
	}
	groups := groupConfigFiles(spec.ConfigFiles)
	blocks := make([]*deployconfig.ConfigBlock, 0, len(groups))
	for _, g := range groups {
		block, err := ensureComponentConfigBlock(ctx, in, comp, spec, g, unit, buildEnvEntries(spec.EnvEntries))
		if err != nil {
			return nil, err
		}
		if err := ensureComponentConfigAttachment(ctx, in, unit, block); err != nil {
			return nil, err
		}
		blocks = append(blocks, block)
	}
	return blocks, nil
}

// componentConfigGroup 一个配置块：块名后缀 + 该块的格式 + 条目。
type componentConfigGroup struct {
	// Suffix 块名后缀（空 = 该步骤的**主块**，块名与历史保持一致 ✓）
	Suffix string
	// Format 块级格式（取该组内**第一个有结构格式的文件** ✓；全无则 text ✓）
	Format deployconfig.FILE_FORMAT
	// Entries 该块的条目（顺序即声明顺序 ✓）
	Entries []deployconfig.FileEntry
}

// groupConfigFiles 把步骤声明的文件按 `BlockName` 分组（**纯函数**，便于单测 ✓）。
//
// 分组顺序按**首次出现**排列 ⇒ 主块（BlockName 空）总是第一个 ✓，
// 块名稳定 ⇒ 幂等重装不会产生"块名漂移"式的重复块 ✗。
func groupConfigFiles(specs []systemcomponent.ConfigFileSpec) []componentConfigGroup {
	order := make([]string, 0, 2)
	byKey := map[string]*componentConfigGroup{}
	for _, f := range specs {
		key := sanitizeBlockSuffix(f.BlockName)
		g, ok := byKey[key]
		if !ok {
			g = &componentConfigGroup{Suffix: key, Format: deployconfig.FILE_FORMAT_TEXT}
			byKey[key] = g
			order = append(order, key)
		}
		g.Entries = append(g.Entries, normalizeConfigEntry(deployconfig.FileEntry{
			AsEnv:     f.AsEnv,
			MountPath: f.MountPath,
			FileMode:  f.FileMode,
			Content:   f.Content,
			Secret:    f.Secret,
		}))
		// 块格式取组内**第一个非 text** 的文件格式：环境变量条目不是文件 ✓，
		// 纯文本文件（无后缀/无对应格式的扩展名）也不该决定整块格式 ✓。
		if g.Format == deployconfig.FILE_FORMAT_TEXT && strings.TrimSpace(f.AsEnv) == "" {
			g.Format = resolveFileFormat(f)
		}
	}
	out := make([]componentConfigGroup, 0, len(order))
	for _, k := range order {
		out = append(out, *byKey[k])
	}
	return out
}

// resolveFileFormat 文件格式：**显式声明优先** ✓，否则按扩展名推导 ✓。
//
// 显式声明必须能压过推导（真实踩到 ✓）：`.conf` 是通用后缀（redis / nats 都用 ✓），
// 按扩展名猜成 nginx 会让平台拿 nginx 语法校验去卡 redis.conf ✗
// （"指令须以分号结尾" ⇒ 配置块根本建不出来 ✗）。
func resolveFileFormat(f systemcomponent.ConfigFileSpec) deployconfig.FILE_FORMAT {
	if v := strings.TrimSpace(f.Format); v != "" {
		return deployconfig.FILE_FORMAT(strings.ToLower(v))
	}
	return fileFormatFor(f.MountPath)
}

// sanitizeBlockSuffix 块名后缀规范化：只保留小写字母/数字/下划线/连字符，其余转 '-'。
func sanitizeBlockSuffix(in string) string {
	raw := strings.ToLower(strings.TrimSpace(in))
	var b strings.Builder
	for _, r := range raw {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

// componentConfigBlockName 配置块名：同组件同步骤同分组在同一环境内唯一（与表的唯一索引一致）。
//
// 后缀在这里**统一规范化** ✓：调用方传什么都不会造出非法/漂移的块名
// （块名是"平台升级后插件能否刷新"的定位键，两处各拼一次必然会漂移 ✗）。
func componentConfigBlockName(componentId, stepName, suffix string) string {
	name := "system-" + strings.TrimSpace(componentId) + "-" + strings.TrimSpace(stepName)
	if s := sanitizeBlockSuffix(suffix); s != "" {
		name += "-" + s
	}
	return name
}

// normalizeConfigEntry 与平台入库时的规范化保持一致 ✓（`FileEntry.Normalize` ✓）。
//
// 为什么必须在这里做（真实踩到 ✓）：平台创建块时会把条目规范化
// （环境变量条目补出 `/env/<KEY>` 合成路径、空 file_mode 补成 0644 ✓），
// 而"期望条目"没规范化 ⇒ `sameComponentFileEntries` 永远判定为"不一致" ✗
// ⇒ 每次安装都白造一个修订（minio 装了 8 次就有 8 个修订 ✓，正是这个原因 ✓）。
func normalizeConfigEntry(e deployconfig.FileEntry) deployconfig.FileEntry {
	out := e
	out.Normalize()
	return out
}

func ensureComponentConfigBlock(
	ctx context.Context,
	in InstallTarget,
	comp *systemcomponent.Component,
	spec systemcomponent.UnitSpec,
	group componentConfigGroup,
	unit *deployunit.DeployUnit,
	envEntries []deployconfig.EnvEntry,
) (*deployconfig.ConfigBlock, error) {
	svc := deployconfig.GetService()
	name := componentConfigBlockName(comp.Id, spec.Name, group.Suffix)
	entries := group.Entries

	q := deployconfig.NewQueryConfigBlockRequest()
	q.Namespace = in.Namespace
	q.EnvironmentId = in.EnvironmentId
	q.Kind = deployconfig.BLOCK_KIND_FILE
	// 显式放大分页：默认 20，块多时会漏掉自己的块 → 误判"不存在" → 重复创建撞唯一键
	q.PageSize = listAllPageSize
	set, err := svc.QueryConfigBlock(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("查询配置块: %w", err)
	}
	var existing *deployconfig.ConfigBlock
	for _, b := range set.Items {
		if b != nil && b.Name == name {
			existing = b
			break
		}
	}

	if existing == nil {
		req := deployconfig.NewCreateConfigBlockRequest()
		req.Namespace = in.Namespace
		req.EnvironmentId = in.EnvironmentId
		req.Name = name
		req.DisplayName = componentConfigBlockDisplayName(comp, spec, group)
		req.Description = "由系统组件安装流程自动维护（随平台版本下发插件与配置），请勿手工修改"
		req.Kind = deployconfig.BLOCK_KIND_FILE
		req.Visibility = deployconfig.VISIBILITY_PRIVATE
		req.OwnerDeployUnitId = unit.Id
		req.FileFormat = group.Format
		req.FileEntries = entries
		req.EnvEntries = envEntries
		req.CreateBy = operatorOr(in.Operator)
		created, err := svc.CreateConfigBlock(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("创建配置块 %s: %w", name, err)
		}
		return created, nil
	}

	// 已存在：内容一致就是幂等成功；不一致则更新 —— 否则平台升级后网关会一直跑旧插件/旧配置。
	// 格式变化同样要更新：把"配置块格式"从 text 修正成 yaml（或反之）只能靠这里 ✓。
	if sameComponentFileEntries(existing.FileEntries, entries) && existing.FileFormat == group.Format {
		return existing, nil
	}
	revision := existing.Revision
	updated, err := svc.UpdateConfigBlock(ctx, &deployconfig.UpdateConfigBlockRequest{
		ConfigBlockId: existing.Id,
		Namespace:     in.Namespace,
		UpdateBy:      operatorOr(in.Operator),
		BaseRevision:  &revision,
		ChangeSummary: "系统组件安装：同步配置文件",
		FileFormat:    group.Format,
		FileEntries:   entries,
		EnvEntries:    envEntries,
	})
	if err != nil {
		return nil, fmt.Errorf("更新配置块 %s: %w", name, err)
	}
	return updated, nil
}

// componentConfigBlockDisplayName 配置块展示名（分组后缀让人一眼看出这是哪一类文件 ✓）。
func componentConfigBlockDisplayName(
	comp *systemcomponent.Component,
	spec systemcomponent.UnitSpec,
	group componentConfigGroup,
) string {
	name := "系统组件 " + comp.Name + " · " + spec.Name
	if s := strings.TrimSpace(group.Suffix); s != "" {
		name += " · " + s
	}
	return name
}

func ensureComponentConfigAttachment(ctx context.Context, in InstallTarget, unit *deployunit.DeployUnit, block *deployconfig.ConfigBlock) error {
	if block == nil || unit == nil {
		return nil
	}
	svc := deployconfig.GetService()
	q := deployconfig.NewQueryAttachmentsRequest()
	q.Namespace = in.Namespace
	q.DeployUnitId = unit.Id
	q.PageSize = listAllPageSize
	set, err := svc.QueryAttachments(ctx, q)
	if err != nil {
		return fmt.Errorf("查询配置附件: %w", err)
	}
	for _, att := range set.Items {
		if att != nil && att.ConfigBlockId == block.Id {
			return nil // 已挂载，幂等
		}
	}
	_, err = svc.CreateAttachment(ctx, &deployconfig.CreateAttachmentRequest{
		CreateConfigAttachmentSpec: deployconfig.CreateConfigAttachmentSpec{
			Namespace:     in.Namespace,
			DeployUnitId:  unit.Id,
			ConfigBlockId: block.Id,
			Enabled:       true,
			Remark:        "系统组件安装自动挂载",
			CreateBy:      operatorOr(in.Operator),
		},
	})
	if err != nil {
		return fmt.Errorf("挂载配置块 %s 到单元 %s: %w", block.Name, unit.Id, err)
	}
	return nil
}

// sameComponentFileEntries 比较期望与实际的文件条目（顺序无关）。
func sameComponentFileEntries(existing, desired []deployconfig.FileEntry) bool {
	if len(existing) != len(desired) {
		return false
	}
	key := func(e deployconfig.FileEntry) string {
		// Secret 必须参与比较：否则把文件从明文改成密文（安全相关！）会被当成"没变化"，
		// 配置块永远不更新 —— 勾了"密文"却不生效，比报错更难发现。
		return strings.TrimSpace(e.MountPath) + "\x00" + strings.TrimSpace(e.AsEnv) + "\x00" +
			strings.TrimSpace(e.FileMode) + "\x00" +
			e.Content + "\x00" + strconv.FormatBool(e.Secret)
	}
	set := make(map[string]int, len(existing))
	for _, e := range existing {
		set[key(e)]++
	}
	for _, e := range desired {
		k := key(e)
		if set[k] == 0 {
			return false
		}
		set[k]--
	}
	return true
}

// buildEnvEntries 把组件声明的环境变量条目转成配置块条目 ✓。
//
// 敏感值**不写进配置文件** ✓，而是 value_mode=secret + secret_name ✓ ⇒
// 值由**密钥管理（/ops/secrets）**持有 ✓，配置块里只有 1 个配置文件 ✓✓（用户要求 ✓）。
func buildEnvEntries(specs []systemcomponent.EnvSpec) []deployconfig.EnvEntry {
	out := make([]deployconfig.EnvEntry, 0, len(specs))
	for _, e := range specs {
		key := strings.TrimSpace(e.Key)
		if key == "" {
			continue
		}
		entry := deployconfig.EnvEntry{Key: key, Enabled: true, Remark: e.Remark}
		if name := strings.TrimSpace(e.SecretName); name != "" {
			entry.ValueMode = deployconfig.VALUE_MODE_SECRET
			entry.SecretName = name
		} else {
			entry.ValueMode = deployconfig.VALUE_MODE_PLAIN
		}
		out = append(out, entry)
	}
	return out
}

// fileFormatFor 按**挂载路径扩展名**推导文件格式 ✓（不写死 ✗）。
//
// 为什么必须推导（真实踩到 ✓）：配置块的格式决定平台的**合并语义** ——
// `application.toml` 若标成 text ✗，平台只能按行合并 ✗，TOML 的结构化合并/toml 校验全部失效 ✓。
//
// 刻意**不把 `.conf` 推成 nginx** ✓（真实踩到 ✓）：`.conf` 是通用后缀
// （redis 的 redis.conf、nats 的 nats-server.conf 都用它 ✓），
// 猜成 nginx 会让平台拿 nginx 语法校验卡住它们 ✗（"指令须以分号结尾" ⇒ 配置块建不出来 ✗）。
// 真需要 nginx 格式的组件用 `ConfigFileSpec.Format` **显式声明** ✓（见 resolveFileFormat ✓）。
//
// `.lua` 则**可以**直接推导 ✓（与 `.conf` 不同 ✓）：它是 APISIX/OpenResty 插件源码的专属后缀 ✓，
// 没有别的组件用它装非 Lua 内容 ✓。推成 lua 后插件块自动获得语法高亮 + Lua 5.1 校验 ✓
// （旧约定把它当 text ⇒ 编辑器既不高亮也不校验 ✗ —— 会话 4 用户要求修正 ✓）。
func fileFormatFor(mountPath string) deployconfig.FILE_FORMAT {
	switch strings.ToLower(path.Ext(strings.TrimSpace(mountPath))) {
	case ".toml":
		return deployconfig.FILE_FORMAT_TOML
	case ".yaml", ".yml":
		return deployconfig.FILE_FORMAT_YAML
	case ".json":
		return deployconfig.FILE_FORMAT_JSON
	case ".properties":
		return deployconfig.FILE_FORMAT_PROPERTIES
	case ".xml":
		return deployconfig.FILE_FORMAT_XML
	case ".lua":
		return deployconfig.FILE_FORMAT_LUA
	default:
		return deployconfig.FILE_FORMAT_TEXT
	}
}
