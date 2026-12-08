package ast

import (
	"reflect"
	"strings"
	"testing"

	"github.com/TheTesterss/bdfd/internal/language/token"
)

var (
	nodeIface = reflect.TypeFor[Node]()
	stmtIface = reflect.TypeFor[Statement]()
	exprIface = reflect.TypeFor[Expression]()
)

var statementNodes = []any{
	&BlockStatement{}, &VarStatement{}, &ConstStatement{}, &EnumStatement{}, &FuncStatement{},
	&ReturnStatement{}, &IfStatement{}, &TryStatement{}, &ThrowStatement{}, &SwitchStatement{},
	&ForStatement{}, &WhileStatement{}, &ContinueStatement{}, &BreakStatement{}, &StopStatement{},
	&StructStatement{}, &ImportStatement{}, &ExportStatement{}, &AsyncStatement{}, &ExpressionStatement{},
}

var expressionNodes = []any{
	&PrefixExpression{}, &InfixExpression{}, &AssignExpression{}, &CallExpression{},
	&IndexExpression{}, &DotExpression{}, &SpreadExpression{}, &AwaitExpression{},
	&Identifier{}, &DollarIdentifier{},
	&IntegerLiteral{}, &FloatLiteral{}, &StringLiteral{}, &BooleanLiteral{}, &NullLiteral{},
	&ListLiteral{}, &MapLiteral{},
}

var subNodes = []any{
	&Program{}, &Declaration{}, &DeclTarget{}, &EnumMember{}, &ElseifBlock{}, &CaseBlock{},
	&FuncParameter{}, &StructField{}, &MapPair{},
}

func allNodeTypes() []any {
	all := append([]any{}, statementNodes...)
	all = append(all, expressionNodes...)
	return append(all, subNodes...)
}

func typeName(v any) string { return reflect.TypeOf(v).Elem().Name() }

// structure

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
	for _, n := range append(append([]any{}, statementNodes...), expressionNodes...) {
		if !hasFieldOfType(n, tokType) {
			t.Errorf("%s n'a pas de champ Token", typeName(n))
		}
	}
}

func TestOperatorFieldsAreStrings(t *testing.T) {
	for _, n := range []any{&PrefixExpression{}, &InfixExpression{}, &AssignExpression{}} {
		f, ok := reflect.TypeOf(n).Elem().FieldByName("Operator")
		if !ok || f.Type.Kind() != reflect.String {
			t.Errorf("%s.Operator doit être un string", typeName(n))
		}
	}
}

func TestMapLiteralIsOrdered(t *testing.T) {
	f, _ := reflect.TypeFor[MapLiteral]().FieldByName("Pairs")
	if f.Type.Kind() == reflect.Map {
		t.Errorf("MapLiteral.Pairs ne doit pas être une map Go")
	}
}

// helpers

func tk(typ token.TokenType, lit string, line, col int) token.Token {
	return token.Token{Type: typ, Literal: lit, Line: line, Column: col}
}
func ident(name string) *Identifier {
	return &Identifier{Token: tk(token.TOKEN_IDENT, name, 1, 1), Value: name}
}
func dollar(name string) *DollarIdentifier {
	return &DollarIdentifier{Token: tk(token.TOKEN_IDENT_DOLLAR, "$"+name, 1, 1), Value: name}
}
func integer(v int64, lit string) *IntegerLiteral {
	return &IntegerLiteral{Token: tk(token.TOKEN_INT_VAL, lit, 1, 1), Value: v}
}
func call(name string, args ...Expression) *CallExpression {
	return &CallExpression{Token: tk(token.TOKEN_IDENT_DOLLAR, "$"+name, 1, 1), Function: dollar(name), Arguments: args}
}
func exprStmt(e Expression) *ExpressionStatement {
	return &ExpressionStatement{Token: tk(token.TOKEN_IDENT_DOLLAR, e.TokenLiteral(), 1, 1), Expression: e}
}
func block(stmts ...Statement) *BlockStatement { return &BlockStatement{Statements: stmts} }

