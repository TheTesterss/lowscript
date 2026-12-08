package lexer

import (
	"strings"

	"github.com/TheTesterss/bdfd/internal/language/token"
)

type Lexer struct {
	position     int    // ch index in input
	nextPosition int    // position + 1
	input        string // full file content
	ch           byte   // current char
	line         int
	column       int
}

// Initialize a new lexer
func New(input string) *Lexer {
	l := &Lexer{
		input:  input,
		line:   1,
		column: 0,
	}
	l.readChar()
	return l
}

// Read the next char & move from 1
func (l *Lexer) readChar() {
	if l.nextPosition >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.nextPosition]
	}
	l.position = l.nextPosition
	l.nextPosition++
	l.column++
}

// Read the char position+1
func (l *Lexer) peekChar() byte {
	if l.nextPosition >= len(l.input) {
		return 0
	}
	return l.input[l.nextPosition]
}

// Read the char position+offset
func (l *Lexer) peekCharIn(offset int) byte {
	pos := l.position + offset
	if pos >= len(l.input) {
		return 0
	}
	return l.input[pos]
}

func (l *Lexer) TokenizeAll() []token.Token {
	var tokens []token.Token
	for {
		tok := l.NextToken()
		tokens = append(tokens, tok)
		if tok.Type == token.TOKEN_EOF {
			break
		}
	}
	return tokens
}

