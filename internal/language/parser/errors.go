package parser

import(
	"fmt"

	"github.com/TheTesterss/bdfd/internal/language/token"
)

func (p *Parser) Errors() []string {
	return p.errors
}

func (p *Parser) peekError(t token.TokenType) {
	msg := fmt.Sprintf("L%d:C%d : %q : Expected token '%s', got '%s'",
				p.curToken.Line, p.curToken.Column, p.curToken.Literal, t, p.curToken.Type)
	p.errors = append(p.errors, msg)
}

func (p *Parser) prefixParseFnError(t token.TokenType) {
	msg := fmt.Sprintf("L%d:C%d : %q : '%s' token shouldn't be used to start an expression",
				p.curToken.Line, p.curToken.Column, p.curToken.Literal, t)
	p.errors = append(p.errors, msg)
}