package evaluator

import (
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/internal/object"
	"github.com/bosley/boq/internal/project"
	"github.com/bosley/boq/parser"
)

// Context carries import resolution state for the evaluator.
type Context struct {
	SourceDir     string
	Loading       map[string]bool
	ExportAllowed bool
	InEnv         bool
	Exports       map[string]bool
	ExportConsts  map[string]bool
	Host          map[string]object.Object
	Modules       map[string]object.Object
	EntryKind     string
	UnitName      string
	UnitVersion   string
	UnitAuthor    string
	LoadingLibs   map[string]bool
	ImportedNames map[string]bool
	Libraries     project.LibrarySet
}

// NewContext creates an evaluator context that resolves imports relative to dir.
func NewContext(dir string) *Context {
	if dir == "" {
		dir = "."
	}
	return &Context{
		SourceDir:     dir,
		Loading:       make(map[string]bool),
		ExportAllowed: true,
		Exports:       make(map[string]bool),
		ExportConsts:  make(map[string]bool),
		LoadingLibs:   make(map[string]bool),
		ImportedNames: make(map[string]bool),
	}
}

func (c *Context) cloneForScope(exportAllowed bool, inEnv bool) *Context {
	return &Context{
		SourceDir:     c.SourceDir,
		Loading:       c.Loading,
		ExportAllowed: exportAllowed,
		InEnv:         inEnv,
		Exports:       c.Exports,
		ExportConsts:  c.ExportConsts,
		Host:          c.Host,
		Modules:       c.Modules,
		EntryKind:     c.EntryKind,
		UnitName:      c.UnitName,
		UnitVersion:   c.UnitVersion,
		UnitAuthor:    c.UnitAuthor,
		LoadingLibs:   c.LoadingLibs,
		ImportedNames: c.ImportedNames,
		Libraries:     c.Libraries,
	}
}

// No need to create new true/false or null objects every time we encounter one, they will
// be the same. Let's reference them instead
var (
	True     = &object.Boolean{Value: true}
	False    = &object.Boolean{Value: false}
	Null     = &object.Null{}
	Break    = &object.Break{}
	Continue = &object.Continue{}
)

// Eval takes an ast.Node (starting with the RootNode) and traverses the AST.
// It switches on the node's type and recursively evaluates them appropriately
func Eval(node ast.Node, env *object.Environment) object.Object {
	return EvalWithContext(node, env, NewContext("."))
}

// EvalWithDir evaluates node with import paths resolved relative to dir.
func EvalWithDir(node ast.Node, env *object.Environment, dir string) object.Object {
	return EvalWithContext(node, env, NewContext(dir))
}

// EvalWithHost evaluates node with import paths and a host extern table.
func EvalWithHost(node ast.Node, env *object.Environment, dir string, host map[string]object.Object) object.Object {
	return EvalWithHostModules(node, env, dir, host, nil)
}

// EvalWithHostModules evaluates node with host externs and native modules.
func EvalWithHostModules(node ast.Node, env *object.Environment, dir string, host map[string]object.Object, modules map[string]object.Object) object.Object {
	ctx := NewContext(dir)
	ctx.Host = host
	ctx.Modules = modules
	return EvalWithContext(node, env, ctx)
}

// EvalWithLibraries evaluates node with source imports resolved relative to dir
// and library imports resolved from libraries.
func EvalWithLibraries(node ast.Node, env *object.Environment, dir string, libraries project.LibrarySet) object.Object {
	ctx := NewContext(dir)
	ctx.Libraries = libraries
	return EvalWithContext(node, env, ctx)
}

// EvalWithContext evaluates node using the provided import and export context.
func EvalWithContext(node ast.Node, env *object.Environment, ctx *Context) object.Object {
	if ctx == nil {
		ctx = NewContext(".")
	}
	return evalNode(node, env, ctx)
}

