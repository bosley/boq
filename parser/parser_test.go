package parser

import (
	"fmt"
	"testing"

	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/lexer"
)

func TestParse(t *testing.T) {
	program, errs := Parse("let x = 1 + 2;")
	if len(errs) != 0 {
		t.Fatalf("Parse returned errors: %v", errs)
	}
	if program == nil {
		t.Fatal("Parse returned nil program")
	}
	if got := program.String(); got != "let x = (1 + 2);" {
		t.Fatalf("program.String() = %q, want %q", got, "let x = (1 + 2);")
	}

	_, errs = Parse("let x = ;")
	if len(errs) == 0 {
		t.Fatal("expected parse errors for invalid source")
	}
}

func TestLetStatements(t *testing.T) {
	tests := []struct {
		input              string
		expectedIdentifier string
		expectedValue      interface{}
	}{
		{"let x = 5;", "x", 5},
		{"let y = true;", "y", true},
		{"let foobar = y;", "foobar", "y"},
	}

	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()

		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain 1 statement. Got: %d", len(program.Statements))
		}

		stmt := program.Statements[0]
		if !testLetStatement(t, stmt, tt.expectedIdentifier) {
			return
		}

		val := stmt.(*ast.LetStatement).Value
		if !testLiteralExpression(t, val, tt.expectedValue) {
			return
		}
	}
}

func TestConstStatements(t *testing.T) {
	tests := []struct {
		input              string
		expectedIdentifier string
		expectedValue      interface{}
	}{
		{"const x = 5;", "x", 5},
		{"const y = true;", "y", true},
		{"const foobar = y;", "foobar", "y"},
	}

	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()

		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain 1 statement. Got: %d", len(program.Statements))
		}

		stmt := program.Statements[0]
		if !testConstStatement(t, stmt, tt.expectedIdentifier) {
			return
		}

		val := stmt.(*ast.ConstStatement).Value
		if !testLiteralExpression(t, val, tt.expectedValue) {
			return
		}
	}
}

func TestForStatement(t *testing.T) {
	input := `for (let x = 1; x < 100; x = x + 1) { x }`
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements does not contain 1 statement. Got: %d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ForStatement)
	if !ok {
		t.Fatalf("program.Statements[0] is not *ast.ForStatement. Got: %T", program.Statements[0])
	}

	if !testLetStatement(t, stmt.Init, "x") {
		return
	}
	if !testInfixExpression(t, stmt.Condition, "x", "<", 100) {
		return
	}
	if !testAssignStatement(t, stmt.Post, "x") {
		return
	}
	if len(stmt.Body.Statements) != 1 {
		t.Fatalf("for body does not contain 1 statement. Got: %d", len(stmt.Body.Statements))
	}

	input = `for (x = 1; x < 3; x++) { x }`
	l = lexer.New(input)
	p = New(l)
	program = p.ParseProgram()
	checkParserErrors(t, p)

	stmt, ok = program.Statements[0].(*ast.ForStatement)
	if !ok {
		t.Fatalf("assignment-init for parsed as %T, want *ast.ForStatement", program.Statements[0])
	}
	if !testAssignStatement(t, stmt.Init, "x") {
		return
	}
	post, ok := stmt.Post.(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("postfix for post is %T, want *ast.ExpressionStatement", stmt.Post)
	}
	if _, ok := post.Expression.(*ast.PostfixExpression); !ok {
		t.Fatalf("postfix for post expression is %T, want *ast.PostfixExpression", post.Expression)
	}

	_, errs := Parse("for (let x = 1 x < 2; x++) { x }")
	if len(errs) == 0 {
		t.Fatal("expected parse errors for for-loop missing initializer semicolon")
	}

	input = `for (let x = 0; x < 3; x++) { break; continue; }`
	l = lexer.New(input)
	p = New(l)
	program = p.ParseProgram()
	checkParserErrors(t, p)

	stmt, ok = program.Statements[0].(*ast.ForStatement)
	if !ok {
		t.Fatalf("break/continue for parsed as %T, want *ast.ForStatement", program.Statements[0])
	}
	if len(stmt.Body.Statements) != 2 {
		t.Fatalf("for body does not contain 2 statements. Got: %d", len(stmt.Body.Statements))
	}
	if _, ok := stmt.Body.Statements[0].(*ast.BreakStatement); !ok {
		t.Fatalf("for body statement 0 is %T, want *ast.BreakStatement", stmt.Body.Statements[0])
	}
	if _, ok := stmt.Body.Statements[1].(*ast.ContinueStatement); !ok {
		t.Fatalf("for body statement 1 is %T, want *ast.ContinueStatement", stmt.Body.Statements[1])
	}
}

