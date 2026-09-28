package deployunit

import "testing"

func TestSupportsRollback(t *testing.T) {
	cases := []struct {
		platform PLATFORM
		kind     UNIT_KIND
		want     bool
	}{
		{PLATFORM_K8S, KIND_DEPLOYMENT, true},
		{PLATFORM_K8S, KIND_STATEFULSET, true},
		{PLATFORM_K8S, KIND_DAEMONSET, false},
		{PLATFORM_VM, KIND_INSTANCE_GROUP, true},
		{PLATFORM_VM, KIND_SINGLE_HOST, true},
		{PLATFORM_AWS, KIND_ECS_SERVICE, false},
	}
	for _, tc := range cases {
		if got := SupportsRollback(tc.platform, tc.kind); got != tc.want {
			t.Fatalf("%s/%s: got %v want %v", tc.platform, tc.kind, got, tc.want)
		}
	}
}
