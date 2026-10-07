package deployconfig

import (
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/pkg/apisix/plugins"
)

// TestValidateLuaConfigAcceptsBuiltinPlugins 用**平台真实下发的插件源码**当输入 ✓。
//
// 为什么必须用真源码而不是自造样例 ✓：这两个文件是 apisix 安装时**真的要写进配置块**的内容 ✓，
// 一旦校验器把它们判成语法错误 ✗，网关组件就装不上 ✗
// （真实代价场景：`.conf` 被猜成 nginx ⇒ redis/nats 配置块建不出来 ✗）。
// 自造样例"和线上不一样"，测过了也挡不住这个坑 ✗。
func TestValidateLuaConfigAcceptsBuiltinPlugins(t *testing.T) {
	cases := map[string]string{
		"shipdeck-admit.lua": plugins.AdmitLua(),
		"shipdeck-dye.lua":   plugins.DyeLua(),
	}
	for name, src := range cases {
		if strings.TrimSpace(src) == "" {
			t.Fatalf("%s 内容为空，用例失去意义", name)
		}
		if err := ValidateLuaConfig(src); err != nil {
			t.Fatalf("%s 是平台自带的合法插件，不该判错：%v", name, err)
		}
	}
}

// TestValidateLuaConfigAcceptsLua51Syntax 覆盖"朴素按行扫描必然误报"的语法 ✓。
//
// 这些正是不能手写配对的原因（见 luavalidate.go 注释 ✓）：
// `repeat…until` 用 until 收尾、长字符串/长注释里可以塞任意 `end`/`}`、字符串里的括号不配对。
func TestValidateLuaConfigAcceptsLua51Syntax(t *testing.T) {
	cases := map[string]string{
		"repeat until":       "repeat\n  n = n - 1\nuntil n <= 0\n",
		"long string 里塞 end": "local s = [[\nend\n}\n)))\n]]\nreturn s\n",
		"长注释里塞 end":          "--[[\nfunction broken(\n]]\nreturn 1\n",
		"字符串里的花括号":           "local s = \"}{ )\"\nreturn s\n",
		"lua 5.1 常见写法": `
local core = require("apisix.core")
local _M = { version = 0.1, priority = 990 }
local function header_value(ctx, name)
    local value = core.request.header(ctx, name)
    if type(value) == "table" then
        return value[1]
    end
    return value
end
function _M.rewrite(conf, ctx)
    for _, rule in ipairs(conf.rules or {}) do
        if rule.type == "user_id" then
            core.request.set_header(ctx, "x-tag", conf.tag_value)
            break
        end
    end
end
return _M
`,
		"缩写方法定义":                 "local t = {}\nfunction t:m(a, b)\n  return a + b\nend\nreturn t\n",
		"goto 不是 5.1 语法但分号空语句可以": "local a = 1;;\nreturn a\n",
	}
	for name, src := range cases {
		if err := ValidateLuaConfig(src); err != nil {
			t.Errorf("%s 是合法 Lua，不该判错：%v", name, err)
		}
	}
}

// TestValidateLuaConfigRejectsBrokenSyntax 真语法错误必须**报出来** ✓（否则等于没有校验）。
//
// 与上一条配对：只测"放过合法"会退化成"永远返回 nil" ✗（改成 `return nil` 也能过 ✗）。
func TestValidateLuaConfigRejectsBrokenSyntax(t *testing.T) {
	cases := map[string]string{
		"少写 end":         "local function f()\n  return 1\n",
		"多写 end":         "return _M\nend\n",
		"字符串未闭合":         "local s = 'abc\n",
		"表未闭合":           "local t = {1, 2\n",
		"repeat 没 until": "repeat\n  x = 1\n",
	}
	for name, src := range cases {
		err := ValidateLuaConfig(src)
		if err == nil {
			t.Errorf("%s 应判为语法错误，却通过了", name)
			continue
		}
		if !strings.HasPrefix(err.Error(), "Lua 语法错误") {
			t.Errorf("%s 报错文案应可辨识（带 Lua 语法错误前缀），got %q", name, err.Error())
		}
	}
}

// TestValidateLuaConfigErrorHasLineNumber 报错必须**带行号** ✓：
// 编辑器要靠它把波浪线落到具体行 ✓（只说"语法错误"等于让用户在大文件里自己找 ✗）。
func TestValidateLuaConfigErrorHasLineNumber(t *testing.T) {
	// 第 3 行是多出来的 end（前两行合法）
	src := "local a = 1\nlocal b = 2\nend\n"
	err := ValidateLuaConfig(src)
	if err == nil {
		t.Fatal("应判为语法错误")
	}
	if !strings.Contains(err.Error(), "第 3 行") {
		t.Fatalf("报错应指向第 3 行，got %q", err.Error())
	}
}

func TestValidateLuaConfigEmpty(t *testing.T) {
	for _, src := range []string{"", "   ", "\n\t\n"} {
		if err := ValidateLuaConfig(src); err == nil {
			t.Fatalf("空内容应报错（与 nginx 校验口径一致），src=%q", src)
		}
	}
}
