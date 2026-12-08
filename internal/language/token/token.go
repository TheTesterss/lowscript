/*
Definition of token
List of all available tokens
Token.String() => print a string equivalent of the token values
LookupIdent(ident string) => token of a word written without $ (TOKEN_IDENT if not in Keywords)
LookupDollarIdent(ident string) => token of a word written with $, ident given without the $ (TOKEN_IDENT_DOLLAR if not in DollarKeywords)
Keywords map: words written WITHOUT $ (in, not, is, and, or, true, false, null, any, void, int, float, bool, string, map)
DollarKeywords map: words written WITH $ ($c, $var, $if, $func, ...)
int, float, string, bool and any are in both maps: bare "int" is a type (TOKEN_INT), "$int" declares a variable (TOKEN_VAR_INT)
*/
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
	TOKEN_IDENT        TokenType = "IDENT"
	TOKEN_IDENT_DOLLAR TokenType = "$IDENT"
	TOKEN_EOF          TokenType = "EOF"
	TOKEN_ILLEGAL      TokenType = "ILLEGAL"
	TOKEN_NEWLINE      TokenType = "\\n"
	TOKEN_COMMENT      TokenType = "COMMENT"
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
	TOKEN_MAP    TokenType = "MAP" // map[string]int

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
	TOKEN_EQUAL         TokenType = "==" // is
	TOKEN_NOT_EQUAL     TokenType = "!=" // is not
	TOKEN_GREATER       TokenType = ">"
	TOKEN_LESS          TokenType = "<"
	TOKEN_GREATER_EQUAL TokenType = ">="
	TOKEN_LESS_EQUAL    TokenType = "<="

	// BOOLEAN OPERATORS
	TOKEN_AND         TokenType = "&&" // and
	TOKEN_OR          TokenType = "||" // or
	TOKEN_NOT         TokenType = "!"  // not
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
	// Typed declarations: $int[a = 0] is a shorter $var[a int = 0]
	TOKEN_VAR_INT    TokenType = "VAR_INT"
	TOKEN_VAR_FLOAT  TokenType = "VAR_FLOAT"
	TOKEN_VAR_STRING TokenType = "VAR_STRING"
	TOKEN_VAR_BOOL   TokenType = "VAR_BOOL"
	TOKEN_VAR_ANY    TokenType = "VAR_ANY"
	TOKEN_IMPORT     TokenType = "IMPORT"
	TOKEN_EXPORT     TokenType = "EXPORT"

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

// Keywords written WITHOUT $. "$true" is not a keyword: it is lexed as TOKEN_IDENT_DOLLAR.
// Exception: int, float, string, bool, any also exist with $ (typed declarations, see DollarKeywords).
var Keywords = map[string]TokenType{
	"in":     TOKEN_IN,
	"not":    TOKEN_NOT,
	"is":     TOKEN_EQUAL, // "is not" is merged into TOKEN_NOT_EQUAL by the lexer
	"and":    TOKEN_AND,
	"or":     TOKEN_OR,
	"true":   TOKEN_TRUE,
	"false":  TOKEN_FALSE,
	"null":   TOKEN_NULL,
	"any":    TOKEN_ANY,
	"void":   TOKEN_VOID,
	"int":    TOKEN_INT,
	"float":  TOKEN_FLOAT,
	"bool":   TOKEN_BOOL,
	"string": TOKEN_STRING,
	"map":    TOKEN_MAP,
}

// Keywords written WITH $ (key given without the $). A bare "if" or "c" is lexed as TOKEN_IDENT.
var DollarKeywords = map[string]TokenType{
	"c":        TOKEN_COMMENT,
	"struct":   TOKEN_STRUCT,
	"stop":     TOKEN_STOP,
	"enum":     TOKEN_ENUM,
	"import":   TOKEN_IMPORT,
	"export":   TOKEN_EXPORT,
	"var":      TOKEN_VAR,
	"const":    TOKEN_CONST,
	"int":      TOKEN_VAR_INT, // $int is a declaration, bare int is a type
	"float":    TOKEN_VAR_FLOAT,
	"string":   TOKEN_VAR_STRING,
	"bool":     TOKEN_VAR_BOOL,
	"any":      TOKEN_VAR_ANY,
	"if":       TOKEN_IF,
	"elseif":   TOKEN_ELSEIF,
	"else":     TOKEN_ELSE,
	"end":      TOKEN_END,
	"for":      TOKEN_FOR,
	"while":    TOKEN_WHILE,
	"break":    TOKEN_BREAK,
	"continue": TOKEN_CONTINUE,
	"switch":   TOKEN_SWITCH,
	"case":     TOKEN_CASE,
	"default":  TOKEN_DEFAULT,
	"func":     TOKEN_FUNC,
	"return":   TOKEN_RETURN,
	"try":      TOKEN_TRY,
	"catch":    TOKEN_CATCH,
	"finally":  TOKEN_FINALLY,
	"throw":    TOKEN_THROW,
	"async":    TOKEN_ASYNC,
	"await":    TOKEN_AWAIT,
}

// Token of a word written without $: keyword or TOKEN_IDENT
func LookupIdent(ident string) TokenType {
	if tok, ok := Keywords[ident]; ok {
		return tok
	}
	return TOKEN_IDENT
}

// Token of a word written with $ (ident given without the $): keyword or TOKEN_IDENT_DOLLAR
func LookupDollarIdent(ident string) TokenType {
	if tok, ok := DollarKeywords[ident]; ok {
		return tok
	}
	return TOKEN_IDENT_DOLLAR
}