func evalNode(node ast.Node, env *object.Environment, ctx *Context) object.Object {
	switch node := node.(type) {

	// Statements
	case *ast.RootNode:
		return evalRootNode(node, env, ctx)

	case *ast.BlockStatement:
		return evalBlockStmt(node, env, ctx)

	case *ast.ExpressionStatement:
		return evalNode(node.Expression, env, ctx)

	case *ast.ReturnStatement:
		if ctx.InEnv {
			return newError("Line %d: return inside env", node.Token.Line)
		}
		val := evalNode(node.ReturnValue, env, ctx)
		if isError(val) {
			return val
		}
		return &object.ReturnValue{Value: val}

	case *ast.BreakStatement:
		return Break

	case *ast.ContinueStatement:
		return Continue

	case *ast.LetStatement:
		val := evalNode(node.Value, env, ctx)
		if isError(val) {
			return val
		}
		env.Set(node.Name.Value, val)

	case *ast.ConstStatement:
		val := evalNode(node.Value, env, ctx)
		if isError(val) {
			return val
		}
		env.SetConst(node.Name.Value, val)

	case *ast.AssignStatement:
		val := evalNode(node.Value, env, ctx)
		if isError(val) {
			return val
		}
		if _, ok := env.Get(node.Name.Value); !ok {
			return newError("Line %d: Identifier not found: %s", node.Token.Line, node.Name.Value)
		}
		if env.IsConst(node.Name.Value) {
			return newError("Line %d: Cannot assign to const: %s", node.Token.Line, node.Name.Value)
		}
		env.Update(node.Name.Value, val)
		return val

	case *ast.ForStatement:
		return evalForStatement(node, env, ctx)

	// Expressions
	case *ast.IntegerLiteral:
		return &object.Integer{Value: node.Value}

	case *ast.FloatLiteral:
		return &object.Float{Value: node.Value}

	case *ast.StringLiteral:
		return &object.String{Value: node.Value}

	case *ast.Boolean:
		return nativeBoolToBooleanObj(node.Value)

	case *ast.PrefixExpression:
		right := evalNode(node.Right, env, ctx)
		if isError(right) {
			return right
		}
		return evalPrefixExpr(node.Operator, right, node.Token.Line)

	case *ast.InfixExpression:
		if node.Operator == "&&" || node.Operator == "||" {
			return evalLogicalExpr(node, env, ctx)
		}

		left := evalNode(node.Left, env, ctx)
		if isError(left) {
			return left
		}
		right := evalNode(node.Right, env, ctx)
		if isError(right) {
			return right
		}
		return evalInfixExpr(node.Operator, left, right, node.Token.Line)

	case *ast.PostfixExpression:
		return evalPostfixExpr(env, node.Operator, node, ctx)

	case *ast.IfExpression:
		return evalIfExpr(node, env, ctx)

	case *ast.Identifier:
		return evalIdentifier(node, env, ctx)

	case *ast.FunctionLiteral:
		params := node.Parameters
		body := node.Body
		return &object.Function{
			Parameters: params,
			Body:       body,
			Env:        env,
			SourceDir:  ctx.SourceDir,
		}

	case *ast.CallExpression:
		fn := evalNode(node.Function, env, ctx)
		if isError(fn) {
			return fn
		}
		args := evalExprs(node.Arguments, env, ctx)
		if len(args) == 1 && isError(args[0]) {
			return args[0]
		}
		return applyFunction(fn, args, node.Token.Line, ctx)

	case *ast.ArrayLiteral:
		elements := evalExprs(node.Elements, env, ctx)
		if len(elements) == 1 && isError(elements[0]) {
			return elements[0]
		}
		return &object.Array{Elements: elements}

	case *ast.IndexExpression:
		left := evalNode(node.Left, env, ctx)
		if isError(left) {
			return left
		}
		index := evalNode(node.Index, env, ctx)
		if isError(index) {
			return index
		}
		return evalIndexExpr(left, index, node.Token.Line)

	case *ast.HashLiteral:
		return evalHashLiteral(node, env, ctx)

	case *ast.EnvLiteral:
		return evalEnvLiteral(node, env, ctx)

	case *ast.ExportStatement:
		return evalExportStatement(node, env, ctx)

	case *ast.ImportStatement:
		return evalImportStatement(node, env, ctx)

	case *ast.UseStatement:
		return evalUseStatement(node, env, ctx)

	case *ast.ExternStatement:
		return evalExternStatement(node, env)

	case *ast.LibraryStatement:
		return evalLibraryStatement(node, ctx)

	case *ast.AppStatement:
		return evalAppStatement(node, ctx)

	case *ast.VersionStatement:
		return evalVersionStatement(node, ctx)

	case *ast.AuthorStatement:
		return evalAuthorStatement(node, ctx)

	case *ast.MemberExpression:
		return evalMemberExpression(node, env, ctx)

	case *ast.MemberAssignStatement:
		return evalMemberAssignStatement(node, env, ctx)
	}

	return nil
}

func evalRootNode(rootNode *ast.RootNode, env *object.Environment, ctx *Context) object.Object {
	var result object.Object

	for _, stmt := range rootNode.Statements {
		result = evalNode(stmt, env, ctx)

		switch result := result.(type) {
		case *object.ReturnValue:
			return result.Value
		case *object.Error:
			return result
		case *object.Break:
			return newError("break outside of loop")
		case *object.Continue:
			return newError("continue outside of loop")
		}
	}

	if errObj := finishEvalEntry(ctx); errObj != nil {
		return errObj
	}

	return result
}

