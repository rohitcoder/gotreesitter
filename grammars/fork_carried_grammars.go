package grammars

import "github.com/odvcencio/gotreesitter"

// The FunC grammar is carried by this fork outside the ts2go manifest: its
// blob is the one cbomkit has shipped and validated, and the grammar source it
// was generated from is not pinned in languages.lock. It therefore has a
// loader here rather than in the generated embedded_grammars_gen.go.

// FuncLanguage returns the func (TON FunC) language definition.
func FuncLanguage() *gotreesitter.Language {
	return loadEmbeddedLanguage("func.bin")
}
