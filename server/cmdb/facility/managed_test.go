package facility

import "testing"

func TestManagedByComponent(t *testing.T) {
	cases := []struct {
		name string
		fac  *Facility
		want bool
	}{
		{"nil 设施不算受管", nil, false},
		{"没有标签不算受管", &Facility{}, false},
		{
			"空标签 map 不算受管",
			&Facility{CreateFacilitySpec: CreateFacilitySpec{
				UpdateFacilitySpec: UpdateFacilitySpec{Labels: map[string]string{}},
			}},
			false,
		},
		{
			"别的标签不算受管",
			&Facility{CreateFacilitySpec: CreateFacilitySpec{
				UpdateFacilitySpec: UpdateFacilitySpec{Labels: map[string]string{"gateway.last_probe_ok": "true"}},
			}},
			false,
		},
		{
			"空白组件 id 不算受管（防脏数据）",
			&Facility{CreateFacilitySpec: CreateFacilitySpec{
				UpdateFacilitySpec: UpdateFacilitySpec{Labels: map[string]string{LabelManagedComponent: "   "}},
			}},
			false,
		},
		{
			"系统组件登记 ⇒ 受管",
			&Facility{CreateFacilitySpec: CreateFacilitySpec{
				UpdateFacilitySpec: UpdateFacilitySpec{Labels: map[string]string{LabelManagedComponent: "apisix-gateway"}},
			}},
			true,
		},
	}
	for _, c := range cases {
		if got := ManagedByComponent(c.fac); got != c.want {
			t.Fatalf("%s: ManagedByComponent = %v, want %v", c.name, got, c.want)
		}
	}
}