func evalBlockStmt(block *ast.BlockStatement, env *object.Environment, ctx *Context) object.Object {
	var result object.Object

	for _, stmt := range block.Statements {
		result = evalNode(stmt, env, ctx)

		if result != nil {
			rt := result.Type()
			if rt == object.ReturnValueObj || rt == object.ErrorObj || rt == object.BreakObj || rt == object.ContinueObj {
				return result
			}
		}
	}

	return result
}

func nativeBoolToBooleanObj(input bool) *object.Boolean {
	if input {
		return True
	}

	return False
}

// Coerce our different object types to booleans for truthy/falsey values
func coerceObjToNativeBool(o object.Object) bool {
	if rv, ok := o.(*object.ReturnValue); ok {
		o = rv.Value
	}

	switch obj := o.(type) {
	case *object.Boolean:
		return obj.Value
	case *object.String:
		return obj.Value != ""
	case *object.Null:
		return false
	case *object.Integer:
		return obj.Value != 0
	case *object.Float:
		return obj.Value != 0
	case *object.Array:
		return len(obj.Elements) > 0
	case *object.Hash:
		return len(obj.Pairs) > 0
	case *object.Bytes:
		return len(obj.Value) > 0
	default:
		return true
	}
}

func evalPrefixExpr(operator string, right object.Object, line int) object.Object {
	switch operator {
	case "!":
		return evalBangOperatorExpr(right)
	case "-":
		return evalMinusPrefixOperatorExpr(right, line)
	default:
		return newError("Line %d: Unknown operator: %s%s", line, operator, right.Type())
	}
}

func evalBangOperatorExpr(right object.Object) object.Object {
	switch right {
	case True:
		return False
	case False:
		return True
	case Null:
		return True
	default:
		return False
	}
}

func evalMinusPrefixOperatorExpr(right object.Object, line int) object.Object {
	switch value := right.(type) {
	case *object.Integer:
		return &object.Integer{Value: -value.Value}
	case *object.Float:
		return &object.Float{Value: -value.Value}
	default:
		return newError("Line %d: Unknown operator: -%s", line, right.Type())
	}
}

func evalPostfixExpr(env *object.Environment, operator string, node *ast.PostfixExpression, ctx *Context) object.Object {
	if operator != "++" && operator != "--" {
		return newError("Line %d: Unknown operator: %s", node.Token.Line, operator)
	}

	val, ok := env.Get(node.Token.Literal)
	if !ok {
		return newError("Line %d: Token literal %s is unknown", node.Token.Line, node.Token.Literal)
	}
	val = resolveExtern(val, ctx)
	if isError(val) {
		return val
	}
	if env.IsConst(node.Token.Literal) {
		return newError("Line %d: Cannot assign to const: %s", node.Token.Line, node.Token.Literal)
	}

	delta := int64(1)
	floatDelta := 1.0
	if operator == "--" {
		delta = -1
		floatDelta = -1.0
	}

	switch arg := val.(type) {
	case *object.Integer:
		if env.IsConst(node.Token.Literal) {
			return newError("Line %d: Cannot assign to const: %s", node.Token.Line, node.Token.Literal)
		}
		env.Update(node.Token.Literal, &object.Integer{Value: arg.Value + delta})
		return arg
	case *object.Float:
		if env.IsConst(node.Token.Literal) {
			return newError("Line %d: Cannot assign to const: %s", node.Token.Line, node.Token.Literal)
		}
		env.Update(node.Token.Literal, &object.Float{Value: arg.Value + floatDelta})
		return arg
	default:
		return newError("Line %d: Invalid left-hand side expression in postfix operation", node.Token.Line)
	}
}

func evalLogicalExpr(node *ast.InfixExpression, env *object.Environment, ctx *Context) object.Object {
	left := evalNode(node.Left, env, ctx)
	if isError(left) {
		return left
	}

	if node.Operator == "&&" {
		if !coerceObjToNativeBool(left) {
			return False
		}
	} else if coerceObjToNativeBool(left) {
		return True
	}

	right := evalNode(node.Right, env, ctx)
	if isError(right) {
		return right
	}

	return nativeBoolToBooleanObj(coerceObjToNativeBool(right))
}

