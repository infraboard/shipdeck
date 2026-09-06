package deployconfig

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"
)

func TestMergeFileContent_JSON_deepMerge(t *testing.T) {
	base := `{
  "app": "base",
  "http": {
    "host": "0.0.0.0",
    "port": 8080
  },
  "tags": ["a"]
}`
	overlay := `{
  "http": {
    "port": 9090,
    "tls": true
  },
  "env": "prod"
}`

	out, err := MergeFileContent(FILE_FORMAT_JSON, base, overlay)
	if err != nil {
		t.Fatalf("merge json: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("parse merged json: %v\n%s", err, out)
	}

	if got["app"] != "base" {
		t.Fatalf("app = %v, want base", got["app"])
	}
	if got["env"] != "prod" {
		t.Fatalf("env = %v, want prod", got["env"])
	}

	http, ok := got["http"].(map[string]any)
	if !ok {
		t.Fatalf("http = %#v, want object", got["http"])
	}
	if http["host"] != "0.0.0.0" {
		t.Fatalf("http.host = %v, want 0.0.0.0", http["host"])
	}
	if http["port"].(float64) != 9090 {
		t.Fatalf("http.port = %v, want 9090", http["port"])
	}
	if http["tls"] != true {
		t.Fatalf("http.tls = %v, want true", http["tls"])
	}
}

func TestMergeFileContent_YAML_deepMerge(t *testing.T) {
	base := `
app: base
http:
  host: 0.0.0.0
  port: 8080
`
	overlay := `
http:
  port: 9090
  tls: true
env: prod
`

	out, err := MergeFileContent(FILE_FORMAT_YAML, base, overlay)
	if err != nil {
		t.Fatalf("merge yaml: %v", err)
	}

	var got map[string]any
	if err := yaml.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("parse merged yaml: %v\n%s", err, out)
	}

	if got["app"] != "base" {
		t.Fatalf("app = %v, want base", got["app"])
	}
	if got["env"] != "prod" {
		t.Fatalf("env = %v, want prod", got["env"])
	}

	http, ok := got["http"].(map[string]any)
	if !ok {
		t.Fatalf("http = %#v, want object", got["http"])
	}
	if http["host"] != "0.0.0.0" {
		t.Fatalf("http.host = %v, want 0.0.0.0", http["host"])
	}
	if http["port"] != 9090 {
		t.Fatalf("http.port = %v, want 9090", http["port"])
	}
	if http["tls"] != true {
		t.Fatalf("http.tls = %v, want true", http["tls"])
	}
}

func TestMergeFileContent_TOML_deepMerge(t *testing.T) {
	base := `[http]
host = "0.0.0.0"
port = 8080

[lock]
provider = "redis"
`
	overlay := `[http]
port = 9090

[app]
name = "devops-server"
`

	out, err := MergeFileContent(FILE_FORMAT_TOML, base, overlay)
	if err != nil {
		t.Fatalf("merge toml: %v", err)
	}

	var got map[string]any
	if _, err := toml.Decode(out, &got); err != nil {
		t.Fatalf("parse merged toml: %v\n%s", err, out)
	}

	http, ok := got["http"].(map[string]any)
	if !ok {
		t.Fatalf("http = %#v, want table", got["http"])
	}
	if http["host"] != "0.0.0.0" {
		t.Fatalf("http.host = %v, want 0.0.0.0", http["host"])
	}
	if int64(http["port"].(int64)) != 9090 {
		t.Fatalf("http.port = %v, want 9090", http["port"])
	}

	lock, ok := got["lock"].(map[string]any)
	if !ok {
		t.Fatalf("lock = %#v, want table", got["lock"])
	}
	if lock["provider"] != "redis" {
		t.Fatalf("lock.provider = %v, want redis", lock["provider"])
	}

	app, ok := got["app"].(map[string]any)
	if !ok {
		t.Fatalf("app = %#v, want table", got["app"])
	}
	if app["name"] != "devops-server" {
		t.Fatalf("app.name = %v, want devops-server", app["name"])
	}
}

func TestMergeFileContent_TOML_samePathDatabaseAndAppConfig(t *testing.T) {
	base := `[datasource]
host = "127.0.0.1"
port = 3306
database = "go20"
username = "${secret:test_database.metadata.username}"
password = "${secret:test_database}"
auto_migrate = true
debug = true
`
	overlay := `[app]
name = "devops-server"
encrypt_key = "wbOcrlU8MgBtkc01AOhWxHj/7+mVZnFMIUG+UBGn11E="

[http]
port = 8080

[lock]
# comment should not break merge
provider = "redis"

[cache]
provider = "redis"
ttl = 300
`
	out, err := MergeFileContent(FILE_FORMAT_TOML, base, overlay)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	for _, section := range []string{"[app]", "[http]", "[lock]", "[cache]", "[datasource]"} {
		if !strings.Contains(out, section) {
			t.Fatalf("missing section %s in merged output:\n%s", section, out)
		}
	}
}

