package gotreesitter

import "testing"

// A hidden node can carry two fields that each label more than one of its
// children. Flattening it into the parent re-applies every repeated field
// across the flattened span. That re-application used to relabel the
// children the hidden node gave the other field, so the span ended up all
// one field, and which one depended on Go's randomised map iteration order.
// C labels each visible child with the field of the nearest production that
// labels it (ts_tree_cursor_current_field_id), here [left left right right],
// the same on every run.
func TestFlattenedRepeatedFieldsKeepEachChildsOwnField(t *testing.T) {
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
	if want := []FieldID{1, 1, 2, 2}; first[0] != want[0] || first[1] != want[1] || first[2] != want[2] || first[3] != want[3] {
		t.Fatalf("field labels %v, want %v: each child keeps the field its own production gives it", first, want)
	}
	for run := 0; run < 64; run++ {
		got := flatten()
		for i := range got {
			if got[i] != first[i] {
				t.Fatalf("run %d: field labels %v, first run gave %v", run, got, first)
			}
		}
	}
}