func evalInfixExpr(operator string, left, right object.Object, line int) object.Object {
	switch {
	case left.Type() == object.IntegerObj && right.Type() == object.IntegerObj:
		return evalIntegerInfixExpr(operator, left, right, line)
	case isNumber(left) && isNumber(right):
		return evalFloatInfixExpr(operator, left, right, line)
	case left.Type() == object.StringObj && right.Type() == object.StringObj:
		return evalStringInfixExpr(operator, left, right, line)
	case left.Type() == object.BytesObj && right.Type() == object.BytesObj:
		return evalBytesInfixExpr(operator, left, right, line)
	case operator == "==":
		return nativeBoolToBooleanObj(left == right)
	case operator == "!=":
		return nativeBoolToBooleanObj(left != right)
	case operator == "&&":
		return nativeBoolToBooleanObj(coerceObjToNativeBool(left) && coerceObjToNativeBool(right))
	case operator == "||":
		return nativeBoolToBooleanObj(coerceObjToNativeBool(left) || coerceObjToNativeBool(right))
	case left.Type() != right.Type():
		return newError("Line %d: Type mismatch: %s %s %s", line, left.Type(), operator, right.Type())
	default:
		fmt.Printf("%s %s %s", left.Type(), operator, right.Type())
		return newError("Line %d: Unknown operator: %s %s %s", line, left.Type(), operator, right.Type())
	}
}

func evalIfExpr(ifExpr *ast.IfExpression, env *object.Environment, ctx *Context) object.Object {
	condition := evalNode(ifExpr.Condition, env, ctx)
	if isError(condition) {
		return condition
	}

	if isTruthy(condition) {
		return evalNode(ifExpr.Consequence, object.NewEnclosedEnvironment(env), ctx.cloneForScope(false, false))
	} else if ifExpr.Alternative != nil {
		return evalNode(ifExpr.Alternative, object.NewEnclosedEnvironment(env), ctx.cloneForScope(false, false))
	} else {
		return Null
	}
}

func evalForStatement(node *ast.ForStatement, env *object.Environment, ctx *Context) object.Object {
	loopEnv := object.NewEnclosedEnvironment(env)
	loopCtx := ctx.cloneForScope(false, false)

	initResult := evalNode(node.Init, loopEnv, loopCtx)
	if isError(initResult) {
		return initResult
	}

	for {
		condition := evalNode(node.Condition, loopEnv, loopCtx)
		if isError(condition) {
			return condition
		}
		if !isTruthy(condition) {
			return Null
		}

		bodyResult := evalNode(node.Body, object.NewEnclosedEnvironment(loopEnv), loopCtx)
		if bodyResult != nil {
			rt := bodyResult.Type()
			if rt == object.ReturnValueObj || rt == object.ErrorObj {
				return bodyResult
			}
			if rt == object.BreakObj {
				return Null
			}
		}

		postResult := evalNode(node.Post, loopEnv, loopCtx)
		if isError(postResult) {
			return postResult
		}
	}
}

func isTruthy(obj object.Object) bool {
	switch obj {
	case Null:
		return false
	case True:
		return true
	case False:
		return false
	default:
		return true
	}
}

func evalIntegerInfixExpr(operator string, left, right object.Object, line int) object.Object {
	leftVal := left.(*object.Integer).Value
	rightVal := right.(*object.Integer).Value

	switch operator {
	case "+":
		return &object.Integer{Value: leftVal + rightVal}
	case "-":
		return &object.Integer{Value: leftVal - rightVal}
	case "*":
		return &object.Integer{Value: leftVal * rightVal}
	case "/":
		if rightVal == 0 {
			return newError("Line %d: division by zero", line)
		}
		return &object.Integer{Value: leftVal / rightVal}
	case "%":
		if rightVal == 0 {
			return newError("Line %d: modulo by zero", line)
		}
		return &object.Integer{Value: leftVal % rightVal}
	case "<":
		return nativeBoolToBooleanObj(leftVal < rightVal)
	case ">":
		return nativeBoolToBooleanObj(leftVal > rightVal)
	case "<=":
		return nativeBoolToBooleanObj(leftVal <= rightVal)
	case ">=":
		return nativeBoolToBooleanObj(leftVal >= rightVal)
	case "==":
		return nativeBoolToBooleanObj(leftVal == rightVal)
	case "!=":
		return nativeBoolToBooleanObj(leftVal != rightVal)
	default:
		return newError("Line %d: Unknown operator: %s %s %s", line, left.Type(), operator, right.Type())
	}
}