func TestAssignStatements(t *testing.T) {
	tests := []struct {
		input              string
		expectedIdentifier string
		expectedValue      interface{}
	}{
		{"x = 5;", "x", 5},
		{"y = true;", "y", true},
		{"foobar = y;", "foobar", "y"},
		{"x = 5", "x", 5},
	}

	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()

		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain 1 statement. Got: %d", len(program.Statements))
		}

		stmt := program.Statements[0]
		if !testAssignStatement(t, stmt, tt.expectedIdentifier) {
			return
		}

		val := stmt.(*ast.AssignStatement).Value
		if !testLiteralExpression(t, val, tt.expectedValue) {
			return
		}
	}

	program, errs := Parse("x = 1 + 2;")
	if len(errs) != 0 {
		t.Fatalf("Parse returned errors: %v", errs)
	}
	if got := program.String(); got != "x = (1 + 2);" {
		t.Fatalf("program.String() = %q, want %q", got, "x = (1 + 2);")
	}

	program, errs = Parse("let x = 1;")
	if len(errs) != 0 {
		t.Fatalf("Parse returned errors: %v", errs)
	}
	if _, ok := program.Statements[0].(*ast.LetStatement); !ok {
		t.Fatalf("let x = 1; parsed as %T, want *ast.LetStatement", program.Statements[0])
	}

	program, errs = Parse("x == 2;")
	if len(errs) != 0 {
		t.Fatalf("Parse returned errors: %v", errs)
	}
	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("x == 2; parsed as %T, want *ast.ExpressionStatement", program.Statements[0])
	}
	if _, ok := stmt.Expression.(*ast.InfixExpression); !ok {
		t.Fatalf("x == 2; expression is %T, want *ast.InfixExpression", stmt.Expression)
	}

	_, errs = Parse("x = ;")
	if len(errs) == 0 {
		t.Fatal("expected parse errors for invalid assignment")
	}
}

func TestReturnStatements(t *testing.T) {
	tests := []struct {
		input         string
		expectedValue interface{}
	}{
		{"return 5;", 5},
		{"return true;", true},
		{"return foobar;", "foobar"},
	}

	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()

		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain 1 statement. Got: %d", len(program.Statements))
		}

		stmt := program.Statements[0]

		returnStmt, ok := stmt.(*ast.ReturnStatement)
		if !ok {
			t.Fatalf("stmt not *ast.ReturnStatement. got=%T", stmt)
		}
		if returnStmt.TokenLiteral() != "return" {
			t.Fatalf("returnStmt.TokenLiteral is not 'return', Got: %q", returnStmt.TokenLiteral())
		}
		if testLiteralExpression(t, returnStmt.ReturnValue, tt.expectedValue) {
			return
		}
	}
}

func TestIdentifierExpression(t *testing.T) {
	input := "foobar;"
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("Program doesn't have enough statements. Got: %d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.Statements[0] is not an *ast.ExpressionStatement. Got: %T", program.Statements[0])
	}

	ident, ok := stmt.Expression.(*ast.Identifier)
	if !ok {
		t.Fatalf("Expr not an *ast.Identifier. Got: %T", stmt.Expression)
	}
	if ident.Value != "foobar" {
		t.Errorf("ident.Value not %s. Got: %s", "foobar", ident.Value)
	}
	if ident.TokenLiteral() != "foobar" {
		t.Errorf("ident.TokenLiteral() not %s. Got: %s", "foobar", ident.TokenLiteral())
	}
}

func TestIntegerLiteralExpression(t *testing.T) {
	input := "5;"

	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("Program doesn't have enough statements. Got: %d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.Statements[0] is not an *ast.ExpressionStatement. Got: %T", program.Statements[0])
	}

	literal, ok := stmt.Expression.(*ast.IntegerLiteral)
	if !ok {
		t.Fatalf("Expr not an *ast.IntegerLiteral. Got: %T", stmt.Expression)
	}
	if literal.Value != 5 {
		t.Errorf("literal.Value not %d. Got: %d", 5, literal.Value)
	}
	if literal.TokenLiteral() != "5" {
		t.Errorf("literal.TokenLiteral() not %s. Got: %s", "5", literal.TokenLiteral())
	}
}

func TestFloatLiteralExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
		literal  string
	}{
		{"3.14;", 3.14, "3.14"},
		{"0.5;", 0.5, "0.5"},
		{".5;", 0.5, ".5"},
	}

	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("Program doesn't have enough statements. Got: %d", len(program.Statements))
		}

		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("program.Statements[0] is not an *ast.ExpressionStatement. Got: %T", program.Statements[0])
		}

		literal, ok := stmt.Expression.(*ast.FloatLiteral)
		if !ok {
			t.Fatalf("Expr not an *ast.FloatLiteral. Got: %T", stmt.Expression)
		}
		if literal.Value != tt.expected {
			t.Errorf("literal.Value not %f. Got: %f", tt.expected, literal.Value)
		}
		if literal.TokenLiteral() != tt.literal {
			t.Errorf("literal.TokenLiteral() not %s. Got: %s", tt.literal, literal.TokenLiteral())
		}
	}
}

func TestParsingPrefixExpressions(t *testing.T) {
	prefixTests := []struct {
		input        string
		operator     string
		integerValue interface{}
	}{
		{"!5;", "!", 5},
		{"-15", "-", 15},
		{"-1.5", "-", 1.5},
		{"!true", "!", true},
		{"!false", "!", false},
	}

	for _, tt := range prefixTests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain %d statements. Got: %d", 1, len(program.Statements))
		}

		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("program.Statements[0] is not an *ast.ExpressionStatement. Got: %T", program.Statements[0])
		}

		prefixExpr, ok := stmt.Expression.(*ast.PrefixExpression)
		if !ok {
			t.Fatalf("stmt is not an *ast.PrefixExpression. Got: %T", stmt.Expression)
		}
		if prefixExpr.Operator != tt.operator {
			t.Fatalf("expr.Operator is not '%s'. Got: %s", tt.operator, prefixExpr.Operator)
		}
		if !testLiteralExpression(t, prefixExpr.Right, tt.integerValue) {
			return
		}
	}
}

