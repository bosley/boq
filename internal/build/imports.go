package build

import "github.com/bosley/boq/ast"

func collectImportPaths(node ast.Node) []string {
	var paths []string
	walkNode(node, func(imp *ast.ImportStatement) {
		for _, lit := range imp.Paths {
			if lit != nil {
				paths = append(paths, lit.Value)
			}
		}
	})
	return paths
}

func walkNode(node ast.Node, visit func(*ast.ImportStatement)) {
	switch n := node.(type) {
	case nil:
		return
	case *ast.RootNode:
		for _, stmt := range n.Statements {
			walkNode(stmt, visit)
		}
	case *ast.BlockStatement:
		if n == nil {
			return
		}
		for _, stmt := range n.Statements {
			walkNode(stmt, visit)
		}
	case *ast.ImportStatement:
		visit(n)
	case *ast.ExpressionStatement:
		walkNode(n.Expression, visit)
	case *ast.LetStatement:
		walkNode(n.Value, visit)
	case *ast.ConstStatement:
		walkNode(n.Value, visit)
	case *ast.AssignStatement:
		walkNode(n.Value, visit)
	case *ast.ReturnStatement:
		walkNode(n.ReturnValue, visit)
	case *ast.ExportStatement:
		walkNode(n.Value, visit)
	case *ast.MemberAssignStatement:
		walkNode(n.Object, visit)
		walkNode(n.Value, visit)
	case *ast.ForStatement:
		walkNode(n.Init, visit)
		walkNode(n.Condition, visit)
		walkNode(n.Post, visit)
		walkNode(n.Body, visit)
	case *ast.IfExpression:
		walkNode(n.Condition, visit)
		walkNode(n.Consequence, visit)
		walkNode(n.Alternative, visit)
	case *ast.FunctionLiteral:
		walkNode(n.Body, visit)
	case *ast.EnvLiteral:
		walkNode(n.Body, visit)
	case *ast.CallExpression:
		walkNode(n.Function, visit)
		for _, arg := range n.Arguments {
			walkNode(arg, visit)
		}
	case *ast.ArrayLiteral:
		for _, el := range n.Elements {
			walkNode(el, visit)
		}
	case *ast.HashLiteral:
		for key, value := range n.Pairs {
			walkNode(key, visit)
			walkNode(value, visit)
		}
	case *ast.IndexExpression:
		walkNode(n.Left, visit)
		walkNode(n.Index, visit)
	case *ast.InfixExpression:
		walkNode(n.Left, visit)
		walkNode(n.Right, visit)
	case *ast.PrefixExpression:
		walkNode(n.Right, visit)
	case *ast.MemberExpression:
		walkNode(n.Object, visit)
	}
}
