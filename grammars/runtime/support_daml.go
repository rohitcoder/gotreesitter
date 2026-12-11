//go:build !grammar_subset || grammar_subset_daml

package grammarruntime

import "sync"

var damlRuntimeOnce sync.Once

// RegisterDamlSupport registers the runtime support for daml.
func RegisterDamlSupport() {
	damlRuntimeOnce.Do(func() {
		registerDamlScanner()
		RegisterExternalScanner("daml", DamlExternalScanner{})
	})
}
