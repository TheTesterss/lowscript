package lexer

import (
	"testing"
	"time"

	"github.com/TheTesterss/bdfd/internal/language/token"
)

type expected struct {
	typ token.TokenType
	lit string
}

func lexAll(t *testing.T, input string) []token.Token {
	t.Helper()
	done := make(chan []token.Token, 1)
	go func() { done <- New(input).TokenizeAll() }()
	select {
	case toks := <-done:
		return toks
	case <-time.After(time.Second):
		t.Fatalf("le lexer ne termine pas (boucle infinie ?) sur %q", input)
		return nil
	}
}

func assertTokens(t *testing.T, input string, want []expected) {
	t.Helper()
	want = append(want, expected{token.TOKEN_EOF, "EOF"})
	got := lexAll(t, input)
	if len(got) != len(want) {
		t.Errorf("%q : %d tokens obtenus, %d attendus\n  obtenus : %v", input, len(got), len(want), got)
		return
	}
	for i := range want {
		if got[i].Type != want[i].typ || got[i].Literal != want[i].lit {
			t.Errorf("%q token[%d] : obtenu (%s, %q), attendu (%s, %q)",
				input, i, got[i].Type, got[i].Literal, want[i].typ, want[i].lit)
		}
	}
}

func TestArithmeticOperators(t *testing.T) {
	assertTokens(t, "+ - * / %", []expected{
		{token.TOKEN_PLUS, "+"},
		{token.TOKEN_MINUS, "-"},
		{token.TOKEN_MULTIPLY, "*"},
		{token.TOKEN_DIVIDE, "/"},
		{token.TOKEN_MODULO, "%"},
	})
}

func TestAssignOperators(t *testing.T) {
	assertTokens(t, "= += -= *= /= %= <<= >>=", []expected{
		{token.TOKEN_ASSIGN, "="},
		{token.TOKEN_PLUS_ASSIGN, "+="},
		{token.TOKEN_MINUS_ASSIGN, "-="},
		{token.TOKEN_MULTIPLY_ASSIGN, "*="},
		{token.TOKEN_DIVIDE_ASSIGN, "/="},
		{token.TOKEN_MODULO_ASSIGN, "%="},
		{token.TOKEN_LSHIFT_ASSIGN, "<<="},
		{token.TOKEN_RSHIFT_ASSIGN, ">>="},
	})
}

func TestComparisonAndShiftOperators(t *testing.T) {
	assertTokens(t, "== != < > <= >= << >>", []expected{
		{token.TOKEN_EQUAL, "=="},
		{token.TOKEN_NOT_EQUAL, "!="},
		{token.TOKEN_LESS, "<"},
		{token.TOKEN_GREATER, ">"},
		{token.TOKEN_LESS_EQUAL, "<="},
		{token.TOKEN_GREATER_EQUAL, ">="},
		{token.TOKEN_LSHIFT, "<<"},
		{token.TOKEN_RSHIFT, ">>"},
	})
}

func TestLogicalAndBitwiseOperators(t *testing.T) {
	assertTokens(t, "&& || ! & | ^", []expected{
		{token.TOKEN_AND, "&&"},
		{token.TOKEN_OR, "||"},
		{token.TOKEN_NOT, "!"},
		{token.TOKEN_BITWISE_AND, "&"},
		{token.TOKEN_BITWISE_OR, "|"},
		{token.TOKEN_BITWISE_XOR, "^"},
	})
}

func TestWordOperators(t *testing.T) {
	assertTokens(t, "and or not is", []expected{
		{token.TOKEN_AND, "and"},
		{token.TOKEN_OR, "or"},
		{token.TOKEN_NOT, "not"},
		{token.TOKEN_EQUAL, "is"},
	})
}

