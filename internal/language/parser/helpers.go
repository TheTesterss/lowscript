package parser

import(
	"github.com/TheTesterss/bdfd/internal/language/token"
)

func (p *Parser) nextToken() { // Move from 1 token
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

func (p *Parser) curTokenIs(t token.TokenType) bool { // Compare curToken type with the given type
	return p.curToken.Type == t
}

func (p *Parser) peekTokenIs(t token.TokenType) bool { // Compare peekToken type with the given type
	return p.peekToken.Type == t
}

func (p *Parser) expectPeek(t token.TokenType) bool { // Check if next token is what we suppose it to be, otherwise add an error to p.errors
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	}
	p.peekError(t)
	return false
}

func (p *Parser) skipNewLines() { // Skip every new line tokens
	for p.curTokenIs(token.TOKEN_NEWLINE) {
		p.nextToken()
	}
}