func TestParsingInfixExpressions(t *testing.T) {
	infixTests := []struct {
		input      string
		leftValue  interface{}
		operator   string
		rightValue interface{}
	}{
		{"5 + 5;", 5, "+", 5},
		{"5 - 5;", 5, "-", 5},
		{"5 * 5;", 5, "*", 5},
		{"5 / 5;", 5, "/", 5},
		{"5 > 5;", 5, ">", 5},
		{"5 < 5;", 5, "<", 5},
		{"5 >= 5;", 5, ">=", 5},
		{"5 <= 5;", 5, "<=", 5},
		{"5 == 5;", 5, "==", 5},
		{"5 != 5;", 5, "!=", 5},
		{"true == true", true, "==", true},
		{"true != false", true, "!=", false},
		{"false == false", false, "==", false},
		{"true && false", true, "&&", false},
		{"true || false", true, "||", false},
		{"10 % 3", 10, "%", 3},
		{"1.5 + 2", 1.5, "+", 2},
		{"1.5 + 2.5", 1.5, "+", 2.5},
	}

	for _, tt := range infixTests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain %d statements. Got: %d", 1, len(program.Statements))
		}

		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("program.Statements[0] is not an *ast.ExpressionStatement. Got: %T", program.Statements[0])
		}

		if !testInfixExpression(t, stmt.Expression, tt.leftValue, tt.operator, tt.rightValue) {
			return
		}
	}
}

func TestParsingPostfixExpressions(t *testing.T) {
	postfixTests := []struct {
		input    string
		operator string
	}{
		{"five++", "++"},
		{"five--", "--"},
	}

	for _, tt := range postfixTests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain %d statements. Got: %d", 1, len(program.Statements))
		}

		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("program.Statements[0] is not an *ast.ExpressionStatement. Got: %T", program.Statements[0])
		}

		postfixExpr, ok := stmt.Expression.(*ast.PostfixExpression)
		if !ok {
			t.Fatalf("stmt is not an *ast.PostfixExpression. Got: %T", stmt.Expression)
		}
		if postfixExpr.Operator != tt.operator {
			t.Fatalf("expr.Operator is not '%s'. Got: %s", tt.operator, postfixExpr.Operator)
		}
	}
}

func TestOperatorPrecedenceParsing(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{
			"-a * b",
			"((-a) * b)",
		},
		{
			"!-a",
			"(!(-a))",
		},
		{
			"a + b + c",
			"((a + b) + c)",
		},
		{
			"a + b - c",
			"((a + b) - c)",
		},
		{
			"a * b * c",
			"((a * b) * c)",
		},
		{
			"a * b / c",
			"((a * b) / c)",
		},
		{
			"a + b / c",
			"(a + (b / c))",
		},
		{
			"a + b * c + d / e - f",
			"(((a + (b * c)) + (d / e)) - f)",
		},
		{
			"3 + 4; -5 * 5",
			"(3 + 4)((-5) * 5)",
		},
		{
			"5 > 4 == 3 < 4",
			"((5 > 4) == (3 < 4))",
		},
		{
			"5 < 4 != 3 > 4",
			"((5 < 4) != (3 > 4))",
		},
		{
			"3 + 4 * 5 == 3 * 1 + 4 * 5",
			"((3 + (4 * 5)) == ((3 * 1) + (4 * 5)))",
		},
		{
			"true",
			"true",
		},
		{
			"false",
			"false",
		},
		{
			"3 > 5 == false",
			"((3 > 5) == false)",
		},
		{
			"3 < 5 == true",
			"((3 < 5) == true)",
		},
		{
			"3 >= 5 == false",
			"((3 >= 5) == false)",
		},
		{
			"3 <= 5 == true",
			"((3 <= 5) == true)",
		},
		{
			"1 + (2 + 3) + 4",
			"((1 + (2 + 3)) + 4)",
		},
		{
			"(5 + 5) * 2",
			"((5 + 5) * 2)",
		},
		{
			"2 / (5 + 5)",
			"(2 / (5 + 5))",
		},
		{
			"(5 + 5) * 2 * (5 + 5)",
			"(((5 + 5) * 2) * (5 + 5))",
		},
		{
			"-(5 + 5)",
			"(-(5 + 5))",
		},
		{
			"!(true == true)",
			"(!(true == true))",
		},
		{
			"a + add(b * c) + d",
			"((a + add((b * c))) + d)",
		},
		{
			"add(a, b, 1, 2 * 3, 4 + 5, add(6, 7 * 8))",
			"add(a, b, 1, (2 * 3), (4 + 5), add(6, (7 * 8)))",
		},
		{
			"add(a + b + c * d / f + g)",
			"add((((a + b) + ((c * d) / f)) + g))",
		},
		{
			"a * [1, 2, 3, 4][b * c] * d",
			"((a * ([1, 2, 3, 4][(b * c)])) * d)",
		},
		{
			"add(a * b[2], b[1], 2 * [1, 2][1])",
			"add((a * (b[2])), (b[1]), (2 * ([1, 2][1])))",
		},
		{
			"a == b && c",
			"((a == b) && c)",
		},
		{
			"a || b == c",
			"(a || (b == c))",
		},
		{
			"a == b && c == d",
			"((a == b) && (c == d))",
		},
		{
			"a && b || c && d",
			"(((a && b) || c) && d)",
		},
	}

	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()
		checkParserErrors(t, p)

		actual := program.String()
		if actual != tt.expected {
			t.Errorf("Expected: %q, got: %q", tt.expected, actual)
		}
	}
}

