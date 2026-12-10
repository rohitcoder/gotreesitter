package gotreesitter

import "testing"

// reachTestNode builds a GSS node whose entry is a node spanning
// [start, end) and whose link-0 predecessor is prev.
func reachTestNode(prev *gssNode, start, end uint32, depth uint32) *gssNode {
	n := &Node{startByte: start, endByte: end}
	return &gssNode{entry: newStackEntryNode(1, n), prev: prev, depth: depth}
}

// The reachability walks stop at nodes that end before the target, since
// nothing at or below such a node can be the target. They must still find a
// target at the same position (zero-width entries) and anything reachable
// through a merged node's extra links.
func TestGSSReachabilityPositionBound(t *testing.T) {
	bottom := &gssNode{entry: stackEntry{state: 1}}
	a := reachTestNode(bottom, 0, 4, 1)    // ends at 4
	b := reachTestNode(a, 5, 9, 2)         // ends at 9
	z := reachTestNode(b, 9, 9, 3)         // zero-width, ends at 9 like b
	c := reachTestNode(z, 10, 12, 4)       // ends at 12
	side := reachTestNode(bottom, 0, 9, 1) // ends at 9, below c only through an extra link
	c.appendExtraLink(gssMainLink{prev: side, entry: c.entry})

	cases := []struct {
		name         string
		from, target *gssNode
		want         bool
	}{
		{"self", c, c, true},
		{"one link down", c, z, true},
		{"through a zero-width node to the same position", c, b, true},
		{"zero-width node to its same-position predecessor", z, b, true},
		{"to the bottom", c, a, true},
		{"through an extra link", c, side, true},
		{"upwards", a, c, false},
		{"same position, not linked", side, b, false},
		{"same position, other direction", b, z, false},
		{"lower node never reaches a higher one", side, c, false},
	}
	for _, tc := range cases {
		if got := gssNodeCanReach(tc.from, tc.target); got != tc.want {
			t.Errorf("gssNodeCanReach %s = %v, want %v", tc.name, got, tc.want)
		}
		p := newGSSMainPreflight(nil)
		if got := p.canReach(tc.from, tc.target); got != tc.want {
			t.Errorf("preflight canReach %s = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// The walks must stop at a node that ends before the target instead of
// descending to the bottom of the stack: that is what keeps a merge check
// proportional to the span being merged rather than to the stack depth. A
// tripwire link below the bound, which a real GSS never has, must not be
// followed.
func TestGSSReachabilityStopsAtPositionBound(t *testing.T) {
	bottom := &gssNode{entry: stackEntry{state: 1}}
	target := reachTestNode(bottom, 5, 9, 1)
	below := reachTestNode(target, 0, 4, 2) // tripwire: ends before target yet links to it
	top := reachTestNode(below, 10, 12, 3)
	if gssNodeCanReach(top, target) {
		t.Error("gssNodeCanReach descended past a node that ends before the target")
	}
	if newGSSMainPreflight(nil).canReach(top, target) {
		t.Error("preflight canReach descended past a node that ends before the target")
	}
}
