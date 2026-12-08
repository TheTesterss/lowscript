package ast

import (
	"strconv"
	"strings"

	"github.com/TheTesterss/bdfd/internal/language/token"
)

// STRUCTURES
type Program struct{ Statements []Statement } // FIRST NODE ; THE ONE ABOVE ALL
type BlockStatement struct {                  // Children of any block opener (if/while/for/async/func/...)
	Token      token.Token
	Statements []Statement
}

// $var[...] and its typed shortcuts $int[...], $float[...], $string[...], $bool[...], $any[...].
// Declarations are separated by ";": $var[a = 0;b = 1]. The form $var[a;1] does not exist.
//
//	$var[a int = 0] => Type "",    Declarations [a int = 0]
//	$int[a = 0]     => Type "int", Declarations [a = 0] (every name declared here is an int)
type VarStatement struct {
	Token        token.Token // $var, $int, $float, $string, $bool or $any
	Type         string      // "" for $var, otherwise the type given by the keyword
	Declarations []*Declaration
}

type ConstStatement struct { // Constant declaration
	Token        token.Token
	Declarations []*Declaration
}

// Declaration of one or several names inside $var / $const.
//
//	$var[x = 1]            => Targets [x],     Value 1
//	$var[s int = 0]        => Targets [s int], Value 0
//	$var[a, b = $get[a;b]] => Targets [a, b],  Value $get[a;b] (unpacking of a multiple $return)
//
// Several targets are only allowed when Value is a call (checker rule): $var[a, b = 1] is an error.
type Declaration struct {
	Token   token.Token // first name
	Targets []*DeclTarget
	Value   Expression // nil when declared without value
}

type DeclTarget struct { // one declared name and its optional type
	Name *Identifier
	Type string // "" = inferred; as written: "int", "int[]" (list), "map[string]int" (map, Go syntax)
}

type EnumStatement struct { // Enumeration declaration
	Token   token.Token
	Name    *Identifier
	Members []*EnumMember
}

type EnumMember struct { // An item of EnumStatement
	Token token.Token
	Name  *Identifier
	Value Expression // nil = automatic value
}

type FuncStatement struct { // All $func
	Token       token.Token
	Name        *Identifier
	Parameters  []*FuncParameter
	ReturnTypes []string // several values can be returned: $return[a;b]
	Body        *BlockStatement
}

type FuncParameter struct { // Parameter for $func
	Name     *Identifier
	Type     string // for a variadic parameter, the type of the whole list: ...args int[] => "int[]"
	Default  Expression
	Variadic bool // ...args int[] : receives every remaining argument as one list
}

type ReturnStatement struct { // Return declaration
	Token  token.Token
	Values []Expression
}

type IfStatement struct { // If declaration
	Token        token.Token
	Condition    Expression
	IfBlock      *BlockStatement
	ElseifBlocks []*ElseifBlock
	ElseBlock    *BlockStatement
}

type ElseifBlock struct { // $elseif part of an IfStatement
	Token     token.Token
	Condition Expression
	Block     *BlockStatement
}

type TryStatement struct { // Try declaration
	Token        token.Token
	TryBlock     *BlockStatement
	CatchVar     *Identifier
	CatchBlock   *BlockStatement
	FinallyBlock *BlockStatement
}

type ThrowStatement struct { // Throw declaration
	Token token.Token
	Error Expression
}

type SwitchStatement struct { // Switch declaration
	Token   token.Token
	Value   Expression
	Cases   []*CaseBlock
	Default *BlockStatement
}

type CaseBlock struct { // Case declaration
	Token  token.Token
	Values []Expression
	Body   *BlockStatement
}

type ForStatement struct { // For declaration: $for[i, v in $list]
	Token     token.Token
	Iterators []*Identifier
	Iterable  Expression
	Condition Expression
	Body      *BlockStatement
}

type WhileStatement struct { // While declaration
	Token     token.Token
	Condition Expression
	Block     *BlockStatement
}

type ContinueStatement struct { // Continue declaration
	Token token.Token
}

type BreakStatement struct { // Break declaration
	Token token.Token
}

type StopStatement struct { // Stop declaration
	Token token.Token
}

type StructStatement struct { // Struct declaration
	Token  token.Token
	Name   *Identifier
	Fields []*StructField
}

type StructField struct { // Struct field declaration
	Name    *Identifier
	Type    string
	Default Expression
}

type ImportStatement struct { // Import declaration
	Token token.Token
	Path  string // Path or lib name
	Alias *Identifier
}

type ExportStatement struct { // Export declaration
	Token     token.Token
	Statement Statement // Export the whole function, variable or structure exported
}

// $async[name] ... $end : block executed asynchronously.
// $await[name] (AwaitExpression) suspends the current block until the named block is finished.
type AsyncStatement struct {
	Token token.Token
	Name  *Identifier
	Body  *BlockStatement
}

type ExpressionStatement struct { // Any function execution ($print for example)
	Token      token.Token
	Expression Expression
}

// Program & blocks

