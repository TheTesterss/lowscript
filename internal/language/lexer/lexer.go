/*
Definition of Lexer
New() => Create a lexer instance and returns it
readChar() => move to the next char
peekChar() => returns the next char
peekCharIn(offset int) => returns the char at position + offset
atEOF() => returns true if we reached the file end
TokenizeAll() => returns the tab of tokens from the input
NextToken() returns the full next token (see token constant to check all the treaten token)
skipWhiteSpace() => consumes all the spaces and tabulations before next real character.
skipNewline() => consumes one line break (\n, \r or \r\n) and updates line/column
matchWord(word string) => consumes the next word if it equals word (after spaces), otherwise restores the lexer
skipComment() => consumes a whole comment c(...) (depth counter, \( and \) are not counted), returns false if never closed
readString(quote byte) => consumes an entire string (opener is " or '), decodes escapes, returns the content and if the string is closed also interpolate values and expressions in
readNumber() => consumes a whole number (int/float/hex/octal/binary), returns the literal and TOKEN_INT_VAL, TOKEN_FLOAT_VAL or TOKEN_ILLEGAL
readIdentifier() => consumes a letters/digits/_ sequence and returns it
isLetter/isDigit/isBinaryDigit/isOctalDigit/isHexDigit(ch byte) => character base
*/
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
	queue        []token.Token // for interpolation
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

// Returns true if we reached the end of the file
func (l *Lexer) atEOF() bool {
	return l.position >= len(l.input)
}

// Consume one line: \n, \r or \r\n (counted as a single line)
func (l *Lexer) skipNewline() {
	if l.ch == '\r' && l.peekChar() == '\n' {
		l.readChar()
	}
	l.line++
	l.column = 0
	l.readChar()
}

