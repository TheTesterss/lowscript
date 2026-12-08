package ast

import (
	"github.com/TheTesterss/bdfd/internal/language/token"
)

// IDENTIFIERS

// Identifier: a name WITHOUT $, only used inside function arguments
// (x in $var[x = 1], a in $func[add;a int], err in $catch[err]...).
type Identifier struct {
	Token token.Token // TOKEN_IDENT
	Value string      // "x"
}

// DollarIdentifier: $x alone, without brackets. The parser can't know if it is a variable read
// or a call without arguments ($time): the resolver decides (see CallExpression).
type DollarIdentifier struct {
	Token token.Token // TOKEN_IDENT_DOLLAR, Literal "$x"
	Value string      // name WITHOUT the $: "x", so it matches the Identifier declared by $var[x = 1]
}

func (i *Identifier) expressionNode()      {}
func (i *Identifier) TokenLiteral() string { return i.Token.Literal }
func (i *Identifier) Pos() (int, int)      { return tokenPos(i.Token) }
func (i *Identifier) String() string       { return i.Value }

func (d *DollarIdentifier) expressionNode()      {}
func (d *DollarIdentifier) TokenLiteral() string { return d.Token.Literal }
func (d *DollarIdentifier) Pos() (int, int)      { return tokenPos(d.Token) }
func (d *DollarIdentifier) String() string       { return "$" + d.Value }