func (p *Program) TokenLiteral() string {
	if len(p.Statements) == 0 {
		return ""
	}
	return p.Statements[0].TokenLiteral()
}
func (p *Program) Pos() (int, int) {
	if len(p.Statements) == 0 {
		return 1, 1
	}
	return p.Statements[0].Pos()
}
func (p *Program) String() string { return joinNodes(p.Statements, "\n") }

func (s *BlockStatement) statementNode()       {}
func (s *BlockStatement) TokenLiteral() string { return s.Token.Literal }
func (s *BlockStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *BlockStatement) String() string       { return joinNodes(s.Statements, "\n") }

// Declarations

func declarations(keyword string, decls []*Declaration) string {
	var b strings.Builder
	b.WriteString(keyword)
	b.WriteByte('[')
	for i, d := range decls {
		if i > 0 {
			b.WriteByte(';')
		}
		b.WriteString(str(d))
	}
	b.WriteByte(']')
	return b.String()
}

func (s *VarStatement) statementNode()       {}
func (s *VarStatement) TokenLiteral() string { return s.Token.Literal }
func (s *VarStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *VarStatement) String() string {
	if s.Type != "" {
		return declarations("$"+s.Type, s.Declarations)
	}
	return declarations("$var", s.Declarations)
}

func (s *ConstStatement) statementNode()       {}
func (s *ConstStatement) TokenLiteral() string { return s.Token.Literal }
func (s *ConstStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *ConstStatement) String() string       { return declarations("$const", s.Declarations) }

func (d *Declaration) TokenLiteral() string { return d.Token.Literal }
func (d *Declaration) Pos() (int, int)      { return tokenPos(d.Token) }
func (d *Declaration) String() string {
	out := joinNodes(d.Targets, ", ")
	if !isNil(d.Value) {
		out += " = " + str(d.Value)
	}
	return out
}

func (t *DeclTarget) TokenLiteral() string { return t.Name.TokenLiteral() }
func (t *DeclTarget) Pos() (int, int)      { return t.Name.Pos() }
func (t *DeclTarget) String() string       { return typed(str(t.Name), t.Type) }

// "name" or "name type"
func typed(name, typ string) string {
	if typ == "" {
		return name
	}
	return name + " " + typ
}

func (s *EnumStatement) statementNode()       {}
func (s *EnumStatement) TokenLiteral() string { return s.Token.Literal }
func (s *EnumStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *EnumStatement) String() string {
	if len(s.Members) == 0 {
		return "$enum[" + str(s.Name) + "]"
	}
	return "$enum[" + str(s.Name) + ";" + joinNodes(s.Members, ";") + "]"
}

func (m *EnumMember) TokenLiteral() string { return m.Token.Literal }
func (m *EnumMember) Pos() (int, int)      { return tokenPos(m.Token) }
func (m *EnumMember) String() string {
	if isNil(m.Value) {
		return str(m.Name)
	}
	return str(m.Name) + " = " + str(m.Value)
}

// Functions

func (s *FuncStatement) statementNode()       {}
func (s *FuncStatement) TokenLiteral() string { return s.Token.Literal }
func (s *FuncStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *FuncStatement) String() string {
	head := "$func[" + str(s.Name)
	if len(s.Parameters) > 0 {
		head += ";" + joinNodes(s.Parameters, ";")
	}
	head += "]"
	if len(s.ReturnTypes) > 0 {
		head += " " + strings.Join(s.ReturnTypes, ", ")
	}
	return head + "\n" + indentBlock(s.Body) + "$end"
}

func (p *FuncParameter) TokenLiteral() string { return p.Name.TokenLiteral() }
func (p *FuncParameter) Pos() (int, int)      { return p.Name.Pos() }
func (p *FuncParameter) String() string {
	out := typed(str(p.Name), p.Type)
	if p.Variadic {
		out = "..." + out
	}
	if !isNil(p.Default) {
		out += " = " + str(p.Default)
	}
	return out
}

func (s *ReturnStatement) statementNode()       {}
func (s *ReturnStatement) TokenLiteral() string { return s.Token.Literal }
func (s *ReturnStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *ReturnStatement) String() string {
	if len(s.Values) == 0 {
		return "$return"
	}
	return "$return[" + joinNodes(s.Values, ";") + "]"
}

// Conditions

func (s *IfStatement) statementNode()       {}
func (s *IfStatement) TokenLiteral() string { return s.Token.Literal }
func (s *IfStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *IfStatement) String() string {
	out := "$if[" + str(s.Condition) + "]\n" + indentBlock(s.IfBlock)
	for _, e := range s.ElseifBlocks {
		out += str(e)
	}
	if s.ElseBlock != nil {
		out += "$else\n" + indentBlock(s.ElseBlock)
	}
	return out + "$end"
}

func (e *ElseifBlock) TokenLiteral() string { return e.Token.Literal }
func (e *ElseifBlock) Pos() (int, int)      { return tokenPos(e.Token) }
func (e *ElseifBlock) String() string {
	return "$elseif[" + str(e.Condition) + "]\n" + indentBlock(e.Block)
}

