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

// A conflict fork leaves the forking stack on the contiguous fast path while
// its fork lives on the GSS. When two readings met again at one state and
// position, only GSS stacks could be packed into one node, so the one-survivor
// merge kept one reading and dropped the other. In C++ `a < b && (c)` the
// template-argument reading outlived the expression reading and the parse
// failed. tree-sitter parses all of these without errors; OpenSSH's
// regress/misc/fuzz-harness/kex_fuzz.cc lost 11 of its 15 functions this way.
func TestCppConvergingReadingsAreBothKept(t *testing.T) {
	for _, src := range []string{
		"void f(){a < b && (c);}\n",
		"void f(){a < b || (T)k;}\n",
		"int f(int a, int k, unsigned n)\n{\n\tif (a < 0 || (size_t)k >= n)\n\t\treturn 1;\n\treturn 0;\n}\n",
	} {
		tree, sexpr := parseForTest(t, grammars.CppLanguage(), src)
		if tree.RootNode().HasError() {
			t.Errorf("valid C++ parsed with errors: %q\n%s", src, sexpr)
		}
		tree.Release()
	}
	tree, sexpr := parseForTest(t, grammars.CppLanguage(), "int f(int a, int k, unsigned n)\n{\n\tif (a < 0 || (size_t)k >= n)\n\t\treturn 1;\n\treturn 0;\n}\n")
	defer tree.Release()
	if !strings.Contains(sexpr, "(binary_expression (cast_expression") {
		t.Fatalf("(size_t)k >= n is not a comparison of a cast:\n%s", sexpr)
	}
}

// Error recovery with C's list fold on. After `#if` inside an initializer
// list, ts_parser__handle_error's potential reductions leave four paths of
// one C stack version, and strategy-1 recovery elects from the summary of
// all of them. The one-survivor merge used to keep only the first path, so
// recovery returned to the wrong state, read `"chacha20",` as the start of a
// concatenated string and swallowed the rest of the file: OpenSSL's
// dtls13_internal_test.c kept 1 of its 87 functions. tree-sitter recovers
// inside the initializer list and keeps both functions here.
func TestCRecoveryKeepsEveryPathOfAVersion(t *testing.T) {
	src := "static const char *cipher_names[] = {\n" +
		"    \"aes-256-ecb\",\n" +
		"#if !defined(OPENSSL_NO_CHACHA)\n" +
		"    \"chacha20\",\n" +
		"#endif\n" +
		"};\n" +
		"static int test_dtls_crypt_sequence_number(int idx)\n" +
		"{\n" +
		"                  \"post-handshake delivery was not tested\");\n" +
		"    }\n" +
		"static int test_dtls13_active_epoch2_app_data(void)\n" +
		"{\n"
	tree, sexpr := parseForTest(t, grammars.CLanguage(), src)
	defer tree.Release()
	if got := strings.Count(sexpr, "(function_definition"); got != 2 {
		t.Fatalf("function_definition count = %d, want 2 as in tree-sitter:\n%s", got, sexpr)
	}
	if !strings.HasPrefix(sexpr, "(translation_unit (declaration") {
		t.Fatalf("initializer declaration was swallowed by error recovery:\n%s", sexpr)
	}
}
