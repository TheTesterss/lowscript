package ast

import (
	"reflect"
	"strings"

	"github.com/TheTesterss/bdfd/internal/language/token"
)

// position of a token
func tokenPos(t token.Token) (int, int) { return t.Line, t.Column }

// true for a nil interface AND for a typed nil pointer stored in an interface
func isNil(n Node) bool {
	if n == nil {
		return true
	}
	v := reflect.ValueOf(n)
	return v.Kind() == reflect.Pointer && v.IsNil()
}

// String() that tolerates missing children
func str(n Node) string {
	if isNil(n) {
		return ""
	}
	return n.String()
}

// String() of every node, joined with sep
func joinNodes[T Node](nodes []T, sep string) string {
	parts := make([]string, 0, len(nodes))
	for _, n := range nodes {
		parts = append(parts, str(n))
	}
	return strings.Join(parts, sep)
}

// Body of a block, indented with one tab and followed by a line break ("" if empty)
func indentBlock(b *BlockStatement) string {
	if b == nil || len(b.Statements) == 0 {
		return ""
	}
	lines := strings.Split(b.String(), "\n")
	for i, l := range lines {
		if l != "" {
			lines[i] = "\t" + l
		}
	}
	return strings.Join(lines, "\n") + "\n"
}
