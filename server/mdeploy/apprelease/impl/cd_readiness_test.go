package impl

import "testing"

// 就绪按需加载的筛选解析：单值 / 逗号 / 重复参数三种写法都要收敛成同一集合。
func TestCDIDSetMergesSingleAndMulti(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		single string
		multi  []string
		want   []string
	}{
		{name: "empty", want: nil},
		{name: "single only", single: "svc-1", want: []string{"svc-1"}},
		{name: "csv", multi: []string{"svc-1,svc-2"}, want: []string{"svc-1", "svc-2"}},
		{name: "repeated params", multi: []string{"svc-1", "svc-2"}, want: []string{"svc-1", "svc-2"}},
		{name: "single + csv merged", single: "svc-0", multi: []string{"svc-1,svc-2"}, want: []string{"svc-0", "svc-1", "svc-2"}},
		{name: "dirty tokens trimmed", multi: []string{" svc-1 , ,svc-2 "}, want: []string{"svc-1", "svc-2"}},
		{name: "duplicates collapse", multi: []string{"svc-1,svc-1"}, want: []string{"svc-1"}},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := cdIDSet(tc.single, tc.multi)
			if len(got) != len(tc.want) {
				t.Fatalf("size = %d, want %d (%v)", len(got), len(tc.want), got)
			}
			for _, k := range tc.want {
				if _, ok := got[k]; !ok {
					t.Fatalf("missing %q in %v", k, got)
				}
			}
		})
	}
}

// 就绪格键必须只由 服务 × 环境 决定（同一组合的多个部署单元要归到同一格）。
func TestCDCellKeyGroupsByServiceEnv(t *testing.T) {
	t.Parallel()

	a := cdCellKey("svc-1", "env-1")
	b := cdCellKey("svc-1", "env-1")
	if a != b {
		t.Fatalf("same cell must share key: %q != %q", a, b)
	}
	if a == cdCellKey("svc-2", "env-1") {
		t.Fatal("different service must not share cell key")
	}
	if a == cdCellKey("svc-1", "env-2") {
		t.Fatal("different env must not share cell key")
	}
	// 边界：空格必须归一，否则前端传参带空格会算出空档。
	if cdCellKey(" svc-1 ", " env-1 ") != a {
		t.Fatal("key must trim whitespace")
	}
}