// String()

func TestExpressionStrings(t *testing.T) {
	tests := []struct {
		node Node
		want string
	}{
		{ident("x"), "x"},
		{dollar("x"), "$x"},
		{integer(31, "0x1F"), "0x1F"},
		{&FloatLiteral{Token: tk(token.TOKEN_FLOAT_VAL, "3.14", 1, 1), Value: 3.14}, "3.14"},
		{&StringLiteral{Value: "a\"b\n"}, `"a\"b\n"`},
		{&BooleanLiteral{Value: true}, "true"},
		{&NullLiteral{}, "null"},
		{&ListLiteral{Elements: []Expression{integer(1, "1"), integer(2, "2")}}, "[1, 2]"},
		{&MapLiteral{Pairs: []*MapPair{
			{Key: &StringLiteral{Value: "b"}, Value: integer(2, "2")},
			{Key: &StringLiteral{Value: "a"}, Value: integer(1, "1")},
		}}, `{"b": 2, "a": 1}`},
		{&PrefixExpression{Operator: "!", Right: dollar("ok")}, "(!$ok)"},
		{&PrefixExpression{Operator: "not", Right: dollar("ok")}, "(not $ok)"},
		{&PrefixExpression{Operator: "-", Right: integer(1, "1")}, "(-1)"},
		{&InfixExpression{Left: integer(1, "1"), Operator: "+", Right: &InfixExpression{
			Left: integer(2, "2"), Operator: "*", Right: integer(3, "3")}}, "(1 + (2 * 3))"},
		{&InfixExpression{Left: dollar("a"), Operator: "is not", Right: &NullLiteral{}}, "($a is not null)"},
		{&AssignExpression{Target: dollar("a"), Operator: "+=", Value: integer(1, "1")}, "$a += 1"},
		{call("print", integer(1, "1"), dollar("x")), "$print[1;$x]"},
		{call("time"), "$time[]"},
		{&IndexExpression{Left: call("generateList", integer(10, "10")), Index: integer(0, "0")}, "$generateList[10][0]"},
		{&DotExpression{Left: dollar("list"), Property: ident("length")}, "$list.length"},
		{call("sum", &SpreadExpression{Value: dollar("args")}), "$sum[$args...]"},
		{&AwaitExpression{Value: call("fetch", dollar("url"))}, "$await[$fetch[$url]]"},
		{&InfixExpression{Operator: "+"}, "( + )"},
	}
	for _, tt := range tests {
		if got := tt.node.String(); got != tt.want {
			t.Errorf("%T.String() = %q, attendu %q", tt.node, got, tt.want)
		}
	}
}