func TestBooleanExpression(t *testing.T) {
	tests := []struct {
		input        string
		expectedBool bool
	}{
		{"true", true},
		{"false", false},
	}

	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program doesn't have enough statements. Got: %d", len(program.Statements))
		}

		stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
		if !ok {
			t.Fatalf("program.Statements[0] is not an *ast.ExpressionStatement. Got: %T", program.Statements[0])
		}

		boolean, ok := stmt.Expression.(*ast.Boolean)
		if !ok {
			t.Fatalf("exp not *ast.Boolean. Got: %T", stmt.Expression)
		}
		if boolean.Value != tt.expectedBool {
			t.Errorf("boolean.Value not %t. Got: %t", tt.expectedBool, boolean.Value)
		}
	}
}

func TestIfExpression(t *testing.T) {
	input := `if (x < y) { x }`
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program doesn't contain %d statements. Got: %d", 1, len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.Statements[0] is not an *ast.ExpressionStatement. Got: %T", program.Statements[0])
	}

	expr, ok := stmt.Expression.(*ast.IfExpression)
	if !ok {
		t.Fatalf("stmt.Expression is not an *ast.IfExpression. Got: %T", stmt.Expression)
	}
	if !testInfixExpression(t, expr.Condition, "x", "<", "y") {
		return
	}
	if len(expr.Consequence.Statements) != 1 {
		t.Errorf("Consequence is not 1 statement. Got: %d", len(expr.Consequence.Statements))
	}

	consequence, ok := expr.Consequence.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("expr.Consequence.Statements[0] is not an *ast.ExpressionStatement. Got: %T", expr.Consequence.Statements[0])
	}
	if !testIdentifier(t, consequence.Expression, "x") {
		return
	}
	if expr.Alternative != nil {
		t.Errorf("expr.Alternative.Statements was not nil. Got: %+v", expr.Alternative)
	}
}

func TestIfElseExpression(t *testing.T) {
	input := `if (x < y) { x } else { y }`

	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements does not contain %d statements. Got: %d\n", 1, len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. Got: %T", program.Statements[0])
	}

	exp, ok := stmt.Expression.(*ast.IfExpression)
	if !ok {
		t.Fatalf("stmt.Expression is not ast.IfExpression. Got: %T", stmt.Expression)
	}

	if !testInfixExpression(t, exp.Condition, "x", "<", "y") {
		return
	}

	if len(exp.Consequence.Statements) != 1 {
		t.Errorf("consequence is not 1 statements. Got: %d\n", len(exp.Consequence.Statements))
	}

	consequence, ok := exp.Consequence.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("Statements[0] is not ast.ExpressionStatement. Got: %T", exp.Consequence.Statements[0])
	}

	if !testIdentifier(t, consequence.Expression, "x") {
		return
	}

	if len(exp.Alternative.Statements) != 1 {
		t.Errorf("exp.Alternative.Statements does not contain 1 statements. Got: %d\n", len(exp.Alternative.Statements))
	}

	alternative, ok := exp.Alternative.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("Statements[0] is not ast.ExpressionStatement. Got: %T", exp.Alternative.Statements[0])
	}

	if !testIdentifier(t, alternative.Expression, "y") {
		return
	}
}

func TestFunctionLiteralParsing(t *testing.T) {
	input := `func(x, y) { x + y; }`
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()

	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements does not contain %d statements. Got: %d", 1, len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("program.Statements[0] is not ast.ExpressionStatement. Got: %T", program.Statements[0])
	}

	function, ok := stmt.Expression.(*ast.FunctionLiteral)
	if !ok {
		t.Fatalf("stmt.Expression is not an *ast.FunctionLiteral. Got: %T", stmt.Expression)
	}

	if len(function.Parameters) != 2 {
		t.Fatalf("function literal parameters wrong. Expected: 2, Got: %d", len(function.Parameters))
	}

	testLiteralExpression(t, function.Parameters[0], "x")
	testLiteralExpression(t, function.Parameters[1], "y")

	if len(function.Body.Statements) != 1 {
		t.Fatalf("function.Body.Statements wrong number of statements. Expected: 1, Got: %d", len(function.Body.Statements))
	}

	bodyStmt, ok := function.Body.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("function body stmt is not an *ast.ExpressionStatement. Got: %T", function.Body.Statements[0])
	}

	testInfixExpression(t, bodyStmt.Expression, "x", "+", "y")
}

func TestFunctionParameterParsing(t *testing.T) {
	tests := []struct {
		input          string
		expectedParams []string
	}{
		{input: "func() {};", expectedParams: []string{}},
		{input: "func(x) {};", expectedParams: []string{"x"}},
		{input: "func(x, y, z) {};", expectedParams: []string{"x", "y", "z"}},
	}

	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()
		checkParserErrors(t, p)

		stmt := program.Statements[0].(*ast.ExpressionStatement)
		function := stmt.Expression.(*ast.FunctionLiteral)

		if len(function.Parameters) != len(tt.expectedParams) {
			t.Errorf("length parameters wrong. Expected: %d. Got: %d\n", len(tt.expectedParams), len(function.Parameters))
		}

		for i, ident := range tt.expectedParams {
			testLiteralExpression(t, function.Parameters[i], ident)
		}
	}
}

func TestCallExpressionParsing(t *testing.T) {
	input := "add(1, 2 * 3, 4 + 5);"
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()

	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements does not contain %d statements. Got: %d", 1, len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("stmt is not an *ast.ExpressionStatement. Got: %T", program.Statements[0])
	}

	expr, ok := stmt.Expression.(*ast.CallExpression)
	if !ok {
		t.Fatalf("stmt.Expression is not an *ast.CallExpression. Got: %T", stmt.Expression)
	}

	if !testIdentifier(t, expr.Function, "add") {
		return
	}

	if len(expr.Arguments) != 3 {
		t.Fatalf("Wrong length of arguments. Got: %d", len(expr.Arguments))
	}

	testLiteralExpression(t, expr.Arguments[0], 1)
	testInfixExpression(t, expr.Arguments[1], 2, "*", 3)
	testInfixExpression(t, expr.Arguments[2], 4, "+", 5)
}

