package grammars_test

import (
	"strings"
	"testing"

	gotreesitter "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars"
)

func parseCleanly(t *testing.T, lang *gotreesitter.Language, src string) string {
	t.Helper()
	tree, err := gotreesitter.NewParser(lang).Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	defer tree.Release()
	sexpr := tree.RootNode().SExpr(lang)
	if tree.RootNode().HasError() {
		t.Fatalf("tree has errors:\n%s", sexpr)
	}
	return sexpr
}

// The Cairo blob is generated from amaanq/tree-sitter-cairo with the Cairo
// 2.x constructs cbomkit's corpora need: bare enum variants, while-let,
// path-qualified and turbofish struct literals. The pinned upstream grammar
// parses none of these.
func TestCarriedCairoGrammarParsesCairo2Constructs(t *testing.T) {
	parseCleanly(t, grammars.CairoLanguage(), `pub enum RoleStatus {
    NotGranted,
    Delayed: u64,
    Effective,
}

fn drain(ref it: Iterator) {
    while let Option::Some(x) = it.next() {
        consume(x);
    }
    let e = CircuitElement::<CircuitInput<0>> {};
    let ev = Events::TotalSupplyChanged { amount: 1 };
}
`)
}

// The Move blob accepts Move 2024's label-style module declaration, which
// Sui uses and the pinned Aptos grammar cannot parse.
func TestCarriedMoveGrammarParsesLabelModule(t *testing.T) {
	sexpr := parseCleanly(t, grammars.MoveLanguage(), "module std::address;\n\npublic fun length(): u64 {\n    32\n}\n")
	if !strings.Contains(sexpr, "(primitive_type)") {
		t.Fatalf("u64 is not a primitive_type:\n%s", sexpr)
	}
}

func TestCarriedFuncGrammarParsesFunC(t *testing.T) {
	parseCleanly(t, grammars.FuncLanguage(), `int add(int a, int b) inline {
    return a + b;
}

() recv_internal(int my_balance, cell in_msg) impure {
    slice cs = in_msg.begin_parse();
    int op = cs~load_uint(32);
}
`)
}