func evalFloatInfixExpr(operator string, left, right object.Object, line int) object.Object {
	leftVal := numberAsFloat(left)
	rightVal := numberAsFloat(right)

	switch operator {
	case "+":
		return &object.Float{Value: leftVal + rightVal}
	case "-":
		return &object.Float{Value: leftVal - rightVal}
	case "*":
		return &object.Float{Value: leftVal * rightVal}
	case "/":
		if rightVal == 0 {
			return newError("Line %d: division by zero", line)
		}
		return &object.Float{Value: leftVal / rightVal}
	case "%":
		if rightVal == 0 {
			return newError("Line %d: modulo by zero", line)
		}
		return &object.Float{Value: math.Mod(leftVal, rightVal)}
	case "<":
		return nativeBoolToBooleanObj(leftVal < rightVal)
	case ">":
		return nativeBoolToBooleanObj(leftVal > rightVal)
	case "<=":
		return nativeBoolToBooleanObj(leftVal <= rightVal)
	case ">=":
		return nativeBoolToBooleanObj(leftVal >= rightVal)
	case "==":
		return nativeBoolToBooleanObj(leftVal == rightVal)
	case "!=":
		return nativeBoolToBooleanObj(leftVal != rightVal)
	default:
		return newError("Line %d: Unknown operator: %s %s %s", line, left.Type(), operator, right.Type())
	}
}

func isNumber(obj object.Object) bool {
	t := obj.Type()
	return t == object.IntegerObj || t == object.FloatObj
}

func numberAsFloat(obj object.Object) float64 {
	switch n := obj.(type) {
	case *object.Integer:
		return float64(n.Value)
	case *object.Float:
		return n.Value
	default:
		return 0
	}
}

func evalBytesInfixExpr(operator string, left, right object.Object, line int) object.Object {
	leftVal := left.(*object.Bytes).Value
	rightVal := right.(*object.Bytes).Value

	switch operator {
	case "+":
		out := make([]byte, 0, len(leftVal)+len(rightVal))
		out = append(out, leftVal...)
		out = append(out, rightVal...)
		return &object.Bytes{Value: out}
	case "==":
		return nativeBoolToBooleanObj(bytesEqual(leftVal, rightVal))
	case "!=":
		return nativeBoolToBooleanObj(!bytesEqual(leftVal, rightVal))
	default:
		return newError("Line %d: Unknown operator: %s %s %s", line, left.Type(), operator, right.Type())
	}
}

func bytesEqual(left, right []byte) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func evalStringInfixExpr(operator string, left, right object.Object, line int) object.Object {
	leftVal := left.(*object.String).Value
	rightVal := right.(*object.String).Value

	switch operator {
	case "+":
		return &object.String{Value: leftVal + rightVal}
	case "==":
		return nativeBoolToBooleanObj(leftVal == rightVal)
	case "!=":
		return nativeBoolToBooleanObj(leftVal != rightVal)
	default:
		return newError("Line %d: Unknown operator: %s %s %s", line, left.Type(), operator, right.Type())
	}

}

func evalIdentifier(node *ast.Identifier, env *object.Environment, ctx *Context) object.Object {
	if val, ok := env.Get(node.Value); ok {
		return resolveExtern(val, ctx)
	}

	if builtinFn, ok := builtinFunctions[node.Value]; ok {
		return builtinFn
	}

	return newError("Line %d: Identifier not found: %s", node.Token.Line, node.Value)
}

func resolveExtern(val object.Object, ctx *Context) object.Object {
	ext, ok := val.(*object.Extern)
	if !ok {
		return val
	}
	if ctx == nil || ctx.Host == nil {
		return newError("unresolved extern %s", ext.Name)
	}
	hostVal, found := ctx.Host[ext.Name]
	if !found {
		return newError("unresolved extern %s", ext.Name)
	}
	return hostVal
}

func evalExternStatement(node *ast.ExternStatement, env *object.Environment) object.Object {
	if env.Has(node.Name.Value) {
		return newError("Line %d: name %s already defined in this scope", node.Token.Line, node.Name.Value)
	}
	if _, ok := builtinFunctions[node.Name.Value]; ok {
		return newError("Line %d: name %s already defined in this scope", node.Token.Line, node.Name.Value)
	}
	env.SetConst(node.Name.Value, &object.Extern{Name: node.Name.Value})
	return nil
}

func evalIndexExpr(left, index object.Object, line int) object.Object {
	switch {
	case left.Type() == object.ArrayObj && index.Type() == object.IntegerObj:
		return evalArrayIndexExpr(left, index)
	case left.Type() == object.BytesObj && index.Type() == object.IntegerObj:
		return evalBytesIndexExpr(left, index)
	case left.Type() == object.HashObj:
		return evalHashIndexExpr(left, index, line)
	default:
		return newError("Line %d: Index operator not supported: %s", line, left.Type())
	}
}

func evalBytesIndexExpr(payload, index object.Object) object.Object {
	bytesObj := payload.(*object.Bytes)
	idx := index.(*object.Integer).Value
	max := int64(len(bytesObj.Value) - 1)
	if idx < 0 || idx > max {
		return Null
	}
	return &object.Integer{Value: int64(bytesObj.Value[idx])}
}