func TestDelimiters(t *testing.T) {
	assertTokens(t, "[ ] ( ) { } , : ; .", []expected{
		{token.TOKEN_LBRACKET, "["},
		{token.TOKEN_RBRACKET, "]"},
		{token.TOKEN_LPARENTHESE, "("},
		{token.TOKEN_RPARENTHESE, ")"},
		{token.TOKEN_LBRACE, "{"},
		{token.TOKEN_RBRACE, "}"},
		{token.TOKEN_COMMA, ","},
		{token.TOKEN_COLON, ":"},
		{token.TOKEN_SEMICOLON, ";"},
		{token.TOKEN_POINT, "."},
	})
}

func TestEllipsis(t *testing.T) {
	assertTokens(t, "...", []expected{{token.TOKEN_ELLIPSIS, "..."}})
	assertTokens(t, "$args...", []expected{
		{token.TOKEN_IDENT_DOLLAR, "$args"},
		{token.TOKEN_ELLIPSIS, "..."},
	})
	assertTokens(t, "..", []expected{
		{token.TOKEN_POINT, "."},
		{token.TOKEN_POINT, "."},
	})
}

func TestDollarKeywords(t *testing.T) {
	cases := map[string]token.TokenType{
		"$var": token.TOKEN_VAR, "$const": token.TOKEN_CONST, "$func": token.TOKEN_FUNC,
		"$struct": token.TOKEN_STRUCT, "$enum": token.TOKEN_ENUM, "$stop": token.TOKEN_STOP,
		"$import": token.TOKEN_IMPORT, "$export": token.TOKEN_EXPORT,
		"$if": token.TOKEN_IF, "$elseif": token.TOKEN_ELSEIF, "$else": token.TOKEN_ELSE, "$end": token.TOKEN_END,
		"$for": token.TOKEN_FOR, "$while": token.TOKEN_WHILE, "$break": token.TOKEN_BREAK,
		"$continue": token.TOKEN_CONTINUE, "$switch": token.TOKEN_SWITCH, "$case": token.TOKEN_CASE,
		"$default": token.TOKEN_DEFAULT, "$return": token.TOKEN_RETURN,
		"$try": token.TOKEN_TRY, "$catch": token.TOKEN_CATCH, "$finally": token.TOKEN_FINALLY,
		"$throw": token.TOKEN_THROW, "$async": token.TOKEN_ASYNC, "$await": token.TOKEN_AWAIT,
		"$int": token.TOKEN_VAR_INT, "$float": token.TOKEN_VAR_FLOAT,
		"$string": token.TOKEN_VAR_STRING, "$bool": token.TOKEN_VAR_BOOL, "$any": token.TOKEN_VAR_ANY,
	}
	for src, typ := range cases {
		assertTokens(t, src, []expected{{typ, src}})
	}
}

func TestBareKeywords(t *testing.T) {
	cases := map[string]token.TokenType{
		"int": token.TOKEN_INT, "string": token.TOKEN_STRING, "bool": token.TOKEN_BOOL,
		"float": token.TOKEN_FLOAT, "void": token.TOKEN_VOID, "any": token.TOKEN_ANY,
		"true": token.TOKEN_TRUE, "false": token.TOKEN_FALSE, "null": token.TOKEN_NULL,
		"in": token.TOKEN_IN, "map": token.TOKEN_MAP,
	}
	for src, typ := range cases {
		assertTokens(t, src, []expected{{typ, src}})
	}
}

func TestIdentifiers(t *testing.T) {
	assertTokens(t, "$print $my_var2 $_x", []expected{
		{token.TOKEN_IDENT_DOLLAR, "$print"},
		{token.TOKEN_IDENT_DOLLAR, "$my_var2"},
		{token.TOKEN_IDENT_DOLLAR, "$_x"},
	})
	assertTokens(t, "foo bar_1", []expected{
		{token.TOKEN_IDENT, "foo"},
		{token.TOKEN_IDENT, "bar_1"},
	})
}

