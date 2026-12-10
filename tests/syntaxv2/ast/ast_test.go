//go:build syntaxv2

// Tests de la syntaxe v2 (sans $) pour internal/language/ast.
// Lancer : test_v2.bat ast
package ast_test

import (
	"reflect"
	"strings"
	"testing"

	. "github.com/TheTesterss/bdfd/internal/language/ast"
	"github.com/TheTesterss/bdfd/internal/language/token"
)

var (
	nodeIface    = reflect.TypeFor[Node]()
	stmtIface    = reflect.TypeFor[Statement]()
	exprIface    = reflect.TypeFor[Expression]()
	typeDefIface = reflect.TypeFor[TypeDefinition]()
)

var statementNodes = []any{
	&BlockStatement{}, &AssignStatement{}, &ConstStatement{}, &TypeStatement{}, &FuncStatement{},
	&ReturnStatement{}, &IfStatement{}, &TryStatement{}, &ThrowStatement{}, &SwitchStatement{},
	&ForStatement{}, &WhileStatement{}, &ContinueStatement{}, &BreakStatement{}, &StopStatement{},
	&ImportStatement{}, &ExportStatement{}, &AsyncStatement{}, &ExpressionStatement{},
}

var expressionNodes = []any{
	&PrefixExpression{}, &InfixExpression{}, &AssignExpression{}, &CallExpression{}, &NamedArgument{},
	&IndexExpression{}, &SliceExpression{}, &DotExpression{}, &SpreadExpression{}, &AwaitExpression{},
	&Identifier{},
	&IntegerLiteral{}, &FloatLiteral{}, &StringLiteral{}, &InterpolatedString{}, &BooleanLiteral{}, &NullLiteral{},
	&ListLiteral{}, &MapLiteral{},
}

var typeDefinitionNodes = []any{&TypeAlias{}, &EnumType{}, &StructType{}}

var subNodes = []any{
	&Program{}, &DeclTarget{}, &EnumMember{}, &StructField{}, &ElseifBlock{}, &CaseBlock{},
	&FuncParameter{}, &MapPair{}, &TypeAlias{}, &EnumType{}, &StructType{},
}

func allNodeTypes() []any {
	all := append([]any{}, statementNodes...)
	all = append(all, expressionNodes...)
	return append(all, subNodes...)
}

func typeName(v any) string { return reflect.TypeOf(v).Elem().Name() }

// ---------------------------------------------------------------- structure

func TestStatementsImplementStatement(t *testing.T) {
	for _, n := range statementNodes {
		if !reflect.TypeOf(n).Implements(stmtIface) {
			t.Errorf("*%s n'implémente pas ast.Statement", typeName(n))
		}
	}
}

func TestExpressionsImplementExpression(t *testing.T) {
	for _, n := range expressionNodes {
		if !reflect.TypeOf(n).Implements(exprIface) {
			t.Errorf("*%s n'implémente pas ast.Expression", typeName(n))
		}
	}
}

func TestTypeDefinitionsImplementTypeDefinition(t *testing.T) {
	for _, n := range typeDefinitionNodes {
		if !reflect.TypeOf(n).Implements(typeDefIface) {
			t.Errorf("*%s n'implémente pas ast.TypeDefinition", typeName(n))
		}
	}
}

func TestSubNodesImplementNodeOnly(t *testing.T) {
	for _, n := range subNodes {
		rt := reflect.TypeOf(n)
		if !rt.Implements(nodeIface) {
			t.Errorf("*%s n'implémente pas ast.Node", typeName(n))
		}
		if rt.Implements(stmtIface) || rt.Implements(exprIface) {
			t.Errorf("*%s ne devrait être ni Statement ni Expression", typeName(n))
		}
	}
}

func TestNoNodeIsBothStatementAndExpression(t *testing.T) {
	for _, n := range allNodeTypes() {
		rt := reflect.TypeOf(n)
		if rt.Implements(stmtIface) && rt.Implements(exprIface) {
			t.Errorf("*%s est à la fois Statement et Expression", typeName(n))
		}
	}
}

