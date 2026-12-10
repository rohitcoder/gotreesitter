package gotreesitter

import "testing"

// A hidden node can carry two fields that each label more than one of its
// children. Flattening it into the parent re-applies every repeated field
// across the flattened span, and those applications do not commute: the
// span ends up labelled by whichever field went last. They used to run in
// map iteration order, which Go randomises, so the same tree came out with
// different field labels from run to run. They now run in the order the
// fields first appear among the hidden node's children.
func TestFlattenedRepeatedFieldsApplyInChildOrder(t *testing.T) {
	lang := &Language{
		SymbolMetadata: []SymbolMetadata{
			{Name: "EOF", Visible: false, Named: false},
			{Name: "_hidden", Visible: false, Named: false},
			{Name: "identifier", Visible: true, Named: true},
		},
		FieldNames: []string{"", "left", "right"},
	}
	flatten := func() []FieldID {
		arena := newNodeArena(arenaClassFull)
		leaves := make([]*Node, 4)
		for i := range leaves {
			start := uint32(i * 2)
			leaves[i] = newLeafNodeInArena(arena, 2, true, start, start+1, Point{Column: start}, Point{Column: start + 1})
		}
		hidden := newParentNodeInArena(arena, 1, false, leaves, []FieldID{1, 1, 2, 2}, 0)
		hidden.setFieldSources([]uint8{fieldSourceDirect, fieldSourceDirect, fieldSourceDirect, fieldSourceDirect})
		children := arena.allocNodeSlice(4)
		fieldIDs := arena.allocFieldIDSlice(4)
		fieldSources := make([]uint8, 4)
		if got := appendFlattenedHiddenChildrenWithFields(children, fieldIDs, fieldSources, 0, hidden, lang.SymbolMetadata, nil); got != 4 {
			t.Fatalf("flattened %d children, want 4", got)
		}
		return append([]FieldID(nil), fieldIDs...)
	}
	first := flatten()
	for run := 0; run < 64; run++ {
		got := flatten()
		for i := range got {
			if got[i] != first[i] {
				t.Fatalf("run %d: field labels %v, first run gave %v", run, got, first)
			}
		}
	}
}