func (s *SwitchStatement) statementNode()       {}
func (s *SwitchStatement) TokenLiteral() string { return s.Token.Literal }
func (s *SwitchStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *SwitchStatement) String() string {
	out := "$switch[" + str(s.Value) + "]\n"
	for _, c := range s.Cases {
		out += str(c)
	}
	if s.Default != nil {
		out += "$default\n" + indentBlock(s.Default)
	}
	return out + "$end"
}

func (c *CaseBlock) TokenLiteral() string { return c.Token.Literal }
func (c *CaseBlock) Pos() (int, int)      { return tokenPos(c.Token) }
func (c *CaseBlock) String() string {
	return "$case[" + joinNodes(c.Values, ";") + "]\n" + indentBlock(c.Body)
}

// Exceptions

func (s *TryStatement) statementNode()       {}
func (s *TryStatement) TokenLiteral() string { return s.Token.Literal }
func (s *TryStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *TryStatement) String() string {
	out := "$try\n" + indentBlock(s.TryBlock)
	if s.CatchBlock != nil || s.CatchVar != nil {
		out += "$catch"
		if s.CatchVar != nil {
			out += "[" + str(s.CatchVar) + "]"
		}
		out += "\n" + indentBlock(s.CatchBlock)
	}
	if s.FinallyBlock != nil {
		out += "$finally\n" + indentBlock(s.FinallyBlock)
	}
	return out + "$end"
}

func (s *ThrowStatement) statementNode()       {}
func (s *ThrowStatement) TokenLiteral() string { return s.Token.Literal }
func (s *ThrowStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *ThrowStatement) String() string       { return "$throw[" + str(s.Error) + "]" }

// Loops

func (s *ForStatement) statementNode()       {}
func (s *ForStatement) TokenLiteral() string { return s.Token.Literal }
func (s *ForStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *ForStatement) String() string {
	head := joinNodes(s.Iterators, ", ")
	if !isNil(s.Iterable) {
		head += " in " + str(s.Iterable)
	}
	if !isNil(s.Condition) {
		if head != "" {
			head += ";"
		}
		head += str(s.Condition)
	}
	return "$for[" + head + "]\n" + indentBlock(s.Body) + "$end"
}

func (s *WhileStatement) statementNode()       {}
func (s *WhileStatement) TokenLiteral() string { return s.Token.Literal }
func (s *WhileStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *WhileStatement) String() string {
	return "$while[" + str(s.Condition) + "]\n" + indentBlock(s.Block) + "$end"
}

func (s *ContinueStatement) statementNode()       {}
func (s *ContinueStatement) TokenLiteral() string { return s.Token.Literal }
func (s *ContinueStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *ContinueStatement) String() string       { return "$continue" }

func (s *BreakStatement) statementNode()       {}
func (s *BreakStatement) TokenLiteral() string { return s.Token.Literal }
func (s *BreakStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *BreakStatement) String() string       { return "$break" }

func (s *StopStatement) statementNode()       {}
func (s *StopStatement) TokenLiteral() string { return s.Token.Literal }
func (s *StopStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *StopStatement) String() string       { return "$stop" }

// Structures, import, export, asynchronisation

func (s *StructStatement) statementNode()       {}
func (s *StructStatement) TokenLiteral() string { return s.Token.Literal }
func (s *StructStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *StructStatement) String() string {
	if len(s.Fields) == 0 {
		return "$struct[" + str(s.Name) + "]"
	}
	return "$struct[" + str(s.Name) + ";" + joinNodes(s.Fields, ";") + "]"
}

func (f *StructField) TokenLiteral() string { return f.Name.TokenLiteral() }
func (f *StructField) Pos() (int, int)      { return f.Name.Pos() }
func (f *StructField) String() string {
	out := typed(str(f.Name), f.Type)
	if !isNil(f.Default) {
		out += " = " + str(f.Default)
	}
	return out
}

func (s *ImportStatement) statementNode()       {}
func (s *ImportStatement) TokenLiteral() string { return s.Token.Literal }
func (s *ImportStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *ImportStatement) String() string {
	out := "$import[" + strconv.Quote(s.Path)
	if s.Alias != nil {
		out += ";" + str(s.Alias)
	}
	return out + "]"
}

func (s *ExportStatement) statementNode()       {}
func (s *ExportStatement) TokenLiteral() string { return s.Token.Literal }
func (s *ExportStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *ExportStatement) String() string       { return "$export " + str(s.Statement) }

func (s *AsyncStatement) statementNode()       {}
func (s *AsyncStatement) TokenLiteral() string { return s.Token.Literal }
func (s *AsyncStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *AsyncStatement) String() string {
	return "$async[" + str(s.Name) + "]\n" + indentBlock(s.Body) + "$end"
}

func (s *ExpressionStatement) statementNode()       {}
func (s *ExpressionStatement) TokenLiteral() string { return s.Token.Literal }
func (s *ExpressionStatement) Pos() (int, int)      { return tokenPos(s.Token) }
func (s *ExpressionStatement) String() string       { return str(s.Expression) }