func TestTypedDeclarations(t *testing.T) {
	assertTokens(t, "$int[a = 0]", []expected{
		{token.TOKEN_VAR_INT, "$int"},
		{token.TOKEN_LBRACKET, "["},
		{token.TOKEN_IDENT, "a"},
		{token.TOKEN_ASSIGN, "="},
		{token.TOKEN_INT_VAL, "0"},
		{token.TOKEN_RBRACKET, "]"},
	})
	assertTokens(t, "$var[a int = 0]", []expected{
		{token.TOKEN_VAR, "$var"},
		{token.TOKEN_LBRACKET, "["},
		{token.TOKEN_IDENT, "a"},
		{token.TOKEN_INT, "int"},
		{token.TOKEN_ASSIGN, "="},
		{token.TOKEN_INT_VAL, "0"},
		{token.TOKEN_RBRACKET, "]"},
	})
}

func TestMapType(t *testing.T) {
	assertTokens(t, "m map[string]int", []expected{
		{token.TOKEN_IDENT, "m"},
		{token.TOKEN_MAP, "map"},
		{token.TOKEN_LBRACKET, "["},
		{token.TOKEN_STRING, "string"},
		{token.TOKEN_RBRACKET, "]"},
		{token.TOKEN_INT, "int"},
	})
}

func TestVariadicParameter(t *testing.T) {
	assertTokens(t, "$func[sum;...args int[]] int", []expected{
		{token.TOKEN_FUNC, "$func"},
		{token.TOKEN_LBRACKET, "["},
		{token.TOKEN_IDENT, "sum"},
		{token.TOKEN_SEMICOLON, ";"},
		{token.TOKEN_ELLIPSIS, "..."},
		{token.TOKEN_IDENT, "args"},
		{token.TOKEN_INT, "int"},
		{token.TOKEN_LBRACKET, "["},
		{token.TOKEN_RBRACKET, "]"},
		{token.TOKEN_RBRACKET, "]"},
		{token.TOKEN_INT, "int"},
	})
}

func TestBareCIsNotAComment(t *testing.T) {
	assertTokens(t, "c", []expected{{token.TOKEN_IDENT, "c"}})
}

func TestDollarKeywordsWithoutDollarAreIdents(t *testing.T) {
	for _, w := range []string{"var", "if", "func", "end", "return", "await", "c"} {
		assertTokens(t, w, []expected{{token.TOKEN_IDENT, w}})
	}
}

func TestBareKeywordsWithDollarAreDollarIdents(t *testing.T) {
	for _, w := range []string{"$true", "$null", "$void", "$map", "$in", "$and", "$is"} {
		assertTokens(t, w, []expected{{token.TOKEN_IDENT_DOLLAR, w}})
	}
}

func TestIsNot(t *testing.T) {
	assertTokens(t, "$a is not $b", []expected{
		{token.TOKEN_IDENT_DOLLAR, "$a"},
		{token.TOKEN_NOT_EQUAL, "is not"},
		{token.TOKEN_IDENT_DOLLAR, "$b"},
	})
	assertTokens(t, "$a is\tnot $b", []expected{
		{token.TOKEN_IDENT_DOLLAR, "$a"},
		{token.TOKEN_NOT_EQUAL, "is not"},
		{token.TOKEN_IDENT_DOLLAR, "$b"},
	})
	assertTokens(t, "is nothing", []expected{
		{token.TOKEN_EQUAL, "is"},
		{token.TOKEN_IDENT, "nothing"},
	})
	assertTokens(t, "is\nnot", []expected{
		{token.TOKEN_EQUAL, "is"},
		{token.TOKEN_NEWLINE, "\\n"},
		{token.TOKEN_NOT, "not"},
	})
}

func TestInvalidNumbers(t *testing.T) {
	cases := map[string]string{
		"0x":     "invalid number 0x",
		"0b":     "invalid number 0b",
		"0o":     "invalid number 0o",
		"0xG":    "invalid number 0xG",
		"0b102":  "invalid number 0b102",
		"0o78":   "invalid number 0o78",
		"123abc": "invalid number 123abc",
		"1e5":    "invalid number 1e5",
		"1.5x":   "invalid number 1.5x",
		"7_000":  "invalid number 7_000",
	}
	for src, lit := range cases {
		assertTokens(t, src, []expected{{token.TOKEN_ILLEGAL, lit}})
	}
	assertTokens(t, "0b12 + 1", []expected{
		{token.TOKEN_ILLEGAL, "invalid number 0b12"},
		{token.TOKEN_PLUS, "+"},
		{token.TOKEN_INT_VAL, "1"},
	})
}