func evalArrayIndexExpr(array, index object.Object) object.Object {
	arrayObj := array.(*object.Array)
	idx := index.(*object.Integer).Value
	max := int64(len(arrayObj.Elements) - 1)

	if idx < 0 || idx > max {
		return Null
	}

	return arrayObj.Elements[idx]
}

func evalHashIndexExpr(hash, index object.Object, line int) object.Object {
	hashObj := hash.(*object.Hash)

	key, ok := index.(object.Hashable)
	if !ok {
		return newError("Line %d: Unusable as a hash key: %s", line, index.Type())
	}

	pair, ok := hashObj.Pairs[key.HashKey()]
	if !ok {
		return Null
	}

	return pair.Value
}

func evalHashLiteral(node *ast.HashLiteral, env *object.Environment, ctx *Context) object.Object {
	pairs := make(map[object.HashKey]object.HashPair)

	for keyNode, valueNode := range node.Pairs {
		key := evalNode(keyNode, env, ctx)
		if isError(key) {
			return key
		}

		hashKey, ok := key.(object.Hashable)
		if !ok {
			return newError("Line %d: Unusable as a hash key: %s", node.Token.Line, key.Type())
		}

		value := evalNode(valueNode, env, ctx)
		if isError(value) {
			return value
		}

		hashed := hashKey.HashKey()
		pairs[hashed] = object.HashPair{Key: key, Value: value}
	}

	return &object.Hash{Pairs: pairs}
}

func evalExprs(exprs []ast.Expression, env *object.Environment, ctx *Context) []object.Object {
	var result []object.Object

	for _, expr := range exprs {
		evaluated := evalNode(expr, env, ctx)
		if isError(evaluated) {
			return []object.Object{evaluated}
		}
		result = append(result, evaluated)
	}

	return result
}

func applyFunction(function object.Object, args []object.Object, line int, ctx *Context) object.Object {
	switch fn := function.(type) {
	case *object.Function:
		if len(args) != len(fn.Parameters) {
			return newError("Line %d: Wrong number of arguments: expected %d, got %d", line, len(fn.Parameters), len(args))
		}
		extendedEnv := extendFunctionEnv(fn, args)
		fnCtx := ctx.cloneForScope(false, false)
		if fn.SourceDir != "" {
			fnCtx.SourceDir = fn.SourceDir
		}
		evaluated := evalNode(fn.Body, extendedEnv, fnCtx)
		if evaluated != nil {
			switch evaluated.Type() {
			case object.BreakObj:
				return newError("break outside of loop")
			case object.ContinueObj:
				return newError("continue outside of loop")
			}
		}
		return unwrapReturnValue(evaluated)
	case *object.Builtin:
		if result := fn.Fn(args...); result != nil {
			return result
		}
		return Null
	case *object.HostFunction:
		if result := fn.Fn(args...); result != nil {
			return result
		}
		return Null
	default:
		return newError("Line %d: Not a function: %s", line, function.Type())
	}
}

func extendFunctionEnv(fn *object.Function, args []object.Object) *object.Environment {
	env := object.NewEnclosedEnvironment(fn.Env)
	for i, param := range fn.Parameters {
		env.Set(param.Value, args[i])
	}
	return env
}

func unwrapReturnValue(obj object.Object) object.Object {
	if returnValue, ok := obj.(*object.ReturnValue); ok {
		return returnValue.Value
	}
	return obj
}

func evalEnvLiteral(node *ast.EnvLiteral, env *object.Environment, ctx *Context) object.Object {
	inner := object.NewEnclosedEnvironment(env)
	envCtx := &Context{
		SourceDir:     ctx.SourceDir,
		Loading:       ctx.Loading,
		ExportAllowed: true,
		InEnv:         true,
		Exports:       make(map[string]bool),
		ExportConsts:  make(map[string]bool),
		Host:          ctx.Host,
		Modules:       ctx.Modules,
		LoadingLibs:   ctx.LoadingLibs,
		Libraries:     ctx.Libraries,
	}

	result := evalNode(node.Body, inner, envCtx)
	if isError(result) {
		return result
	}

	return object.NewEnvFromEval(inner, envCtx.Exports, envCtx.ExportConsts)
}

func evalExportStatement(node *ast.ExportStatement, env *object.Environment, ctx *Context) object.Object {
	if !ctx.ExportAllowed {
		return newError("Line %d: export is only legal at the top level of a file or env body", node.Token.Line)
	}
	if env.Has(node.Name.Value) && (ctx.ImportedNames == nil || !ctx.ImportedNames[node.Name.Value]) {
		return newError("Line %d: name %s already defined in this scope", node.Token.Line, node.Name.Value)
	}

	val := evalNode(node.Value, env, ctx)
	if isError(val) {
		return val
	}

	if node.Constant {
		env.SetConst(node.Name.Value, val)
		ctx.ExportConsts[node.Name.Value] = true
	} else {
		env.Set(node.Name.Value, val)
	}
	ctx.Exports[node.Name.Value] = true
	return nil
}