func TestAllFieldsAreExported(t *testing.T) {
	for _, n := range allNodeTypes() {
		rt := reflect.TypeOf(n).Elem()
		for f := range rt.Fields() {
			if !f.IsExported() {
				t.Errorf("%s.%s n'est pas exporté", rt.Name(), f.Name)
			}
		}
	}
}

func hasFieldOfType(v any, want reflect.Type) bool {
	for f := range reflect.TypeOf(v).Elem().Fields() {
		if f.Type == want {
			return true
		}
	}
	return false
}

func TestBlockNodesHaveABody(t *testing.T) {
	block := reflect.TypeFor[*BlockStatement]()
	for _, n := range []any{
		&FuncStatement{}, &IfStatement{}, &ElseifBlock{}, &TryStatement{},
		&CaseBlock{}, &ForStatement{}, &WhileStatement{}, &AsyncStatement{},
	} {
		if !hasFieldOfType(n, block) {
			t.Errorf("%s n'a pas de champ *BlockStatement (corps)", typeName(n))
		}
	}
}

func TestNodesKeepTheirToken(t *testing.T) {
	tokType := reflect.TypeFor[token.Token]()
	nodes := append(append([]any{}, statementNodes...), expressionNodes...)
	nodes = append(nodes, typeDefinitionNodes...)
	for _, n := range nodes {
		if !hasFieldOfType(n, tokType) {
			t.Errorf("%s n'a pas de champ Token", typeName(n))
		}
	}
}

func TestAssignStatementShape(t *testing.T) {
	rt := reflect.TypeFor[AssignStatement]()
	for name, want := range map[string]reflect.Type{
		"Targets": reflect.TypeFor[[]*DeclTarget](),
		"Values":  reflect.TypeFor[[]Expression](),
	} {
		if f, ok := rt.FieldByName(name); !ok || f.Type != want {
			t.Errorf("AssignStatement.%s doit être %s", name, want)
		}
	}
}

func TestTypeStatementShape(t *testing.T) {
	f, ok := reflect.TypeFor[TypeStatement]().FieldByName("Definition")
	if !ok || f.Type != typeDefIface {
		t.Errorf("TypeStatement.Definition doit être ast.TypeDefinition")
	}
}

func TestMapLiteralIsOrdered(t *testing.T) {
	f, _ := reflect.TypeFor[MapLiteral]().FieldByName("Pairs")
	if f.Type.Kind() == reflect.Map {
		t.Errorf("MapLiteral.Pairs ne doit pas être une map Go")
	}
}

// ---------------------------------------------------------------- helpers

func tk(typ token.TokenType, lit string, line, col int) token.Token {
	return token.Token{Type: typ, Literal: lit, Line: line, Column: col}
}
func ident(name string) *Identifier {
	return &Identifier{Token: tk(token.TOKEN_IDENT, name, 1, 1), Value: name}
}
func integer(v int64, lit string) *IntegerLiteral {
	return &IntegerLiteral{Token: tk(token.TOKEN_INT_VAL, lit, 1, 1), Value: v}
}
func strLit(v string) *StringLiteral { return &StringLiteral{Value: v} }
func call(name string, args ...Expression) *CallExpression {
	return &CallExpression{Token: tk(token.TOKEN_IDENT, name, 1, 1), Function: ident(name), Arguments: args}
}
func named(name string, v Expression) *NamedArgument {
	return &NamedArgument{Name: ident(name), Value: v}
}
func exprStmt(e Expression) *ExpressionStatement {
	return &ExpressionStatement{Token: tk(token.TOKEN_IDENT, e.TokenLiteral(), 1, 1), Expression: e}
}
func block(stmts ...Statement) *BlockStatement { return &BlockStatement{Statements: stmts} }
func target(name, typ string) *DeclTarget      { return &DeclTarget{Name: ident(name), Type: typ} }
func assignStmt(targets []*DeclTarget, values ...Expression) *AssignStatement {
	return &AssignStatement{Targets: targets, Values: values}
}
func list(elems ...Expression) *ListLiteral { return &ListLiteral{Elements: elems} }

// ---------------------------------------------------------------- String() : expressions

