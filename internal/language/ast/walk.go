package ast

// Walk visits node, then its children depth-first in source order.
// If fn returns false, the children of that node are skipped (the walk goes on with its siblings).
// nil children (missing else, value-less declaration...) are ignored.
//
//	ast.Walk(prog, func(n ast.Node) bool {
//		if call, ok := n.(*ast.CallExpression); ok {
//			fmt.Println(call.Function)
//		}
//		return true
//	})
func Walk(node Node, fn func(Node) bool) {
	if isNil(node) || !fn(node) {
		return
	}

	switch n := node.(type) {
	// statements
	case *Program:
		walkList(n.Statements, fn)
	case *BlockStatement:
		walkList(n.Statements, fn)
	case *AssignStatement:
		walkList(n.Targets, fn)
		walkList(n.Values, fn)
	case *ConstStatement:
		walkList(n.Targets, fn)
		walkList(n.Values, fn)
	case *DeclTarget:
		Walk(n.Name, fn)
	case *TypeStatement:
		Walk(n.Name, fn)
		Walk(n.Definition, fn)
	case *EnumType:
		walkList(n.Members, fn)
	case *StructType:
		walkList(n.Fields, fn)
	case *EnumMember:
		Walk(n.Name, fn)
		Walk(n.Value, fn)
	case *FuncStatement:
		Walk(n.Name, fn)
		walkList(n.Parameters, fn)
		Walk(n.Body, fn)
	case *FuncParameter:
		Walk(n.Name, fn)
		Walk(n.Default, fn)
	case *ReturnStatement:
		walkList(n.Values, fn)
	case *IfStatement:
		Walk(n.Condition, fn)
		Walk(n.IfBlock, fn)
		walkList(n.ElseifBlocks, fn)
		Walk(n.ElseBlock, fn)
	case *ElseifBlock:
		Walk(n.Condition, fn)
		Walk(n.Block, fn)
	case *TryStatement:
		Walk(n.TryBlock, fn)
		Walk(n.CatchVar, fn)
		Walk(n.CatchBlock, fn)
		Walk(n.FinallyBlock, fn)
	case *ThrowStatement:
		Walk(n.Error, fn)
	case *SwitchStatement:
		Walk(n.Value, fn)
		walkList(n.Cases, fn)
		Walk(n.Default, fn)
	case *CaseBlock:
		walkList(n.Values, fn)
		Walk(n.Body, fn)
	case *ForStatement:
		walkList(n.Iterators, fn)
		Walk(n.Iterable, fn)
		Walk(n.Condition, fn)
		Walk(n.Body, fn)
	case *WhileStatement:
		Walk(n.Condition, fn)
		Walk(n.Block, fn)
	case *StructField:
		Walk(n.Name, fn)
		Walk(n.Default, fn)
	case *ImportStatement:
		Walk(n.Alias, fn)
	case *ExportStatement:
		Walk(n.Statement, fn)
	case *AsyncStatement:
		Walk(n.Name, fn)
		Walk(n.Body, fn)
	case *ExpressionStatement:
		Walk(n.Expression, fn)

	// expressions
	case *PrefixExpression:
		Walk(n.Right, fn)
	case *InfixExpression:
		Walk(n.Left, fn)
		Walk(n.Right, fn)
	case *AssignExpression:
		Walk(n.Target, fn)
		Walk(n.Value, fn)
	case *CallExpression:
		Walk(n.Function, fn)
		walkList(n.Arguments, fn)
	case *IndexExpression:
		Walk(n.Left, fn)
		Walk(n.Index, fn)
	case *DotExpression:
		Walk(n.Left, fn)
		Walk(n.Property, fn)
	case *SliceExpression:
		Walk(n.Left, fn)
		Walk(n.Start, fn)
		Walk(n.End, fn)
	case *NamedArgument:
		Walk(n.Name, fn)
		Walk(n.Value, fn)
	case *InterpolatedString:
		walkList(n.Parts, fn)
	case *SpreadExpression:
		Walk(n.Value, fn)
	case *AwaitExpression:
		Walk(n.Value, fn)
	case *ListLiteral:
		walkList(n.Elements, fn)
	case *MapLiteral:
		walkList(n.Pairs, fn)
	case *MapPair:
		Walk(n.Key, fn)
		Walk(n.Value, fn)

		// leaves (no children): Identifier, TypeAlias, IntegerLiteral, FloatLiteral,
		// StringLiteral, BooleanLiteral, NullLiteral, ContinueStatement, BreakStatement, StopStatement
	}
}

func walkList[T Node](nodes []T, fn func(Node) bool) {
	for _, n := range nodes {
		Walk(n, fn)
	}
}
