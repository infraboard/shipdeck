package task

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAppendDispatchHopNoSecrets(t *testing.T) {
	tk := &Task{TaskStatus: TaskStatus{StatusExtras: map[string]string{}}}
	tk.AppendDispatchHop(DispatchHop{
		Hop:     "dispatch",
		Code:    "DISPATCH_ACK_TIMEOUT",
		AgentID: "ag-1",
		Path:    "fabric",
	})
	raw := tk.StatusExtras[StatusExtraDispatchTrace]
	if strings.Contains(strings.ToLower(raw), "secret") {
		t.Fatalf("secret leaked: %s", raw)
	}
	var hops []DispatchHop
	if err := json.Unmarshal([]byte(raw), &hops); err != nil {
		t.Fatal(err)
	}
	if len(hops) != 1 || hops[0].Hop != "dispatch" || hops[0].AgentID != "ag-1" {
		t.Fatalf("%+v", hops)
	}
	if hops[0].At == "" {
		t.Fatal("at required")
	}
}

func TestMergeDurableKeepsConfirmWhenAddingDispatch(t *testing.T) {
	tk := NewTask(NewTaskSpec())
	tk.InitEmbeddedFields()
	tk.AppendDispatchHop(DispatchHop{Hop: "schedule", At: "1", AgentID: "a"})
	tk.AppendDispatchHop(DispatchHop{Hop: "dispatch", At: "2", AgentID: "a"})
	db := map[string]string{
		StatusExtraDispatchTrace: `[{"hop":"schedule","at":"1","agent_id":"a"},{"hop":"confirm","at":"1.5","agent_id":"a"}]`,
	}
	tk.MergeDurableStatusExtras(db)
	raw := tk.StatusExtras[StatusExtraDispatchTrace]
	if !strings.Contains(raw, `"hop":"confirm"`) {
		t.Fatalf("confirm hop lost after persist merge: %s", raw)
	}
	if !strings.Contains(raw, `"hop":"dispatch"`) {
		t.Fatalf("dispatch hop lost: %s", raw)
	}
}

func TestMergeDispatchTraceKeepsBothHops(t *testing.T) {
	a := `[{"hop":"schedule","at":"1","agent_id":"a"}]`
	b := `[{"hop":"schedule","at":"1","agent_id":"a"},{"hop":"confirm","at":"2","agent_id":"a"}]`
	raw := MergeDispatchTraceJSON(a, b)
	var hops []DispatchHop
	if err := json.Unmarshal([]byte(raw), &hops); err != nil {
		t.Fatal(err)
	}
	if len(hops) != 2 || hops[1].Hop != "confirm" {
		t.Fatalf("%+v", hops)
	}
}

func TestAppendDispatchHopCaps(t *testing.T) {
	tk := &Task{TaskStatus: TaskStatus{StatusExtras: map[string]string{}}}
	for i := 0; i < 40; i++ {
		tk.AppendDispatchHop(DispatchHop{Hop: "dispatch", Code: "x"})
	}
	if n := len(tk.DispatchHops()); n != maxDispatchHops {
		t.Fatalf("got %d", n)
	}
}