// Consume the next word if it is exactly word (spaces/tabs allowed) if not matching it restores the lexer state
func (l *Lexer) matchWord(word string) bool {
	saved := *l
	l.skipWhiteSpace()
	if isLetter(l.ch) && l.readIdentifier() == word {
		return true
	}
	*l = saved
	return false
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
	if len(l.queue) > 0 {
		tok := l.queue[0]
		l.queue = l.queue[1:]
		return tok

	}

	var tok token.Token
	l.skipWhiteSpace()

	startLine := l.line
	startCol := l.column

	switch l.ch {
	case '+': // + or +=
		if l.peekChar() == '=' { // += found
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_PLUS_ASSIGN, Line: startLine, Column: startCol}
		} else { // +
			tok = token.Token{Literal: "+", Type: token.TOKEN_PLUS, Line: startLine, Column: startCol}
		}
	case '-': // - or -=
		if l.peekChar() == '=' { // -= found
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_MINUS_ASSIGN, Line: startLine, Column: startCol}
		} else { // -
			tok = token.Token{Literal: "-", Type: token.TOKEN_MINUS, Line: startLine, Column: startCol}
		}
	case '*': // * or +=
		if l.peekChar() == '=' { // *= found
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_MULTIPLY_ASSIGN, Line: startLine, Column: startCol}
		} else { // *
			tok = token.Token{Literal: "*", Type: token.TOKEN_MULTIPLY, Line: startLine, Column: startCol}
		}
	case '/': // / or /=
		if l.peekChar() == '=' { // /= found
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_DIVIDE_ASSIGN, Line: startLine, Column: startCol}
		} else { // /
			tok = token.Token{Literal: "/", Type: token.TOKEN_DIVIDE, Line: startLine, Column: startCol}
		}
	case '%': // % or %=
		if l.peekChar() == '=' { // %= found
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_MODULO_ASSIGN, Line: startLine, Column: startCol}
		} else { // %
			tok = token.Token{Literal: "%", Type: token.TOKEN_MODULO, Line: startLine, Column: startCol}
		}
	case '<': // < || <= || << || <<=
		if l.peekChar() == '<' && l.peekCharIn(2) == '=' { // <<=
			ch := l.ch
			l.readChar()
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(ch) + string(l.ch), Type: token.TOKEN_LSHIFT_ASSIGN, Line: startLine, Column: startCol}
		} else if l.peekChar() == '<' { // <<
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_LSHIFT, Line: startLine, Column: startCol}
		} else if l.peekChar() == '=' { // <=
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_LESS_EQUAL, Line: startLine, Column: startCol}
		} else { // <
			tok = token.Token{Literal: "<", Type: token.TOKEN_LESS, Line: startLine, Column: startCol}
		}
	case '>': // > || >= || >> || >>=
		if l.peekChar() == '>' && l.peekCharIn(2) == '=' { // >>=
			ch := l.ch
			l.readChar()
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(ch) + string(l.ch), Type: token.TOKEN_RSHIFT_ASSIGN, Line: startLine, Column: startCol}
		} else if l.peekChar() == '>' { // >>
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_RSHIFT, Line: startLine, Column: startCol}
		} else if l.peekChar() == '=' { // >=
			ch := l.ch
			l.readChar()
			tok = token.Token{Literal: string(ch) + string(l.ch), Type: token.TOKEN_GREATER_EQUAL, Line: startLine, Column: startCol}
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
		} else {
			tok = token.Token{Literal: ".", Type: token.TOKEN_POINT, Line: startLine, Column: startCol}
		}
	case '\r', '\n': // New lines (consecutive / blank lines are merged in one token)
		for l.ch == '\r' || l.ch == '\n' {
			l.skipNewline()
			l.skipWhiteSpace()
		}
		return token.Token{Type: token.TOKEN_NEWLINE, Literal: "\\n", Line: startLine, Column: startCol}
	case '"', '\'': // strings with interpolation
		return l.readString(startLine, startCol)
	case 0: // EOF
		if l.atEOF() {
			return token.Token{Type: token.TOKEN_EOF, Literal: "EOF", Line: startLine, Column: startCol}
		}
		tok = token.Token{Type: token.TOKEN_ILLEGAL, Literal: `\x00`, Line: startLine, Column: startCol}
	default:
		if isLetter(l.ch) {
			ident := l.readIdentifier()
			if ident == "c" {
				saved := *l
				l.skipWhiteSpace()
				if l.ch == '(' {
					if !l.skipComment() {
						return token.Token{Type: token.TOKEN_ILLEGAL, Literal: "unclosed comment", Line: startLine, Column: startCol}
					}
					return token.Token{Type: token.TOKEN_COMMENT, Literal: "c", Line: startLine, Column: startCol}
				}
				*l = saved
				return token.Token{Type: token.TOKEN_ILLEGAL, Literal: "c", Line: startLine, Column: startCol}
			}

			if ident == "is" && l.matchWord("not") { // "is not" => !=
				return token.Token{Type: token.TOKEN_NOT_EQUAL, Literal: "is not", Line: startLine, Column: startCol}
			}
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
	for l.ch == ' ' || l.ch == '\t' {
		l.readChar()
	}
}

// Consume a whole comment c(...); l.ch is the opening '('.
// ( and ) change the depth, \( and \) (any escaped char) do not. Returns false if the comment is never closed.
func (l *Lexer) skipComment() bool {
	depth := 1
	l.readChar() // consume '('

	for !l.atEOF() {
		switch l.ch {
		case '\\': // escaped char: never counted
			l.readChar()
			if l.atEOF() {
				return false
			}
			if l.ch == '\r' || l.ch == '\n' {
				l.skipNewline()
				continue
			}
		case '\r', '\n':
			l.skipNewline()
			continue
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				l.readChar() // consume the closing ')'
				return true
			}
		}
		l.readChar()
	}

	return false
}

