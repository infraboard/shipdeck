package systemcomponent

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// 初始化动作类型。
const (
	// InitActionExec 在 Pod 内执行命令（Vault init/unseal 这类）。
	InitActionExec = "exec"
	// InitActionHTTP 调用组件自己的 HTTP 接口（如建仓库、建项目）。
	InitActionHTTP = "http"
)

// InitSpec 部署就绪后要执行的初始化动作。
//
// 为什么需要这一层：有些组件**装完还不能用** ——
// 典型是 Vault：部署起来是 sealed 状态，必须 init + unseal 才可用；
// 而 init 会产出 **unseal key / root token**，产不出来或丢了，等于把密钥库锁死。
// 现有模型只有「部署 → 健康门禁 → 登记设施」，没有"初始化"这一层。
type InitSpec struct {
	Name string
	// StepName 在哪个部署步骤（工作负载）里执行；空则用组件的第一个步骤。
	StepName string
	// Kind InitActionExec / InitActionHTTP
	Kind string

	// ---- exec 模式 ----
	// Command 要执行的命令（在组件的工作负载容器内）。
	Command []string
	// CheckCommand 幂等判定命令：输出里含 DoneMarker 即视为"已初始化"。
	CheckCommand []string
	// DoneMarker 幂等判定的标志串。
	DoneMarker string
	// CheckIgnoreExitCode 判定命令**非 0 退出不算失败**（退出码本身编码了状态）。
	//
	// 真实踩到：`vault status` 在 sealed 时退出码是 2（这是正常状态），
	// 被当成"判定失败"后走了"按未初始化处理" → 又去 init → 被 Vault 拒绝。
	CheckIgnoreExitCode bool

	// ---- http 模式 ----
	Path   string
	Method string
	Body   string
	// CheckPath 幂等判定地址：返回 2xx 视为"已初始化"。
	CheckPath string

	// Persist 把初始化产物落成平台密钥。
	//
	// **必须至少声明一条**（对 init 类动作而言）：
	// 否则一旦初始化产出了密钥（如 Vault 的 unseal key）而平台没留痕，
	// 组件就会处于"起来了但谁也进不去"的状态。
	Persist []InitPersist
}

// InitPersist 初始化产物 → 平台密钥 的提取规则。
type InitPersist struct {
	// Name 产物名（如 unseal_key_1 / root_token），落成密钥的字段名。
	Name string
	// JSONField 从 JSON 输出里按点路径取值，支持数组下标（如 unseal_keys_b64.0）。
	JSONField string
	// Regex 从纯文本输出里取第一个捕获组。
	Regex string
}

func (s InitSpec) validate() error {
	if strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("初始化步骤缺少名称")
	}
	switch strings.TrimSpace(s.Kind) {
	case InitActionExec:
		if len(s.Command) == 0 {
			return fmt.Errorf("初始化步骤 %s: exec 模式必须提供 command", s.Name)
		}
	case InitActionHTTP:
		if strings.TrimSpace(s.Path) == "" {
			return fmt.Errorf("初始化步骤 %s: http 模式必须提供 path", s.Name)
		}
	default:
		return fmt.Errorf("初始化步骤 %s: 未知类型 %q（可选 exec/http）", s.Name, s.Kind)
	}
	for _, p := range s.Persist {
		if strings.TrimSpace(p.Name) == "" {
			return fmt.Errorf("初始化步骤 %s: 产物缺少名称", s.Name)
		}
		if strings.TrimSpace(p.JSONField) == "" && strings.TrimSpace(p.Regex) == "" {
			return fmt.Errorf("初始化步骤 %s: 产物 %s 必须提供 json_field 或 regex", s.Name, p.Name)
		}
	}
	return nil
}

// ValidateInitSpecs 校验一组初始化步骤。
func ValidateInitSpecs(specs []InitSpec) error {
	seen := map[string]bool{}
	for _, s := range specs {
		if err := s.validate(); err != nil {
			return err
		}
		if seen[s.Name] {
			return fmt.Errorf("初始化步骤名重复: %s", s.Name)
		}
		seen[s.Name] = true
	}
	return nil
}