func evalUseStatement(node *ast.UseStatement, env *object.Environment, ctx *Context) object.Object {
	for _, nameLit := range node.Names {
		name := nameLit.Value
		if env.Has(name) {
			return newError("Line %d: use collision: %s already defined in this scope", node.Token.Line, name)
		}
		if _, ok := builtinFunctions[name]; ok {
			return newError("Line %d: use collision: %s already defined in this scope", node.Token.Line, name)
		}
		if ctx == nil || ctx.Modules == nil {
			return newError("unresolved module %s", name)
		}
		mod, found := ctx.Modules[name]
		if !found {
			return newError("unresolved module %s", name)
		}
		env.SetConst(name, mod)
	}
	return nil
}

func evalImportStatement(node *ast.ImportStatement, env *object.Environment, ctx *Context) object.Object {
	for _, pathLit := range node.Paths {
		if !project.IsSourceImport(pathLit.Value) && ctx != nil && ctx.Modules != nil {
			if _, ok := ctx.Modules[pathLit.Value]; ok {
				return newError("Line %d: %s is a native module; use use(\"%s\")", node.Token.Line, pathLit.Value, pathLit.Value)
			}
		}
		var imported *object.Env
		var errObj *object.Error
		if project.IsSourceImport(pathLit.Value) {
			imported, errObj = loadImportedModule(pathLit.Value, ctx)
		} else {
			imported, errObj = loadImportedLibrary(pathLit.Value, ctx)
		}
		if errObj != nil {
			return errObj
		}

		for name := range imported.EvalExports {
			if env.Has(name) {
				return newError("Line %d: import collision: %s already defined in this scope", node.Token.Line, name)
			}
			val, getErr := imported.GetMember(name)
			if getErr != nil {
				return newError("Line %d: %s", node.Token.Line, getErr.Error())
			}
			if imported.Constants[name] {
				env.SetConst(name, val)
			} else {
				env.Set(name, val)
			}
			if ctx.ImportedNames == nil {
				ctx.ImportedNames = make(map[string]bool)
			}
			ctx.ImportedNames[name] = true
		}
	}
	return nil
}

func loadImportedModule(path string, ctx *Context) (*object.Env, *object.Error) {
	resolved := path
	if !filepath.IsAbs(resolved) {
		resolved = filepath.Join(ctx.SourceDir, resolved)
	}
	abs, err := filepath.Abs(resolved)
	if err != nil {
		return nil, newError("import %s: %s", path, err.Error())
	}
	if ctx.Loading[abs] {
		return nil, newError("circular import: %s", path)
	}

	src, err := os.ReadFile(abs)
	if err != nil {
		return nil, newError("import %s: %s", path, err.Error())
	}

	program, errs := parser.ParseFile(abs, string(src))
	if len(errs) > 0 {
		return nil, newError("import %s: %s", path, errs[0].Error())
	}

	ctx.Loading[abs] = true
	defer delete(ctx.Loading, abs)

	modEnv := object.NewEnvironment()
	modCtx := &Context{
		SourceDir:     filepath.Dir(abs),
		Loading:       ctx.Loading,
		ExportAllowed: true,
		Exports:       make(map[string]bool),
		ExportConsts:  make(map[string]bool),
		Host:          ctx.Host,
		Modules:       ctx.Modules,
		LoadingLibs:   ctx.LoadingLibs,
		ImportedNames: make(map[string]bool),
		Libraries:     ctx.Libraries,
	}

	result := evalNode(program, modEnv, modCtx)
	if isError(result) {
		return nil, result.(*object.Error)
	}

	return object.NewEnvFromEval(modEnv, modCtx.Exports, modCtx.ExportConsts), nil
}

func evalMemberExpression(node *ast.MemberExpression, env *object.Environment, ctx *Context) object.Object {
	left := evalNode(node.Object, env, ctx)
	if isError(left) {
		return left
	}

	getter, ok := left.(object.MemberGetter)
	if !ok {
		return newError("Line %d: Member access not supported: %s", node.Token.Line, left.Type())
	}

	val, err := getter.GetMember(node.Member.Value)
	if err != nil {
		return newError("Line %d: %s", node.Token.Line, err.Error())
	}
	return val
}