func TestExpressionStrings(t *testing.T) {
	tests := []struct {
		node Node
		want string
	}{
		{ident("x"), "x"},
		{integer(31, "0x1F"), "0x1F"},
		{&FloatLiteral{Token: tk(token.TOKEN_FLOAT_VAL, "3.14", 1, 1), Value: 3.14}, "3.14"},
		{strLit("a\"b\n"), `"a\"b\n"`},
		{&BooleanLiteral{Value: true}, "true"},
		{&NullLiteral{}, "null"},
		{list(integer(1, "1"), integer(2, "2")), "[1; 2]"},
		{list(), "[]"},
		{&MapLiteral{Pairs: []*MapPair{
			{Key: strLit("b"), Value: integer(2, "2")},
			{Key: strLit("a"), Value: integer(1, "1")},
		}}, `{"b": 2; "a": 1}`},
		{&PrefixExpression{Operator: "!", Right: ident("ok")}, "(!ok)"},
		{&PrefixExpression{Operator: "not", Right: ident("ok")}, "(not ok)"},
		{&PrefixExpression{Operator: "-", Right: integer(1, "1")}, "(-1)"},
		{&InfixExpression{Left: integer(1, "1"), Operator: "+", Right: &InfixExpression{
			Left: integer(2, "2"), Operator: "*", Right: integer(3, "3")}}, "(1 + (2 * 3))"},
		{&InfixExpression{Left: ident("a"), Operator: "is not", Right: &NullLiteral{}}, "(a is not null)"},
		{&InfixExpression{Operator: "+"}, "( + )"},
		{&AssignExpression{Target: ident("a"), Operator: "+=", Value: integer(1, "1")}, "a += 1"},
		{&AssignExpression{Target: &IndexExpression{Left: ident("l"), Index: integer(0, "0")},
			Operator: "=", Value: integer(5, "5")}, "l[0] = 5"},
		{&AssignExpression{Target: &DotExpression{Left: ident("p"), Property: ident("x")},
			Operator: "=", Value: integer(1, "1")}, "p.x = 1"},
		// appels : () et ; entre les arguments
		{call("print", integer(1, "1"), ident("x")), "print(1; x)"},
		{call("time"), "time()"},
		{call("sum", &SpreadExpression{Value: ident("args")}), "sum(args...)"},
		// initialisation de structure, façon Python
		{call("Point", integer(1, "1"), integer(2, "2")), "Point(1; 2)"},
		{call("Point", named("x", integer(1, "1")), named("y", integer(2, "2"))), "Point(x = 1; y = 2)"},
		{named("x", integer(1, "1")), "x = 1"},
		// [] : index, recherche dans une map, slicing
		{&IndexExpression{Left: call("generateList", integer(10, "10")), Index: integer(0, "0")}, "generateList(10)[0]"},
		{&IndexExpression{Left: ident("m"), Index: strLit("k")}, `m["k"]`},
		{&SliceExpression{Left: ident("l"), Start: integer(1, "1"), End: integer(3, "3")}, "l[1:3]"},
		{&SliceExpression{Left: ident("l"), End: integer(2, "2")}, "l[:2]"},
		{&SliceExpression{Left: ident("l"), Start: integer(1, "1")}, "l[1:]"},
		{&SliceExpression{Left: ident("l")}, "l[:]"},
		{&DotExpression{Left: ident("list"), Property: ident("length")}, "list.length"},
		{&AwaitExpression{Value: ident("b")}, "await(b)"},
	}
	for _, tt := range tests {
		if got := tt.node.String(); got != tt.want {
			t.Errorf("%T.String() = %q, attendu %q", tt.node, got, tt.want)
		}
	}
}

// ---------------------------------------------------------------- String() : chaînes

func TestStringLiteralEscapesDollar(t *testing.T) {
	// la valeur "cost $50" vient de "cost \$50" : String() doit redonner une source valide
	if got, want := strLit("cost $50").String(), `"cost \$50"`; got != want {
		t.Errorf("StringLiteral.String() = %s, attendu %s", got, want)
	}
}

