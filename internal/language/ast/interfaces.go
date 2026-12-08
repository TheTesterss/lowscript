package ast

// INTERFACES
type Node interface {
	TokenLiteral() string // literal of the token that starts the node
	String() string       // canonical source form (debug / tests)
	Pos() (line, col int) // position of the node in the source (for error messages)
}

type Statement interface {
	Node
	statementNode()
}

type Expression interface {
	Node
	expressionNode()
}
