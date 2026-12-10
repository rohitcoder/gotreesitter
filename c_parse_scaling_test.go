package gotreesitter_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars"
)

// C lists take C's repetition fold (grammars/runtime_profiles.go, "c"). Without
// it every list boundary forked the GLR stacks, and parse time grew with the
// square of the list length or worse: a 96-argument call took ~0.3s, and a
// 256-entry table after a declaration whose initializer ends in a trailing
// comma took ~7s. Four times the entries must take well under sixteen times
// as long, and every tree must stay free of errors, trailing commas included.
func TestCListsParseLinearly(t *testing.T) {
	lang := grammars.CLanguage()
	parse := func(src []byte) time.Duration {
		best := time.Duration(1<<63 - 1)
		for i := 0; i < 3; i++ {
			p := gotreesitter.NewParser(lang)
			start := time.Now()
			tree, err := p.Parse(src)
			d := time.Since(start)
			if err != nil || tree == nil || tree.RootNode() == nil {
				t.Fatalf("parse failed: err=%v", err)
			}
			if tree.RootNode().HasError() {
				t.Fatalf("tree has errors for valid C:\n%s", src)
			}
			tree.Release()
			if d < best {
				best = d
			}
		}
		return best
	}
	items := func(n int, format string) string {
		parts := make([]string, n)
		for i := range parts {
			parts[i] = fmt.Sprintf(format, i)
		}
		return strings.Join(parts, ", ")
	}
	shapes := map[string]func(n int) []byte{
		"call arguments": func(n int) []byte {
			return []byte("void f(void)\n{\n\tx(" + items(n, "c->f%d") + ");\n}\n")
		},
		"table after a trailing comma": func(n int) []byte {
			return []byte("int a[] = {1, 2, 3,};\nstatic const unsigned b[] = {" + items(n, "0x%xU") + ",};\n")
		},
		"concatenated string": func(n int) []byte {
			return []byte("const char *s =\n" + strings.Repeat("\t\"0123456789abcdef\"\n", n) + ";\n")
		},
	}
	for name, gen := range shapes {
		small, large := parse(gen(200)), parse(gen(800))
		if large > 8*small+50*time.Millisecond {
			t.Errorf("%s: 800 entries took %v, 200 took %v; parse time grows faster than linearly", name, large, small)
		}
	}
}
