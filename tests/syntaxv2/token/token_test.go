//go:build syntaxv2

// Tests de la syntaxe v2 (sans $) pour internal/language/token.
// Lancer : test_v2.bat token
package token_test

import (
	"strings"
	"testing"

	"github.com/TheTesterss/bdfd/internal/language/token"
)

// Tous les mots-clés s'écrivent désormais SANS $ et passent par LookupIdent.
func TestAllKeywordsAreBare(t *testing.T) {
	cases := map[string]token.TokenType{
		// opérateurs-mots
		"in": token.TOKEN_IN, "not": token.TOKEN_NOT, "is": token.TOKEN_EQUAL,
		"and": token.TOKEN_AND, "or": token.TOKEN_OR,
		// littéraux
		"true": token.TOKEN_TRUE, "false": token.TOKEN_FALSE, "null": token.TOKEN_NULL,
		// types
		"int": token.TOKEN_INT, "float": token.TOKEN_FLOAT, "bool": token.TOKEN_BOOL,
		"string": token.TOKEN_STRING, "any": token.TOKEN_ANY, "void": token.TOKEN_VOID,
		"map": token.TOKEN_MAP, "list": token.TOKEN_LIST,
		// déclarations de types
		"type": token.TOKEN_TYPE, "enum": token.TOKEN_ENUM, "struct": token.TOKEN_STRUCT,
		// commentaire : c est réservé, comme if
		"c": token.TOKEN_COMMENT,
		// déclarations
		"func": token.TOKEN_FUNC, "const": token.TOKEN_CONST, "stop": token.TOKEN_STOP,
		"import": token.TOKEN_IMPORT, "export": token.TOKEN_EXPORT,
		// contrôle
		"if": token.TOKEN_IF, "elseif": token.TOKEN_ELSEIF, "else": token.TOKEN_ELSE, "end": token.TOKEN_END,
		"for": token.TOKEN_FOR, "while": token.TOKEN_WHILE, "break": token.TOKEN_BREAK,
		"continue": token.TOKEN_CONTINUE, "switch": token.TOKEN_SWITCH, "case": token.TOKEN_CASE,
		"default": token.TOKEN_DEFAULT, "return": token.TOKEN_RETURN,
		// exceptions & async
		"try": token.TOKEN_TRY, "catch": token.TOKEN_CATCH, "finally": token.TOKEN_FINALLY,
		"throw": token.TOKEN_THROW, "async": token.TOKEN_ASYNC, "await": token.TOKEN_AWAIT,
	}
	for word, want := range cases {
		if got := token.LookupIdent(word); got != want {
			t.Errorf("LookupIdent(%q) = %s, attendu %s", word, got, want)
		}
	}
}

// Mots qui ne sont PLUS des mots-clés (ou ne l'ont jamais été) : simples identifiants.
func TestNonKeywordsAreIdents(t *testing.T) {
	for _, w := range []string{
		"var",            // var() supprimé
		"Enum", "Struct", // sensible à la casse : seuls enum / struct sont des mots-clés
		"print", "score", "Point", "UserID",
	} {
		if got := token.LookupIdent(w); got != token.TOKEN_IDENT {
			t.Errorf("LookupIdent(%q) = %s, attendu IDENT", w, got)
		}
	}
}

func TestKeywordsMapHasNoDollar(t *testing.T) {
	for k := range token.Keywords {
		if strings.Contains(k, "$") {
			t.Errorf("le mot-clé %q contient encore un $", k)
		}
	}
}

func TestKeywordsMapIsComplete(t *testing.T) {
	// 5 opérateurs-mots + 3 littéraux + 8 types + 3 décl. de types
	// + 5 déclarations + 12 contrôle + 6 exceptions/async + c = 43 (même liste que le test ci-dessus)
	if got, want := len(token.Keywords), 43; got != want {
		t.Errorf("token.Keywords contient %d entrées, attendu %d", got, want)
	}
}
