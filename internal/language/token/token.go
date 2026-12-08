package token

import "fmt"

type TokenType string // constant under
type Token struct {
	Literal string    // content of the token
	Type    TokenType // constant under
	Line    int
	Column  int
}

func (t Token) String() string {
	return fmt.Sprintf("Token(%s, %q, L%d:C%d)", t.Type, t.Literal, t.Line, t.Column)
}

/* TokenTypes */
const (
	// BASES
	TOKEN_IDENT            TokenType = "IDENT"
	TOKEN_IDENT_DOLLAR     TokenType = "$IDENT"
	TOKEN_EOF              TokenType = "EOF"
	TOKEN_ILLEGAL          TokenType = "ILLEGAL"
	TOKEN_COMMENT          TokenType = "COMMENT"
	/*
		$c[ [] is not valid, when first bracket is detected a depth counter is set to 0. First left bracket coming is
		increasing the count to 1 then the closing bracket sets it to 0 and the rest of the file (before another closing
		bracket) is all consumed and risk to break your folder. To not increase the counter while using a [, use \[
		it basically avoid the counter to increase
		$c[ \[] is valid.
	*/

	// TYPES
	TOKEN_INT    TokenType = "INT"
	TOKEN_STRING TokenType = "STRING"
	TOKEN_BOOL   TokenType = "BOOL"
	TOKEN_FLOAT  TokenType = "FLOAT"
	TOKEN_VOID   TokenType = "VOID"
	TOKEN_ANY    TokenType = "ANY"

	// LITERAL VALUES
	TOKEN_INT_VAL    TokenType = "INT_VAL"
	TOKEN_STRING_VAL TokenType = "STRING_VAL"
	TOKEN_FLOAT_VAL  TokenType = "FLOAT_VAL"
	TOKEN_TRUE       TokenType = "TRUE"
	TOKEN_FALSE      TokenType = "FALSE"
	TOKEN_NULL       TokenType = "NULL"

	// CHARS
	TOKEN_LBRACKET    TokenType = "["
	TOKEN_RBRACKET    TokenType = "]"
	TOKEN_LPARENTHESE TokenType = "("
	TOKEN_RPARENTHESE TokenType = ")"
	TOKEN_LBRACE      TokenType = "{"
	TOKEN_RBRACE      TokenType = "}"
	TOKEN_COMMA       TokenType = ","
	TOKEN_COLON       TokenType = ":"
	TOKEN_SEMICOLON   TokenType = ";"
	TOKEN_POINT       TokenType = "."
	TOKEN_ELLIPSIS    TokenType = "..."

	// OPERATORS & ASSIGNMENT OPERATORS
	TOKEN_PLUS            TokenType = "+"
	TOKEN_MINUS           TokenType = "-"
	TOKEN_MULTIPLY        TokenType = "*"
	TOKEN_DIVIDE          TokenType = "/"
	TOKEN_MODULO          TokenType = "%"
	TOKEN_LSHIFT          TokenType = "<<"
	TOKEN_RSHIFT          TokenType = ">>"
	TOKEN_ASSIGN          TokenType = "="
	TOKEN_PLUS_ASSIGN     TokenType = "+="
	TOKEN_MINUS_ASSIGN    TokenType = "-="
	TOKEN_MULTIPLY_ASSIGN TokenType = "*="
	TOKEN_DIVIDE_ASSIGN   TokenType = "/="
	TOKEN_MODULO_ASSIGN   TokenType = "%="
	TOKEN_LSHIFT_ASSIGN   TokenType = "<<="
	TOKEN_RSHIFT_ASSIGN   TokenType = ">>="

	// COMPARISON
	TOKEN_EQUAL         TokenType = "=="
	TOKEN_NOT_EQUAL     TokenType = "!="
	TOKEN_GREATER       TokenType = ">"
	TOKEN_LESS          TokenType = "<"
	TOKEN_GREATER_EQUAL TokenType = ">="
	TOKEN_LESS_EQUAL    TokenType = "<="

	// BOOLEAN OPERATORS
	TOKEN_AND         TokenType = "&&"
	TOKEN_OR          TokenType = "||"
	TOKEN_NOT         TokenType = "!"
	TOKEN_BITWISE_AND TokenType = "&"
	TOKEN_BITWISE_OR  TokenType = "|"
	TOKEN_BITWISE_XOR TokenType = "^"

	// STRUCTURES & DECLARATIONS
	TOKEN_STRUCT TokenType = "STRUCT"
	TOKEN_FUNC   TokenType = "FUNC"
	TOKEN_STOP   TokenType = "STOP"
	TOKEN_ENUM   TokenType = "ENUM"
	TOKEN_CONST  TokenType = "CONST"
	TOKEN_VAR    TokenType = "VAR"
	TOKEN_IMPORT TokenType = "IMPORT"
	TOKEN_EXPORT TokenType = "EXPORT"

	// KEYWORDS
	TOKEN_IF       TokenType = "IF"
	TOKEN_ELSEIF   TokenType = "ELSEIF"
	TOKEN_ELSE     TokenType = "ELSE"
	TOKEN_FOR      TokenType = "FOR"
	TOKEN_WHILE    TokenType = "WHILE"
	TOKEN_IN       TokenType = "IN"
	TOKEN_BREAK    TokenType = "BREAK"
	TOKEN_CONTINUE TokenType = "CONTINUE"
	TOKEN_SWITCH   TokenType = "SWITCH"
	TOKEN_CASE     TokenType = "CASE"
	TOKEN_DEFAULT  TokenType = "DEFAULT"
	TOKEN_RETURN   TokenType = "RETURN"
	TOKEN_END      TokenType = "END"

	// ASYNC & EXCEPTIONS
	TOKEN_TRY     TokenType = "TRY"
	TOKEN_CATCH   TokenType = "CATCH"
	TOKEN_FINALLY TokenType = "FINALLY"
	TOKEN_THROW   TokenType = "THROW"
	TOKEN_ASYNC   TokenType = "ASYNC"
	TOKEN_AWAIT   TokenType = "AWAIT"
)

