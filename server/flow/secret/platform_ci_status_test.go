package secret

import "testing"

func TestBuildPlatformCIStatus(t *testing.T) {
	items := []*Secret{
		{
			CreateSecretSpec: CreateSecretSpec{
				SecretName: PlatformCISecretRegistry,
				UpdateSecretSpec: UpdateSecretSpec{
					SecretKind:  KindReference,
					RefSecretId: "sys-1",
					SecretLabel: map[string]string{
						LabelKeySource:  LabelSourcePlatformCI,
						LabelKeyManaged: LabelManagedTrue,
					},
				},
			},
		},
	}
	st := BuildPlatformCIStatus("shop", DOMAIN_DELIVERY, items)
	if st.Ready {
		t.Fatal("missing devops_api_token → not ready")
	}
	if len(st.Missing) != 1 || st.Missing[0] != PlatformCISecretDevOpsAPIToken {
		t.Fatalf("missing=%v", st.Missing)
	}
	var reg *PlatformCINameStatus
	for i := range st.Items {
		if st.Items[i].Name == PlatformCISecretRegistry {
			reg = &st.Items[i]
		}
	}
	if reg == nil || !reg.Ready || !reg.Managed {
		t.Fatalf("registry status=%+v", reg)
	}
}
