package secret

import "testing"

func TestMigrateStorageRequestValidate(t *testing.T) {
	req := &MigrateStorageRequest{SecretId: "s1", TargetEngine: STORAGE_VAULT}
	if err := req.Validate(); err == nil {
		t.Fatal("expected confirm required")
	}
	req.Confirm = true
	if err := req.Validate(); err != nil {
		t.Fatal(err)
	}
	if req.TargetEngine != STORAGE_VAULT {
		t.Fatalf("engine=%s", req.TargetEngine)
	}
	req.TargetEngine = STORAGE_KMS
	if err := req.Validate(); err == nil {
		t.Fatal("kms should fail")
	}
	req.TargetEngine = "nope"
	if err := req.Validate(); err == nil {
		t.Fatal("invalid engine should fail")
	}
}