func TestInterpolatedStringStrings(t *testing.T) {
	tests := []struct {
		parts []Expression
		want  string
	}{
		{[]Expression{strLit("Hello "), ident("name"), strLit("!")}, `"Hello $name!"`},
		{[]Expression{ident("score")}, `"$score"`},
		{[]Expression{ident("a"), ident("b")}, `"$a$b"`},
		{[]Expression{strLit("$"), ident("x")}, `"\$$x"`},
		{[]Expression{strLit("a\"b\n"), ident("x")}, `"a\"b\n$x"`},
		// ${...} pour tout ce qui n'est pas un simple nom
		{[]Expression{strLit("Total: "), &InfixExpression{Left: ident("price"), Operator: "*", Right: ident("qty")}},
			`"Total: ${(price * qty)}"`},
		{[]Expression{call("getName")}, `"${getName()}"`},
		{[]Expression{&DotExpression{Left: ident("user"), Property: ident("name")}}, `"${user.name}"`},
		// un nom suivi d'une lettre, d'un chiffre ou de _ : ${a}, sinon "$abc" se relirait comme la variable abc
		{[]Expression{ident("a"), strLit("bc")}, `"${a}bc"`},
		{[]Expression{ident("a"), strLit("_x")}, `"${a}_x"`},
		{[]Expression{ident("a"), strLit("1")}, `"${a}1"`},
		{[]Expression{ident("a"), strLit(" bc")}, `"$a bc"`},
	}
	for _, tt := range tests {
		n := &InterpolatedString{Parts: tt.parts}
		if got := n.String(); got != tt.want {
			t.Errorf("InterpolatedString.String() = %s, attendu %s", got, tt.want)
		}
	}
}

// ---------------------------------------------------------------- String() : statements

func TestStatementStrings(t *testing.T) {
	tests := []struct {
		node Node
		want string
	}{
		// a = 1 / a int = 1 déclarent et assignent
		{assignStmt([]*DeclTarget{target("x", "")}, integer(1, "1")), "x = 1"},
		{assignStmt([]*DeclTarget{target("x", "int")}, integer(1, "1")), "x int = 1"},
		{assignStmt([]*DeclTarget{target("x", "int")}), "x int"},
		{assignStmt([]*DeclTarget{target("a", "")}, list(integer(1, "1"), integer(2, "2"))), "a = [1; 2]"},
		{assignStmt([]*DeclTarget{target("a", "list(int)")}, list(integer(1, "1"), integer(2, "2"))), "a list(int) = [1; 2]"},
		{assignStmt([]*DeclTarget{target("m", "map(string; int)")},
			&MapLiteral{Pairs: []*MapPair{{Key: strLit("a"), Value: integer(1, "1")}}}), `m map(string; int) = {"a": 1}`},
		// plus de var(...) : a, b = 1, 2
		{assignStmt([]*DeclTarget{target("a", ""), target("b", "")}, integer(1, "1"), integer(2, "2")), "a, b = 1, 2"},
		{assignStmt([]*DeclTarget{target("a", ""), target("b", "")}, call("get", ident("a"), ident("b"))), "a, b = get(a; b)"},
		{assignStmt([]*DeclTarget{target("p", "")}, call("Point", named("x", integer(1, "1")))), "p = Point(x = 1)"},
		{&ConstStatement{Targets: []*DeclTarget{target("x", "")}, Values: []Expression{integer(1, "1")}}, "const x = 1"},
		{&ConstStatement{Targets: []*DeclTarget{target("x", ""), target("y", "int")},
			Values: []Expression{integer(1, "1"), integer(2, "2")}}, "const x, y int = 1, 2"},
		// type(...)
		{&TypeStatement{Name: ident("UserID"), Definition: &TypeAlias{Type: "int"}}, "type(UserID; int)"},
		{&TypeStatement{Name: ident("IDs"), Definition: &TypeAlias{Type: "list(UserID)"}}, "type(IDs; list(UserID))"},
		{&TypeStatement{Name: ident("UserRoles"), Definition: &EnumType{Members: []*EnumMember{
			{Name: ident("ADMIN")}, {Name: ident("MODO")}, {Name: ident("GUIDE")}, {Name: ident("MEMBRE")}}}},
			"type(UserRoles; enum(ADMIN; MODO; GUIDE; MEMBRE))"},
		{&TypeStatement{Name: ident("Color"), Definition: &EnumType{Members: []*EnumMember{
			{Name: ident("Red")}, {Name: ident("Green"), Value: integer(5, "5")}}}}, "type(Color; enum(Red; Green = 5))"},
		{&TypeStatement{Name: ident("E"), Definition: &EnumType{}}, "type(E; enum())"},
		{&TypeStatement{Name: ident("Point"), Definition: &StructType{Fields: []*StructField{
			{Name: ident("x"), Type: "int"}, {Name: ident("y"), Type: "int", Default: integer(0, "0")}}}},
			"type(Point; struct(x int; y int = 0))"},
		// mots-clés sans $
		{&ReturnStatement{Values: []Expression{ident("a"), ident("b")}}, "return(a; b)"},
		{&ReturnStatement{}, "return"},
		{&ThrowStatement{Error: strLit("boom")}, `throw("boom")`},
		{&BreakStatement{}, "break"},
		{&ContinueStatement{}, "continue"},
		{&StopStatement{}, "stop"},
		{&ImportStatement{Path: "math", Alias: ident("m")}, `import("math"; m)`},
		{&ImportStatement{Path: "math"}, `import("math")`},
		{&ExportStatement{Statement: assignStmt([]*DeclTarget{target("x", "")}, integer(1, "1"))}, "export x = 1"},
		{exprStmt(call("print", integer(1, "1"))), "print(1)"},
	}
	for _, tt := range tests {
		if got := tt.node.String(); got != tt.want {
			t.Errorf("%T.String() = %q, attendu %q", tt.node, got, tt.want)
		}
	}
}