func evalMemberAssignStatement(node *ast.MemberAssignStatement, env *object.Environment, ctx *Context) object.Object {
	left := evalNode(node.Object, env, ctx)
	if isError(left) {
		return left
	}

	envObj, ok := left.(*object.Env)
	if !ok {
		return newError("Line %d: Member assignment not supported: %s", node.Token.Line, left.Type())
	}

	val := evalNode(node.Value, env, ctx)
	if isError(val) {
		return val
	}

	if err := envObj.SetMember(node.Member.Value, val); err != nil {
		return newError("Line %d: %s", node.Token.Line, err.Error())
	}
	return val
}

func finishEvalEntry(ctx *Context) *object.Error {
	if ctx.EntryKind != "library" && ctx.EntryKind != "app" {
		return nil
	}
	if ctx.UnitName == "" || ctx.UnitVersion == "" || ctx.UnitAuthor == "" {
		return newError("%s entry requires name, version, and author", ctx.EntryKind)
	}
	if ctx.EntryKind == "library" && len(ctx.Exports) == 0 {
		return newError("library must export at least one name")
	}
	return nil
}

func evalLibraryStatement(node *ast.LibraryStatement, ctx *Context) object.Object {
	if ctx.EntryKind != "library" {
		return newError("Line %d: library is only legal in lib.boq", node.Token.Line)
	}
	if ctx.UnitName != "" {
		return newError("Line %d: library name already declared", node.Token.Line)
	}
	ctx.UnitName = node.Name
	return nil
}

func evalAppStatement(node *ast.AppStatement, ctx *Context) object.Object {
	if ctx.EntryKind != "app" {
		return newError("Line %d: app is only legal in app.boq", node.Token.Line)
	}
	if ctx.UnitName != "" {
		return newError("Line %d: app name already declared", node.Token.Line)
	}
	ctx.UnitName = node.Name
	return nil
}

func evalVersionStatement(node *ast.VersionStatement, ctx *Context) object.Object {
	if ctx.EntryKind != "library" && ctx.EntryKind != "app" {
		return newError("Line %d: version is only legal in lib.boq or app.boq", node.Token.Line)
	}
	if ctx.UnitVersion != "" {
		return newError("Line %d: version already declared", node.Token.Line)
	}
	ctx.UnitVersion = node.Value
	return nil
}

func evalAuthorStatement(node *ast.AuthorStatement, ctx *Context) object.Object {
	if ctx.EntryKind != "library" && ctx.EntryKind != "app" {
		return newError("Line %d: author is only legal in lib.boq or app.boq", node.Token.Line)
	}
	if ctx.UnitAuthor != "" {
		return newError("Line %d: author already declared", node.Token.Line)
	}
	ctx.UnitAuthor = node.Value
	return nil
}

func loadImportedLibrary(name string, ctx *Context) (*object.Env, *object.Error) {
	if ctx.LoadingLibs == nil {
		ctx.LoadingLibs = make(map[string]bool)
	}
	if ctx.LoadingLibs[name] {
		return nil, newError("library cycle: %s", name)
	}
	dir, err := ctx.Libraries.Dir(name)
	if err != nil {
		return nil, newError("%s", err.Error())
	}
	path := filepath.Join(dir, project.LibFile)
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, newError("import %s: %s", name, err.Error())
	}
	program, errs := parser.ParseFile(path, string(src))
	if len(errs) > 0 {
		return nil, newError("import %s: %s", name, errs[0].Error())
	}

	ctx.LoadingLibs[name] = true
	defer delete(ctx.LoadingLibs, name)

	modEnv := object.NewEnvironment()
	modCtx := &Context{
		SourceDir:     dir,
		Loading:       ctx.Loading,
		ExportAllowed: true,
		Exports:       make(map[string]bool),
		ExportConsts:  make(map[string]bool),
		Host:          ctx.Host,
		Modules:       ctx.Modules,
		EntryKind:     "library",
		LoadingLibs:   ctx.LoadingLibs,
		ImportedNames: make(map[string]bool),
		Libraries:     ctx.Libraries,
	}
	result := evalNode(program, modEnv, modCtx)
	if isError(result) {
		return nil, result.(*object.Error)
	}
	if modCtx.UnitName != "" && modCtx.UnitName != name {
		return nil, newError("library name mismatch: imported %s, found %s", name, modCtx.UnitName)
	}
	return object.NewEnvFromEval(modEnv, modCtx.Exports, modCtx.ExportConsts), nil
}

func newError(msgWithFormatVerbs string, values ...interface{}) *object.Error {
	return &object.Error{Message: fmt.Sprintf(msgWithFormatVerbs, values...)}
}

func isError(obj object.Object) bool {
	if obj != nil {
		return obj.Type() == object.ErrorObj
	}
	return false
}
