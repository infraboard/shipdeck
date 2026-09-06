package secret

import "testing"

func TestAuthorizeAccess_JobNameOrDisplayName(t *testing.T) {
	sec := &Secret{
		CreateSecretSpec: CreateSecretSpec{
			UpdateSecretSpec: UpdateSecretSpec{
				SecurityLevel: SECURITY_L4,
				AccessPolicy: AccessPolicy{
					Mode: ACCESS_ALLOWLIST,
					Rules: []AccessRule{{
						ResourceKind:  RESOURCE_JOB,
						ResourceIds:   []string{"job-uuid-1"},
						ResourceNames: []string{"腾讯云轻量同步"},
					}},
				},
			},
		},
	}
	// 历史白名单只存了展示名：编码名应可通过别名命中
	if err := AuthorizeAccess(sec, RESOURCE_JOB, "", "tencent_lighthouse_sync", "腾讯云轻量同步"); err != nil {
		t.Fatalf("alias match: %v", err)
	}
	// 按 ID 命中
	if err := AuthorizeAccess(sec, RESOURCE_JOB, "job-uuid-1", "tencent_lighthouse_sync"); err != nil {
		t.Fatalf("id match: %v", err)
	}
	// 编码名不在名单且无别名 → 拒绝
	if err := AuthorizeAccess(sec, RESOURCE_JOB, "", "tencent_lighthouse_sync"); err == nil {
		t.Fatal("expected deny")
	}
}

func TestAuthorizeDomain(t *testing.T) {
	sec := &Secret{
		CreateSecretSpec: CreateSecretSpec{Domain: DOMAIN_DELIVERY},
	}
	if err := AuthorizeDomain(sec, DOMAIN_DELIVERY, false); err != nil {
		t.Fatalf("same domain: %v", err)
	}
	if err := AuthorizeDomain(sec, DOMAIN_OPS, false); err == nil {
		t.Fatal("expected domain mismatch")
	}
	if err := AuthorizeDomain(sec, DOMAIN_OPS, true); err != nil {
		t.Fatalf("allow cross: %v", err)
	}
	if err := AuthorizeDomain(sec, "", false); err != nil {
		t.Fatalf("empty expected skips: %v", err)
	}
}

func TestAuthorizeAccess_OwnerServiceAccount(t *testing.T) {
	sec := &Secret{
		CreateSecretSpec: CreateSecretSpec{
			UpdateSecretSpec: UpdateSecretSpec{
				OwnerServiceAccountId: 42,
				SecurityLevel:         SECURITY_L3,
				AccessPolicy: AccessPolicy{
					Mode:  ACCESS_ALLOWLIST,
					Rules: nil,
				},
			},
		},
	}
	if err := AuthorizeAccess(sec, RESOURCE_SERVICE_ACCOUNT, "42"); err != nil {
		t.Fatalf("owner sa should pass: %v", err)
	}
	if err := AuthorizeAccess(sec, RESOURCE_SERVICE_ACCOUNT, "99"); err == nil {
		t.Fatal("non-owner sa should deny")
	}
	if err := AuthorizeAccess(sec, RESOURCE_JOB, "job-1"); err == nil {
		t.Fatal("empty allowlist should deny job")
	}
}
