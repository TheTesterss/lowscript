package ast

import (
	"strconv"

	"github.com/TheTesterss/bdfd/internal/language/token"
)

// LITERALS
type IntegerLiteral struct {
	Token token.Token // TOKEN_INT_VAL, Literal keeps the source form (0x1F, 0b101...)
	Value int64
}

type FloatLiteral struct {
	Token token.Token // TOKEN_FLOAT_VAL
	Value float64
}

type StringLiteral struct {
	Token token.Token // TOKEN_STRING_VAL
	Value string      // already unescaped by the lexer
}

type BooleanLiteral struct {
	Token token.Token // TOKEN_TRUE / TOKEN_FALSE
	Value bool
}

type NullLiteral struct { // null
	Token token.Token // TOKEN_NULL
}

type ListLiteral struct { // [1, 2, 3]
	Token    token.Token // [
	Elements []Expression
}

type MapLiteral struct { // {"a": 1, "b": 2}
	Token token.Token // {
	Pairs []*MapPair  // List of Map pair (shown under)
}

type MapPair struct { // "a": 1
	Key   Expression
	Value Expression
}

func (l *IntegerLiteral) expressionNode()      {}
func (l *IntegerLiteral) TokenLiteral() string { return l.Token.Literal }
func (l *IntegerLiteral) Pos() (int, int)      { return tokenPos(l.Token) }
func (l *IntegerLiteral) String() string       { return l.Token.Literal }

func (l *FloatLiteral) expressionNode()      {}
func (l *FloatLiteral) TokenLiteral() string { return l.Token.Literal }
func (l *FloatLiteral) Pos() (int, int)      { return tokenPos(l.Token) }
func (l *FloatLiteral) String() string       { return l.Token.Literal }

func (l *StringLiteral) expressionNode()      {}
func (l *StringLiteral) TokenLiteral() string { return l.Token.Literal }
func (l *StringLiteral) Pos() (int, int)      { return tokenPos(l.Token) }
func (l *StringLiteral) String() string       { return strconv.Quote(l.Value) }

func (l *BooleanLiteral) expressionNode()      {}
func (l *BooleanLiteral) TokenLiteral() string { return l.Token.Literal }
func (l *BooleanLiteral) Pos() (int, int)      { return tokenPos(l.Token) }
func (l *BooleanLiteral) String() string       { return strconv.FormatBool(l.Value) }

func (l *NullLiteral) expressionNode()      {}
func (l *NullLiteral) TokenLiteral() string { return l.Token.Literal }
func (l *NullLiteral) Pos() (int, int)      { return tokenPos(l.Token) }
func (l *NullLiteral) String() string       { return "null" }

func (l *ListLiteral) expressionNode()      {}
func (l *ListLiteral) TokenLiteral() string { return l.Token.Literal }
func (l *ListLiteral) Pos() (int, int)      { return tokenPos(l.Token) }
func (l *ListLiteral) String() string       { return "[" + joinNodes(l.Elements, ", ") + "]" }

func (l *MapLiteral) expressionNode()      {}
func (l *MapLiteral) TokenLiteral() string { return l.Token.Literal }
func (l *MapLiteral) Pos() (int, int)      { return tokenPos(l.Token) }
func (l *MapLiteral) String() string       { return "{" + joinNodes(l.Pairs, ", ") + "}" }

func (p *MapPair) TokenLiteral() string { return p.Key.TokenLiteral() }
func (p *MapPair) Pos() (int, int)      { return p.Key.Pos() }
func (p *MapPair) String() string       { return str(p.Key) + ": " + str(p.Value) }
