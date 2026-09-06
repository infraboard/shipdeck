package secret

import "testing"

func TestMigrateSecretDomainRequestValidate(t *testing.T) {
	t.Parallel()
	req := &MigrateSecretDomainRequest{SecretId: "s1", TargetDomain: DOMAIN_OPS}
	if err := req.Validate(); err == nil {
		t.Fatal("confirm=false should fail")
	}
	req.Confirm = true
	if err := req.Validate(); err != nil {
		t.Fatalf("valid request: %v", err)
	}
	if req.TargetDomain != DOMAIN_OPS {
		t.Fatalf("normalized domain = %s", req.TargetDomain)
	}
	req.TargetDomain = "invalid"
	if err := req.Validate(); err == nil {
		t.Fatal("invalid domain should fail")
	}
}
