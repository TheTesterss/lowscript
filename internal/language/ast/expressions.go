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

type AssignExpression struct { // Like $a += 1
	Token    token.Token // +=
	Target   Expression  // $a
	Operator string      // +=
	Value    Expression  // 1
}

// CallExpression: $name[...], the FIRST brackets glued to a $name.
//
// $print[1] (call) and $list[0] (index of a variable) have the same syntax, so the parser
// always builds a CallExpression and the resolver, which knows if $name is a variable or a
// function, turns it into an IndexExpression with AsIndex(). Every following [...] is an
// IndexExpression: $generateList[10][0] => Index(Call($generateList, 10), 0).
type CallExpression struct {
	Token     token.Token  // TOKEN_IDENT_DOLLAR
	Function  Expression   // $print
	Arguments []Expression // 1 (arguments are separated by ; in the source)
}

type IndexExpression struct { // Like $myList[0] once resolved, or $f[10][0]
	Token token.Token // [
	Left  Expression  // $myList
	Index Expression  // 0
}

type DotExpression struct { // Like $myList.length
	Token    token.Token // .
	Left     Expression  // $myList
	Property *Identifier // length
}

type SpreadExpression struct { // Like $args... (unpacks a list in a call)
	Token token.Token // ...
	Value Expression  // $args
}

type AwaitExpression struct { // Like $await[b]: waits until the $async[b] block is finished
	Token token.Token // $await
	Value Expression  // b (Identifier naming an $async block)
}

// AsIndex reinterprets $name[x] as an index access, when the resolver finds that $name is a
// variable and not a function. Only possible with exactly one argument.
func (c *CallExpression) AsIndex() (*IndexExpression, bool) {
	if len(c.Arguments) != 1 {
		return nil, false
	}
	return &IndexExpression{Token: c.Token, Left: c.Function, Index: c.Arguments[0]}, true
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
	return str(e.Function) + "[" + joinNodes(e.Arguments, ";") + "]"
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
func (e *AwaitExpression) String() string       { return "$await[" + str(e.Value) + "]" }