// Read every tokens from the input
func (l *Lexer) NextToken() token.Token {
	var tok token.Token
	l.skipWhiteSpace()

	startLine := l.line
	startCol := l.column

	// TODO: Treat comments

	switch l.ch {
	case '+': // + or +=
		if l.peekChar() == '=' { // += found
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_EQUAL, Line: startLine, Column: startCol}
		} else { // +
			tok = token.Token{Literal: "+", Type: token.TOKEN_ASSIGN, Line: startLine, Column: startCol}
		}
	case '-': // - or -=
		if l.peekChar() == '=' { // -= found
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_EQUAL, Line: startLine, Column: startCol}
		} else { // -
			tok = token.Token{Literal: "-", Type: token.TOKEN_ASSIGN, Line: startLine, Column: startCol}
		}
	case '*': // * or +=
		if l.peekChar() == '=' { // *= found
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_EQUAL, Line: startLine, Column: startCol}
		} else { // *
			tok = token.Token{Literal: "*", Type: token.TOKEN_ASSIGN, Line: startLine, Column: startCol}
		}
	case '/': // / or /=
		if l.peekChar() == '=' { // /= found
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_EQUAL, Line: startLine, Column: startCol}
		} else { // /
			tok = token.Token{Literal: "/", Type: token.TOKEN_ASSIGN, Line: startLine, Column: startCol}
		}
	case '%': // % or %=
		if l.peekChar() == '=' { // %= found
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_EQUAL, Line: startLine, Column: startCol}
		} else { // %
			tok = token.Token{Literal: "%", Type: token.TOKEN_ASSIGN, Line: startLine, Column: startCol}
		}
	case '<': // < || <= || << || <<=
		if l.peekChar() == '=' { // <=
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_LESS_EQUAL, Line: startLine, Column: startCol}
		} else if l.peekChar() == '<' { // <<
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_LSHIFT, Line: startLine, Column: startCol}
		} else if l.peekChar() == '<' && l.peekCharIn(2) == '=' { // <<=
			ch := l.ch
			l.readChar()
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(ch) + string(l.ch), Type: token.TOKEN_LSHIFT, Line: startLine, Column: startCol}
		} else { // <
			tok = token.Token{Literal: "<", Type: token.TOKEN_LESS, Line: startLine, Column: startCol}
		}
	case '>': // > || >= || >> || >>=
		if l.peekChar() == '=' { // >=
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_GREATER_EQUAL, Line: startLine, Column: startCol}
		} else if l.peekChar() == '>' { // >>
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_RSHIFT, Line: startLine, Column: startCol}
		} else if l.peekChar() == '>' && l.peekCharIn(2) == '=' { // >>=
			ch := l.ch
			l.readChar()
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(ch) + string(l.ch), Type: token.TOKEN_RSHIFT_ASSIGN, Line: startLine, Column: startCol}
		} else { // >
			tok = token.Token{Literal: ">", Type: token.TOKEN_GREATER, Line: startLine, Column: startCol}
		}
	case '=': // = or ==
		if l.peekChar() == '=' { // == found
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_EQUAL, Line: startLine, Column: startCol}
		} else { // =
			tok = token.Token{Literal: "=", Type: token.TOKEN_ASSIGN, Line: startLine, Column: startCol}
		}
	case '!': // ! or !=
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_NOT_EQUAL, Line: startLine, Column: startCol}
		} else { // !
			tok = token.Token{Literal: "!", Type: token.TOKEN_NOT, Line: startLine, Column: startCol}
		}
	case '&': // & or &&
		if l.peekChar() == '&' {
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_AND, Line: startLine, Column: startCol}
		} else { // &
			tok = token.Token{Literal: "&", Type: token.TOKEN_BITWISE_AND, Line: startLine, Column: startCol}
		}
	case '|': // | or ||
		if l.peekChar() == '|' {
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_OR, Line: startLine, Column: startCol}
		} else { // |
			tok = token.Token{Literal: "|", Type: token.TOKEN_BITWISE_OR, Line: startLine, Column: startCol}
		}
	case '^': // ^
		tok = token.Token{Literal: "^", Type: token.TOKEN_BITWISE_XOR, Line: startLine, Column: startCol}
	case '[': // [
		tok = token.Token{Literal: "[", Type: token.TOKEN_LBRACKET, Line: startLine, Column: startCol}
	case ']': // ]
		tok = token.Token{Literal: "]", Type: token.TOKEN_RBRACKET, Line: startLine, Column: startCol}
	case '(': // (
		tok = token.Token{Literal: "(", Type: token.TOKEN_LPARENTHESE, Line: startLine, Column: startCol}
	case ')': // )
		tok = token.Token{Literal: ")", Type: token.TOKEN_RPARENTHESE, Line: startLine, Column: startCol}
	case '{': // {
		tok = token.Token{Literal: "{", Type: token.TOKEN_LBRACE, Line: startLine, Column: startCol}
	case '}': // }
		tok = token.Token{Literal: "}", Type: token.TOKEN_RBRACE, Line: startLine, Column: startCol}
	case ':': // :
		tok = token.Token{Literal: ":", Type: token.TOKEN_COLON, Line: startLine, Column: startCol}
	case ';': // ;
		tok = token.Token{Literal: ";", Type: token.TOKEN_SEMICOLON, Line: startLine, Column: startCol}
	case ',': // ,
		tok = token.Token{Literal: ",", Type: token.TOKEN_COMMA, Line: startLine, Column: startCol}
	case '.': // . or ...
		if l.peekChar() == '.' && l.peekCharIn(2) == '.' { // ...
			l.readChar()
			l.readChar()
			tok = token.Token{Literal: "...", Type: token.TOKEN_ELLIPSIS, Line: startLine, Column: startCol}
		}
		tok = token.Token{Literal: ".", Type: token.TOKEN_POINT, Line: startLine, Column: startCol}
	case '"', '\'': // strings
		str, closed := l.readString(l.ch)
		if !closed {
			return token.Token{Type: token.TOKEN_ILLEGAL, Literal: "unclosed string", Line: startLine, Column: startCol}
		}
		return token.Token{Type: token.TOKEN_STRING_VAL, Literal: str, Line: startLine, Column: startCol}
	case '$': // functions & variables & keywords
		l.readChar() // consume "$"
		if !isLetter(l.ch) {
			return token.Token{Type: token.TOKEN_ILLEGAL, Literal: "$", Line: startLine, Column: startCol}
		}

		ident := l.readIdentifier()
		if ident == "c" && l.ch == '[' {
			if !l.skipComment() {
				return token.Token{Type: token.TOKEN_ILLEGAL, Literal: "unclosed comment", Line: startLine, Column: startCol}
			}
		}

		tokType := token.LookupIdent(ident)
		return token.Token{Type: tokType, Literal: "$" + ident, Line: startLine, Column: startCol}
	case 0:
		return token.Token{Type: token.TOKEN_EOF, Literal: "EOF", Line: startLine, Column: startCol}
	default:
		if isLetter(l.ch) {
			ident := l.readIdentifier()
			tokType := token.LookupIdent(ident)
			return token.Token{Type: tokType, Literal: ident, Line: startLine, Column: startCol}
		} else if isDigit(l.ch) {
			literal, tokType := l.readNumber()
			return token.Token{Type: tokType, Literal: literal, Line: startLine, Column: startCol}
		} else {
			tok = token.Token{Type: token.TOKEN_ILLEGAL, Literal: string(l.ch), Line: startLine, Column: startCol}
		}
	}

	l.readChar()
	return tok
}