// Read a complete string (l.ch is the opening quote), stops ON the closing quote.
// Escapes \n \t \r \0 \\ \" \' are decoded, any other escape (\(, \$, ...) is kept as written.
// $ or used for interpolation "$score" returns a string with only the value of the score variable.
func (l *Lexer) readString(line int, col int) token.Token {
	quote := l.ch
	var str strings.Builder
	var parts []token.Token
	textLine, textCol := 0, 0 // position of the first char in a part
	interpolated, invalid := false, false

	markText := func() { // Remember starting position of the current part
		if str.Len() == 0 {
			textLine, textCol = l.line, l.column
		}
	}

	flushText := func() { // when a $ is found we split up the string into different parts
		if str.Len() > 0 {
			parts = append(parts, token.Token{Type: token.TOKEN_STRING_VAL, Literal: str.String(), Line: textLine, Column: textCol})
			str.Reset()
		}
	}

	l.readChar() // Consume the quote
	for !l.atEOF() && l.ch != quote {
		switch l.ch {
		case '\\':
			markText()
			l.readChar() // Consume the \
			if l.atEOF() {
				return token.Token{Type: token.TOKEN_ILLEGAL, Literal: "unclosed string", Line: line, Column: col}
			}
			switch l.ch {
			case 'n':
				str.WriteByte('\n')
			case 't':
				str.WriteByte('\t')
			case 'r':
				str.WriteByte('\r')
			case '0':
				str.WriteByte(0)
			case '\\', '"', '\'', '$':
				str.WriteByte(l.ch)
			case '\r', '\n':
				str.WriteByte('\\')
				l.readNewlineInto(&str)
				continue
			default:
				str.WriteByte('\\')
				str.WriteByte(l.ch)
			}
			l.readChar()
		case '$':
			interpolated = true
			dollarLine, dollarCol := l.line, l.column
			l.readChar() // Consume the $
			switch {
			case l.ch == '{': // ${expression}
				flushText()
				tokens, closed := l.readInterpolationExpression(dollarLine, dollarCol)
				if !closed {
					return token.Token{Type: token.TOKEN_ILLEGAL, Literal: "unclosed string", Line: line, Column: col}
				}
				if tokens == nil { /* ${} */
					invalid = true
				}
				parts = append(parts, tokens...)
			case isLetter(l.ch): // $value ; consume all as a brand new token until next space/line break/tabulation
				flushText()
				parts = append(parts, token.Token{Type: token.TOKEN_IDENT, Literal: l.readIdentifier(), Line: dollarLine, Column: dollarCol})
			default:
				invalid = true
			}
		case '\r', '\n':
			markText()
			l.readNewlineInto(&str)
		default:
			markText()
			str.WriteByte(l.ch)
			l.readChar()
		}
	}

	if l.atEOF() {
		return token.Token{Type: token.TOKEN_ILLEGAL, Literal: "unclosed string", Line: line, Column: col}
	}
	endLine, endCol := l.line, l.column
	l.readChar() // Consume closing quote cause not end of file

	if invalid {
		return token.Token{Type: token.TOKEN_ILLEGAL, Literal: "invalid interpolation", Line: line, Column: col}
	}

	if !interpolated {
		return token.Token{Type: token.TOKEN_STRING_VAL, Literal: str.String(), Line: line, Column: col}
	}
	flushText()

	q := string(quote)
	l.queue = append(parts, token.Token{Type: token.TOKEN_INTERPOLATION_END, Literal: q, Line: endLine, Column: endCol})
	return token.Token{Type: token.TOKEN_INTERPOLATION_START, Literal: q, Line: line, Column: col}
}