func TestStatementStrings(t *testing.T) {
	tests := []struct {
		node Node
		want string
	}{
		{&VarStatement{Declarations: []*Declaration{{
			Targets: []*DeclTarget{{Name: ident("x")}}, Value: integer(1, "1")}}}, "$var[x = 1]"},
		{&VarStatement{Declarations: []*Declaration{{
			Targets: []*DeclTarget{{Name: ident("x"), Type: "int"}}, Value: integer(1, "1")}}}, "$var[x int = 1]"},
		// déclarations typées : $int[a = 0] == $var[a int = 0]
		{&VarStatement{Type: "int", Declarations: []*Declaration{{
			Targets: []*DeclTarget{{Name: ident("a")}}, Value: integer(0, "0")}}}, "$int[a = 0]"},
		{&VarStatement{Type: "float", Declarations: []*Declaration{{
			Targets: []*DeclTarget{{Name: ident("f")}}, Value: &FloatLiteral{Token: tk(token.TOKEN_FLOAT_VAL, "1.5", 1, 1), Value: 1.5}}}}, "$float[f = 1.5]"},
		{&VarStatement{Type: "string", Declarations: []*Declaration{
			{Targets: []*DeclTarget{{Name: ident("a")}}, Value: &StringLiteral{Value: "x"}},
			{Targets: []*DeclTarget{{Name: ident("b")}}},
		}}, `$string[a = "x";b]`},
		{&VarStatement{Type: "bool", Declarations: []*Declaration{{
			Targets: []*DeclTarget{{Name: ident("ok")}}, Value: &BooleanLiteral{Value: true}}}}, "$bool[ok = true]"},
		// types liste et map : stockés tels qu'écrits
		{&VarStatement{Declarations: []*Declaration{{
			Targets: []*DeclTarget{{Name: ident("l"), Type: "int[]"}},
			Value:   &ListLiteral{Elements: []Expression{integer(1, "1"), integer(2, "2")}}}}}, "$var[l int[] = [1, 2]]"},
		{&VarStatement{Declarations: []*Declaration{{
			Targets: []*DeclTarget{{Name: ident("m"), Type: "map[string]int"}},
			Value:   &MapLiteral{Pairs: []*MapPair{{Key: &StringLiteral{Value: "a"}, Value: integer(1, "1")}}}}}}, `$var[m map[string]int = {"a": 1}]`},
		{&VarStatement{Type: "any", Declarations: []*Declaration{{
			Targets: []*DeclTarget{{Name: ident("v")}}, Value: &NullLiteral{}}}}, "$any[v = null]"},
		{&VarStatement{Declarations: []*Declaration{{
			Targets: []*DeclTarget{{Name: ident("a")}, {Name: ident("b")}},
			Value:   call("get", ident("a"), ident("b"))}}}, "$var[a, b = $get[a;b]]"},
		{&ConstStatement{Declarations: []*Declaration{
			{Targets: []*DeclTarget{{Name: ident("x")}}, Value: integer(1, "1")},
			{Targets: []*DeclTarget{{Name: ident("y")}}},
		}}, "$const[x = 1;y]"},
		{&ReturnStatement{Values: []Expression{dollar("a"), dollar("b")}}, "$return[$a;$b]"},
		{&ReturnStatement{}, "$return"},
		{&ThrowStatement{Error: &StringLiteral{Value: "boom"}}, `$throw["boom"]`},
		{&BreakStatement{}, "$break"},
		{&ContinueStatement{}, "$continue"},
		{&StopStatement{}, "$stop"},
		{&EnumStatement{Name: ident("Color"), Members: []*EnumMember{
			{Name: ident("Red")}, {Name: ident("Green"), Value: integer(5, "5")}}}, "$enum[Color;Red;Green = 5]"},
		{&StructStatement{Name: ident("Point"), Fields: []*StructField{
			{Name: ident("x"), Type: "int"}, {Name: ident("y"), Type: "int", Default: integer(0, "0")}}},
			"$struct[Point;x int;y int = 0]"},
		{&ImportStatement{Path: "math", Alias: ident("m")}, `$import["math";m]`},
		{&ExportStatement{Statement: &VarStatement{Declarations: []*Declaration{{
			Targets: []*DeclTarget{{Name: ident("x")}}, Value: integer(1, "1")}}}}, "$export $var[x = 1]"},
		{exprStmt(call("print", integer(1, "1"))), "$print[1]"},
	}
	for _, tt := range tests {
		if got := tt.node.String(); got != tt.want {
			t.Errorf("%T.String() = %q, attendu %q", tt.node, got, tt.want)
		}
	}
}