// Skip every useless chars
func (l *Lexer) skipWhiteSpace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\r' || l.ch == '\n' {
		if l.ch == '\n' {
			l.line++
			l.column = 0
		}
		l.readChar()
	}
}

// Skip every character that counts after a comment is open (includes depth counter)
func (l *Lexer) skipComment() bool {
	depth := 1
	l.readChar()
	
	for depth > 0 && l.ch != 0 { // Still inside of the file
		if l.ch != '\\' {
			l.readChar()
			if l.ch == 0 { // End of file
				return false
			}

			if l.ch == '\n' {
				l.line++
				l.column = 0
			}

			l.readChar()
			continue
		}

		switch(l.ch) {
		case '[':
			depth++
		case ']':
			depth--
		case '\n':
			l.line++
			l.column=0
		}
	}

	return true
}

// Read a complete string and returns the content of it and the closure state
func (l *Lexer) readString(quote byte) (string, bool) {
	var str strings.Builder
	l.readChar()

	for l.ch != quote && l.ch != 0 { // Still inside of the file
		if l.ch == '\\' {
			str.WriteByte(l.ch)
			l.readChar()
			if l.ch == 0 { // Still inside of the file
				return str.String(), false
			}
			str.WriteByte(l.ch)
			l.readChar()
			continue
		}

		if l.ch == '\n' {
			l.line++
			l.column = 0
		}

		str.WriteByte(l.ch)
		l.readChar()
	}

	if l.ch == 0 { // Still inside of the file
		return str.String(), false
	}

	return str.String(), true
}

// Read a number on different format (hex, binary, octal, float, int)
func (l *Lexer) readNumber() (string, token.TokenType) {
	start := l.position
	tokType := token.TOKEN_INT_VAL

	if l.ch == '0' {
		switch l.peekChar() {
		case 'x', 'X': // 0x : une valeur hexadécimale
			l.readChar()
			l.readChar()
			for isHexDigit(l.ch) {
				l.readChar()
			}
			return l.input[start:l.position], tokType
		case 'b', 'B': // 0b : une valeur binaire
			l.readChar()
			l.readChar()
			for isBinaryDigit(l.ch) {
				l.readChar()
			}
			return l.input[start:l.position], tokType
		case 'o', 'O': // 0o : une valeur octale
			l.readChar()
			l.readChar()
			for isOctalDigit(l.ch) {
				l.readChar()
			}
			return l.input[start:l.position], tokType
		}
	}

	for isDigit(l.ch) {
		l.readChar()
	}

	if l.ch == '.' && isDigit(l.peekChar()) {
		tokType = token.TOKEN_FLOAT_VAL
		l.readChar()
		for isDigit(l.ch) {
			l.readChar()
		}
	}

	return l.input[start:l.position], tokType
}

// Read any int/float/string value
func (l *Lexer) readIdentifier() string {
	start := l.position
	for isDigit(l.ch) || isLetter(l.ch) {
		l.readChar()
	}
	return l.input[start:l.position]
}

func isLetter(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func isBinaryDigit(ch byte) bool {
	return ch == '0' || ch == '1'
}

func isOctalDigit(ch byte) bool {
	return ch >= '0' && ch <= '7'
}

func isHexDigit(ch byte) bool {
	return isDigit(ch) || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
}
