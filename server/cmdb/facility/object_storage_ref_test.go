package facility

import "testing"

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