func TestMergeFileContent_TOML_emptyBase(t *testing.T) {
	overlay := `[app]
name = "only-overlay"
`
	out, err := MergeFileContent(FILE_FORMAT_TOML, "", overlay)
	if err != nil {
		t.Fatalf("merge toml with empty base: %v", err)
	}

	var got map[string]any
	if _, err := toml.Decode(out, &got); err != nil {
		t.Fatalf("parse merged toml: %v\n%s", err, out)
	}
	app, ok := got["app"].(map[string]any)
	if !ok || app["name"] != "only-overlay" {
		t.Fatalf("app.name = %#v, want only-overlay", got["app"])
	}
}

func TestMergeFileContent_Properties_mergeAndOverwrite(t *testing.T) {
	base := `
# base config
app.name=base
http.port=8080
http.host=0.0.0.0
`
	overlay := `
http.port=9090
env=prod
`

	out, err := MergeFileContent(FILE_FORMAT_PROPERTIES, base, overlay)
	if err != nil {
		t.Fatalf("merge properties: %v", err)
	}

	got := parseProperties(out)
	want := map[string]string{
		"app.name":  "base",
		"http.port": "9090",
		"http.host": "0.0.0.0",
		"env":       "prod",
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("%s = %q, want %q\nmerged:\n%s", k, got[k], v, out)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("got %d keys, want %d: %#v", len(got), len(want), got)
	}
}

func TestMergeFileContent_Properties_colonSeparator(t *testing.T) {
	base := "key: value"
	overlay := "key: updated"

	out, err := MergeFileContent(FILE_FORMAT_PROPERTIES, base, overlay)
	if err != nil {
		t.Fatalf("merge properties: %v", err)
	}
	got := parseProperties(out)
	if got["key"] != "updated" {
		t.Fatalf("key = %q, want updated\n%s", got["key"], out)
	}
}

func TestMergeFileContent_unsupportedFormat(t *testing.T) {
	_, err := MergeFileContent(FILE_FORMAT_TEXT, "a", "b")
	if err == nil {
		t.Fatal("expected error for unsupported format")
	}
	if !strings.Contains(err.Error(), "does not support merge") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestMergeFileContent_invalidInput(t *testing.T) {
	cases := []struct {
		name    string
		format  FILE_FORMAT
		base    string
		overlay string
	}{
		{name: "invalid json base", format: FILE_FORMAT_JSON, base: "{", overlay: "{}"},
		{name: "invalid json overlay", format: FILE_FORMAT_JSON, base: "{}", overlay: "{"},
		{name: "invalid yaml base", format: FILE_FORMAT_YAML, base: ":\n- bad", overlay: "a: 1"},
		{name: "invalid toml base", format: FILE_FORMAT_TOML, base: "[[[", overlay: "a = 1"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := MergeFileContent(tc.format, tc.base, tc.overlay)
			if err == nil {
				t.Fatal("expected parse error")
			}
		})
	}
}

func TestIsMergeableFileFormat(t *testing.T) {
	mergeable := []FILE_FORMAT{
		FILE_FORMAT_JSON,
		FILE_FORMAT_YAML,
		FILE_FORMAT_TOML,
		FILE_FORMAT_PROPERTIES,
	}
	for _, f := range mergeable {
		if !IsMergeableFileFormat(f) {
			t.Fatalf("%s should be mergeable", f)
		}
		if DefaultMountMergeMode(f) != MOUNT_MERGE_MODE_MERGE {
			t.Fatalf("%s default merge mode = %s, want merge", f, DefaultMountMergeMode(f))
		}
	}

	nonMergeable := []FILE_FORMAT{FILE_FORMAT_TEXT, FILE_FORMAT_XML, FILE_FORMAT_OTHER}
	for _, f := range nonMergeable {
		if IsMergeableFileFormat(f) {
			t.Fatalf("%s should not be mergeable", f)
		}
		if DefaultMountMergeMode(f) != MOUNT_MERGE_MODE_OVERWRITE {
			t.Fatalf("%s default merge mode = %s, want overwrite", f, DefaultMountMergeMode(f))
		}
	}
}