func TestCallExpressionParameterParsing(t *testing.T) {
	tests := []struct {
		input         string
		expectedIdent string
		expectedArgs  []string
	}{
		{
			input:         "add();",
			expectedIdent: "add",
			expectedArgs:  []string{},
		},
		{
			input:         "add(1);",
			expectedIdent: "add",
			expectedArgs:  []string{"1"},
		},
		{
			input:         "add(1, 2 * 3, 4 + 5);",
			expectedIdent: "add",
			expectedArgs:  []string{"1", "(2 * 3)", "(4 + 5)"},
		},
	}

	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()

		checkParserErrors(t, p)

		stmt := program.Statements[0].(*ast.ExpressionStatement)
		exp, ok := stmt.Expression.(*ast.CallExpression)
		if !ok {
			t.Fatalf("stmt.Expression is not an *ast.CallExpression. Got: %T", stmt.Expression)
		}

		if !testIdentifier(t, exp.Function, tt.expectedIdent) {
			return
		}

		if len(exp.Arguments) != len(tt.expectedArgs) {
			t.Fatalf("Wrong number of arguments. Expected: %d, Got: %d", len(tt.expectedArgs), len(exp.Arguments))
		}

		for i, arg := range tt.expectedArgs {
			if exp.Arguments[i].String() != arg {
				t.Errorf("Argument %d wrong. Expected: %q, Got: %q", i, arg, exp.Arguments[i].String())
			}
		}
	}
}

func TestStringLiteralExpression(t *testing.T) {
	input := `"hello world";`

	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)
	stmt := program.Statements[0].(*ast.ExpressionStatement)

	literal, ok := stmt.Expression.(*ast.StringLiteral)
	if !ok {
		t.Fatalf("expr not an *ast.StringLiteral. Got: %T", stmt.Expression)
	}

	if literal.Value != "hello world" {
		t.Errorf("literal.Value not %q. Got: %q", "hello world", literal.Value)
	}
}

func TestParsingArrayLiterals(t *testing.T) {
	input := "[1, 2 * 2, 3 + 3]"
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)

	array, ok := stmt.Expression.(*ast.ArrayLiteral)
	if !ok {
		t.Fatalf("expr not an *ast.ArrayLiteral. Got: %T", stmt.Expression)
	}

	if len(array.Elements) != 3 {
		t.Fatalf("len(array.Elements) not 3. Got: %d", len(array.Elements))
	}

	testIntegerLiteral(t, array.Elements[0], 1)
	testInfixExpression(t, array.Elements[1], 2, "*", 2)
	testInfixExpression(t, array.Elements[2], 3, "+", 3)
}

func TestParsingHashLiteralsStringKeys(t *testing.T) {
	input := `{"one": 1, "two": 2, "three": 3}`
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	stmt := program.Statements[0].(*ast.ExpressionStatement)

	hash, ok := stmt.Expression.(*ast.HashLiteral)
	if !ok {
		t.Fatalf("Expr is not an *ast.HashLiteral. Got: %T", stmt.Expression)
	}

	expected := map[string]int64{
		"one":   1,
		"two":   2,
		"three": 3,
	}

	if len(hash.Pairs) != len(expected) {
		t.Errorf("hash.Pairs has wrong length. Got: %d", len(hash.Pairs))
	}

	for key, value := range hash.Pairs {
		literal, ok := key.(*ast.StringLiteral)
		if !ok {
			t.Errorf("Key is not an *ast.StringLiteral. Got: %T", key)
			continue
		}

		expectedValue := expected[literal.String()]
		testIntegerLiteral(t, value, expectedValue)
	}
}

func TestParsingEmptyHashLiteral(t *testing.T) {
	input := "{}"
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	stmt := program.Statements[0].(*ast.ExpressionStatement)

	hash, ok := stmt.Expression.(*ast.HashLiteral)
	if !ok {
		t.Fatalf("Expr is not an *ast.HashLiteral. Got: %T", stmt.Expression)
	}

	if len(hash.Pairs) != 0 {
		t.Errorf("hash.Pairs has wrong length. Got: %d", len(hash.Pairs))
	}
}

func TestParsingHashLiteralsWithExpressions(t *testing.T) {
	input := `{"one": 0 + 1, "two": 10 - 8, "three": 15 / 5}`
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	stmt := program.Statements[0].(*ast.ExpressionStatement)

	hash, ok := stmt.Expression.(*ast.HashLiteral)
	if !ok {
		t.Fatalf("Expr is not an *ast.HashLiteral. Got: %T", stmt.Expression)
	}

	if len(hash.Pairs) != 3 {
		t.Errorf("hash.Pairs has wrong length. Got: %d", len(hash.Pairs))
	}

	tests := map[string]func(ast.Expression){
		"one": func(e ast.Expression) {
			testInfixExpression(t, e, 0, "+", 1)
		},
		"two": func(e ast.Expression) {
			testInfixExpression(t, e, 10, "-", 8)
		},
		"three": func(e ast.Expression) {
			testInfixExpression(t, e, 15, "/", 5)
		},
	}

	for key, value := range hash.Pairs {
		literal, ok := key.(*ast.StringLiteral)
		if !ok {
			t.Errorf("Key is not an *ast.StringLiteral. Got: %T", key)
			continue
		}

		testFunc, ok := tests[literal.String()]
		if !ok {
			t.Errorf("No test function for key %q found", literal.String())
			continue
		}

		testFunc(value)
	}
}

