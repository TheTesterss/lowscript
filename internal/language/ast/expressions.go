package ast

import (
	"github.com/TheTesterss/bdfd/internal/language/token"
)

// EXPRESSIONS
type PrefixExpression struct { // Like !true, not true, -1
	Token    token.Token // !
	Operator string      // !
	Right    Expression  // true
}

type InfixExpression struct { // Like 1 + 1
	Token    token.Token // +
	Left     Expression  // 1
	Operator string      // +
	Right    Expression  // 1
}

type AssignExpression struct { // Like a += 1, l[0] = 5, p.x = 1 (a = 1 / a int = 1 is an AssignStatement)
	Token    token.Token // +=
	Target   Expression  // a, l[0], p.x
	Operator string      // +=
	Value    Expression  // 1
}

// CallExpression: anything followed by (...): print(1; x), generateList(10)(0)...
// A struct initialisation has the same syntax: Point(1; 2) or Point(x = 1; y = 2) (NamedArgument).
// The resolver, which knows if the name is a function or a type, tells them apart.
type CallExpression struct {
	Token     token.Token  // token of the called name
	Function  Expression   // print
	Arguments []Expression // 1; x (arguments are separated by ; in the source)
}

type IndexExpression struct { // Like l[0], m["key"] (map lookup), f(10)[0]
	Token token.Token // [
	Left  Expression  // l
	Index Expression  // 0
}

type DotExpression struct { // Like myList.length
	Token    token.Token // .
	Left     Expression  // myList
	Property *Identifier // length
}

type SpreadExpression struct { // Like args... (unpacks a list in a call)
	Token token.Token // ...
	Value Expression  // args
}

type AwaitExpression struct { // Like await(b): waits until the async(b) block is finished
	Token token.Token // await
	Value Expression  // b (Identifier naming an async block)
}

func (e *PrefixExpression) expressionNode()      {}
func (e *PrefixExpression) TokenLiteral() string { return e.Token.Literal }
func (e *PrefixExpression) Pos() (int, int)      { return tokenPos(e.Token) }
func (e *PrefixExpression) String() string {
	if e.Operator == "not" { // word operator needs a space
		return "(not " + str(e.Right) + ")"
	}
	return "(" + e.Operator + str(e.Right) + ")"
}

func (e *InfixExpression) expressionNode()      {}
func (e *InfixExpression) TokenLiteral() string { return e.Token.Literal }
func (e *InfixExpression) Pos() (int, int)      { return tokenPos(e.Token) }
func (e *InfixExpression) String() string {
	return "(" + str(e.Left) + " " + e.Operator + " " + str(e.Right) + ")"
}

func (e *AssignExpression) expressionNode()      {}
func (e *AssignExpression) TokenLiteral() string { return e.Token.Literal }
func (e *AssignExpression) Pos() (int, int)      { return tokenPos(e.Token) }
func (e *AssignExpression) String() string {
	return str(e.Target) + " " + e.Operator + " " + str(e.Value)
}

func (e *CallExpression) expressionNode()      {}
func (e *CallExpression) TokenLiteral() string { return e.Token.Literal }
func (e *CallExpression) Pos() (int, int)      { return tokenPos(e.Token) }
func (e *CallExpression) String() string {
	return str(e.Function) + "(" + joinNodes(e.Arguments, "; ") + ")"
}

func (e *IndexExpression) expressionNode()      {}
func (e *IndexExpression) TokenLiteral() string { return e.Token.Literal }
func (e *IndexExpression) Pos() (int, int)      { return tokenPos(e.Token) }
func (e *IndexExpression) String() string       { return str(e.Left) + "[" + str(e.Index) + "]" }

func (e *DotExpression) expressionNode()      {}
func (e *DotExpression) TokenLiteral() string { return e.Token.Literal }
func (e *DotExpression) Pos() (int, int)      { return tokenPos(e.Token) }
func (e *DotExpression) String() string       { return str(e.Left) + "." + str(e.Property) }

func (e *SpreadExpression) expressionNode()      {}
func (e *SpreadExpression) TokenLiteral() string { return e.Token.Literal }
func (e *SpreadExpression) Pos() (int, int)      { return tokenPos(e.Token) }
func (e *SpreadExpression) String() string       { return str(e.Value) + "..." }

func (e *AwaitExpression) expressionNode()      {}
func (e *AwaitExpression) TokenLiteral() string { return e.Token.Literal }
func (e *AwaitExpression) Pos() (int, int)      { return tokenPos(e.Token) }
func (e *AwaitExpression) String() string       { return "await(" + str(e.Value) + ")" }

type SliceExpression struct { // l[1:3], l[:2], l[1:], l[:]
	Token token.Token // [
	Left  Expression  // l
	Start Expression  // nil = from the beginning
	End   Expression  // nil = up to the end
}

type NamedArgument struct { // x = 1 inside Point(x = 1)
	Token token.Token // x
	Name  *Identifier
	Value Expression
}

func (e *SliceExpression) expressionNode()      {}
func (e *SliceExpression) TokenLiteral() string { return e.Token.Literal }
func (e *SliceExpression) Pos() (int, int)      { return tokenPos(e.Token) }
func (e *SliceExpression) String() string {
	return str(e.Left) + "[" + str(e.Start) + ":" + str(e.End) + "]"
}

func (e *NamedArgument) expressionNode()      {}
func (e *NamedArgument) TokenLiteral() string { return e.Token.Literal }
func (e *NamedArgument) Pos() (int, int)      { return tokenPos(e.Token) }
func (e *NamedArgument) String() string       { return str(e.Name) + " = " + str(e.Value) }