// InitObservation 幂等判定的观测结果（纯数据，便于单测）。
type InitObservation struct {
	// CheckOutput 判定命令的输出或 HTTP 响应体
	CheckOutput string
	// CheckStatus HTTP 判定时的状态码（exec 模式为 0）
	CheckStatus int
	// CheckErr 判定本身的错误（命令执行失败、网络不通等）
	CheckErr error
}

// ShouldRunInit 判断该初始化步骤是否还需要执行（纯函数）。
//
// 返回 (是否执行, 原因)。判定原则：
//   - **没有幂等判定 → 视为未初始化并执行**（并如实说明"无判定"）；
//     Vault 这类组件重复 init 会作废原 key，所以目录里必须给判定方式；
//   - exec：判定命令失败 = 还没初始化（命令本身通常是"读状态"，读不到就说明没就绪）；
//   - http：2xx = 已初始化；其它 = 未初始化。
func ShouldRunInit(spec InitSpec, obs InitObservation) (bool, string) {
	kind := strings.TrimSpace(spec.Kind)
	if kind == InitActionHTTP {
		if strings.TrimSpace(spec.CheckPath) == "" {
			return true, "未声明幂等判定（check_path），按未初始化处理"
		}
		if obs.CheckErr != nil {
			return true, "幂等判定失败（" + obs.CheckErr.Error() + "），按未初始化处理"
		}
		if obs.CheckStatus >= 200 && obs.CheckStatus < 300 {
			return false, "已初始化（判定接口返回 2xx）"
		}
		return true, fmt.Sprintf("未初始化（判定接口返回 %d）", obs.CheckStatus)
	}

	// exec
	if len(spec.CheckCommand) == 0 {
		return true, "未声明幂等判定（check_command），按未初始化处理"
	}
	if obs.CheckErr != nil && !spec.CheckIgnoreExitCode {
		return true, "幂等判定失败（" + obs.CheckErr.Error() + "），按未初始化处理"
	}
	marker := strings.TrimSpace(spec.DoneMarker)
	if marker == "" {
		return true, "未声明判定标志（done_marker），按未初始化处理"
	}
	if markerMatched(obs.CheckOutput, marker) {
		return false, "已初始化（判定输出含 " + marker + "）"
	}
	return true, "未初始化（判定输出不含 " + marker + "）"
}

// ExpandInitCommand 把命令里的 ${INIT:<name>} 替换成前面步骤产出的密钥（纯函数）。
//
// 为什么必需：unseal 这类动作的参数**只能来自上一步的输出**
// （init 产出的 unseal key），静态声明写不出来；
// 而把它留给人工"复制粘贴"就等于把自动化断在这里。
//
// 引用的密钥缺失时**必须报错** —— 拿空值去 unseal 会得到一个看似成功、
// 实际未解封的 Vault（后续所有操作都会莫名失败）。
func ExpandInitCommand(command []string, secrets map[string]string) ([]string, error) {
	out := make([]string, 0, len(command))
	for _, arg := range command {
		expanded, err := expandInitArg(arg, secrets)
		if err != nil {
			return nil, err
		}
		out = append(out, expanded)
	}
	return out, nil
}

func expandInitArg(arg string, secrets map[string]string) (string, error) {
	const prefix = "${INIT:"
	if !strings.Contains(arg, prefix) {
		return arg, nil
	}
	var b strings.Builder
	rest := arg
	for {
		i := strings.Index(rest, prefix)
		if i < 0 {
			b.WriteString(rest)
			break
		}
		b.WriteString(rest[:i])
		end := strings.Index(rest[i:], "}")
		if end < 0 {
			return "", fmt.Errorf("命令参数 %q 里的 ${INIT: 缺少右括号", arg)
		}
		name := strings.TrimSpace(rest[i+len(prefix) : i+end])
		v, ok := secrets[name]
		if !ok || strings.TrimSpace(v) == "" {
			return "", fmt.Errorf("命令引用了尚不存在的初始化产物 %q（请检查步骤顺序）", name)
		}
		b.WriteString(v)
		rest = rest[i+end+1:]
	}
	return b.String(), nil
}

