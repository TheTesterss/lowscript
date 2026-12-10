package ast

import (
	"strconv"
	"strings"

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

type ListLiteral struct { // [1; 2; 3]
	Token    token.Token // [
	Elements []Expression
}

type MapLiteral struct { // {"a": 1; "b": 2}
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
func (l *StringLiteral) String() string       { return quoteText(l.Value) }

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
func (l *ListLiteral) String() string       { return "[" + joinNodes(l.Elements, "; ") + "]" }

func (l *MapLiteral) expressionNode()      {}
func (l *MapLiteral) TokenLiteral() string { return l.Token.Literal }
func (l *MapLiteral) Pos() (int, int)      { return tokenPos(l.Token) }
func (l *MapLiteral) String() string       { return "{" + joinNodes(l.Pairs, "; ") + "}" }

func (p *MapPair) TokenLiteral() string { return p.Key.TokenLiteral() }
func (p *MapPair) Pos() (int, int)      { return p.Key.Pos() }
func (p *MapPair) String() string       { return str(p.Key) + ": " + str(p.Value) }

// "Hello $name!" or "Total: ${price * qty}"
// $name gives an *Identifier, ${expr} gives any Expression (call, operation, field...).
type InterpolatedString struct {
	Token token.Token  // TOKEN_INTERPOLATION_START
	Parts []Expression // *StringLiteral (text) and interpolated expressions, in source order
}

func (l *InterpolatedString) expressionNode()      {}
func (l *InterpolatedString) TokenLiteral() string { return l.Token.Literal }
func (l *InterpolatedString) Pos() (int, int)      { return tokenPos(l.Token) }

// Text is escaped ($ => \$), a name is written $name, anything else ${expr}.
// A name directly followed by a letter, digit or _ is written ${name} ("${a}bc", not "$abc").
func (l *InterpolatedString) String() string {
	var b strings.Builder
	b.WriteByte('"')
	for i, p := range l.Parts {
		switch v := p.(type) {
		case *StringLiteral:
			q := quoteText(v.Value)
			b.WriteString(q[1 : len(q)-1])
		case *Identifier:
			if i+1 < len(l.Parts) && startsWithNameChar(l.Parts[i+1]) {
				writeExpr(&b, v.Value)
			} else {
				b.WriteByte('$')
				b.WriteString(v.Value)
			}
		default:
			writeExpr(&b, str(p))
		}
	}
	b.WriteByte('"')
	return b.String()
}

// writes ${expr}
func writeExpr(b *strings.Builder, expr string) {
	b.WriteString("${")
	b.WriteString(expr)
	b.WriteByte('}')
}

// true if n is a text part starting with a letter, a digit or _
func startsWithNameChar(n Expression) bool {
	s, ok := n.(*StringLiteral)
	if !ok || s.Value == "" {
		return false
	}
	c := s.Value[0]
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

// strconv.Quote + $ escaped as \$
func quoteText(s string) string { return strings.ReplaceAll(strconv.Quote(s), "$", `\$`) }