func TestNumbers(t *testing.T) {
	assertTokens(t, "0 42 3.14 0x1F 0XaB 0b101 0B1 0o17 0O7", []expected{
		{token.TOKEN_INT_VAL, "0"},
		{token.TOKEN_INT_VAL, "42"},
		{token.TOKEN_FLOAT_VAL, "3.14"},
		{token.TOKEN_INT_VAL, "0x1F"},
		{token.TOKEN_INT_VAL, "0XaB"},
		{token.TOKEN_INT_VAL, "0b101"},
		{token.TOKEN_INT_VAL, "0B1"},
		{token.TOKEN_INT_VAL, "0o17"},
		{token.TOKEN_INT_VAL, "0O7"},
	})
	assertTokens(t, "1.", []expected{
		{token.TOKEN_INT_VAL, "1"},
		{token.TOKEN_POINT, "."},
	})
}

func TestNumberPrefixWithoutDigits(t *testing.T) {
	for _, src := range []string{"0x", "0b", "0o"} {
		toks := lexAll(t, src)
		if toks[0].Type == token.TOKEN_INT_VAL {
			t.Errorf("%q lu comme INT_VAL valide, attendu ILLEGAL", src)
		}
	}
}

func TestStrings(t *testing.T) {
	assertTokens(t, `"hello" 'world' ""`, []expected{
		{token.TOKEN_STRING_VAL, "hello"},
		{token.TOKEN_STRING_VAL, "world"},
		{token.TOKEN_STRING_VAL, ""},
	})
	assertTokens(t, `"a\"b" 'it\'s'`, []expected{
		{token.TOKEN_STRING_VAL, `a"b`},
		{token.TOKEN_STRING_VAL, `it's`},
	})
	assertTokens(t, `"l'eau"`, []expected{{token.TOKEN_STRING_VAL, "l'eau"}})
}

func TestStringEscapes(t *testing.T) {
	assertTokens(t, `"a\nb\tc\\d\re\0f"`, []expected{
		{token.TOKEN_STRING_VAL, "a\nb\tc\\d\re\x00f"},
	})
	// Échappements inconnus gardés tels quels
	assertTokens(t, `"\[ \] \$ \q"`, []expected{
		{token.TOKEN_STRING_VAL, `\[ \] \$ \q`},
	})
}

func TestStringWithNewlines(t *testing.T) {
	toks := lexAll(t, "\"a\r\nb\rc\" $x")
	if toks[0].Type != token.TOKEN_STRING_VAL || toks[0].Literal != "a\r\nb\rc" {
		t.Errorf("obtenu %v", toks[0])
	}
	if toks[1].Literal != "$x" || toks[1].Line != 3 {
		t.Errorf("attendu $x ligne 3, obtenu %v", toks[1])
	}
}

