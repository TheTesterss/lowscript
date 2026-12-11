package parser

import (
	"github.com/TheTesterss/bdfd/internal/language/token"
)

type Precedence int
const(
	_ Precedence = iota // 0 is lowest precedence
	LOWEST
	OR // or, ||
	AND // and, &&
	EQUALS // ==, !=, is, is not
	LESSGREATER // >, <, >=, <=
	SUM // +, -
	PRODUCT // *, /, %
	PREFIX // -X, !X, not X
	CALL // myFunc(X), myFunc(X)(Y)
	INDEX // myList[0], myMap["key"]
)

var precedences = map[token.TokenType]Precedence{
	token.TOKEN_OR: OR,
	token.TOKEN_AND: AND,
	token.TOKEN_EQUAL: EQUALS,
	token.TOKEN_NOT_EQUAL: EQUALS,
	token.TOKEN_LESS: LESSGREATER,
	token.TOKEN_LESS_EQUAL: LESSGREATER,
	token.TOKEN_GREATER: LESSGREATER,
	token.TOKEN_GREATER_EQUAL: LESSGREATER,
	token.TOKEN_PLUS: SUM,
	token.TOKEN_MINUS: SUM,
	token.TOKEN_MULTIPLY: PRODUCT,
	token.TOKEN_DIVIDE: PRODUCT,
	token.TOKEN_MODULO: PRODUCT,
	token.TOKEN_ELLIPSIS: CALL,
	token.TOKEN_LPARENTHESE: CALL,
	token.TOKEN_LBRACKET: INDEX,
	token.TOKEN_POINT: INDEX,
}

func (p *Parser) curPrecedence() Precedence {
	if p, ok := precedences[p.curToken.Type]; ok {
		return p
	}
	return LOWEST
}

func (p *Parser) peekPrecedence() Precedence {
	if p, ok := precedences[p.peekToken.Type]; ok {
		return p
	}
	return LOWEST
}