// ParseInitSecrets 从初始化输出里提取要落库的产物（纯函数）。
//
// **提取失败必须报错**：初始化产物（尤其 Vault 的 unseal key / root token）
// 一旦产出了却没留痕，组件就再也进不去了 —— 宁可让这一步失败并保留原始输出，
// 也不能"静默地少存一条"。
func ParseInitSecrets(raw string, persists []InitPersist) (map[string]string, error) {
	out := map[string]string{}
	if len(persists) == 0 {
		return out, nil
	}
	var parsed any
	jsonReady := false
	for _, p := range persists {
		if field := strings.TrimSpace(p.JSONField); field != "" {
			if !jsonReady {
				if err := json.Unmarshal([]byte(strings.TrimSpace(raw)), &parsed); err != nil {
					return nil, fmt.Errorf("初始化输出不是合法 JSON，无法按 json_field 提取 %s: %w", p.Name, err)
				}
				jsonReady = true
			}
			v, err := jsonPathValue(parsed, field)
			if err != nil {
				return nil, fmt.Errorf("提取产物 %s（json_field=%s）失败: %w", p.Name, field, err)
			}
			out[p.Name] = v
			continue
		}
		re, err := regexp.Compile(p.Regex)
		if err != nil {
			return nil, fmt.Errorf("产物 %s 的正则不合法: %w", p.Name, err)
		}
		m := re.FindStringSubmatch(raw)
		if len(m) < 2 {
			return nil, fmt.Errorf("提取产物 %s 失败：输出里没有匹配 %q 的内容", p.Name, p.Regex)
		}
		out[p.Name] = strings.TrimSpace(m[1])
	}
	return out, nil
}

// jsonPathValue 按点路径取值，支持数组下标（如 unseal_keys_b64.0）。
func jsonPathValue(root any, path string) (string, error) {
	cur := root
	for _, seg := range strings.Split(strings.TrimSpace(path), ".") {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			return "", fmt.Errorf("路径 %q 含空段", path)
		}
		switch node := cur.(type) {
		case map[string]any:
			v, ok := node[seg]
			if !ok {
				return "", fmt.Errorf("字段 %q 不存在", seg)
			}
			cur = v
		case []any:
			idx, err := strconv.Atoi(seg)
			if err != nil {
				return "", fmt.Errorf("在数组上用非数字下标 %q", seg)
			}
			if idx < 0 || idx >= len(node) {
				return "", fmt.Errorf("数组下标 %d 越界（长度 %d）", idx, len(node))
			}
			cur = node[idx]
		default:
			return "", fmt.Errorf("在非对象/数组上取字段 %q", seg)
		}
	}
	switch v := cur.(type) {
	case string:
		return strings.TrimSpace(v), nil
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), nil
	case bool:
		return strconv.FormatBool(v), nil
	default:
		return "", fmt.Errorf("路径 %q 指向的不是标量值", path)
	}
}

// markerMatched 判断判定输出是否命中标志 —— **忽略空白差异**。
//
// 真实踩到：Vault 的 `vault status -format=json` 输出是**紧凑 JSON**
// （`"initialized":true`，冒号后没有空格），而目录里写的标志是 `"initialized": true`，
// 于是判定不命中 → **重复执行 init**（被 Vault 拒绝"already initialized"）。
// 后果本来可能很严重（若组件不自我防护，重复 init 会作废原密钥），
// 所以标志匹配不该依赖空白这种格式细节。
//
// 做法：两侧都压掉所有空白再比较。标志本身应当是足够独特的片段。
func markerMatched(output, marker string) bool {
	return strings.Contains(compactSpace(output), compactSpace(marker))
}

func compactSpace(in string) string {
	return strings.Join(strings.Fields(in), "")
}