func TestBlockStatementStrings(t *testing.T) {
	printX := exprStmt(call("print", ident("x")))
	tests := []struct {
		node Node
		want string
	}{
		{&FuncStatement{
			Name: ident("add"),
			Parameters: []*FuncParameter{
				{Name: ident("a"), Type: "int"},
				{Name: ident("b"), Type: "int", Default: integer(1, "1")},
				{Name: ident("rest"), Type: "list(any)", Variadic: true},
			},
			ReturnTypes: []string{"int", "string"},
			Body: block(&ReturnStatement{Values: []Expression{
				&InfixExpression{Left: ident("a"), Operator: "+", Right: ident("b")},
				strLit("ok"),
			}}),
		}, "func(add; a int; b int = 1; ...rest list(any)) int, string\n\treturn((a + b); \"ok\")\nend"},
		{&FuncStatement{Name: ident("main"), Body: block()}, "func(main)\nend"},
		{&IfStatement{
			Condition:    &InfixExpression{Left: ident("x"), Operator: ">", Right: integer(1, "1")},
			IfBlock:      block(printX),
			ElseifBlocks: []*ElseifBlock{{Condition: &BooleanLiteral{Value: true}, Block: block(&BreakStatement{})}},
			ElseBlock:    block(&StopStatement{}),
		}, "if((x > 1))\n\tprint(x)\nelseif(true)\n\tbreak\nelse\n\tstop\nend"},
		{&TryStatement{
			TryBlock:     block(printX),
			CatchVar:     ident("err"),
			CatchBlock:   block(exprStmt(call("print", ident("err")))),
			FinallyBlock: block(&StopStatement{}),
		}, "try\n\tprint(x)\ncatch(err)\n\tprint(err)\nfinally\n\tstop\nend"},
		{&SwitchStatement{
			Value:   ident("x"),
			Cases:   []*CaseBlock{{Values: []Expression{integer(1, "1"), integer(2, "2")}, Body: block(printX)}},
			Default: block(&BreakStatement{}),
		}, "switch(x)\ncase(1; 2)\n\tprint(x)\ndefault\n\tbreak\nend"},
		{&ForStatement{
			Iterators: []*Identifier{ident("i"), ident("v")},
			Iterable:  ident("list"),
			Body:      block(printX),
		}, "for(i, v in list)\n\tprint(x)\nend"},
		{&WhileStatement{Condition: &BooleanLiteral{Value: true}, Block: block(&BreakStatement{})},
			"while(true)\n\tbreak\nend"},
		{&AsyncStatement{Name: ident("b"), Body: block(exprStmt(&AwaitExpression{Value: ident("a")}))},
			"async(b)\n\tawait(a)\nend"},
		{&WhileStatement{Condition: &BooleanLiteral{Value: true}, Block: block(
			&IfStatement{Condition: ident("ok"), IfBlock: block(&BreakStatement{})})},
			"while(true)\n\tif(ok)\n\t\tbreak\n\tend\nend"},
	}
	for _, tt := range tests {
		if got := tt.node.String(); got != tt.want {
			t.Errorf("%T.String() =\n%s\nattendu\n%s", tt.node, got, tt.want)
		}
	}
}

