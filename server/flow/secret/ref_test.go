package secret

import "testing"

func TestParseSecretRef_Standard(t *testing.T) {
	cases := []struct {
		in, name, field string
	}{
		{"${secret:db_pass}", "db_pass", "value"},
		{"${secret:db_pass.value}", "db_pass", "value"},
		{"${secret:kube.metadata.token}", "kube", "metadata.token"},
	}
	for _, c := range cases {
		ref, err := ParseSecretRef(c.in)
		if err != nil {
			t.Fatalf("%s: %v", c.in, err)
		}
		if ref.Legacy || ref.Name != c.name || ref.FieldPath() != c.field {
			t.Fatalf("%s => %+v want name=%s field=%s", c.in, ref, c.name, c.field)
		}
	}
}

func TestParseSecretRef_Legacy(t *testing.T) {
	ref, err := ParseSecretRef("${db_pass.value}")
	if err != nil {
		t.Fatal(err)
	}
	if !ref.Legacy || ref.Name != "db_pass" || ref.FieldPath() != "value" {
		t.Fatalf("%+v", ref)
	}
}

func TestFormatSecretRef(t *testing.T) {
	if got := FormatSecretRef("db", "value"); got != "${secret:db}" {
		t.Fatalf("got %s", got)
	}
	if got := FormatSecretRef("db", "metadata.user"); got != "${secret:db.metadata.user}" {
		t.Fatalf("got %s", got)
	}
}

func TestExpandSecretRefsInString_Mixed(t *testing.T) {
	in := "u=${secret:db.metadata.user} p=${db.value}"
	out, err := ExpandSecretRefsInString(in, func(ref *SecretRef) (string, error) {
		if ref.Name == "db" && ref.FieldPath() == "metadata.user" {
			return "root", nil
		}
		if ref.Name == "db" && ref.FieldPath() == "value" {
			return "secret", nil
		}
		return "", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if out != "u=root p=secret" {
		t.Fatalf("got %q", out)
	}
}

func TestExtractSecretNames(t *testing.T) {
	names := ExtractSecretNames(`${secret:a} ${b.value} ${secret:a}`)
	if len(names) != 2 {
		t.Fatalf("%v", names)
	}
}