func TestParsingIndexExpressions(t *testing.T) {
	input := "myArray[1 + 1]"
	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)

	indexExp, ok := stmt.Expression.(*ast.IndexExpression)
	if !ok {
		t.Fatalf("Expr not an *ast.IndexExpression. Got: %T", stmt.Expression)
	}

	if !testIdentifier(t, indexExp.Left, "myArray") {
		return
	}

	if !testInfixExpression(t, indexExp.Index, 1, "+", 1) {
		return
	}
}

func TestFunctionLiteralWithName(t *testing.T) {
	input := `let myFunction = func() { };`

	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Body does not contain %d statements. Got: %d\n", 1, len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.LetStatement)
	if !ok {
		t.Fatalf("program.Statements[0] is not ast.LetStatement. Got: %T", program.Statements[0])
	}

	function, ok := stmt.Value.(*ast.FunctionLiteral)
	if !ok {
		t.Fatalf("stmt.Value is not ast.FunctionLiteral. Got: %T", stmt.Value)
	}

	if function.Name != "myFunction" {
		t.Fatalf("function literal name wrong. Expected 'myFunction'. Got: %q\n", function.Name)
	}
}

func testIdentifier(t *testing.T, expr ast.Expression, value string) bool {
	ident, ok := expr.(*ast.Identifier)
	if !ok {
		t.Errorf("expr not *ast.Identifier. got=%T", expr)
		return false
	}

	if ident.Value != value {
		t.Errorf("ident.Value not %s. Got: %s", value, ident.Value)
		return false
	}

	if ident.TokenLiteral() != value {
		t.Errorf("ident.TokenLiteral not %s. Got: %s", value, ident.TokenLiteral())
		return false
	}

	return true
}

func testInfixExpression(
	t *testing.T,
	expr ast.Expression,
	left interface{},
	operator string,
	right interface{},
) bool {
	opExpr, ok := expr.(*ast.InfixExpression)
	if !ok {
		t.Errorf("expr is not ast.InfixExpression. got=%T(%s)", expr, expr)
		return false
	}

	if !testLiteralExpression(t, opExpr.Left, left) {
		return false
	}

	if opExpr.Operator != operator {
		t.Errorf("exp.Operator is not '%s'. Got: %q", operator, opExpr.Operator)
		return false
	}

	if !testLiteralExpression(t, opExpr.Right, right) {
		return false
	}

	return true
}

func testBooleanLiteral(t *testing.T, expr ast.Expression, value bool) bool {
	b, ok := expr.(*ast.Boolean)
	if !ok {
		t.Errorf("exp not *ast.Boolean. got=%T", expr)
		return false
	}

	if b.Value != value {
		t.Errorf("b.Value not %t. got=%t", value, b.Value)
		return false
	}

	if b.TokenLiteral() != fmt.Sprintf("%t", value) {
		t.Errorf("bo.TokenLiteral not %t. got=%s", value, b.TokenLiteral())
		return false
	}

	return true
}

func testLiteralExpression(t *testing.T, expr ast.Expression, expected interface{}) bool {
	switch v := expected.(type) {
	case int:
		return testIntegerLiteral(t, expr, int64(v))
	case int64:
		return testIntegerLiteral(t, expr, v)
	case float64:
		return testFloatLiteral(t, expr, v)
	case string:
		return testIdentifier(t, expr, v)
	case bool:
		return testBooleanLiteral(t, expr, v)
	}
	t.Errorf("Type of expr not handled. Got: %T", expr)
	return false
}

func testIntegerLiteral(t *testing.T, intLiteral ast.Expression, value int64) bool {
	integer, ok := intLiteral.(*ast.IntegerLiteral)
	if !ok {
		t.Errorf("intLiteral not an *ast.IntegerLiteral. Got: %T", intLiteral)
		return false
	}
	if integer.Value != value {
		t.Errorf("integer.Value not %d. Got: %d", value, integer.Value)
		return false
	}
	if integer.TokenLiteral() != fmt.Sprintf("%d", value) {
		t.Errorf("integer.TokenLiteral() not %d. Got: %s", value, integer.TokenLiteral())
		return false
	}

	return true
}

func testFloatLiteral(t *testing.T, floatLiteral ast.Expression, value float64) bool {
	fl, ok := floatLiteral.(*ast.FloatLiteral)
	if !ok {
		t.Errorf("floatLiteral not an *ast.FloatLiteral. Got: %T", floatLiteral)
		return false
	}
	if fl.Value != value {
		t.Errorf("float.Value not %f. Got: %f", value, fl.Value)
		return false
	}

	return true
}

func checkParserErrors(t *testing.T, p *Parser) {
	errors := p.Errors()
	if len(errors) == 0 {
		return
	}

	t.Errorf("Parser has %d errors", len(errors))
	for _, msg := range errors {
		t.Errorf("Parser error: %s", msg)
	}
	t.FailNow()
}

