package secret

import "testing"

func TestRejectUnauthorizedPlatformCICreate(t *testing.T) {
	spec := NewCreateSecretSpec()
	spec.SecretName = PlatformCISecretRegistry
	spec.Namespace = "default"
	if err := RejectUnauthorizedPlatformCICreate(spec); err == nil {
		t.Fatal("expected reject reserved name in business ns")
	}

	sys := NewCreateSecretSpec()
	sys.SecretName = PlatformCISecretRegistry
	sys.Namespace = "system"
	if err := RejectUnauthorizedPlatformCICreate(sys); err != nil {
		t.Fatalf("system ns should allow reserved name body: %v", err)
	}

	spec2 := NewCreateSecretSpec()
	spec2.SecretName = "my_token"
	spec2.SecretLabel = map[string]string{LabelKeySource: LabelSourcePlatformCI}
	if err := RejectUnauthorizedPlatformCICreate(spec2); err == nil {
		t.Fatal("expected reject forged platform_ci label")
	}

	spec3 := NewCreateSecretSpec()
	spec3.SecretName = "my_token"
	if err := RejectUnauthorizedPlatformCICreate(spec3); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}

func TestRejectManagedPlatformCIMutation(t *testing.T) {
	ins := NewSecret(NewCreateSecretSpec())
	ins.SecretName = PlatformCISecretRegistry
	ins.SecretKind = KindReference
	ins.RefSecretId = "target-1"
	MarkManagedPlatformCIRef(&ins.CreateSecretSpec)

	if err := RejectManagedPlatformCIMutation(ins, KindReference, "other", "", false); err == nil {
		t.Fatal("expected reject retarget")
	}
	if err := RejectManagedPlatformCIMutation(ins, "password", "target-1", "", false); err == nil {
		t.Fatal("expected reject kind change")
	}
	if err := RejectManagedPlatformCIMutation(ins, KindReference, "target-1", "plain", false); err == nil {
		t.Fatal("expected reject local value")
	}
	if err := RejectManagedPlatformCIMutation(ins, KindReference, "target-1", "", true); err == nil {
		t.Fatal("expected reject share")
	}
	if err := RejectManagedPlatformCIMutation(ins, KindReference, "target-1", MaskedValue, false); err != nil {
		t.Fatalf("noop update should pass: %v", err)
	}
}

func TestIsManagedPlatformCIRef(t *testing.T) {
	ins := NewSecret(NewCreateSecretSpec())
	ins.SecretKind = KindReference
	if IsManagedPlatformCIRef(ins) {
		t.Fatal("unlabeled should be false")
	}
	MarkManagedPlatformCIRef(&ins.CreateSecretSpec)
	if !IsManagedPlatformCIRef(ins) {
		t.Fatal("expected managed")
	}
}
