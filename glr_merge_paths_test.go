package gotreesitter_test

import (
	"strings"
	"testing"

	"github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars"
)

func parseForTest(t *testing.T, lang *gotreesitter.Language, src string) (*gotreesitter.Tree, string) {
	t.Helper()
	tree, err := gotreesitter.NewParser(lang).Parse([]byte(src))
	if err != nil || tree == nil || tree.RootNode() == nil {
		t.Fatalf("parse failed: err=%v", err)
	}
	return tree, tree.RootNode().SExpr(lang)
}

// `(digests[alg])` reads either as a subscript in parentheses or as the
// start of a cast to an array type, and the two readings meet in one GSS
// node. The reduction that follows pops both paths; every path is a live
// version, as in C's ts_stack_pop_count. The extra paths used to be kept
// only once an error had occurred earlier in the file, so with nothing to
// recover from above it (the initializer list's trailing comma no longer
// forks into a dead version) the subscript reading was dropped and the line
// parsed as a cast with a MISSING operand. Reduced from OpenSSH's
// digest-openssl.c; tree-sitter parses it without errors.
func TestCMultiPathReductionKeepsEveryPath(t *testing.T) {
	src := "{EVP_MD;}\n" +
		"ssh_digest digests[]={{},{},{},};\n" +
		"ssh_digest ssh_digest_by_alg(){(digests[alg]);}\n" +
		"ssh_digest_alg_by_name(char){for(;;alg++){}}\n" +
		"ssh_digest_alg_name(int){if((ret)){}}\n" +
		"ssh_digest_copy_state(dlen){}\n"
	tree, sexpr := parseForTest(t, grammars.CLanguage(), src)
	defer tree.Release()
	if tree.RootNode().HasError() {
		t.Fatalf("valid C parsed with errors:\n%s", sexpr)
	}
	if !strings.Contains(sexpr, "(parenthesized_expression (subscript_expression") {
		t.Fatalf("(digests[alg]) is not a parenthesized subscript:\n%s", sexpr)
	}
}
