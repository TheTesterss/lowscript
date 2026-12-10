//go:build syntaxv2

// Tests de la syntaxe v2 (sans $) pour internal/language/lexer.
// Lancer : test_v2.bat lexer
package lexer_test

import (
	"testing"
	"time"

	"github.com/TheTesterss/bdfd/internal/language/lexer"
	"github.com/TheTesterss/bdfd/internal/language/token"
)

type expected struct {
	typ token.TokenType
	lit string
}

func lexAll(t *testing.T, input string) []token.Token {
	t.Helper()
	done := make(chan []token.Token, 1)
	go func() { done <- lexer.New(input).TokenizeAll() }()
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

type pos struct {
	lit       string
	line, col int
}

func assertPositions(t *testing.T, input string, want []pos) {
	t.Helper()
	toks := lexAll(t, input)
	if len(toks) != len(want) {
		t.Fatalf("%q : %d tokens, attendu %d : %v", input, len(toks), len(want), toks)
	}
	for i, w := range want {
		if toks[i].Literal != w.lit || toks[i].Line != w.line || toks[i].Column != w.col {
			t.Errorf("%q token[%d] = %v, attendu %q L%d:C%d", input, i, toks[i], w.lit, w.line, w.col)
		}
	}
}

// Raccourcis
var (
	lp     = expected{token.TOKEN_LPARENTHESE, "("}
	rp     = expected{token.TOKEN_RPARENTHESE, ")"}
	lb     = expected{token.TOKEN_LBRACKET, "["}
	rb     = expected{token.TOKEN_RBRACKET, "]"}
	semi   = expected{token.TOKEN_SEMICOLON, ";"}
	comma  = expected{token.TOKEN_COMMA, ","}
	assign = expected{token.TOKEN_ASSIGN, "="}
	nl     = expected{token.TOKEN_NEWLINE, "\\n"}
	dq     = `"`
)

func id(name string) expected  { return expected{token.TOKEN_IDENT, name} }
func num(lit string) expected  { return expected{token.TOKEN_INT_VAL, lit} }
func str(lit string) expected  { return expected{token.TOKEN_STRING_VAL, lit} }
func istart(q string) expected { return expected{token.TOKEN_INTERPOLATION_START, q} }
func iend(q string) expected   { return expected{token.TOKEN_INTERPOLATION_END, q} }

// ---------------------------------------------------------------- opérateurs (inchangés)

func TestOperatorsUnchanged(t *testing.T) {
	assertTokens(t, "+ - * / % << >> = += -= *= /= %= <<= >>=", []expected{
		{token.TOKEN_PLUS, "+"}, {token.TOKEN_MINUS, "-"}, {token.TOKEN_MULTIPLY, "*"},
		{token.TOKEN_DIVIDE, "/"}, {token.TOKEN_MODULO, "%"}, {token.TOKEN_LSHIFT, "<<"},
		{token.TOKEN_RSHIFT, ">>"}, assign, {token.TOKEN_PLUS_ASSIGN, "+="},
		{token.TOKEN_MINUS_ASSIGN, "-="}, {token.TOKEN_MULTIPLY_ASSIGN, "*="},
		{token.TOKEN_DIVIDE_ASSIGN, "/="}, {token.TOKEN_MODULO_ASSIGN, "%="},
		{token.TOKEN_LSHIFT_ASSIGN, "<<="}, {token.TOKEN_RSHIFT_ASSIGN, ">>="},
	})
	assertTokens(t, "== != < > <= >= && || ! & | ^", []expected{
		{token.TOKEN_EQUAL, "=="}, {token.TOKEN_NOT_EQUAL, "!="}, {token.TOKEN_LESS, "<"},
		{token.TOKEN_GREATER, ">"}, {token.TOKEN_LESS_EQUAL, "<="}, {token.TOKEN_GREATER_EQUAL, ">="},
		{token.TOKEN_AND, "&&"}, {token.TOKEN_OR, "||"}, {token.TOKEN_NOT, "!"},
		{token.TOKEN_BITWISE_AND, "&"}, {token.TOKEN_BITWISE_OR, "|"}, {token.TOKEN_BITWISE_XOR, "^"},
	})
	assertTokens(t, "and or not is", []expected{
		{token.TOKEN_AND, "and"}, {token.TOKEN_OR, "or"}, {token.TOKEN_NOT, "not"}, {token.TOKEN_EQUAL, "is"},
	})
}

func TestDelimiters(t *testing.T) {
	assertTokens(t, "[ ] ( ) { } , : ; . ...", []expected{
		lb, rb, lp, rp, {token.TOKEN_LBRACE, "{"}, {token.TOKEN_RBRACE, "}"},
		comma, {token.TOKEN_COLON, ":"}, semi, {token.TOKEN_POINT, "."}, {token.TOKEN_ELLIPSIS, "..."},
	})
}

func TestIsNot(t *testing.T) {
	assertTokens(t, "a is not b", []expected{id("a"), {token.TOKEN_NOT_EQUAL, "is not"}, id("b")})
	assertTokens(t, "is nothing", []expected{{token.TOKEN_EQUAL, "is"}, id("nothing")})
}

// ---------------------------------------------------------------- plus de $

func TestKeywordsAreBare(t *testing.T) {
	cases := map[string]token.TokenType{
		"if": token.TOKEN_IF, "elseif": token.TOKEN_ELSEIF, "else": token.TOKEN_ELSE, "end": token.TOKEN_END,
		"for": token.TOKEN_FOR, "while": token.TOKEN_WHILE, "break": token.TOKEN_BREAK,
		"continue": token.TOKEN_CONTINUE, "switch": token.TOKEN_SWITCH, "case": token.TOKEN_CASE,
		"default": token.TOKEN_DEFAULT, "return": token.TOKEN_RETURN, "func": token.TOKEN_FUNC,
		"const": token.TOKEN_CONST, "stop": token.TOKEN_STOP, "import": token.TOKEN_IMPORT,
		"export": token.TOKEN_EXPORT, "try": token.TOKEN_TRY, "catch": token.TOKEN_CATCH,
		"finally": token.TOKEN_FINALLY, "throw": token.TOKEN_THROW, "async": token.TOKEN_ASYNC,
		"await": token.TOKEN_AWAIT, "type": token.TOKEN_TYPE, "enum": token.TOKEN_ENUM,
		"struct": token.TOKEN_STRUCT, "list": token.TOKEN_LIST, "map": token.TOKEN_MAP,
		"int": token.TOKEN_INT, "float": token.TOKEN_FLOAT, "string": token.TOKEN_STRING,
		"bool": token.TOKEN_BOOL, "any": token.TOKEN_ANY, "void": token.TOKEN_VOID,
		"true": token.TOKEN_TRUE, "false": token.TOKEN_FALSE, "null": token.TOKEN_NULL,
		"in": token.TOKEN_IN,
	}
	for src, typ := range cases {
		assertTokens(t, src, []expected{{typ, src}})
	}
}

func TestRemovedKeywordsAreIdents(t *testing.T) {
	for _, w := range []string{"var", "Enum", "Struct"} {
		assertTokens(t, w, []expected{id(w)})
	}
}

func TestIdentifiers(t *testing.T) {
	assertTokens(t, "print my_var2 _x score", []expected{id("print"), id("my_var2"), id("_x"), id("score")})
}

// $ hors d'une chaîne n'existe plus : ILLEGAL, puis la suite est lue normalement.
func TestDollarOutsideStringIsIllegal(t *testing.T) {
	assertTokens(t, "$x", []expected{{token.TOKEN_ILLEGAL, "$"}, id("x")})
	assertTokens(t, "$if", []expected{{token.TOKEN_ILLEGAL, "$"}, {token.TOKEN_IF, "if"}})
	assertTokens(t, "$", []expected{{token.TOKEN_ILLEGAL, "$"}})
}

func TestNoDollarIdentTokenEverProduced(t *testing.T) {
	for _, src := range []string{"$a", "a", `"$a"`, "$c[x]", "$var[a = 1]"} {
		for _, tok := range lexAll(t, src) {
			if tok.Type == token.TokenType("$IDENT") {
				t.Errorf("%q : token $IDENT produit (%v), il doit être supprimé", src, tok)
			}
		}
	}
}

// ---------------------------------------------------------------- variables

func TestDeclarations(t *testing.T) {
	assertTokens(t, "a = 1", []expected{id("a"), assign, num("1")})
	assertTokens(t, "a int = 1", []expected{id("a"), {token.TOKEN_INT, "int"}, assign, num("1")})
	assertTokens(t, "a, b = 1, 2", []expected{id("a"), comma, id("b"), assign, num("1"), comma, num("2")})
	assertTokens(t, "x, y = 1, 2", []expected{id("x"), comma, id("y"), assign, num("1"), comma, num("2")})
}

func TestListDeclarations(t *testing.T) {
	assertTokens(t, "a = [1;2]", []expected{id("a"), assign, lb, num("1"), semi, num("2"), rb})
	assertTokens(t, "a list(int) = [1;2]", []expected{
		id("a"), {token.TOKEN_LIST, "list"}, lp, {token.TOKEN_INT, "int"}, rp,
		assign, lb, num("1"), semi, num("2"), rb,
	})
	assertTokens(t, "m map(string; int)", []expected{
		id("m"), {token.TOKEN_MAP, "map"}, lp, {token.TOKEN_STRING, "string"}, semi, {token.TOKEN_INT, "int"}, rp,
	})
}

// ---------------------------------------------------------------- () pour les appels, [] pour les listes

func TestCallsUseParentheses(t *testing.T) {
	assertTokens(t, "print(1; x)", []expected{id("print"), lp, num("1"), semi, id("x"), rp})
	assertTokens(t, "time()", []expected{id("time"), lp, rp})
	assertTokens(t, "sum(args...)", []expected{id("sum"), lp, id("args"), {token.TOKEN_ELLIPSIS, "..."}, rp})
}

func TestIndexSliceAndMapLookup(t *testing.T) {
	assertTokens(t, "l[0]", []expected{id("l"), lb, num("0"), rb})
	assertTokens(t, "l[1:3]", []expected{id("l"), lb, num("1"), {token.TOKEN_COLON, ":"}, num("3"), rb})
	assertTokens(t, `m["k"]`, []expected{id("m"), lb, str("k"), rb})
}

func TestStructInit(t *testing.T) {
	assertTokens(t, "p = Point(x = 1; y = 2)", []expected{
		id("p"), assign, id("Point"), lp, id("x"), assign, num("1"), semi, id("y"), assign, num("2"), rp,
	})
}

// ---------------------------------------------------------------- type(...)

func TestTypeDeclarations(t *testing.T) {
	typ := expected{token.TOKEN_TYPE, "type"}
	assertTokens(t, "type(UserID; int)", []expected{typ, lp, id("UserID"), semi, {token.TOKEN_INT, "int"}, rp})
	assertTokens(t, "type(UserRoles; enum(ADMIN; MODO; GUIDE; MEMBRE))", []expected{
		typ, lp, id("UserRoles"), semi, {token.TOKEN_ENUM, "enum"}, lp,
		id("ADMIN"), semi, id("MODO"), semi, id("GUIDE"), semi, id("MEMBRE"), rp, rp,
	})
	assertTokens(t, "type(Point; struct(x int; y int = 0))", []expected{
		typ, lp, id("Point"), semi, {token.TOKEN_STRUCT, "struct"}, lp,
		id("x"), {token.TOKEN_INT, "int"}, semi, id("y"), {token.TOKEN_INT, "int"}, assign, num("0"), rp, rp,
	})
}

func TestFuncDeclaration(t *testing.T) {
	assertTokens(t, "func(sum; ...args list(int)) int", []expected{
		{token.TOKEN_FUNC, "func"}, lp, id("sum"), semi, {token.TOKEN_ELLIPSIS, "..."}, id("args"),
		{token.TOKEN_LIST, "list"}, lp, {token.TOKEN_INT, "int"}, rp, rp, {token.TOKEN_INT, "int"},
	})
}

// ---------------------------------------------------------------- commentaires c(...)

func TestComments(t *testing.T) {
	comment := expected{token.TOKEN_COMMENT, "c"}
	assertTokens(t, "c( hello ) print", []expected{comment, id("print")})
	assertTokens(t, "c( a ( b ) c ) print", []expected{comment, id("print")})
	assertTokens(t, `c( \( ) print`, []expected{comment, id("print")})
	assertTokens(t, "c() print", []expected{comment, id("print")})
	assertTokens(t, "c( [ ] ) print", []expected{comment, id("print")}) // [ ] ne comptent plus
	// espaces / tabulations entre c et ( : toujours un commentaire
	assertTokens(t, "c (x) print", []expected{comment, id("print")})
	assertTokens(t, "c \t (x) print", []expected{comment, id("print")})
}

// c est réservé (comme if) : sans ( derrière, c'est ILLEGAL "c", et la suite est lue normalement.
func TestBareCIsIllegal(t *testing.T) {
	bad := expected{token.TOKEN_ILLEGAL, "c"}
	assertTokens(t, "c", []expected{bad})
	assertTokens(t, "c = 1", []expected{bad, assign, num("1")})
	assertTokens(t, "c\n(x)", []expected{bad, nl, lp, id("x"), rp}) // ( sur la ligne suivante
	assertTokens(t, "c[0]", []expected{bad, lb, num("0"), rb})      // ancienne syntaxe $c[...]
}

func TestNotAComment(t *testing.T) {
	assertTokens(t, "abc(x)", []expected{id("abc"), lp, id("x"), rp})
	assertTokens(t, "cc(x)", []expected{id("cc"), lp, id("x"), rp})
	assertTokens(t, "c1 = 1", []expected{id("c1"), assign, num("1")})
}

func TestCommentBackslashDoesNotHang(t *testing.T) {
	assertTokens(t, `c( a\b \) ) print`, []expected{{token.TOKEN_COMMENT, "c"}, id("print")})
	if toks := lexAll(t, `c(\) print`); toks[0].Type != token.TOKEN_ILLEGAL {
		t.Errorf("attendu ILLEGAL, obtenu %v", toks[0])
	}
}

func TestUnclosedComment(t *testing.T) {
	for _, src := range []string{"c( abc", "c(ab", "c( ( ) ", `c( \)`, `c(\`} {
		toks := lexAll(t, src)
		if toks[0].Type != token.TOKEN_ILLEGAL || toks[0].Literal != "unclosed comment" {
			t.Errorf("%q : attendu ILLEGAL \"unclosed comment\", obtenu %v", src, toks[0])
		}
	}
}

func TestCommentKeepsLineCount(t *testing.T) {
	toks := lexAll(t, "c( a\nb\nc )\nprint")
	if last := toks[len(toks)-2]; last.Literal != "print" || last.Line != 4 {
		t.Errorf("attendu print ligne 4, obtenu %v", last)
	}
}

func TestCommentPosition(t *testing.T) {
	assertPositions(t, "x c( hi ) y", []pos{{"x", 1, 1}, {"c", 1, 3}, {"y", 1, 11}, {"EOF", 1, 12}})
}

// ---------------------------------------------------------------- chaînes

func TestPlainStrings(t *testing.T) {
	assertTokens(t, `"hello" 'world' ""`, []expected{str("hello"), str("world"), str("")})
	assertTokens(t, `"a\"b" 'it\'s' "l'eau"`, []expected{str(`a"b`), str("it's"), str("l'eau")})
	assertTokens(t, `"a\nb\tc\\d\re\0f"`, []expected{str("a\nb\tc\\d\re\x00f")})
	assertTokens(t, `"\[ \] \( \q"`, []expected{str(`\[ \] \( \q`)}) // inconnus : gardés tels quels
}

// \$ laisse un $ littéral et ne déclenche pas d'interpolation.
func TestEscapedDollar(t *testing.T) {
	assertTokens(t, `"cost \$50"`, []expected{str("cost $50")})
	assertTokens(t, `"\$score"`, []expected{str("$score")})
	assertTokens(t, `'\$'`, []expected{str("$")})
}

func TestInterpolation(t *testing.T) {
	assertTokens(t, `"Hello $name!"`, []expected{istart(dq), str("Hello "), id("name"), str("!"), iend(dq)})
	assertTokens(t, `"$score"`, []expected{istart(dq), id("score"), iend(dq)})
	assertTokens(t, `"$a$b"`, []expected{istart(dq), id("a"), id("b"), iend(dq)})
	assertTokens(t, `"$a $b"`, []expected{istart(dq), id("a"), str(" "), id("b"), iend(dq)})
	assertTokens(t, `"$my_var2."`, []expected{istart(dq), id("my_var2"), str("."), iend(dq)})
	assertTokens(t, `'hi $x'`, []expected{istart("'"), str("hi "), id("x"), iend("'")})
}

// Seul un nom est capturé : $user.name => variable user puis le texte ".name"
func TestInterpolationOnlyCapturesAName(t *testing.T) {
	assertTokens(t, `"$user.name"`, []expected{istart(dq), id("user"), str(".name"), iend(dq)})
	assertTokens(t, `"$l[0]"`, []expected{istart(dq), id("l"), str("[0]"), iend(dq)})
}

func TestInterpolationWithEscapes(t *testing.T) {
	assertTokens(t, `"\$a $b"`, []expected{istart(dq), str("$a "), id("b"), iend(dq)})
	assertTokens(t, `"a\tb $x\n"`, []expected{istart(dq), str("a\tb "), id("x"), str("\n"), iend(dq)})
}

func TestStringsAroundInterpolation(t *testing.T) {
	assertTokens(t, `print("Score: $score"; 1)`, []expected{
		id("print"), lp, istart(dq), str("Score: "), id("score"), iend(dq), semi, num("1"), rp,
	})
}

// ${expr} : n'importe quelle expression (appel, calcul, champ...). Le lexer émet
// INTERPOLATION_LBRACE "${", les tokens normaux de l'expression, puis RBRACE "}".
func TestExpressionInterpolation(t *testing.T) {
	ilb := expected{token.TOKEN_INTERPOLATION_LBRACE, "${"}
	rbr := expected{token.TOKEN_RBRACE, "}"}
	assertTokens(t, `"Total: ${price * qty}"`, []expected{
		istart(dq), str("Total: "), ilb, id("price"), {token.TOKEN_MULTIPLY, "*"}, id("qty"), rbr, iend(dq)})
	assertTokens(t, `"${getName()}"`, []expected{istart(dq), ilb, id("getName"), lp, rp, rbr, iend(dq)})
	assertTokens(t, `"${score}"`, []expected{istart(dq), ilb, id("score"), rbr, iend(dq)})
	assertTokens(t, `"Hi ${user.name}!"`, []expected{
		istart(dq), str("Hi "), ilb, id("user"), {token.TOKEN_POINT, "."}, id("name"), rbr, str("!"), iend(dq)})
	assertTokens(t, `"$a${b}"`, []expected{istart(dq), id("a"), ilb, id("b"), rbr, iend(dq)})
	assertTokens(t, `'${x}'`, []expected{istart("'"), ilb, id("x"), rbr, iend("'")})
}

// Dans ${...}, les { } s'équilibrent et les chaînes sont lues comme des chaînes (même avec " dedans).
func TestExpressionInterpolationNesting(t *testing.T) {
	ilb := expected{token.TOKEN_INTERPOLATION_LBRACE, "${"}
	rbr := expected{token.TOKEN_RBRACE, "}"}
	assertTokens(t, `"${f("x")}"`, []expected{istart(dq), ilb, id("f"), lp, str("x"), rp, rbr, iend(dq)})
	assertTokens(t, `"${f("}")}"`, []expected{istart(dq), ilb, id("f"), lp, str("}"), rp, rbr, iend(dq)})
	assertTokens(t, `"${ {"a": 1}["a"] }"`, []expected{
		istart(dq), ilb, {token.TOKEN_LBRACE, "{"}, str("a"), {token.TOKEN_COLON, ":"}, num("1"), rbr,
		lb, str("a"), rb, rbr, iend(dq)})
	// interpolation dans une chaîne dans une interpolation
	assertTokens(t, `"${f("$x")}"`, []expected{
		istart(dq), ilb, id("f"), lp, istart(dq), id("x"), iend(dq), rp, rbr, iend(dq)})
}

func TestEscapedExpressionInterpolation(t *testing.T) {
	assertTokens(t, `"\${x}"`, []expected{str("${x}")})
}

// $ non suivi d'un nom ni de { dans une chaîne, ou ${} vide : toute la chaîne devient ILLEGAL, la suite est lue.
func TestInvalidInterpolation(t *testing.T) {
	for _, src := range []string{`"$50"`, `"a $"`, `"$ x"`, `"${}"`, `"${  }"`} {
		assertTokens(t, src+" y", []expected{{token.TOKEN_ILLEGAL, "invalid interpolation"}, id("y")})
	}
}

func TestUnclosedString(t *testing.T) {
	for _, src := range []string{`"abc`, `'abc`, `"abc\`, `"a $x`, `"$x`, `"${a`, `"${a"`, `"${f("x)}"`} {
		toks := lexAll(t, src)
		if len(toks) != 2 || toks[0].Type != token.TOKEN_ILLEGAL || toks[0].Literal != "unclosed string" {
			t.Errorf("%q : attendu [ILLEGAL \"unclosed string\", EOF], obtenu %v", src, toks)
		}
	}
}

func TestInterpolationPositions(t *testing.T) {
	// "ab $x"  =>  " C1, ab  C2, $x C5 (position du $), " C7
	assertPositions(t, `"ab $x"`, []pos{{dq, 1, 1}, {"ab ", 1, 2}, {"x", 1, 5}, {dq, 1, 7}, {"EOF", 1, 8}})
	toks := lexAll(t, "\"a\n$x\" y")
	if toks[2].Literal != "x" || toks[2].Line != 2 || toks[2].Column != 1 {
		t.Errorf("attendu x L2:C1, obtenu %v", toks[2])
	}
	if toks[4].Literal != "y" || toks[4].Line != 2 {
		t.Errorf("attendu y ligne 2, obtenu %v", toks[4])
	}
	// "x ${a + b}" : ${ C4 (position du $), a C6, + C8, b C10, } C11, " C12
	assertPositions(t, `"x ${a + b}"`, []pos{
		{dq, 1, 1}, {"x ", 1, 2}, {"${", 1, 4}, {"a", 1, 6}, {"+", 1, 8}, {"b", 1, 10},
		{"}", 1, 11}, {dq, 1, 12}, {"EOF", 1, 13}})
}

// ---------------------------------------------------------------- nombres, lignes, positions (inchangés)

func TestNumbers(t *testing.T) {
	assertTokens(t, "0 42 3.14 0x1F 0b101 0o17", []expected{
		num("0"), num("42"), {token.TOKEN_FLOAT_VAL, "3.14"}, num("0x1F"), num("0b101"), num("0o17"),
	})
	for src, lit := range map[string]string{"0x": "invalid number 0x", "0b102": "invalid number 0b102", "123abc": "invalid number 123abc"} {
		assertTokens(t, src, []expected{{token.TOKEN_ILLEGAL, lit}})
	}
}

func TestNewlines(t *testing.T) {
	assertTokens(t, "a\r\n\r\n\nb", []expected{id("a"), nl, id("b")})
	assertTokens(t, "a\n   \n\t\nb", []expected{id("a"), nl, id("b")})
}

func TestNulByte(t *testing.T) {
	assertTokens(t, "a\x00b", []expected{id("a"), {token.TOKEN_ILLEGAL, `\x00`}, id("b")})
	assertTokens(t, "c( \x00 ) b", []expected{{token.TOKEN_COMMENT, "c"}, id("b")})
}

func TestPositions(t *testing.T) {
	assertPositions(t, "x = 1\n  print(x)", []pos{
		{"x", 1, 1}, {"=", 1, 3}, {"1", 1, 5}, {"\\n", 1, 6},
		{"print", 2, 3}, {"(", 2, 8}, {"x", 2, 9}, {")", 2, 10}, {"EOF", 2, 11},
	})
}

func TestIllegal(t *testing.T) {
	assertTokens(t, "@ # ~", []expected{{token.TOKEN_ILLEGAL, "@"}, {token.TOKEN_ILLEGAL, "#"}, {token.TOKEN_ILLEGAL, "~"}})
}

func TestEOFIsSticky(t *testing.T) {
	l := lexer.New("")
	for i := range 3 {
		if tok := l.NextToken(); tok.Type != token.TOKEN_EOF {
			t.Fatalf("appel %d : attendu EOF, obtenu %v", i, tok)
		}
	}
}

// ---------------------------------------------------------------- programme complet

func TestSmallProgram(t *testing.T) {
	src := "score int = 10\n" +
		"if(score >= 5 and not false)\n" +
		"\tscore += 1\n" +
		"\tprint(\"Score: $score\")\n" +
		"end"
	assertTokens(t, src, []expected{
		id("score"), {token.TOKEN_INT, "int"}, assign, num("10"), nl,
		{token.TOKEN_IF, "if"}, lp, id("score"), {token.TOKEN_GREATER_EQUAL, ">="}, num("5"),
		{token.TOKEN_AND, "and"}, {token.TOKEN_NOT, "not"}, {token.TOKEN_FALSE, "false"}, rp, nl,
		id("score"), {token.TOKEN_PLUS_ASSIGN, "+="}, num("1"), nl,
		id("print"), lp, istart(dq), str("Score: "), id("score"), iend(dq), rp, nl,
		{token.TOKEN_END, "end"},
	})
}

func TestEveryTokenTypeIsProduced(t *testing.T) {
	all := []token.TokenType{
		token.TOKEN_IDENT, token.TOKEN_EOF, token.TOKEN_ILLEGAL, token.TOKEN_NEWLINE, token.TOKEN_COMMENT,
		token.TOKEN_INT, token.TOKEN_STRING, token.TOKEN_BOOL, token.TOKEN_FLOAT, token.TOKEN_VOID,
		token.TOKEN_ANY, token.TOKEN_MAP, token.TOKEN_LIST,
		token.TOKEN_INT_VAL, token.TOKEN_STRING_VAL, token.TOKEN_FLOAT_VAL, token.TOKEN_TRUE, token.TOKEN_FALSE, token.TOKEN_NULL,
		token.TOKEN_INTERPOLATION_START, token.TOKEN_INTERPOLATION_END, token.TOKEN_INTERPOLATION_LBRACE,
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
		token.TOKEN_TYPE, token.TOKEN_STRUCT, token.TOKEN_ENUM, token.TOKEN_FUNC, token.TOKEN_STOP, token.TOKEN_CONST,
		token.TOKEN_IMPORT, token.TOKEN_EXPORT,
		token.TOKEN_IF, token.TOKEN_ELSEIF, token.TOKEN_ELSE, token.TOKEN_FOR, token.TOKEN_WHILE, token.TOKEN_IN,
		token.TOKEN_BREAK, token.TOKEN_CONTINUE, token.TOKEN_SWITCH, token.TOKEN_CASE, token.TOKEN_DEFAULT,
		token.TOKEN_RETURN, token.TOKEN_END,
		token.TOKEN_TRY, token.TOKEN_CATCH, token.TOKEN_FINALLY, token.TOKEN_THROW, token.TOKEN_ASYNC, token.TOKEN_AWAIT,
	}
	snippets := []string{
		"foo", "c(x)", "@", "\n",
		"int string bool float void any map list", `1 "s" 1.5 true false null`, `"$x"`, `"${x}"`,
		"[ ] ( ) { } , : ; .", "...",
		"+ - * / % << >> =", "+= -= *= /= %=", "<<=", ">>=",
		"== != > < >= <= && || ! & | ^",
		"type struct enum func stop const import export",
		"if elseif else for while in break continue switch case default return end",
		"try catch finally throw async await",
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
