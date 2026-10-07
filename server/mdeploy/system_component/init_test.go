package systemcomponent

import (
	"errors"
	"strings"
	"testing"
)

// 幂等判定是这一层最关键的语义：Vault 重复 init 会作废原 unseal key，
// 所以"已初始化就必须跳过"不能靠调用方自觉。
func TestShouldRunInit(t *testing.T) {
	execSpec := InitSpec{Name: "vault-init", Kind: InitActionExec, Command: []string{"vault", "operator", "init"},
		CheckCommand: []string{"vault", "status", "-format=json"}, DoneMarker: `"initialized": true`}
	httpSpec := InitSpec{Name: "create-repo", Kind: InitActionHTTP, Path: "/api/v1/projects", CheckPath: "/api/v1/projects"}

	cases := []struct {
		name    string
		spec    InitSpec
		obs     InitObservation
		wantRun bool
		reason  string
	}{
		{"exec 已初始化 → 跳过", execSpec, InitObservation{CheckOutput: `{"initialized": true}`}, false, "已初始化"},
		{"exec 未初始化 → 执行", execSpec, InitObservation{CheckOutput: `{"initialized": false}`}, true, "未初始化"},
		{"exec 判定失败 → 执行", execSpec, InitObservation{CheckErr: errors.New("pod 未就绪")}, true, "按未初始化处理"},
		{"exec 没给判定 → 执行（并说明）", InitSpec{Name: "x", Kind: InitActionExec, Command: []string{"x"}}, InitObservation{}, true, "未声明幂等判定"},
		{"exec 没给标志 → 执行（并说明）", InitSpec{Name: "x", Kind: InitActionExec, Command: []string{"x"}, CheckCommand: []string{"y"}}, InitObservation{}, true, "未声明判定标志"},
		{"http 2xx → 跳过", httpSpec, InitObservation{CheckStatus: 200}, false, "已初始化"},
		{"http 404 → 执行", httpSpec, InitObservation{CheckStatus: 404}, true, "未初始化"},
		{"http 判定失败 → 执行", httpSpec, InitObservation{CheckErr: errors.New("timeout")}, true, "按未初始化处理"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			run, reason := ShouldRunInit(c.spec, c.obs)
			if run != c.wantRun {
				t.Fatalf("run=%v want %v（原因：%s）", run, c.wantRun, reason)
			}
			if !strings.Contains(reason, c.reason) {
				t.Fatalf("原因应包含 %q，got %q", c.reason, reason)
			}
		})
	}
}

// 产物提取：**失败必须报错**，绝不能"静默少存一条"。
func TestParseInitSecrets(t *testing.T) {
	raw := `{"unseal_keys_b64":["key-one","key-two"],"root_token":"root-tok","n":3}`

	got, err := ParseInitSecrets(raw, []InitPersist{
		{Name: "unseal_key_1", JSONField: "unseal_keys_b64.0"},
		{Name: "unseal_key_2", JSONField: "unseal_keys_b64.1"},
		{Name: "root_token", JSONField: "root_token"},
		{Name: "shares", JSONField: "n"},
	})
	if err != nil {
		t.Fatalf("提取失败: %v", err)
	}
	if got["unseal_key_1"] != "key-one" || got["unseal_key_2"] != "key-two" ||
		got["root_token"] != "root-tok" || got["shares"] != "3" {
		t.Fatalf("提取结果不对: %+v", got)
	}

	// 正则提取（非 JSON 输出）
	text := "Unseal Key 1: abc123\nInitial Root Token: tok-xyz\n"
	got2, err := ParseInitSecrets(text, []InitPersist{
		{Name: "unseal_key_1", Regex: `Unseal Key 1:\s*(\S+)`},
		{Name: "root_token", Regex: `Initial Root Token:\s*(\S+)`},
	})
	if err != nil {
		t.Fatalf("正则提取失败: %v", err)
	}
	if got2["unseal_key_1"] != "abc123" || got2["root_token"] != "tok-xyz" {
		t.Fatalf("正则提取结果不对: %+v", got2)
	}
}

func TestParseInitSecretsFailsLoudly(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		p    []InitPersist
	}{
		{"JSON 非法", "not-json", []InitPersist{{Name: "k", JSONField: "a"}}},
		{"字段不存在", `{"a":1}`, []InitPersist{{Name: "k", JSONField: "b"}}},
		{"数组越界", `{"a":["x"]}`, []InitPersist{{Name: "k", JSONField: "a.3"}}},
		{"数组用非数字下标", `{"a":["x"]}`, []InitPersist{{Name: "k", JSONField: "a.b"}}},
		{"正则不匹配", "nothing here", []InitPersist{{Name: "k", Regex: `Key:\s*(\S+)`}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := ParseInitSecrets(c.raw, c.p); err == nil {
				t.Fatal("必须报错：产物提不出来时静默通过，等于把组件锁死")
			}
		})
	}
}

