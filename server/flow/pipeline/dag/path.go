package dag

import (
	"fmt"
	"slices"
	"strings"
)

// ancestorNames returns all nodes on any dependency path to name, including name itself.
func (d *DAG) ancestorNames(name string) map[string]struct{} {
	if d == nil || d.Nodes == nil {
		return nil
	}
	if _, ok := d.Nodes[name]; !ok {
		return nil
	}
	out := make(map[string]struct{})
	var walk func(string)
	walk = func(n string) {
		if _, seen := out[n]; seen {
			return
		}
		out[n] = struct{}{}
		node := d.Nodes[n]
		if node == nil {
			return
		}
		for _, dep := range node.DependsNodes() {
			walk(dep)
		}
	}
	walk(name)
	return out
}

// DescendantNames returns name and all nodes that transitively depend on name.
func (d *DAG) DescendantNames(name string) map[string]struct{} {
	return d.descendantNames(name)
}

// descendantNames returns name and all nodes that transitively depend on name.
func (d *DAG) descendantNames(name string) map[string]struct{} {
	if d == nil || d.Nodes == nil {
		return nil
	}
	if _, ok := d.Nodes[name]; !ok {
		return nil
	}
	dependents := make(map[string][]string, len(d.Nodes))
	for n := range d.Nodes {
		dependents[n] = []string{}
	}
	for n, node := range d.Nodes {
		if node == nil {
			continue
		}
		for _, dep := range node.DependsNodes() {
			dependents[dep] = append(dependents[dep], n)
		}
	}
	out := make(map[string]struct{})
	stack := []string{name}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if _, seen := out[n]; seen {
			continue
		}
		out[n] = struct{}{}
		stack = append(stack, dependents[n]...)
	}
	return out
}

// IsAncestor reports whether ancestor lies on a dependency path to descendant (inclusive).
func (d *DAG) IsAncestor(ancestor, descendant string) bool {
	ancestor = strings.TrimSpace(ancestor)
	descendant = strings.TrimSpace(descendant)
	if ancestor == "" || descendant == "" {
		return false
	}
	if ancestor == descendant {
		return true
	}
	anc := d.ancestorNames(descendant)
	_, ok := anc[ancestor]
	return ok
}

// NodesBetween returns sorted node names in ancestors(target) ∩ descendants(checkpoint).
// Used to scope checkpoint rerun resets in multi-branch DAGs.
func (d *DAG) NodesBetween(checkpoint, target string) ([]string, error) {
	checkpoint = strings.TrimSpace(checkpoint)
	target = strings.TrimSpace(target)
	if checkpoint == "" || target == "" {
		return nil, fmt.Errorf("checkpoint 与 target 不能为空")
	}
	if _, ok := d.Nodes[checkpoint]; !ok {
		return nil, fmt.Errorf("检查点节点 %q 不存在", checkpoint)
	}
	if _, ok := d.Nodes[target]; !ok {
		return nil, fmt.Errorf("目标节点 %q 不存在", target)
	}
	anc := d.ancestorNames(target)
	desc := d.descendantNames(checkpoint)
	names := make([]string, 0, len(anc))
	for n := range anc {
		if _, ok := desc[n]; ok {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	if len(names) == 0 {
		return nil, fmt.Errorf("检查点 %q 与目标节点 %q 无共同路径", checkpoint, target)
	}
	return names, nil
}
