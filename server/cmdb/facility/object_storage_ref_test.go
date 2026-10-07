package facility

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/secret"
)

func TestParseOSFRef(t *testing.T) {
	raw := FormatOSFRef("env1", "fac1", "shipdeck-reports", "reports/ns/a.html")
	scheme, osf, bucket, key, err := ParseObjectRef(raw)
	if err != nil {
		t.Fatal(err)
	}
	if scheme != "osf" || osf == nil {
		t.Fatalf("scheme=%s osf=%v", scheme, osf)
	}
	if osf.EnvironmentID != "env1" || osf.FacilityID != "fac1" {
		t.Fatalf("osf=%+v", osf)
	}
	if bucket != "shipdeck-reports" || key != "reports/ns/a.html" {
		t.Fatalf("bucket=%s key=%s", bucket, key)
	}
}

func TestParseS3Ref(t *testing.T) {
	scheme, osf, bucket, key, err := ParseObjectRef("s3://bkt/path/to/file.html")
	if err != nil {
		t.Fatal(err)
	}
	if scheme != "s3" || osf != nil || bucket != "bkt" || key != "path/to/file.html" {
		t.Fatalf("got %s %v %s %s", scheme, osf, bucket, key)
	}
}

func TestParseS3SecretJSON(t *testing.T) {
	ak, sk, err := ParseS3SecretValue([]byte(`{"access_key":"ak","secret_key":"sk"}`))
	if err != nil || ak != "ak" || sk != "sk" {
		t.Fatalf("%s %s %v", ak, sk, err)
	}
}

// 设施直接引用**组件声明的密钥**时，AK 在 metadata、主值是 SK ✓
//（形态 2）。两种形态都必须解析出同一对 AK/SK ✓。
func TestParseS3CredentialBothForms(t *testing.T) {
	// 形态 1：设施自持密钥（明文即 JSON）
	legacy := &secret.Secret{}
	legacy.SecretValue = `{"access_key":"ak","secret_key":"sk"}`
	ak, sk, err := parseS3Credential(legacy)
	if err != nil || ak != "ak" || sk != "sk" {
		t.Fatalf("JSON 形态解析错误: %s %s %v", ak, sk, err)
	}

	// 形态 2：组件密钥（主值 = secret_key，metadata.access_key = access_key）
	component := &secret.Secret{}
	component.SecretValue = "sk"
	component.MetaData = map[string]string{"access_key": "ak"}
	ak, sk, err = parseS3Credential(component)
	if err != nil || ak != "ak" || sk != "sk" {
		t.Fatalf("组件密钥形态解析错误: %s %s %v", ak, sk, err)
	}

	// 空 secret 不应报错（无凭证设施）
	if ak, sk, err := parseS3Credential(nil); err != nil || ak != "" || sk != "" {
		t.Fatalf("nil 应返回空: %s %s %v", ak, sk, err)
	}
}
