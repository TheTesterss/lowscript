package ast

import (
	"github.com/TheTesterss/bdfd/internal/language/token"
)

// IDENTIFIERS

// Identifier: any name (variables, functions, types, parameters, struct fields...).
// There is no $ anymore: score, print, Point, err in catch(err)...
type Identifier struct {
	Token token.Token // TOKEN_IDENT
	Value string      // "x"
}

func (i *Identifier) expressionNode()      {}
func (i *Identifier) TokenLiteral() string { return i.Token.Literal }
func (i *Identifier) Pos() (int, int)      { return tokenPos(i.Token) }
func (i *Identifier) String() string       { return i.Value }