func testLetStatement(t *testing.T, stmt ast.Statement, name string) bool {
	if stmt.TokenLiteral() != "let" {
		t.Errorf("stmt.TokenLiteral not 'let'. Got: %q", stmt.TokenLiteral())
		return false
	}

	letStmt, ok := stmt.(*ast.LetStatement)
	if !ok {
		t.Errorf("stmt is not an *ast.LetStatement. Got: %T", stmt)
		return false
	}

	if letStmt.Name.Value != name {
		t.Errorf("letStmt.Name.Value not '%s'. Got: %s", name, letStmt.Name.Value)
		return false
	}

	if letStmt.Name.TokenLiteral() != name {
		t.Errorf("letStmt.Name.TokenLiteral not '%s'. Got: %s", name, letStmt.Name.TokenLiteral())
		return false
	}

	return true
}

func testAssignStatement(t *testing.T, stmt ast.Statement, name string) bool {
	if stmt.TokenLiteral() != name {
		t.Errorf("stmt.TokenLiteral not %q. Got: %q", name, stmt.TokenLiteral())
		return false
	}

	assignStmt, ok := stmt.(*ast.AssignStatement)
	if !ok {
		t.Errorf("stmt is not an *ast.AssignStatement. Got: %T", stmt)
		return false
	}

	if assignStmt.Name.Value != name {
		t.Errorf("assignStmt.Name.Value not '%s'. Got: %s", name, assignStmt.Name.Value)
		return false
	}

	if assignStmt.Name.TokenLiteral() != name {
		t.Errorf("assignStmt.Name.TokenLiteral not '%s'. Got: %s", name, assignStmt.Name.TokenLiteral())
		return false
	}

	return true
}

func testConstStatement(t *testing.T, stmt ast.Statement, name string) bool {
	if stmt.TokenLiteral() != "const" {
		t.Errorf("stmt.TokenLiteral not 'const'. Got: %q", stmt.TokenLiteral())
		return false
	}

	constStmt, ok := stmt.(*ast.ConstStatement)
	if !ok {
		t.Errorf("stmt is not an *ast.ConstStatement. Got: %T", stmt)
		return false
	}

	if constStmt.Name.Value != name {
		t.Errorf("constStmt.Name.Value not '%s'. Got: %s", name, constStmt.Name.Value)
		return false
	}

	if constStmt.Name.TokenLiteral() != name {
		t.Errorf("constStmt.Name.TokenLiteral not '%s'. Got: %s", name, constStmt.Name.TokenLiteral())
		return false
	}

	return true
}

func TestEnvLiteralParsing(t *testing.T) {
	input := `let myObject = env({
  let a = 3;
  export myFunc = func() { a };
});`

	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements does not contain 1 statement. Got: %d", len(program.Statements))
	}

	letStmt, ok := program.Statements[0].(*ast.LetStatement)
	if !ok {
		t.Fatalf("stmt is not *ast.LetStatement. Got: %T", program.Statements[0])
	}

	envLit, ok := letStmt.Value.(*ast.EnvLiteral)
	if !ok {
		t.Fatalf("let value is not *ast.EnvLiteral. Got: %T", letStmt.Value)
	}

	if len(envLit.Body.Statements) != 2 {
		t.Fatalf("env body does not contain 2 statements. Got: %d", len(envLit.Body.Statements))
	}

	if _, ok := envLit.Body.Statements[0].(*ast.LetStatement); !ok {
		t.Fatalf("first env statement is not *ast.LetStatement. Got: %T", envLit.Body.Statements[0])
	}

	exportStmt, ok := envLit.Body.Statements[1].(*ast.ExportStatement)
	if !ok {
		t.Fatalf("second env statement is not *ast.ExportStatement. Got: %T", envLit.Body.Statements[1])
	}
	if exportStmt.Name.Value != "myFunc" {
		t.Fatalf("export name wrong. Got: %s", exportStmt.Name.Value)
	}
	if exportStmt.Constant {
		t.Fatal("expected mutable export")
	}
}

func TestExportStatements(t *testing.T) {
	tests := []struct {
		input        string
		expectedName string
		constant     bool
	}{
		{`export name = "boq";`, "name", false},
		{`export const PI = 3;`, "PI", true},
	}

	for _, tt := range tests {
		l := lexer.New(tt.input)
		p := New(l)
		program := p.ParseProgram()
		checkParserErrors(t, p)

		if len(program.Statements) != 1 {
			t.Fatalf("program.Statements does not contain 1 statement. Got: %d", len(program.Statements))
		}

		stmt, ok := program.Statements[0].(*ast.ExportStatement)
		if !ok {
			t.Fatalf("stmt is not *ast.ExportStatement. Got: %T", program.Statements[0])
		}
		if stmt.Name.Value != tt.expectedName {
			t.Fatalf("export name wrong. Expected %s, got %s", tt.expectedName, stmt.Name.Value)
		}
		if stmt.Constant != tt.constant {
			t.Fatalf("export constant flag wrong. Expected %t, got %t", tt.constant, stmt.Constant)
		}
	}
}

func TestExternStatementParsing(t *testing.T) {
	input := `extern greet;`

	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements does not contain 1 statement. Got: %d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ExternStatement)
	if !ok {
		t.Fatalf("stmt is not *ast.ExternStatement. Got: %T", program.Statements[0])
	}
	if stmt.Name.Value != "greet" {
		t.Fatalf("extern name = %q, want greet", stmt.Name.Value)
	}
}