func TestBlockStatementStrings(t *testing.T) {
	printX := exprStmt(call("print", dollar("x")))
	tests := []struct {
		node Node
		want string
	}{
		{&FuncStatement{
			Name: ident("add"),
			Parameters: []*FuncParameter{
				{Name: ident("a"), Type: "int"},
				{Name: ident("b"), Type: "int", Default: integer(1, "1")},
				{Name: ident("rest"), Type: "any[]", Variadic: true},
			},
			ReturnTypes: []string{"int", "string"},
			Body: block(&ReturnStatement{Values: []Expression{
				&InfixExpression{Left: dollar("a"), Operator: "+", Right: dollar("b")},
				&StringLiteral{Value: "ok"},
			}}),
		}, "$func[add;a int;b int = 1;...rest any[]] int, string\n\t$return[($a + $b);\"ok\"]\n$end"},
		{&IfStatement{
			Condition:    &InfixExpression{Left: dollar("x"), Operator: ">", Right: integer(1, "1")},
			IfBlock:      block(printX),
			ElseifBlocks: []*ElseifBlock{{Condition: &BooleanLiteral{Value: true}, Block: block(&BreakStatement{})}},
			ElseBlock:    block(&StopStatement{}),
		}, "$if[($x > 1)]\n\t$print[$x]\n$elseif[true]\n\t$break\n$else\n\t$stop\n$end"},
		{&TryStatement{
			TryBlock:     block(printX),
			CatchVar:     ident("err"),
			CatchBlock:   block(exprStmt(call("print", dollar("err")))),
			FinallyBlock: block(&StopStatement{}),
		}, "$try\n\t$print[$x]\n$catch[err]\n\t$print[$err]\n$finally\n\t$stop\n$end"},
		{&SwitchStatement{
			Value:   dollar("x"),
			Cases:   []*CaseBlock{{Values: []Expression{integer(1, "1"), integer(2, "2")}, Body: block(printX)}},
			Default: block(&BreakStatement{}),
		}, "$switch[$x]\n$case[1;2]\n\t$print[$x]\n$default\n\t$break\n$end"},
		{&ForStatement{
			Iterators: []*Identifier{ident("i"), ident("v")},
			Iterable:  dollar("list"),
			Body:      block(printX),
		}, "$for[i, v in $list]\n\t$print[$x]\n$end"},
		{&WhileStatement{Condition: &BooleanLiteral{Value: true}, Block: block(&BreakStatement{})},
			"$while[true]\n\t$break\n$end"},
		{&AsyncStatement{Name: ident("b"), Body: block(exprStmt(&AwaitExpression{Value: ident("a")}))},
			"$async[b]\n\t$await[a]\n$end"},
		{&WhileStatement{Condition: &BooleanLiteral{Value: true}, Block: block(
			&IfStatement{Condition: dollar("ok"), IfBlock: block(&BreakStatement{})})},
			"$while[true]\n\t$if[$ok]\n\t\t$break\n\t$end\n$end"},
		{&WhileStatement{Condition: &BooleanLiteral{Value: true}, Block: block()}, "$while[true]\n$end"},
	}
	for _, tt := range tests {
		if got := tt.node.String(); got != tt.want {
			t.Errorf("%T.String() =\n%s\nattendu\n%s", tt.node, got, tt.want)
		}
	}
}

func TestProgramString(t *testing.T) {
	prog := &Program{Statements: []Statement{
		&VarStatement{Declarations: []*Declaration{{Targets: []*DeclTarget{{Name: ident("x")}}, Value: integer(1, "1")}}},
		exprStmt(call("print", dollar("x"))),
	}}
	if got, want := prog.String(), "$var[x = 1]\n$print[$x]"; got != want {
		t.Errorf("Program.String() = %q, attendu %q", got, want)
	}
	if (&Program{}).String() != "" {
		t.Errorf("programme vide : String() doit être vide")
	}
}

// TokenLiteral() / Pos()

