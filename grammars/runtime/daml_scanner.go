//go:build !grammar_subset || grammar_subset_daml

package grammarruntime

import (
	gotreesitter "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/internal/scanmode"
)

// DamlExternalScanner is the Haskell layout scanner serving the DAML grammar.
//
// DAML is a Haskell dialect. tree-sitter-daml's scanner.c is
// tree-sitter-haskell's with a handful of changes, and the shipped DAML
// grammar's 49 externals are Haskell's, in the same order. The Haskell port
// binds its token slots to a Language positionally (see
// HaskellExternalScanner.ExternalScannerForLanguage), so once bound to the
// DAML Language it emits DAML's own symbol IDs. The dialect flag on the
// scanner state turns on the changes that apply to this grammar (see
// hsEnv.daml). tree-sitter-daml's `with` layout (START_WITH, WithLayout) needs
// its 50th external, _cmd_layout_start_with, which this grammar does not
// have, so it is not ported.
type DamlExternalScanner struct {
	haskell HaskellExternalScanner
}

// ExternalScannerForLanguage binds the wrapped Haskell scanner to lang.
func (DamlExternalScanner) ExternalScannerForLanguage(lang *gotreesitter.Language) gotreesitter.ExternalScanner {
	bound, _ := HaskellExternalScanner{}.ExternalScannerForLanguage(lang).(HaskellExternalScanner)
	return DamlExternalScanner{haskell: bound}
}

func (DamlExternalScanner) Create() any {
	state := HaskellExternalScanner{}.Create().(*hsState)
	state.damlDialect = true
	return state
}

func (DamlExternalScanner) Destroy(payload any) { HaskellExternalScanner{}.Destroy(payload) }

func (DamlExternalScanner) Serialize(payload any, buf []byte) int {
	return HaskellExternalScanner{}.Serialize(payload, buf)
}

func (DamlExternalScanner) Deserialize(payload any, buf []byte) {
	HaskellExternalScanner{}.Deserialize(payload, buf)
}

func (s DamlExternalScanner) Scan(payload any, lexer *gotreesitter.ExternalLexer, validSymbols []bool) bool {
	return s.haskell.Scan(payload, lexer, validSymbols)
}

// damlExternalScannerSpec records the scanner source this port follows. The
// externals are the DAML blob's, which are tree-sitter-haskell's list; the
// scanner.c is tree-sitter-daml's, whose differences from tree-sitter-haskell's
// are ported behind hsState.damlDialect.
var damlExternalScannerSpec = ExternalScannerSpec{
	Language:       "daml",
	UpstreamRepo:   "https://github.com/ProtasSemyon/tree-sitter-daml",
	UpstreamCommit: "b49874f2b88b571299be3f7911e5bcccdf76787b",
	SourceFiles: []ExternalScannerSourceFile{
		{Path: "src/scanner.c", SHA256: "25829fd648648c30c64cb575342ec2e6627536ad92b1db662a0586580316b57d"},
	},
	Externals: hsExternalScannerSpec.Externals,
}

func registerDamlScanner() {
	RegisterExternalScannerSpec(damlExternalScannerSpec)
	scanmode.RegisterScanner(DamlExternalScanner{}, (*hsState)(nil), func(v any) (any, []byte, bool) {
		s := v.(DamlExternalScanner)
		s.haskell.externalToToken = append([]int(nil), s.haskell.externalToToken...)
		return s, scannerKey(s.haskell.symbols[:], s.haskell.externalToToken), true
	}, func(left, right any) bool {
		a, b := left.(DamlExternalScanner), right.(DamlExternalScanner)
		return scannerConfigEqual(a.haskell.symbols[:], b.haskell.symbols[:], a.haskell.externalToToken, b.haskell.externalToToken)
	})
}
