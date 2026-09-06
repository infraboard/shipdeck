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