// Read a ${expression}
func (l *Lexer) readInterpolationExpression(line int, col int) ([]token.Token, bool) {
	l.readChar() // Consume {
	textLine, textCol := l.line, l.column
	start := l.position
	depth := 1

scan:
	for !l.atEOF() {
		switch l.ch {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 { // l.ch is the closing }
				break scan
			}
		case '"', '\'': // A string inside the expression
			q := l.ch
			l.readChar() // Consume the quote
			for !l.atEOF() && l.ch != q {
				if l.ch == '\\' {
					l.readChar()
				}
				if l.ch == '\r' || l.ch == '\n' {
					l.skipNewline()
					continue
				}
				l.readChar()
			}
			if l.atEOF() {
				return nil, false
			}
		case '\r', '\n':
			l.skipNewline()
			continue
		}
		l.readChar()
	}

	if l.atEOF() {
		return nil, false
	}

	expression := l.input[start:l.position]
	closing := token.Token{Type: token.TOKEN_RBRACE, Literal: "}", Line: l.line, Column: l.column}
	l.readChar() // Consume }
	if strings.TrimSpace(expression) == "" {
		return nil, true
	}

	tokens := []token.Token{{Type: token.TOKEN_INTERPOLATION_LBRACE, Literal: "${", Line: line, Column: col}}
	for _, t := range New(expression).TokenizeAll() { // Tokenize all of the interpolized expression to retrieve every tokens.
		if t.Type == token.TOKEN_EOF {
			break // EOF
		}

		if t.Line == 1 {
			t.Column += textCol - 1
		}
		t.Line += textLine - 1
		tokens = append(tokens, t)
	}

	return append(tokens, closing), true
}

// Copy a line break (\n, \r or \r\n) into str and consume it
func (l *Lexer) readNewlineInto(str *strings.Builder) {
	if l.ch == '\r' && l.peekChar() == '\n' {
		str.WriteByte('\r')
		l.readChar()
	}
	str.WriteByte(l.ch)
	l.skipNewline()
}

// Read a number: 42, 3.14, 0x1F, 0b101, 0o17.
// Returns TOKEN_ILLEGAL ("invalid number <text>") when a prefix has no digit (0x)
// or when the number is glued to letters/digits that do not belong to it (0b102, 123abc, 0xG, 1e5).
func (l *Lexer) readNumber() (string, token.TokenType) {
	start := l.position
	tokType := token.TOKEN_INT_VAL

	if l.ch == '0' {
		var valid func(byte) bool
		switch l.peekChar() {
		case 'x', 'X': /* 0x : hexadecimal */
			valid = isHexDigit
		case 'b', 'B': /* 0b : binary */
			valid = isBinaryDigit
		case 'o', 'O': /* 0o : octal */
			valid = isOctalDigit
		}
		if valid != nil {
			l.readChar() // 0
			l.readChar() // x / b / o
			digits := 0
			for valid(l.ch) {
				l.readChar()
				digits++
			}
			if digits == 0 {
				return l.invalidNumber(start)
			}
			return l.endNumber(start, tokType)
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

	return l.endNumber(start, tokType)
}

// A number must not be directly followed by a letter, a digit or _ (0b102, 123abc)
func (l *Lexer) endNumber(start int, tokType token.TokenType) (string, token.TokenType) {
	if isLetter(l.ch) || isDigit(l.ch) {
		return l.invalidNumber(start)
	}
	return l.input[start:l.position], tokType
}

// Consume the rest of the malformed number and returns it as TOKEN_ILLEGAL
func (l *Lexer) invalidNumber(start int) (string, token.TokenType) {
	for isLetter(l.ch) || isDigit(l.ch) {
		l.readChar()
	}
	return "invalid number " + l.input[start:l.position], token.TOKEN_ILLEGAL
}

// Read any int/float/string value
func (l *Lexer) readIdentifier() string {
	start := l.position
	for isDigit(l.ch) || isLetter(l.ch) {
		l.readChar()
	}
	return l.input[start:l.position]
}

func isLetter(ch byte) bool      { return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_' }
func isDigit(ch byte) bool       { return ch >= '0' && ch <= '9' }
func isBinaryDigit(ch byte) bool { return ch == '0' || ch == '1' }
func isOctalDigit(ch byte) bool  { return ch >= '0' && ch <= '7' }
func isHexDigit(ch byte) bool {
	return isDigit(ch) || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
}