func TestMetaStatementParsing(t *testing.T) {
	input := `library "math";
app "demo";
version "0.1.0";
author "Boq";`

	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 4 {
		t.Fatalf("program.Statements does not contain 4 statements. Got: %d", len(program.Statements))
	}

	lib, ok := program.Statements[0].(*ast.LibraryStatement)
	if !ok || lib.Name != "math" {
		t.Fatalf("library statement = %#v", program.Statements[0])
	}
	app, ok := program.Statements[1].(*ast.AppStatement)
	if !ok || app.Name != "demo" {
		t.Fatalf("app statement = %#v", program.Statements[1])
	}
	version, ok := program.Statements[2].(*ast.VersionStatement)
	if !ok || version.Value != "0.1.0" {
		t.Fatalf("version statement = %#v", program.Statements[2])
	}
	author, ok := program.Statements[3].(*ast.AuthorStatement)
	if !ok || author.Value != "Boq" {
		t.Fatalf("author statement = %#v", program.Statements[3])
	}
}

func TestImportStatementParsing(t *testing.T) {
	input := `import("some_file.boq", "other.boq");`

	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements does not contain 1 statement. Got: %d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.ImportStatement)
	if !ok {
		t.Fatalf("stmt is not *ast.ImportStatement. Got: %T", program.Statements[0])
	}
	if len(stmt.Paths) != 2 {
		t.Fatalf("expected 2 import paths, got %d", len(stmt.Paths))
	}
	if stmt.Paths[0].Value != "some_file.boq" || stmt.Paths[1].Value != "other.boq" {
		t.Fatalf("import paths wrong: %q, %q", stmt.Paths[0].Value, stmt.Paths[1].Value)
	}
}

func TestImportNotValidOnAssignment(t *testing.T) {
	l := lexer.New(`let x = import("some_file.boq");`)
	p := New(l)
	p.ParseProgram()
	if len(p.Errors()) == 0 {
		t.Fatal("expected parse error for import used as an expression")
	}
}

func TestUseStatementParsing(t *testing.T) {
	input := `use("fs", "demo");`

	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements does not contain 1 statement. Got: %d", len(program.Statements))
	}

	stmt, ok := program.Statements[0].(*ast.UseStatement)
	if !ok {
		t.Fatalf("stmt is not *ast.UseStatement. Got: %T", program.Statements[0])
	}
	if len(stmt.Names) != 2 {
		t.Fatalf("expected 2 use names, got %d", len(stmt.Names))
	}
	if stmt.Names[0].Value != "fs" || stmt.Names[1].Value != "demo" {
		t.Fatalf("use names wrong: %q, %q", stmt.Names[0].Value, stmt.Names[1].Value)
	}
}

func TestUseNotValidOnAssignment(t *testing.T) {
	l := lexer.New(`let x = use("fs");`)
	p := New(l)
	p.ParseProgram()
	if len(p.Errors()) == 0 {
		t.Fatal("expected parse error for use used as an expression")
	}
	if p.Errors()[0].Code != "E0213" {
		t.Fatalf("expected E0213, got %s", p.Errors()[0].Code)
	}
}

func TestMemberExpressionParsing(t *testing.T) {
	input := `myObject.setName("josh");`

	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	stmt, ok := program.Statements[0].(*ast.ExpressionStatement)
	if !ok {
		t.Fatalf("stmt is not *ast.ExpressionStatement. Got: %T", program.Statements[0])
	}

	call, ok := stmt.Expression.(*ast.CallExpression)
	if !ok {
		t.Fatalf("expression is not *ast.CallExpression. Got: %T", stmt.Expression)
	}

	member, ok := call.Function.(*ast.MemberExpression)
	if !ok {
		t.Fatalf("call function is not *ast.MemberExpression. Got: %T", call.Function)
	}
	if member.Member.Value != "setName" {
		t.Fatalf("member name wrong. Got: %s", member.Member.Value)
	}
}

func TestMemberAssignParsing(t *testing.T) {
	input := `myObject.somethingElse = "changed";`

	l := lexer.New(input)
	p := New(l)
	program := p.ParseProgram()
	checkParserErrors(t, p)

	stmt, ok := program.Statements[0].(*ast.MemberAssignStatement)
	if !ok {
		t.Fatalf("stmt is not *ast.MemberAssignStatement. Got: %T", program.Statements[0])
	}
	if stmt.Member.Value != "somethingElse" {
		t.Fatalf("member name wrong. Got: %s", stmt.Member.Value)
	}
}

func TestParseErrors(t *testing.T) {
	cases := []struct {
		input string
		code  string
	}{
		{"(x)++", "E0211"},
		{"arr[0]++", "E0211"},
		{"++x", "E0202"},
		{"x++++", "E0211"},
		{"if (true) { 1 } else if (false) { 2 }", "E0209"},
		{"arr[0] = 1", "E0206"},
		{"return;", "E0202"},
		{"import()", "E0207"},
		{"env(1)", "E0201"},
		{"for (const x = 1; x < 2; x++) { x }", "E0205"},
		{"[1,]", "E0209"},
		{"add(1,)", "E0209"},
		{";", "E0209"},
		{"let x = ;", "E0202"},
		{`let x = import("file.boq");`, "E0210"},
		{`use()`, "E0213"},
		{`let x = use("fs");`, "E0213"},
		{`library math;`, "E0212"},
		{`app;`, "E0212"},
		{"if (true) { 1", "E0208"},
		{`"hello`, "E0102"},
		{"/* open", "E0103"},
		{"&", "E0101"},
		{"08", "E0203"},
	}

	for _, tt := range cases {
		_, errs := Parse(tt.input)
		if len(errs) == 0 {
			t.Errorf("expected parse errors for %q", tt.input)
			continue
		}
		found := false
		for _, err := range errs {
			if string(err.Code) == tt.code {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Parse(%q) errors %v, want code %s", tt.input, errs, tt.code)
		}
	}
}