func TestProgramString(t *testing.T) {
	prog := &Program{Statements: []Statement{
		assignStmt([]*DeclTarget{target("x", "")}, integer(1, "1")),
		exprStmt(call("print", ident("x"))),
	}}
	if got, want := prog.String(), "x = 1\nprint(x)"; got != want {
		t.Errorf("Program.String() = %q, attendu %q", got, want)
	}
}

// ---------------------------------------------------------------- TokenLiteral() / Pos()

func TestTokenLiteralAndPos(t *testing.T) {
	a := &AssignStatement{Token: tk(token.TOKEN_IDENT, "x", 3, 5)}
	if l, c := a.Pos(); l != 3 || c != 5 || a.TokenLiteral() != "x" {
		t.Errorf("AssignStatement : %d:%d %q, attendu 3:5 \"x\"", l, c, a.TokenLiteral())
	}
	ty := &TypeStatement{Token: tk(token.TOKEN_TYPE, "type", 2, 1)}
	if l, c := ty.Pos(); l != 2 || c != 1 || ty.TokenLiteral() != "type" {
		t.Errorf("TypeStatement : %d:%d %q", l, c, ty.TokenLiteral())
	}
	name := &Identifier{Token: tk(token.TOKEN_IDENT, "a", 7, 9), Value: "a"}
	for _, n := range []Node{&FuncParameter{Name: name}, &StructField{Name: name}, &DeclTarget{Name: name},
		&MapPair{Key: name, Value: integer(1, "1")}} {
		if l, c := n.Pos(); l != 7 || c != 9 || n.TokenLiteral() != "a" {
			t.Errorf("%T : Pos %d:%d literal %q, attendu 7:9 \"a\"", n, l, c, n.TokenLiteral())
		}
	}
}

// ---------------------------------------------------------------- Walk()

func collect(n Node) string {
	var out []string
	Walk(n, func(n Node) bool {
		out = append(out, strings.TrimPrefix(reflect.TypeOf(n).String(), "*ast."))
		return true
	})
	return strings.Join(out, " ")
}

func TestWalkOrder(t *testing.T) {
	// x = 1 + y
	// if(x) print(x) end
	prog := &Program{Statements: []Statement{
		assignStmt([]*DeclTarget{target("x", "")}, &InfixExpression{Left: integer(1, "1"), Operator: "+", Right: ident("y")}),
		&IfStatement{Condition: ident("x"), IfBlock: block(exprStmt(call("print", ident("x"))))},
	}}
	want := "Program AssignStatement DeclTarget Identifier InfixExpression IntegerLiteral Identifier " +
		"IfStatement Identifier BlockStatement ExpressionStatement CallExpression Identifier Identifier"
	if got := collect(prog); got != want {
		t.Errorf("ordre de parcours :\n%s\nattendu\n%s", got, want)
	}
}