var Keywords = map[string]TokenType{
	"c": TOKEN_COMMENT,
	"int": TOKEN_INT,
	"string": TOKEN_STRING,
	"bool": TOKEN_BOOL,
	"float": TOKEN_FLOAT,
	"void": TOKEN_VOID,
	"any": TOKEN_ANY,
	"struct": TOKEN_STRUCT,
	"stop": TOKEN_STOP,
	"enum": TOKEN_ENUM,
	"true": TOKEN_TRUE,
	"false": TOKEN_FALSE,
	"null": TOKEN_NULL,
	"import": TOKEN_IMPORT,
	"export": TOKEN_EXPORT,
	"var": TOKEN_VAR,
	"const": TOKEN_CONST,
	"if": TOKEN_IF,
	"elseif": TOKEN_ELSEIF,
	"else": TOKEN_ELSE,
	"end": TOKEN_END,
	"for": TOKEN_FOR,
	"while": TOKEN_WHILE,
	"in": TOKEN_IN,
	"break": TOKEN_BREAK,
	"continue": TOKEN_CONTINUE,
	"switch": TOKEN_SWITCH,
	"case": TOKEN_CASE,
	"default": TOKEN_DEFAULT,
	"func": TOKEN_FUNC,
	"return": TOKEN_RETURN,
	"try": TOKEN_TRY,
	"catch": TOKEN_CATCH,
	"finally": TOKEN_FINALLY,
	"throw": TOKEN_THROW,
	"async": TOKEN_ASYNC,
	"await": TOKEN_AWAIT,
}

// Checks if ident is in keywords, if not returns IDENT_DOLLAR token
func LookupIdent(ident string) TokenType {
	if tok, ok := Keywords[ident]; ok {
		return tok
	}
	return TOKEN_IDENT_DOLLAR
}