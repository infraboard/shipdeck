package dag

import (
	"slices"
	"testing"
)

func TestIsAncestorAndNodesBetween(t *testing.T) {
	//   a
	//  / \
	// b   c
	//  \ /
	//   d
	d := mustDAG(t,
		&DAGNode{Name: "a"},
		&DAGNode{Name: "b", Dependencies: []string{"a"}},
		&DAGNode{Name: "c", Dependencies: []string{"a"}},
		&DAGNode{Name: "d", Dependencies: []string{"b", "c"}},
	)

	if !d.IsAncestor("a", "d") || !d.IsAncestor("b", "d") {
		t.Fatal("expected ancestors")
	}
	if d.IsAncestor("c", "b") {
		t.Fatal("c is not ancestor of b")
	}

	between, err := d.NodesBetween("b", "d")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(between, []string{"b", "d"}) {
		t.Fatalf("between=%v", between)
	}

	if _, err := d.NodesBetween("b", "c"); err == nil {
		t.Fatal("b and c have no common path")
	}
}

func TestDescendantNames(t *testing.T) {
	d := mustDAG(t,
		&DAGNode{Name: "a"},
		&DAGNode{Name: "b", Dependencies: []string{"a"}},
		&DAGNode{Name: "c", Dependencies: []string{"b"}},
	)
	desc := d.DescendantNames("a")
	for _, name := range []string{"a", "b", "c"} {
		if _, ok := desc[name]; !ok {
			t.Fatalf("missing descendant %s", name)
		}
	}
}