func TestWalkNewNodes(t *testing.T) {
	tests := []struct {
		node Node
		want string
	}{
		{&TypeStatement{Name: ident("C"), Definition: &EnumType{Members: []*EnumMember{
			{Name: ident("A")}, {Name: ident("B"), Value: integer(1, "1")}}}},
			"TypeStatement Identifier EnumType EnumMember Identifier EnumMember Identifier IntegerLiteral"},
		{&TypeStatement{Name: ident("P"), Definition: &StructType{Fields: []*StructField{{Name: ident("x"), Type: "int"}}}},
			"TypeStatement Identifier StructType StructField Identifier"},
		{&TypeStatement{Name: ident("ID"), Definition: &TypeAlias{Type: "int"}}, "TypeStatement Identifier TypeAlias"},
		{&SliceExpression{Left: ident("l"), Start: integer(1, "1"), End: integer(2, "2")},
			"SliceExpression Identifier IntegerLiteral IntegerLiteral"},
		{call("Point", named("x", integer(1, "1"))), "CallExpression Identifier NamedArgument Identifier IntegerLiteral"},
		{&InterpolatedString{Parts: []Expression{strLit("a"), ident("b")}}, "InterpolatedString StringLiteral Identifier"},
		{&InterpolatedString{Parts: []Expression{strLit("a"), &InfixExpression{Left: ident("b"), Operator: "+", Right: ident("c")}}},
			"InterpolatedString StringLiteral InfixExpression Identifier Identifier"},
		{&ConstStatement{Targets: []*DeclTarget{target("x", "")}, Values: []Expression{integer(1, "1")}},
			"ConstStatement DeclTarget Identifier IntegerLiteral"},
	}
	for _, tt := range tests {
		if got := collect(tt.node); got != tt.want {
			t.Errorf("%T :\n%s\nattendu\n%s", tt.node, got, tt.want)
		}
	}
}

func TestWalkSkipsChildrenWhenFalse(t *testing.T) {
	prog := &Program{Statements: []Statement{
		&FuncStatement{Name: ident("f"), Body: block(exprStmt(call("secret")))},
		exprStmt(call("print")),
	}}
	var seen []string
	Walk(prog, func(n Node) bool {
		if c, ok := n.(*CallExpression); ok {
			seen = append(seen, c.String())
		}
		_, isFunc := n.(*FuncStatement)
		return !isFunc
	})
	if strings.Join(seen, ",") != "print()" {
		t.Errorf("appels vus : %v, attendu seulement print()", seen)
	}
}

func TestWalkIgnoresNilChildren(t *testing.T) {
	var nilIdent *Identifier
	nodes := []Node{
		&IfStatement{}, &TryStatement{}, &ForStatement{}, &FuncStatement{}, &AssignStatement{},
		&InfixExpression{Left: nilIdent}, &DotExpression{}, &ExportStatement{}, &AsyncStatement{},
		&TypeStatement{}, &SliceExpression{}, &NamedArgument{}, &InterpolatedString{}, &ConstStatement{},
	}
	for _, n := range nodes {
		count := 0
		Walk(n, func(Node) bool { count++; return true })
		if count != 1 {
			t.Errorf("%T vide : %d nœuds visités, attendu 1", n, count)
		}
	}
	Walk(nil, func(Node) bool { t.Error("fn appelée sur nil"); return true })
}

func TestWalkVisitsEveryChildField(t *testing.T) {
	for _, proto := range allNodeTypes() {
		rt := reflect.TypeOf(proto).Elem()
		v := reflect.New(rt)
		expected := 0
		for i := range rt.NumField() {
			f := rt.Field(i)
			fv := v.Elem().Field(i)
			switch {
			case f.Type.Kind() == reflect.Slice && f.Type.Elem().Implements(nodeIface):
				fv.Set(reflect.MakeSlice(f.Type, 1, 1))
				fv.Index(0).Set(sampleFor(f.Type.Elem()))
				expected++
			case f.Type.Implements(nodeIface):
				fv.Set(sampleFor(f.Type))
				expected++
			}
		}
		children := 0
		root := v.Interface().(Node)
		Walk(root, func(n Node) bool {
			if n != root {
				children++
			}
			return n == root
		})
		if children != expected {
			t.Errorf("%s : Walk visite %d enfants directs, %d champs Node", rt.Name(), children, expected)
		}
	}
}

func sampleFor(t reflect.Type) reflect.Value {
	switch {
	case t == stmtIface:
		return reflect.ValueOf(&BreakStatement{})
	case t == typeDefIface:
		return reflect.ValueOf(&TypeAlias{Type: "int"})
	case t == exprIface || t == nodeIface:
		return reflect.ValueOf(ident("x"))
	case t.Kind() == reflect.Pointer:
		return reflect.New(t.Elem())
	}
	panic("type non géré : " + t.String())
}
