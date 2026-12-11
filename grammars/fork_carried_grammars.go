package grammars

import "github.com/odvcencio/gotreesitter"

// The DAML and FunC grammars are carried by this fork outside the ts2go
// manifest: their blobs are the ones cbomkit has shipped and validated, and
// the grammar sources they were generated from are not pinned in
// languages.lock. They therefore have loaders here rather than in the
// generated embedded_grammars_gen.go.

// DamlLanguage returns the daml language definition.
func DamlLanguage() *gotreesitter.Language {
	return loadEmbeddedLanguage("daml.bin")
}

// FuncLanguage returns the func (TON FunC) language definition.
func FuncLanguage() *gotreesitter.Language {
	return loadEmbeddedLanguage("func.bin")
}
