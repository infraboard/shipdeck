package secret

import (
	"testing"
)

func TestContainsSecretRef(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"${devops_api_token.value}", true},
		{"${devops_api_token.metadata.server_url}", true},
		{"${secret:devops_api_token}", true},
		{"${secret:devops_api_token.value}", true},
		{"prefix/${x.metadata.endpoint}/s", true},
		{"${build.image}", false},
		{"${env}", false},
		{"plain", false},
	}
	for _, tc := range cases {
		if got := ContainsSecretRef(tc.in); got != tc.want {
			t.Fatalf("%q: got %v want %v", tc.in, got, tc.want)
		}
	}
}

func TestExpandSecretRefsInString_LegacyJob(t *testing.T) {
	got, err := ExpandSecretRefsInString(
		"url=${tok.metadata.server_url} token=${tok.value}",
		func(ref *SecretRef) (string, error) {
			if ref.Name == "tok" && ref.FieldPath() == "value" {
				return "secret-token", nil
			}
			if ref.Name == "tok" && ref.FieldPath() == "metadata.server_url" {
				return "https://api.example.com", nil
			}
			return "", nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	want := "url=https://api.example.com token=secret-token"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestExpandSecretRefsInString_Standard(t *testing.T) {
	got, err := ExpandSecretRefsInString(
		"p=${secret:db} u=${secret:db.metadata.user}",
		func(ref *SecretRef) (string, error) {
			if ref.FieldPath() == "value" {
				return "secret", nil
			}
			return "root", nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got != "p=secret u=root" {
		t.Fatalf("got %q", got)
	}
}

// 按字段取值只有一处实现（value / metadata.<key>）：这里把它钉住，
// 三个消费方（Job 入参 / 配置文件 / 主机落点）才不会各自漂移。
func TestResolveFieldValue(t *testing.T) {
	ins := &Secret{}
	ins.SecretName = "db"
	ins.SecretValue = "  p@ss  "
	ins.MetaData = map[string]string{"username": " root ", "empty": "  "}

	if v, err := ResolveFieldValue(ins, "db", ""); err != nil || v != "p@ss" {
		t.Fatalf("value 字段应取密文并去空白: %q err=%v", v, err)
	}
	if v, err := ResolveFieldValue(ins, "db", "value"); err != nil || v != "p@ss" {
		t.Fatalf("显式 value 同上: %q err=%v", v, err)
	}
	if v, err := ResolveFieldValue(ins, "db", "metadata.username"); err != nil || v != "root" {
		t.Fatalf("metadata 字段应取 metadata: %q err=%v", v, err)
	}
	// 不支持的字段 / 缺字段 / 无密文都必须报错（不能静默给空串，否则会写出空口令 ✗）
	for _, f := range []string{"metadata.missing", "metadata.empty", "metadata.", "password"} {
		if _, err := ResolveFieldValue(ins, "db", f); err == nil {
			t.Errorf("字段 %q 应报错", f)
		}
	}
	empty := &Secret{}
	empty.SecretName = "x"
	if _, err := ResolveFieldValue(empty, "x", "value"); err == nil {
		t.Error("空密文应报错")
	}
	if _, err := ResolveFieldValue(nil, "x", "value"); err == nil {
		t.Error("空密钥实例应报错")
	}
}
