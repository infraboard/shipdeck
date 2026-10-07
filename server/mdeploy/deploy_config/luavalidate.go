package deployconfig

import (
	"fmt"
	"strings"

	"github.com/yuin/gopher-lua/parse"
)

// ValidateLuaConfig Lua 语法校验（Lua 5.1，即 OpenResty / LuaJIT 的方言 ✓）。
//
// 为什么用**真正的解析器**（gopher-lua 的 `parse.Parse` ✓）而不是自己数配对 ✗：
//
//   - Lua 用 `end` 收尾的块有 5 类（function / if / do / for / while ✓），
//     还有用 `until` 收尾的 `repeat…until` ✓ —— 写错一个就是"误报正确配置" ✗；
//   - 长字符串 `[[…]]` / `[==[…]==]`、长注释 `--[[…]]`、字符串里的 `end` / `}` ✗
//     都会让"按行扫描"的朴素实现把**合法**的 Lua 判成语法错误 ✗。
//
// 误报的代价在平台侧是硬伤 ✓：配置块**压根存不进去** ✗
// （真实踩到：`.conf` 被当成 nginx ⇒ redis/nats 的配置被"指令须以分号结尾"卡住 ✗）。
// 所以这里选"宁可放过、不可错杀"：解析器只做语法解析、**不执行任何代码** ✓（无沙箱风险 ✓）。
//
// 真实输入用例见 `luavalidate_test.go`：直接拿平台自带的
// `shipdeck-admit.lua` / `shipdeck-dye.lua` 两个线上插件源码验证 ✓。
func ValidateLuaConfig(content string) error {
	raw := strings.TrimSpace(content)
	if raw == "" {
		return fmt.Errorf("Lua 配置不能为空")
	}
	if _, err := parse.Parse(strings.NewReader(raw), "config"); err != nil {
		return fmt.Errorf("%s", luaErrorMessage(raw, err))
	}
	return nil
}

// luaErrorMessage 把解析器的英文报错转成**带行号的中文**提示 ✓。
//
// 行号必须给 ✓：编辑器要靠它把波浪线落到出错那一行 ✓
// （纯文本"Lua 语法错误"会让用户在大文件里自己找 ✗）。
func luaErrorMessage(raw string, err error) string {
	pe, ok := err.(*parse.Error)
	if !ok {
		return fmt.Sprintf("Lua 语法错误：%v", err)
	}
	reason := luaReasonText(pe.Message)
	// Pos.Line == parse.EOF（-1）⇒ 输入提前结束，报在"最后一行附近"最有用 ✓
	if pe.Pos.Line == parse.EOF {
		return fmt.Sprintf("Lua 语法错误（第 %d 行附近）：语句未写完，或有未闭合的 end / } / )",
			strings.Count(raw, "\n")+1)
	}
	line := pe.Pos.Line
	if line < 1 {
		line = 1
	}
	if tok := strings.TrimSpace(pe.Token); tok != "" {
		return fmt.Sprintf("Lua 语法错误：第 %d 行 第 %d 列 附近 '%s'（%s）",
			line, pe.Pos.Column+1, tok, reason)
	}
	return fmt.Sprintf("Lua 语法错误：第 %d 行（%s）", line, reason)
}

// luaReasonText 解析器报错文案中文化（未命中就保留原文，不隐藏信息 ✓）。
func luaReasonText(msg string) string {
	switch strings.TrimSpace(msg) {
	case "syntax error":
		return "语法错误"
	case "unterminated string":
		return "字符串未闭合"
	case "invalid long string delimiter":
		return "长字符串定界符不合法"
	case "malformed number":
		return "数字字面量不合法"
	default:
		if m := strings.TrimSpace(msg); m != "" {
			return m
		}
		return "语法错误"
	}
}