func TestValidateInitSpecs(t *testing.T) {
	ok := []InitSpec{{
		Name: "vault-init", Kind: InitActionExec, Command: []string{"vault", "operator", "init"},
		Persist: []InitPersist{{Name: "root_token", JSONField: "root_token"}},
	}}
	if err := ValidateInitSpecs(ok); err != nil {
		t.Fatalf("合法声明被拒: %v", err)
	}
	bad := [][]InitSpec{
		{{Name: "", Kind: InitActionExec, Command: []string{"x"}}},
		{{Name: "x", Kind: "shell", Command: []string{"x"}}},
		{{Name: "x", Kind: InitActionExec}},
		{{Name: "x", Kind: InitActionHTTP}},
		{{Name: "x", Kind: InitActionExec, Command: []string{"x"}, Persist: []InitPersist{{Name: "k"}}}},
		{{Name: "dup", Kind: InitActionExec, Command: []string{"x"}}, {Name: "dup", Kind: InitActionExec, Command: []string{"y"}}},
	}
	for i, specs := range bad {
		if err := ValidateInitSpecs(specs); err == nil {
			t.Fatalf("第 %d 组非法声明应被拒", i+1)
		}
	}
}

// 标志匹配必须忽略空白：真实踩到 —— Vault 的紧凑 JSON 里冒号后没有空格，
// 而目录里写的标志带空格，导致判定不命中、重复执行 init。
func TestMarkerMatchingIgnoresWhitespace(t *testing.T) {
	compact := `{"type":"shamir","initialized":true,"sealed":false}`
	pretty := `{
  "type": "shamir",
  "initialized": true,
  "sealed": false
}`
	for _, marker := range []string{`"initialized":true`, `"initialized": true`, `"initialized" :true`} {
		if run, reason := ShouldRunInit(
			InitSpec{Name: "x", Kind: InitActionExec, Command: []string{"x"}, CheckCommand: []string{"y"}, DoneMarker: marker},
			InitObservation{CheckOutput: compact},
		); run {
			t.Fatalf("紧凑 JSON 应命中标志 %q，实际判定为未初始化（%s）", marker, reason)
		}
		if run, reason := ShouldRunInit(
			InitSpec{Name: "x", Kind: InitActionExec, Command: []string{"x"}, CheckCommand: []string{"y"}, DoneMarker: marker},
			InitObservation{CheckOutput: pretty},
		); run {
			t.Fatalf("多行 JSON 应命中标志 %q，实际判定为未初始化（%s）", marker, reason)
		}
	}
	// 不含标志时仍须判定为未初始化
	if run, _ := ShouldRunInit(
		InitSpec{Name: "x", Kind: InitActionExec, Command: []string{"x"}, CheckCommand: []string{"y"}, DoneMarker: `"initialized":true`},
		InitObservation{CheckOutput: `{"initialized":false}`},
	); !run {
		t.Fatal("未初始化时应判定为需要执行")
	}
}

// 判定命令的退出码可能**编码状态**而不是失败：`vault status` 在 sealed 时退出码为 2。
// 把它当失败会导致"按未初始化处理"→ 重复 init（真实踩到）。
func TestShouldRunInitIgnoresExitCodeWhenDeclared(t *testing.T) {
	spec := InitSpec{
		Name: "vault-init", Kind: InitActionExec, Command: []string{"vault", "operator", "init"},
		CheckCommand: []string{"vault", "status", "-format=json"}, DoneMarker: `"initialized":true`,
		CheckIgnoreExitCode: true,
	}
	// 退出码非 0，但输出显示已初始化 → 必须跳过
	if run, reason := ShouldRunInit(spec, InitObservation{
		CheckOutput: `{"initialized":true,"sealed":true}`,
		CheckErr:    errors.New("command terminated with exit code 2"),
	}); run {
		t.Fatalf("输出显示已初始化时应跳过（忽略退出码），实际执行了：%s", reason)
	}
	// 未声明忽略退出码时，行为保持原样
	spec.CheckIgnoreExitCode = false
	if run, _ := ShouldRunInit(spec, InitObservation{
		CheckOutput: `{"initialized":true,"sealed":true}`,
		CheckErr:    errors.New("exit code 2"),
	}); !run {
		t.Fatal("未声明忽略退出码时应按未初始化处理")
	}
}