func TestUnclosedString(t *testing.T) {
	for _, src := range []string{`"abc`, `'abc`, `"abc\`} {
		toks := lexAll(t, src)
		if toks[0].Type != token.TOKEN_ILLEGAL {
			t.Errorf("%q : attendu ILLEGAL, obtenu %v", src, toks[0])
		}
		if toks[len(toks)-1].Type != token.TOKEN_EOF {
			t.Errorf("%q : le flux doit finir par EOF", src)
		}
	}
}

func TestComments(t *testing.T) {
	assertTokens(t, "$c[ hello ] $print", []expected{
		{token.TOKEN_COMMENT, "$c"},
		{token.TOKEN_IDENT_DOLLAR, "$print"},
	})
	assertTokens(t, "$c[ a [ b ] c ] $print", []expected{
		{token.TOKEN_COMMENT, "$c"},
		{token.TOKEN_IDENT_DOLLAR, "$print"},
	})
	assertTokens(t, `$c[ \[ ] $print`, []expected{
		{token.TOKEN_COMMENT, "$c"},
		{token.TOKEN_IDENT_DOLLAR, "$print"},
	})
	assertTokens(t, "$c[] $print", []expected{
		{token.TOKEN_COMMENT, "$c"},
		{token.TOKEN_IDENT_DOLLAR, "$print"},
	})
}

func TestCommentBackslashDoesNotHang(t *testing.T) {
	assertTokens(t, `$c[ a\b \] ] $print`, []expected{
		{token.TOKEN_COMMENT, "$c"},
		{token.TOKEN_IDENT_DOLLAR, "$print"},
	})
	toks := lexAll(t, `$c[\] $print`)
	if toks[0].Type != token.TOKEN_ILLEGAL {
		t.Errorf("attendu ILLEGAL, obtenu %v", toks[0])
	}
}

func TestCommentKeepsLineCount(t *testing.T) {
	toks := lexAll(t, "$c[ a\nb\nc ]\n$print")
	last := toks[len(toks)-2] // $print
	if last.Literal != "$print" || last.Line != 4 {
		t.Errorf("attendu $print ligne 4, obtenu %v", last)
	}
}

func TestUnclosedComment(t *testing.T) {
	for _, src := range []string{"$c[ abc", "$c[ab", "$c[ [ ] ", `$c[ \]`, `$c[\`} {
		toks := lexAll(t, src)
		if toks[0].Type != token.TOKEN_ILLEGAL {
			t.Errorf("%q : attendu ILLEGAL, obtenu %v", src, toks[0])
		}
	}
}

func TestNewlines(t *testing.T) {
	assertTokens(t, "$a\n$b", []expected{
		{token.TOKEN_IDENT_DOLLAR, "$a"},
		{token.TOKEN_NEWLINE, "\\n"},
		{token.TOKEN_IDENT_DOLLAR, "$b"},
	})
	assertTokens(t, "$a\r\n\r\n\n$b", []expected{
		{token.TOKEN_IDENT_DOLLAR, "$a"},
		{token.TOKEN_NEWLINE, "\\n"},
		{token.TOKEN_IDENT_DOLLAR, "$b"},
	})
}

func TestCarriageReturnCountsAsLine(t *testing.T) {
	for _, src := range []string{"$a\r$b", "$a\n$b", "$a\r\n$b"} {
		toks := lexAll(t, src)
		if toks[2].Literal != "$b" || toks[2].Line != 2 || toks[2].Column != 1 {
			t.Errorf("%q : attendu $b L2:C1, obtenu %v", src, toks[2])
		}
	}
	toks := lexAll(t, "$a\r\r\n\n$b")
	if toks[2].Line != 4 {
		t.Errorf("attendu $b ligne 4, obtenu %v", toks[2])
	}
}

func TestBlankLinesWithSpacesMerged(t *testing.T) {
	assertTokens(t, "$a\n   \n\t\n$b", []expected{
		{token.TOKEN_IDENT_DOLLAR, "$a"},
		{token.TOKEN_NEWLINE, "\\n"},
		{token.TOKEN_IDENT_DOLLAR, "$b"},
	})
}

func TestNulByteIsNotEOF(t *testing.T) {
	assertTokens(t, "$a\x00$b", []expected{
		{token.TOKEN_IDENT_DOLLAR, "$a"},
		{token.TOKEN_ILLEGAL, "\\x00"},
		{token.TOKEN_IDENT_DOLLAR, "$b"},
	})
	assertTokens(t, "\"a\x00b\"", []expected{{token.TOKEN_STRING_VAL, "a\x00b"}})
	assertTokens(t, "$c[ \x00 ] $b", []expected{
		{token.TOKEN_COMMENT, "$c"},
		{token.TOKEN_IDENT_DOLLAR, "$b"},
	})
}

func TestPositions(t *testing.T) {
	toks := lexAll(t, "$var x = 1\n  $print[x]")
	want := []struct {
		lit       string
		line, col int
	}{
		{"$var", 1, 1}, {"x", 1, 6}, {"=", 1, 8}, {"1", 1, 10}, {"\\n", 1, 11},
		{"$print", 2, 3}, {"[", 2, 9}, {"x", 2, 10}, {"]", 2, 11}, {"EOF", 2, 12},
	}
	if len(toks) != len(want) {
		t.Fatalf("%d tokens, attendu %d : %v", len(toks), len(want), toks)
	}
	for i, w := range want {
		if toks[i].Literal != w.lit || toks[i].Line != w.line || toks[i].Column != w.col {
			t.Errorf("token[%d] = %v, attendu %q L%d:C%d", i, toks[i], w.lit, w.line, w.col)
		}
	}
}

func TestPositionAfterMultilineString(t *testing.T) {
	toks := lexAll(t, "\"a\nb\" $x")
	if toks[1].Literal != "$x" || toks[1].Line != 2 || toks[1].Column != 4 {
		t.Errorf("attendu $x L2:C4, obtenu %v", toks[1])
	}
}

func TestIllegal(t *testing.T) {
	assertTokens(t, "@ # ~", []expected{
		{token.TOKEN_ILLEGAL, "@"},
		{token.TOKEN_ILLEGAL, "#"},
		{token.TOKEN_ILLEGAL, "~"},
	})
	assertTokens(t, "$1", []expected{
		{token.TOKEN_ILLEGAL, "$"},
		{token.TOKEN_INT_VAL, "1"},
	})
	assertTokens(t, "$", []expected{{token.TOKEN_ILLEGAL, "$"}})
}

func TestEOFIsSticky(t *testing.T) {
	l := New("")
	for i := range 3 {
		if tok := l.NextToken(); tok.Type != token.TOKEN_EOF {
			t.Fatalf("appel %d : attendu EOF, obtenu %v", i, tok)
		}
	}
}

func TestSmallProgram(t *testing.T) {
	src := "$var x: int = 10\n$if[$x >= 5 and not false]\n$x += 1\n$end"
	assertTokens(t, src, []expected{
		{token.TOKEN_VAR, "$var"}, {token.TOKEN_IDENT, "x"}, {token.TOKEN_COLON, ":"},
		{token.TOKEN_INT, "int"}, {token.TOKEN_ASSIGN, "="}, {token.TOKEN_INT_VAL, "10"},
		{token.TOKEN_NEWLINE, "\\n"},
		{token.TOKEN_IF, "$if"}, {token.TOKEN_LBRACKET, "["}, {token.TOKEN_IDENT_DOLLAR, "$x"},
		{token.TOKEN_GREATER_EQUAL, ">="}, {token.TOKEN_INT_VAL, "5"}, {token.TOKEN_AND, "and"},
		{token.TOKEN_NOT, "not"}, {token.TOKEN_FALSE, "false"}, {token.TOKEN_RBRACKET, "]"},
		{token.TOKEN_NEWLINE, "\\n"},
		{token.TOKEN_IDENT_DOLLAR, "$x"}, {token.TOKEN_PLUS_ASSIGN, "+="}, {token.TOKEN_INT_VAL, "1"},
		{token.TOKEN_NEWLINE, "\\n"},
		{token.TOKEN_END, "$end"},
	})
}

func TestEveryTokenTypeIsProduced(t *testing.T) {
	all := []token.TokenType{
		token.TOKEN_IDENT, token.TOKEN_IDENT_DOLLAR, token.TOKEN_EOF, token.TOKEN_ILLEGAL,
		token.TOKEN_NEWLINE, token.TOKEN_COMMENT,
		token.TOKEN_INT, token.TOKEN_STRING, token.TOKEN_BOOL, token.TOKEN_FLOAT, token.TOKEN_VOID, token.TOKEN_ANY, token.TOKEN_MAP,
		token.TOKEN_INT_VAL, token.TOKEN_STRING_VAL, token.TOKEN_FLOAT_VAL, token.TOKEN_TRUE, token.TOKEN_FALSE, token.TOKEN_NULL,
		token.TOKEN_LBRACKET, token.TOKEN_RBRACKET, token.TOKEN_LPARENTHESE, token.TOKEN_RPARENTHESE,
		token.TOKEN_LBRACE, token.TOKEN_RBRACE, token.TOKEN_COMMA, token.TOKEN_COLON, token.TOKEN_SEMICOLON,
		token.TOKEN_POINT, token.TOKEN_ELLIPSIS,
		token.TOKEN_PLUS, token.TOKEN_MINUS, token.TOKEN_MULTIPLY, token.TOKEN_DIVIDE, token.TOKEN_MODULO,
		token.TOKEN_LSHIFT, token.TOKEN_RSHIFT, token.TOKEN_ASSIGN,
		token.TOKEN_PLUS_ASSIGN, token.TOKEN_MINUS_ASSIGN, token.TOKEN_MULTIPLY_ASSIGN, token.TOKEN_DIVIDE_ASSIGN,
		token.TOKEN_MODULO_ASSIGN, token.TOKEN_LSHIFT_ASSIGN, token.TOKEN_RSHIFT_ASSIGN,
		token.TOKEN_EQUAL, token.TOKEN_NOT_EQUAL, token.TOKEN_GREATER, token.TOKEN_LESS,
		token.TOKEN_GREATER_EQUAL, token.TOKEN_LESS_EQUAL,
		token.TOKEN_AND, token.TOKEN_OR, token.TOKEN_NOT, token.TOKEN_BITWISE_AND, token.TOKEN_BITWISE_OR, token.TOKEN_BITWISE_XOR,
		token.TOKEN_STRUCT, token.TOKEN_FUNC, token.TOKEN_STOP, token.TOKEN_ENUM, token.TOKEN_CONST, token.TOKEN_VAR,
		token.TOKEN_IMPORT, token.TOKEN_EXPORT,
		token.TOKEN_VAR_INT, token.TOKEN_VAR_FLOAT, token.TOKEN_VAR_STRING, token.TOKEN_VAR_BOOL, token.TOKEN_VAR_ANY,
		token.TOKEN_IF, token.TOKEN_ELSEIF, token.TOKEN_ELSE, token.TOKEN_FOR, token.TOKEN_WHILE, token.TOKEN_IN,
		token.TOKEN_BREAK, token.TOKEN_CONTINUE, token.TOKEN_SWITCH, token.TOKEN_CASE, token.TOKEN_DEFAULT,
		token.TOKEN_RETURN, token.TOKEN_END,
		token.TOKEN_TRY, token.TOKEN_CATCH, token.TOKEN_FINALLY, token.TOKEN_THROW, token.TOKEN_ASYNC, token.TOKEN_AWAIT,
	}
	// Extraits indépendants : un bug sur une ligne (ex. commentaire qui avale la suite) ne masque pas les autres.
	snippets := []string{
		"foo", "$foo", "$c[x]", "@", "\n",
		"int string bool float void any map", `1 "s" 1.5 true false null`,
		"[ ] ( ) { } , : ; .", "...",
		"+ - * / % << >> =", "+= -= *= /= %=", "<<=", ">>=",
		"== != > < >= <= && || ! & | ^",
		"$struct $func $stop $enum $const $var $import $export",
		"$int $float $string $bool $any",
		"$if $elseif $else $for $while in $break $continue $switch $case $default $return $end",
		"$try $catch $finally $throw $async $await",
	}
	seen := map[token.TokenType]bool{}
	for _, src := range snippets {
		for _, tok := range lexAll(t, src) {
			seen[tok.Type] = true
		}
	}
	for _, typ := range all {
		if !seen[typ] {
			t.Errorf("TokenType %q jamais produit par le lexer", typ)
		}
	}
}
