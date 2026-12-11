package parser

import (
	"github.com/TheTesterss/bdfd/internal/language/ast"
	"github.com/TheTesterss/bdfd/internal/language/lexer"
	"github.com/TheTesterss/bdfd/internal/language/token"
)

type Parser struct {
	l *lexer.Lexer
	errors []string // errors encountered during parsing (stocked for compiling errors listing)

	curToken token.Token // current token being parsed
	peekToken token.Token // next token to be parsed

	prefixParseFns map[token.TokenType]prefixParseFn // functions to parse prefix expressions
	infixParseFns map[token.TokenType]infixParseFn // functions to parse infix expressions
}

type(
	prefixParseFn func() ast.Expression
	infixParseFn func(ast.Expression) ast.Expression
)

func New (l *lexer.Lexer) *Parser {
	p := &Parser{ // Default setup
		l: l,
		errors: []string{},
	}

	// Register parsing functions for prefix expressions
	p.prefixParseFns = make(map[token.TokenType]prefixParseFn)

	// Register parsing functions for infix expressions
	p.infixParseFns = make(map[token.TokenType]infixParseFn)
	

	p.nextToken()
	p.nextToken() // Initialize curToken and peekToken

	return p
}

func (p *Parser) ParseProgram() *ast.Program {
	prog := &ast.Program{
		Statements: []ast.Statement{},
	}

	for p.curToken.Type != token.TOKEN_EOF { // While not end of file
		p.skipNewLines()
		stmt := p.parseStatement()
		if stmt != nil {
			prog.Statements = append(prog.Statements, stmt)
		}
		p.nextToken()
	}

	return prog
}