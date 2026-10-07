package systemcomponent

import (
	"fmt"

	"github.com/infraboard/shipdeck/server/mdeploy/deploy_config"
	"strings"

	"github.com/infraboard/shipdeck/server/pkg/apisix/plugins"
)

// ConfigFileSpec 组件要下发的配置文件。
//
// 注意：配置文件**不走清单里的 ConfigMap**，而是走「应用配置」（配置块 + 挂载附件）。
// 这样配置有版本、能发布、能回滚，并且执行器会在起负载之前先落 ConfigMap 再注入挂载。
type ConfigFileSpec struct {
	// MountPath 容器内绝对路径。
	MountPath string
	// FileMode 可选，八进制字符串。
	FileMode string
	// Content 内联内容（支持 ${PARAM} 占位符）。
	Content string
	// ContentFile catalog 内的文件路径；与 Content 二选一，优先 ContentFile。
	ContentFile string
	// Secret true 表示内容敏感，走 Secret 而不是 ConfigMap。
	Secret bool
	// Format 文件格式（toml/yaml/json/properties/xml/nginx/lua/text ✓）。
	//
	// 为空时**按挂载路径的扩展名自动推导** ✓ —— 不写死 ✗：
	// 平台按格式做**结构化合并**（mergeTOML/mergeYAML ✓），格式错了就退化成按行文本 ✗
	// （真实踩到：application.toml 被标成 text ✓，UI 显示"文本" ✗、合并语义丢失 ✗）。
	//
	// 显式声明时**以声明为准** ✓：扩展名是**猜测**，猜错会让平台拿错误的
	// 语法校验去卡内容（真实踩到：`.conf` 被当成 nginx ⇒ redis/nats 的配置
	// 被 nginx 校验判为"指令须以分号结尾"而拒绝 ✗）。
	Format string
	// BlockName 该文件所属的配置块（块名后缀；空 = 该步骤的**主块**）。
	//
	// 为什么需要（真实踩到 ✓）：配置块的格式是**块级**的，
	// 一个块表达不了混合格式 ✗（网关的 config.yaml 是 yaml，两个插件是 lua ✗）。
	// 解法不是给块硬塞一个格式，而是**一格式一块** ✓：
	// 同类文件声明同一个 BlockName ⇒ 平台按组生成多个配置块 ✓。
	BlockName string
	// AsEnv 非空表示这条内容注入成环境变量而不是挂载文件。
	//
	// 大多数现成组件（MinIO / Vault / 数据库 / Redis）只认环境变量传配置；
	// 值仍走 Secret/ConfigMap + valueFrom，不会明文出现在 Pod spec 里。
	AsEnv string
}

// 内置内容标记：引用平台自带、随平台版本一起下发的文件。
// 不用把它们复制进 catalog —— 复制就会漂移，而"网关跑旧插件"正是要避免的问题。
const (
	BuiltinAdmitPlugin = "@builtin:shipdeck-admit"
	BuiltinDyePlugin   = "@builtin:shipdeck-dye"
)

// ResolveContent 解析出文件的最终正文。
func (f ConfigFileSpec) ResolveContent() (string, error) {
	switch strings.TrimSpace(f.Content) {
	case BuiltinAdmitPlugin:
		return plugins.AdmitLua(), nil
	case BuiltinDyePlugin:
		return plugins.DyeLua(), nil
	}
	if file := strings.TrimSpace(f.ContentFile); file != "" {
		raw, err := catalogFS.ReadFile("catalog/" + file)
		if err != nil {
			return "", fmt.Errorf("读取配置文件 %s: %w", file, err)
		}
		return string(raw), nil
	}
	return f.Content, nil
}

// RenderConfigFiles 渲染步骤声明的配置文件：占位符替换 + 内置内容解析 + 路径校验。
func (c *Component) RenderConfigFiles(step StepSpec, params Params) ([]ConfigFileSpec, error) {
	if c == nil || len(step.ConfigFiles) == 0 {
		return nil, nil
	}
	out := make([]ConfigFileSpec, 0, len(step.ConfigFiles))
	seen := map[string]bool{}
	for _, spec := range step.ConfigFiles {
		content, err := spec.ResolveContent()
		if err != nil {
			return nil, err
		}
		for k, v := range params {
			content = strings.ReplaceAll(content, placeholder(k), v)
		}
		if left := unresolvedPlaceholder.FindString(content); left != "" {
			return nil, fmt.Errorf("配置文件 %s 存在未声明的占位符 %s", spec.MountPath, left)
		}
		path := strings.TrimSpace(spec.MountPath)
		// 环境变量型条目**不做文件挂载**，因此不要求挂载路径：
		// 统一用合成路径当条目键（配置子系统的键/diff/摘要都建立在路径上）。
		if env := strings.TrimSpace(spec.AsEnv); env != "" {
			if path == "" {
				path = deployconfig.EnvEntryPath(env)
			}
		} else if path == "" || !strings.HasPrefix(path, "/") {
			return nil, fmt.Errorf("配置文件挂载路径必须是绝对路径: %q", spec.MountPath)
		}
		if seen[path] {
			return nil, fmt.Errorf("同一个步骤里配置文件挂载路径重复: %s", path)
		}
		seen[path] = true
		resolved := spec
		resolved.MountPath = path
		resolved.Content = content
		resolved.ContentFile = ""
		out = append(out, resolved)
	}
	return out, nil
}

// apisixConfigTemplate 网关主配置文件模板（catalog 内）。
const apisixConfigTemplate = "apisix/config.yaml.tmpl"

// apisixPluginsBlock apisix 插件块的块名后缀（与主配置分块，见 ConfigFileSpec.BlockName）。
const apisixPluginsBlock = "plugins"

// ApisixPluginsBlockName 插件块名后缀（供安装流程/用例断言分块结果，避免两处各写一个字符串）。
func ApisixPluginsBlockName() string { return apisixPluginsBlock }

// apisixPluginDir 插件目录在容器内的位置（APISIX 3.x debian 镜像）。
const apisixPluginDir = "/usr/local/apisix/apisix/plugins"
