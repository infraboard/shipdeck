package presence

import (
	"context"
	"testing"
	"time"
)

func TestAbsentSinceStartsOnMissingSession(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	since, err := st.AbsentSince(ctx, "a1")
	if err != nil || since == nil {
		t.Fatalf("gone: %v %v", since, err)
	}
	again, err := st.AbsentSince(ctx, "a1")
	if err != nil || again == nil {
		t.Fatal(err)
	}
	if again.Sub(*since) > time.Second {
		t.Fatalf("clock should stick, %v vs %v", since, again)
	}
	_, err = st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true})
	if err != nil {
		t.Fatal(err)
	}
	since, err = st.AbsentSince(ctx, "a1")
	if err != nil || since != nil {
		t.Fatalf("online should clear gone: %v %v", since, err)
	}
}

func TestAbsentSinceClearedOnDelThenSet(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	out, err := st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Del(ctx, "a1", out.Epoch); err != nil {
		t.Fatal(err)
	}
	since, err := st.AbsentSince(ctx, "a1")
	if err != nil || since == nil {
		t.Fatalf("after del: %v %v", since, err)
	}
}

func TestIsGoneAfterDel(t *testing.T) {
	st, _ := testStore(t, 90)
	ctx := context.Background()
	gone, err := st.IsGone(ctx, "a1")
	if err != nil || gone {
		t.Fatalf("fresh id should not be gone: %v %v", gone, err)
	}
	out, err := st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Del(ctx, "a1", out.Epoch); err != nil {
		t.Fatal(err)
	}
	gone, err = st.IsGone(ctx, "a1")
	if err != nil || !gone {
		t.Fatalf("del should mark gone: %v %v", gone, err)
	}
	_, err = st.Put(ctx, &Session{AgentID: "a1", Namespace: "ns", NodeID: "gw", Env: "dev", Indexed: true})
	if err != nil {
		t.Fatal(err)
	}
	gone, err = st.IsGone(ctx, "a1")
	if err != nil || gone {
		t.Fatalf("register Put should clear gone: %v %v", gone, err)
	}
}
