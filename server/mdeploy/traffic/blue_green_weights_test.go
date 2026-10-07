package traffic_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/traffic"
)

func TestBlueGreenWeightsFromReady(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name               string
		readyOpp, readyPri int
		wantOpp, wantPri   int
	}{
		{"empty", 0, 0, 0, 100},
		{"only_primary", 0, 10, 0, 100},
		{"only_opposite", 5, 0, 100, 0},
		{"one_of_ten", 1, 10, 9, 91},
		{"two_of_ten", 2, 10, 17, 83},
		{"half", 5, 5, 50, 50},
		{"neg_clamp", -1, 4, 0, 100},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			o, p := traffic.BlueGreenWeightsFromReady(tc.readyOpp, tc.readyPri)
			if o != tc.wantOpp || p != tc.wantPri {
				t.Fatalf("got %d/%d want %d/%d", o, p, tc.wantOpp, tc.wantPri)
			}
			if o+p != 100 {
				t.Fatalf("sum=%d", o+p)
			}
		})
	}
}
