package gotreesitter

import "testing"

// The C-recovery aggregates of a subtree (its error cost and visible node
// count) are stored on the node when first computed, as C stores error_cost
// and node_count in the subtree header (ts_subtree_summarize_children). They
// used to live only in a fixed-size memo; a large parse in error recovery
// held more subtrees than the memo has slots, so every per-token stack cost
// read evicted and re-walked whole subtrees (OpenSSH's libcrux_internal.h:
// 35-90s, against 0.1s in C).
func TestCRecoveryAggregatesLiveOnTheSubtree(t *testing.T) {
	lang := &Language{
		SymbolMetadata: []SymbolMetadata{
			{Name: "EOF", Visible: false, Named: false},
			{Name: "identifier", Visible: true, Named: true},
			{Name: "_hidden", Visible: false, Named: false},
		},
	}
	arena := newNodeArena(arenaClassFull)
	leaf := func(start uint32) *Node {
		return newLeafNodeInArena(arena, 1, true, start, start+3, Point{Column: start}, Point{Column: start + 3})
	}
	hidden := newParentNodeInArena(arena, 2, false, []*Node{leaf(4), leaf(8)}, nil, 0)
	region := newParentNodeInArena(arena, errorSymbol, true, []*Node{leaf(0), hidden}, nil, 0)

	p := &Parser{language: lang}
	p.cNodeMemoCache = make([]cNodeMemoCacheEntry, cNodeMemoCacheInitialSize)
	p.mergeScratch = &glrMergeScratch{arena: arena}

	wantCost := cNodeErrorCostLang(lang, region)
	wantVis := cNodeVisibleSubtreeCountUncachedLang(lang, region)
	if got := p.cNodeErrorCost(region); got != wantCost {
		t.Fatalf("cNodeErrorCost = %d, want %d", got, wantCost)
	}
	if got := p.cNodeVisibleSubtreeCount(region); got != wantVis {
		t.Fatalf("cNodeVisibleSubtreeCount = %d, want %d", got, wantVis)
	}
	if region.cErrorCost != wantCost+1 || region.cVisibleCount != uint32(wantVis)+1 {
		t.Fatalf("aggregates not stored on the node: cost=%d vis=%d, want %d %d (stored +1)",
			region.cErrorCost, region.cVisibleCount, wantCost+1, wantVis+1)
	}
	if hidden.cErrorCost == 0 || hidden.cVisibleCount == 0 {
		t.Fatal("child subtree aggregates not stored on the child")
	}

	// A recovery-relevant in-place change clears the stored values, and the
	// next read is the full-walk answer for the new contents.
	region.children = append(region.children, leaf(12))
	region.endByte, region.endPoint = 15, Point{Column: 15}
	nodeBumpEquivVersion(region)
	if region.cErrorCost != 0 || region.cVisibleCount != 0 {
		t.Fatal("nodeBumpEquivVersion left stale aggregates on the node")
	}
	if got, want := p.cNodeErrorCost(region), cNodeErrorCostLang(lang, region); got != want {
		t.Fatalf("cNodeErrorCost after change = %d, want %d", got, want)
	}
	if got, want := p.cNodeVisibleSubtreeCount(region), cNodeVisibleSubtreeCountUncachedLang(lang, region); got != want {
		t.Fatalf("cNodeVisibleSubtreeCount after change = %d, want %d", got, want)
	}

	// A node from another arena (a subtree reused from an older tree) is
	// shared read-only: it is answered through the memo and never written.
	other := newNodeArena(arenaClassFull)
	foreign := newParentNodeInArena(other, errorSymbol, true, []*Node{newLeafNodeInArena(other, 1, true, 0, 3, Point{}, Point{Column: 3})}, nil, 0)
	if got, want := p.cNodeErrorCost(foreign), cNodeErrorCostLang(lang, foreign); got != want {
		t.Fatalf("foreign cNodeErrorCost = %d, want %d", got, want)
	}
	p.cNodeVisibleSubtreeCount(foreign)
	if foreign.cErrorCost != 0 || foreign.cVisibleCount != 0 {
		t.Fatal("aggregates written onto a node from another arena")
	}
}

// A single-path speculative step (missing-token insertion, EOF advance) whose
// reduction forked through a multi-link GSS node cannot carry the extra
// versions, so it fails and drops them, in every merge mode. Now that the
// dispatch loop drains queued versions whatever the merge mode, versions left
// queued here would be drained later at an unrelated token.
func TestRejectUndrainedPendingForkStacksInEveryMergeMode(t *testing.T) {
	p := &Parser{mergeScratch: &glrMergeScratch{}}
	if faithfulCapOneMergeEnabled(p.mergeScratch) {
		t.Fatal("test needs the non-faithful merge mode")
	}
	s := &glrStack{}
	p.pendingForkStacks = append(p.pendingForkStacks, glrStack{})
	if !p.rejectUndrainedPendingForkStacks(s) {
		t.Fatal("forked speculative step was not rejected")
	}
	if len(p.pendingForkStacks) != 0 || !s.dead {
		t.Fatalf("pending=%d dead=%v, want queued versions dropped and the step's stack dead", len(p.pendingForkStacks), s.dead)
	}
}