func TestTokenLiteralAndPos(t *testing.T) {
	v := &VarStatement{Token: tk(token.TOKEN_VAR, "$var", 3, 5)}
	if v.TokenLiteral() != "$var" {
		t.Errorf("TokenLiteral = %q", v.TokenLiteral())
	}
	if l, c := v.Pos(); l != 3 || c != 5 {
		t.Errorf("Pos = %d:%d, attendu 3:5", l, c)
	}

	prog := &Program{Statements: []Statement{v}}
	if l, c := prog.Pos(); l != 3 || c != 5 || prog.TokenLiteral() != "$var" {
		t.Errorf("Program : %d:%d %q", l, c, prog.TokenLiteral())
	}
	empty := &Program{}
	if l, c := empty.Pos(); l != 1 || c != 1 || empty.TokenLiteral() != "" {
		t.Errorf("Program vide : %d:%d %q", l, c, empty.TokenLiteral())
	}

	name := &Identifier{Token: tk(token.TOKEN_IDENT, "a", 7, 9), Value: "a"}
	for _, n := range []Node{&FuncParameter{Name: name}, &StructField{Name: name}, &DeclTarget{Name: name},
		&MapPair{Key: name, Value: integer(1, "1")}} {
		if l, c := n.Pos(); l != 7 || c != 9 || n.TokenLiteral() != "a" {
			t.Errorf("%T : Pos %d:%d literal %q, attendu 7:9 \"a\"", n, l, c, n.TokenLiteral())
		}
	}
}

// Walk()

func collect(n Node) []string {
	var out []string
	Walk(n, func(n Node) bool {
		out = append(out, strings.TrimPrefix(reflect.TypeOf(n).String(), "*ast."))
		return true
	})
	return out
}

func TestWalkOrder(t *testing.T) {
	// $var[x = 1 + $y]
	// $if[$x] $print[$x] $end
	prog := &Program{Statements: []Statement{
		&VarStatement{Declarations: []*Declaration{{
			Targets: []*DeclTarget{{Name: ident("x")}},
			Value:   &InfixExpression{Left: integer(1, "1"), Operator: "+", Right: dollar("y")},
		}}},
		&IfStatement{Condition: dollar("x"), IfBlock: block(exprStmt(call("print", dollar("x"))))},
	}}
	got := strings.Join(collect(prog), " ")
	want := "Program VarStatement Declaration DeclTarget Identifier InfixExpression IntegerLiteral DollarIdentifier " +
		"IfStatement DollarIdentifier BlockStatement ExpressionStatement CallExpression DollarIdentifier DollarIdentifier"
	if got != want {
		t.Errorf("ordre de parcours :\n%s\nattendu\n%s", got, want)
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
	if strings.Join(seen, ",") != "$print[]" {
		t.Errorf("appels vus : %v, attendu seulement $print[]", seen)
	}
}

func TestWalkIgnoresNilChildren(t *testing.T) {
	var nilIdent *Identifier
	nodes := []Node{
		&IfStatement{}, &TryStatement{}, &ForStatement{}, &FuncStatement{}, &Declaration{},
		&InfixExpression{Left: nilIdent}, &DotExpression{}, &ExportStatement{}, &AsyncStatement{},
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
			case f.Type.Implements(nodeIface) || (f.Type.Kind() == reflect.Interface && f.Type.Implements(nodeIface)):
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
	case t == exprIface || t == nodeIface:
		return reflect.ValueOf(ident("x"))
	case t.Kind() == reflect.Pointer:
		return reflect.New(t.Elem())
	}
	panic("type non géré : " + t.String())
}


func TestCallAsIndex(t *testing.T) {
	c := call("list", integer(0, "0"))
	idx, ok := c.AsIndex()
	if !ok || idx.String() != "$list[0]" || idx.Left != c.Function || idx.Index != c.Arguments[0] {
		t.Fatalf("AsIndex : %v %v", idx, ok)
	}
	if _, ok := call("list").AsIndex(); ok {
		t.Error("$list[] ne peut pas être un index")
	}
	if _, ok := call("list", integer(0, "0"), integer(1, "1")).AsIndex(); ok {
		t.Error("$list[0;1] ne peut pas être un index")
	}
}
