// Package parser parses Boq source into an AST.
package parser

import (
	"fmt"
	"strconv"

	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/internal/diag"
	"github.com/bosley/boq/lexer"
	"github.com/bosley/boq/token"
)

// Prefix expressions are often referred to as unary expressions: -x
// Infix expressions are often referred to as binary expressions: 5 * 5

// Define operator precedence constants
const (
	Lowest      = iota + 1
	Logical     // && and ||
	Equals      // == and !=
	LessGreater // > or <
	Sum         // +
	Product     // *
	Mod         // %
	Prefix      // -x or !x
	Call        // myFunction(x)
	Index       // array[index], hash[key], object.member
)

// Define operator precedence table
var precedences = map[token.Type]int{
	token.EqualEqual:   Equals,
	token.BangEqual:    Equals,
	token.Less:         LessGreater,
	token.Greater:      LessGreater,
	token.LessEqual:    LessGreater,
	token.GreaterEqual: LessGreater,
	token.Plus:         Sum,
	token.Minus:        Sum,
	token.Slash:        Product,
	token.Star:         Product,
	token.Mod:          Mod,
	token.And:          Logical,
	token.Or:           Logical,
	token.LeftParen:    Call,
	token.LeftBracket:  Index,
	token.Period:       Index,
}

type (
	prefixParseFunc  func() ast.Expression
	infixParseFunc   func(ast.Expression) ast.Expression
	postfixParseFunc func() ast.Expression
)

// Parser holds a Lexer, its errors, the currentToken, peekToken (next token), and
// prevToken (used for ++ and --), as well as the prefix/infix/postfix functions
type Parser struct {
	lexer    *lexer.Lexer
	errors   []diag.Diagnostic
	filename string

	currentToken token.Token
	peekToken    token.Token
	prevToken    token.Token

	prefixParseFuncs  map[token.Type]prefixParseFunc
	infixParseFuncs   map[token.Type]infixParseFunc
	postfixParseFuncs map[token.Type]postfixParseFunc
}

// Parse lexes and parses Boq source. The returned AST may be partial when
// the error list is non-empty.
func Parse(input string) (*ast.RootNode, []diag.Diagnostic) {
	return ParseFile("<input>", input)
}

// ParseFile lexes and parses Boq source tagged with filename.
func ParseFile(filename, input string) (*ast.RootNode, []diag.Diagnostic) {
	p := New(lexer.NewFile(filename, input))
	return p.ParseProgram(), p.Errors()
}

// New takes a Lexer, creates a Parser with that Lexer, sets the current and
// peek tokens, and returns the Parser.
func New(l *lexer.Lexer) *Parser {
	p := &Parser{
		lexer:             l,
		errors:            []diag.Diagnostic{},
		filename:          l.Filename(),
		prefixParseFuncs:  make(map[token.Type]prefixParseFunc),
		infixParseFuncs:   make(map[token.Type]infixParseFunc),
		postfixParseFuncs: make(map[token.Type]postfixParseFunc),
	}

	// Register all of our prefix parse funcs
	p.registerPrefix(token.Identifier, p.parseIdentifier)
	p.registerPrefix(token.Integer, p.parseIntegerLiteral)
	p.registerPrefix(token.Float, p.parseFloatLiteral)
	p.registerPrefix(token.Bang, p.parsePrefixExpression)
	p.registerPrefix(token.Minus, p.parsePrefixExpression)
	p.registerPrefix(token.True, p.parseBoolean)
	p.registerPrefix(token.False, p.parseBoolean)
	p.registerPrefix(token.LeftParen, p.parseGroupedExpression)
	p.registerPrefix(token.If, p.parseIfExpression)
	p.registerPrefix(token.Function, p.parseFunctionLiteral)
	p.registerPrefix(token.String, p.parseStringLiteral)
	p.registerPrefix(token.LeftBracket, p.parseArrayLiteral)
	p.registerPrefix(token.LeftBrace, p.parseHashLiteral)
	p.registerPrefix(token.Env, p.parseEnvLiteral)

	// Register all of our infix parse funcs
	p.registerInfix(token.Plus, p.parseInfixExpression)
	p.registerInfix(token.Minus, p.parseInfixExpression)
	p.registerInfix(token.Slash, p.parseInfixExpression)
	p.registerInfix(token.Star, p.parseInfixExpression)
	p.registerInfix(token.Mod, p.parseInfixExpression)
	p.registerInfix(token.EqualEqual, p.parseInfixExpression)
	p.registerInfix(token.BangEqual, p.parseInfixExpression)
	p.registerInfix(token.Less, p.parseInfixExpression)
	p.registerInfix(token.Greater, p.parseInfixExpression)
	p.registerInfix(token.LessEqual, p.parseInfixExpression)
	p.registerInfix(token.GreaterEqual, p.parseInfixExpression)
	p.registerInfix(token.LeftParen, p.parseCallExpression)
	p.registerInfix(token.LeftBracket, p.parseIndexExpr)
	p.registerInfix(token.Period, p.parseMemberExpr)
	p.registerInfix(token.And, p.parseInfixExpression)
	p.registerInfix(token.Or, p.parseInfixExpression)

	// Register all of our postfix parse funcs
	p.registerPostfix(token.PlusPlus, p.parsePostfixExpression)
	p.registerPostfix(token.MinusMinus, p.parsePostfixExpression)

	// Read two tokens, so currentToken and peekToken are both set.
	p.nextToken()
	p.nextToken()

	return p
}

// ParseProgram parses tokens and creates an AST. It returns the RootNode
// which holds a slice of Statements (and in turn, the rest of the tree)
func (p *Parser) ParseProgram() *ast.RootNode {
	rootNode := &ast.RootNode{}
	rootNode.Statements = []ast.Statement{}

	for !p.currentTokenTypeIs(token.EOF) {
		if p.currentTokenTypeIs(token.Illegal) {
			p.nextToken()
			continue
		}
		stmt := p.parseStatement()
		if stmt != nil {
			rootNode.Statements = append(rootNode.Statements, stmt)
		}
		p.nextToken()
	}

	return rootNode
}

func (p *Parser) parseStatement() ast.Statement {
	switch p.currentToken.Type {
	case token.Semicolon:
		p.errorAt(p.currentToken, diag.E0209, "unexpected token `;`", "unexpected `;`")
		return nil
	case token.Let:
		return p.parseLetStatement()
	case token.Const:
		return p.parseConstStatement()
	case token.Return:
		return p.parseReturnStatement()
	case token.Break:
		return p.parseBreakStatement()
	case token.Continue:
		return p.parseContinueStatement()
	case token.For:
		return p.parseForStatement()
	case token.Export:
		return p.parseExportStatement()
	case token.Import:
		return p.parseImportStatement()
	case token.Use:
		return p.parseUseStatement()
	case token.Extern:
		return p.parseExternStatement()
	case token.Library:
		return p.parseLibraryStatement()
	case token.App:
		return p.parseAppStatement()
	case token.Version:
		return p.parseVersionStatement()
	case token.Author:
		return p.parseAuthorStatement()
	case token.Identifier:
		if p.peekTokenTypeIs(token.Equal) {
			return p.parseAssignStatement()
		}
		return p.parseExprStatement()
	default:
		return p.parseExprStatement()
	}
}

func (p *Parser) parseIdentifier() ast.Expression {
	postfix := p.postfixParseFuncs[p.peekToken.Type]
	if postfix != nil {
		p.nextToken()
		return postfix()
	}

	return &ast.Identifier{
		Token: p.currentToken,
		Value: p.currentToken.Literal,
	}
}

func (p *Parser) nextToken() {
	p.prevToken = p.currentToken
	p.currentToken = p.peekToken
	p.peekToken = p.lexer.NextToken()
	p.skipIllegal()
}

func (p *Parser) skipIllegal() {
	for p.currentTokenTypeIs(token.Illegal) {
		p.currentToken = p.peekToken
		p.peekToken = p.lexer.NextToken()
		if p.currentTokenTypeIs(token.EOF) {
			break
		}
	}
	for p.peekTokenTypeIs(token.Illegal) {
		p.peekToken = p.lexer.NextToken()
	}
}

// Errors is simply a helper function that returns the parser's errors
func (p *Parser) Errors() []diag.Diagnostic {
	out := append([]diag.Diagnostic{}, p.lexer.Errors()...)
	out = append(out, p.errors...)
	return out
}

func (p *Parser) peekError(t token.Type) {
	if p.peekTokenTypeIs(token.EOF) && isCloser(t) {
		p.unclosedError(t, p.peekToken)
		return
	}
	p.errorAt(
		p.peekToken,
		diag.E0201,
		fmt.Sprintf("expected %s, got %s", tokenName(t), tokenName(p.peekToken.Type)),
		fmt.Sprintf("expected %s", tokenName(t)),
	)
}

func (p *Parser) errorAt(tok token.Token, code diag.Code, message, label string) {
	p.errors = append(p.errors, diag.New(code, diag.CategoryParse, p.filename, tok, message, label))
}

func (p *Parser) unclosedError(closer token.Type, tok token.Token) {
	p.errorAt(
		tok,
		diag.E0208,
		fmt.Sprintf("unclosed delimiter, expected %s", tokenName(closer)),
		fmt.Sprintf("expected %s", tokenName(closer)),
	)
}

func isCloser(t token.Type) bool {
	return t == token.RightParen || t == token.RightBrace || t == token.RightBracket
}

func tokenName(t token.Type) string {
	switch t {
	case token.Identifier:
		return "identifier"
	case token.Integer:
		return "integer"
	case token.Float:
		return "float"
	case token.String:
		return "string"
	case token.Illegal:
		return "unexpected character"
	case token.EOF:
		return "end of file"
	case token.Function:
		return "`func`"
	case token.Let:
		return "`let`"
	case token.Const:
		return "`const`"
	case token.True:
		return "`true`"
	case token.False:
		return "`false`"
	case token.If:
		return "`if`"
	case token.Else:
		return "`else`"
	case token.Return:
		return "`return`"
	case token.For:
		return "`for`"
	case token.Break:
		return "`break`"
	case token.Continue:
		return "`continue`"
	case token.Env:
		return "`env`"
	case token.Export:
		return "`export`"
	case token.Import:
		return "`import`"
	default:
		if t == "" {
			return "end of file"
		}
		return fmt.Sprintf("`%s`", t)
	}
}

func (p *Parser) currentTokenTypeIs(t token.Type) bool {
	return p.currentToken.Type == t
}

func (p *Parser) peekTokenTypeIs(t token.Type) bool {
	return p.peekToken.Type == t
}

func (p *Parser) expectPeekType(t token.Type) bool {
	if p.peekTokenTypeIs(t) {
		p.nextToken()
		return true
	}

	p.peekError(t)
	return false
}

func (p *Parser) peekTokenPrecedence() int {
	if p, ok := precedences[p.peekToken.Type]; ok {
		return p
	}

	return Lowest
}

func (p *Parser) currentTokenPrecedence() int {
	if p, ok := precedences[p.currentToken.Type]; ok {
		return p
	}

	return Lowest
}

func (p *Parser) parseAssignStatement() *ast.AssignStatement {
	stmt := &ast.AssignStatement{Token: p.currentToken}

	stmt.Name = &ast.Identifier{
		Token: p.currentToken,
		Value: p.currentToken.Literal,
	}

	if !p.expectPeekType(token.Equal) {
		return nil
	}

	p.nextToken()

	stmt.Value = p.parseExpr(Lowest)

	if p.peekTokenTypeIs(token.Semicolon) {
		p.nextToken()
	}

	return stmt
}

func (p *Parser) parseLetStatement() *ast.LetStatement {
	stmt := &ast.LetStatement{Token: p.currentToken}

	if !p.expectPeekType(token.Identifier) {
		return nil
	}

	stmt.Name = &ast.Identifier{
		Token: p.currentToken,
		Value: p.currentToken.Literal,
	}

	if !p.expectPeekType(token.Equal) {
		return nil
	}

	p.nextToken()

	stmt.Value = p.parseExpr(Lowest)

	if fl, ok := stmt.Value.(*ast.FunctionLiteral); ok {
		fl.Name = stmt.Name.Value
	}

	if p.peekTokenTypeIs(token.Semicolon) {
		p.nextToken()
	}

	return stmt
}

func (p *Parser) parseConstStatement() *ast.ConstStatement {
	stmt := &ast.ConstStatement{Token: p.currentToken}

	if !p.expectPeekType(token.Identifier) {
		return nil
	}

	stmt.Name = &ast.Identifier{
		Token: p.currentToken,
		Value: p.currentToken.Literal,
	}

	if !p.expectPeekType(token.Equal) {
		return nil
	}

	p.nextToken()

	stmt.Value = p.parseExpr(Lowest)

	if fl, ok := stmt.Value.(*ast.FunctionLiteral); ok {
		fl.Name = stmt.Name.Value
	}

	if p.peekTokenTypeIs(token.Semicolon) {
		p.nextToken()
	}

	return stmt
}

func (p *Parser) parseReturnStatement() *ast.ReturnStatement {
	stmt := &ast.ReturnStatement{Token: p.currentToken}

	p.nextToken()

	stmt.ReturnValue = p.parseExpr(Lowest)

	if p.peekTokenTypeIs(token.Semicolon) {
		p.nextToken()
	}

	return stmt
}

func (p *Parser) parseBreakStatement() *ast.BreakStatement {
	stmt := &ast.BreakStatement{Token: p.currentToken}

	if p.peekTokenTypeIs(token.Semicolon) {
		p.nextToken()
	}

	return stmt
}

func (p *Parser) parseContinueStatement() *ast.ContinueStatement {
	stmt := &ast.ContinueStatement{Token: p.currentToken}

	if p.peekTokenTypeIs(token.Semicolon) {
		p.nextToken()
	}

	return stmt
}

func (p *Parser) parseForStatement() *ast.ForStatement {
	stmt := &ast.ForStatement{Token: p.currentToken}

	if !p.expectPeekType(token.LeftParen) {
		return nil
	}

	p.nextToken()

	switch {
	case p.currentTokenTypeIs(token.Let):
		stmt.Init = p.parseLetStatement()
	case p.currentTokenTypeIs(token.Identifier) && p.peekTokenTypeIs(token.Equal):
		stmt.Init = p.parseAssignStatement()
	default:
		p.errorAt(
			p.currentToken,
			diag.E0205,
			fmt.Sprintf("expected for-loop initializer to be a let binding or assignment, got %s", tokenName(p.currentToken.Type)),
			"expected `let` or assignment",
		)
		return nil
	}

	if stmt.Init == nil {
		return nil
	}

	if !p.currentTokenTypeIs(token.Semicolon) {
		p.peekError(token.Semicolon)
		return nil
	}

	p.nextToken()
	stmt.Condition = p.parseExpr(Lowest)
	if stmt.Condition == nil {
		return nil
	}

	if !p.expectPeekType(token.Semicolon) {
		return nil
	}

	p.nextToken()

	if p.currentTokenTypeIs(token.Identifier) && p.peekTokenTypeIs(token.Equal) {
		stmt.Post = p.parseAssignStatement()
	} else {
		stmt.Post = p.parseExprStatement()
	}

	if stmt.Post == nil {
		return nil
	}

	if !p.expectPeekType(token.RightParen) {
		return nil
	}

	if !p.expectPeekType(token.LeftBrace) {
		return nil
	}

	stmt.Body = p.parseBlockStatement()

	return stmt
}

func (p *Parser) parseExprStatement() ast.Statement {
	stmtToken := p.currentToken
	expr := p.parseExpr(Lowest)

	if p.peekTokenTypeIs(token.Equal) {
		member, ok := expr.(*ast.MemberExpression)
		if !ok {
			p.errorAt(stmtToken, diag.E0206, "invalid assignment target", "cannot assign here")
			return nil
		}

		p.nextToken()
		p.nextToken()

		stmt := &ast.MemberAssignStatement{
			Token:  member.Token,
			Object: member.Object,
			Member: member.Member,
			Value:  p.parseExpr(Lowest),
		}

		if p.peekTokenTypeIs(token.Semicolon) {
			p.nextToken()
		}

		return stmt
	}

	stmt := &ast.ExpressionStatement{Token: stmtToken, Expression: expr}

	if p.peekTokenTypeIs(token.Semicolon) {
		p.nextToken()
	}

	return stmt
}

func (p *Parser) parseExportStatement() *ast.ExportStatement {
	stmt := &ast.ExportStatement{Token: p.currentToken}

	if p.peekTokenTypeIs(token.Const) {
		p.nextToken()
		stmt.Constant = true
	}

	if !p.expectPeekType(token.Identifier) {
		return nil
	}

	stmt.Name = &ast.Identifier{
		Token: p.currentToken,
		Value: p.currentToken.Literal,
	}

	if !p.expectPeekType(token.Equal) {
		return nil
	}

	p.nextToken()
	stmt.Value = p.parseExpr(Lowest)

	if fl, ok := stmt.Value.(*ast.FunctionLiteral); ok {
		fl.Name = stmt.Name.Value
	}

	if p.peekTokenTypeIs(token.Semicolon) {
		p.nextToken()
	}

	return stmt
}

func (p *Parser) parseImportStatement() *ast.ImportStatement {
	stmt := &ast.ImportStatement{Token: p.currentToken}

	if !p.expectPeekType(token.LeftParen) {
		return nil
	}

	if p.peekTokenTypeIs(token.RightParen) {
		p.errorAt(p.currentToken, diag.E0207, "import requires at least one string literal path", "expected a path")
		return nil
	}

	for {
		if !p.expectPeekType(token.String) {
			return nil
		}

		stmt.Paths = append(stmt.Paths, &ast.StringLiteral{
			Token: p.currentToken,
			Value: p.currentToken.Literal,
		})

		if p.peekTokenTypeIs(token.Comma) {
			p.nextToken()
			continue
		}
		break
	}

	if !p.expectPeekType(token.RightParen) {
		return nil
	}

	if p.peekTokenTypeIs(token.Semicolon) {
		p.nextToken()
	}

	return stmt
}

func (p *Parser) parseUseStatement() *ast.UseStatement {
	stmt := &ast.UseStatement{Token: p.currentToken}

	if !p.expectPeekType(token.LeftParen) {
		return nil
	}

	if p.peekTokenTypeIs(token.RightParen) {
		p.errorAt(p.currentToken, diag.E0213, "use requires at least one string literal module name", "expected a module name")
		return nil
	}

	for {
		if !p.expectPeekType(token.String) {
			p.errors[len(p.errors)-1].Code = diag.E0213
			return nil
		}

		stmt.Names = append(stmt.Names, &ast.StringLiteral{
			Token: p.currentToken,
			Value: p.currentToken.Literal,
		})

		if p.peekTokenTypeIs(token.Comma) {
			p.nextToken()
			continue
		}
		break
	}

	if !p.expectPeekType(token.RightParen) {
		return nil
	}

	if p.peekTokenTypeIs(token.Semicolon) {
		p.nextToken()
	}

	return stmt
}

func (p *Parser) parseMetaString(kind string) (string, bool) {
	if !p.peekTokenTypeIs(token.String) {
		p.errorAt(p.peekToken, diag.E0212, kind+" requires a string", "expected a string")
		return "", false
	}
	p.nextToken()
	value := p.currentToken.Literal
	if p.peekTokenTypeIs(token.Semicolon) {
		p.nextToken()
	}
	return value, true
}

func (p *Parser) parseLibraryStatement() *ast.LibraryStatement {
	stmt := &ast.LibraryStatement{Token: p.currentToken}
	name, ok := p.parseMetaString("`library`")
	if !ok {
		return nil
	}
	stmt.Name = name
	return stmt
}

func (p *Parser) parseAppStatement() *ast.AppStatement {
	stmt := &ast.AppStatement{Token: p.currentToken}
	name, ok := p.parseMetaString("`app`")
	if !ok {
		return nil
	}
	stmt.Name = name
	return stmt
}

func (p *Parser) parseVersionStatement() *ast.VersionStatement {
	stmt := &ast.VersionStatement{Token: p.currentToken}
	value, ok := p.parseMetaString("`version`")
	if !ok {
		return nil
	}
	stmt.Value = value
	return stmt
}

func (p *Parser) parseAuthorStatement() *ast.AuthorStatement {
	stmt := &ast.AuthorStatement{Token: p.currentToken}
	value, ok := p.parseMetaString("`author`")
	if !ok {
		return nil
	}
	stmt.Value = value
	return stmt
}

func (p *Parser) parseExternStatement() *ast.ExternStatement {
	stmt := &ast.ExternStatement{Token: p.currentToken}

	if !p.expectPeekType(token.Identifier) {
		return nil
	}

	stmt.Name = &ast.Identifier{
		Token: p.currentToken,
		Value: p.currentToken.Literal,
	}

	if p.peekTokenTypeIs(token.Semicolon) {
		p.nextToken()
	}

	return stmt
}

func (p *Parser) parseEnvLiteral() ast.Expression {
	lit := &ast.EnvLiteral{Token: p.currentToken}

	if !p.expectPeekType(token.LeftParen) {
		return nil
	}

	if !p.expectPeekType(token.LeftBrace) {
		return nil
	}

	lit.Body = p.parseBlockStatement()

	if !p.expectPeekType(token.RightParen) {
		return nil
	}

	return lit
}

func (p *Parser) parseMemberExpr(left ast.Expression) ast.Expression {
	expr := &ast.MemberExpression{Token: p.currentToken, Object: left}

	if !p.expectPeekType(token.Identifier) {
		return nil
	}

	expr.Member = &ast.Identifier{
		Token: p.currentToken,
		Value: p.currentToken.Literal,
	}

	return expr
}

func (p *Parser) parseExpr(precedence int) ast.Expression {
	prefix := p.prefixParseFuncs[p.currentToken.Type]
	if prefix == nil {
		p.noPrefixParseFuncError(p.currentToken.Type)
		return nil
	}
	leftExpr := prefix()

	for !p.peekTokenTypeIs(token.Semicolon) && precedence < p.peekTokenPrecedence() {
		infix := p.infixParseFuncs[p.peekToken.Type]
		if infix == nil {
			break
		}

		p.nextToken()
		leftExpr = infix(leftExpr)
	}

	if p.peekTokenTypeIs(token.PlusPlus) || p.peekTokenTypeIs(token.MinusMinus) {
		p.nextToken()
		p.errorAt(
			p.currentToken,
			diag.E0211,
			"postfix ++ and -- require an identifier",
			"++/-- needs a name",
		)
		return nil
	}

	return leftExpr
}

func (p *Parser) parseIntegerLiteral() ast.Expression {
	lit := &ast.IntegerLiteral{Token: p.currentToken}

	value, err := strconv.ParseInt(p.currentToken.Literal, 0, 64)
	if err != nil {
		p.errorAt(
			p.currentToken,
			diag.E0203,
			fmt.Sprintf("could not parse %q as integer", p.currentToken.Literal),
			"invalid integer",
		)
		return nil
	}

	lit.Value = value

	return lit
}

func (p *Parser) parseFloatLiteral() ast.Expression {
	lit := &ast.FloatLiteral{Token: p.currentToken}

	value, err := strconv.ParseFloat(p.currentToken.Literal, 64)
	if err != nil {
		p.errorAt(
			p.currentToken,
			diag.E0204,
			fmt.Sprintf("could not parse %q as float", p.currentToken.Literal),
			"invalid float",
		)
		return nil
	}

	lit.Value = value

	return lit
}

func (p *Parser) parseBoolean() ast.Expression {
	return &ast.Boolean{
		Token: p.currentToken,
		Value: p.currentTokenTypeIs(token.True),
	}
}

func (p *Parser) parseGroupedExpression() ast.Expression {
	p.nextToken()

	expr := p.parseExpr(Lowest)

	if !p.expectPeekType(token.RightParen) {
		return nil
	}

	return expr
}

func (p *Parser) parseBlockStatement() *ast.BlockStatement {
	block := &ast.BlockStatement{Token: p.currentToken}
	block.Statements = []ast.Statement{}

	p.nextToken()

	for !p.currentTokenTypeIs(token.RightBrace) && !p.currentTokenTypeIs(token.EOF) {
		if p.currentTokenTypeIs(token.Illegal) {
			p.nextToken()
			continue
		}
		stmt := p.parseStatement()
		if stmt != nil {
			block.Statements = append(block.Statements, stmt)
		}
		p.nextToken()
	}

	if p.currentTokenTypeIs(token.EOF) {
		p.unclosedError(token.RightBrace, block.Token)
	}

	return block
}

func (p *Parser) parseIfExpression() ast.Expression {
	expr := &ast.IfExpression{Token: p.currentToken}

	if !p.expectPeekType(token.LeftParen) {
		return nil
	}

	p.nextToken()
	expr.Condition = p.parseExpr(Lowest)

	if !p.expectPeekType(token.RightParen) {
		return nil
	}

	if !p.expectPeekType(token.LeftBrace) {
		return nil
	}

	expr.Consequence = p.parseBlockStatement()

	if p.peekTokenTypeIs(token.Else) {
		p.nextToken()

		if p.peekTokenTypeIs(token.If) {
			p.errorAt(p.peekToken, diag.E0209, "`else if` is not supported; use `else { if ... }`", "unexpected `if`")
			return nil
		}

		if !p.expectPeekType(token.LeftBrace) {
			return nil
		}

		expr.Alternative = p.parseBlockStatement()
	}

	return expr
}

func (p *Parser) parseFunctionParameters() []*ast.Identifier {
	identifiers := []*ast.Identifier{}

	if p.peekTokenTypeIs(token.RightParen) {
		p.nextToken()
		return identifiers
	}

	p.nextToken()

	ident := &ast.Identifier{
		Token: p.currentToken,
		Value: p.currentToken.Literal,
	}
	identifiers = append(identifiers, ident)

	for p.peekTokenTypeIs(token.Comma) {
		p.nextToken()
		p.nextToken()

		ident := &ast.Identifier{
			Token: p.currentToken,
			Value: p.currentToken.Literal,
		}
		identifiers = append(identifiers, ident)
	}

	if !p.expectPeekType(token.RightParen) {
		return nil
	}

	return identifiers
}

func (p *Parser) parseFunctionLiteral() ast.Expression {
	lit := &ast.FunctionLiteral{Token: p.currentToken}

	if !p.expectPeekType(token.LeftParen) {
		return nil
	}

	lit.Parameters = p.parseFunctionParameters()

	if !p.expectPeekType(token.LeftBrace) {
		return nil
	}

	lit.Body = p.parseBlockStatement()

	return lit
}

func (p *Parser) parseStringLiteral() ast.Expression {
	return &ast.StringLiteral{
		Token: p.currentToken,
		Value: p.currentToken.Literal,
	}
}

func (p *Parser) parseArrayLiteral() ast.Expression {
	array := &ast.ArrayLiteral{Token: p.currentToken}
	array.Elements = p.parseExprList(token.RightBracket)

	return array
}

func (p *Parser) parseHashLiteral() ast.Expression {
	hash := &ast.HashLiteral{
		Token: p.currentToken,
		Pairs: make(map[ast.Expression]ast.Expression),
	}

	for !p.peekTokenTypeIs(token.RightBrace) {
		if p.peekTokenTypeIs(token.EOF) {
			p.unclosedError(token.RightBrace, hash.Token)
			return nil
		}
		p.nextToken()
		key := p.parseExpr(Lowest)

		if !p.expectPeekType(token.Colon) {
			return nil
		}

		p.nextToken()

		value := p.parseExpr(Lowest)
		hash.Pairs[key] = value

		if !p.peekTokenTypeIs(token.RightBrace) && !p.expectPeekType(token.Comma) {
			return nil
		}
	}

	if !p.expectPeekType(token.RightBrace) {
		return nil
	}

	return hash
}

func (p *Parser) parseIndexExpr(left ast.Expression) ast.Expression {
	expr := &ast.IndexExpression{Token: p.currentToken, Left: left}
	p.nextToken()
	expr.Index = p.parseExpr(Lowest)

	if !p.expectPeekType(token.RightBracket) {
		return nil
	}

	return expr
}

func (p *Parser) parseCallArguments() []ast.Expression {
	args := []ast.Expression{}

	if p.peekTokenTypeIs(token.RightParen) {
		p.nextToken()
		return args
	}

	p.nextToken()
	args = append(args, p.parseExpr(Lowest))

	for p.peekTokenTypeIs(token.Comma) {
		p.nextToken()
		if p.peekTokenTypeIs(token.RightParen) {
			p.errorAt(p.currentToken, diag.E0209, "unexpected trailing comma", "remove this comma")
			p.nextToken()
			return args
		}
		p.nextToken()
		args = append(args, p.parseExpr(Lowest))
	}

	if !p.expectPeekType(token.RightParen) {
		return nil
	}

	return args
}

func (p *Parser) parseCallExpression(function ast.Expression) ast.Expression {
	expr := &ast.CallExpression{
		Token:    p.currentToken,
		Function: function,
	}
	expr.Arguments = p.parseExprList(token.RightParen)

	return expr
}

func (p *Parser) parseExprList(end token.Type) []ast.Expression {
	list := []ast.Expression{}

	if p.peekTokenTypeIs(end) {
		p.nextToken()
		return list
	}

	p.nextToken()
	list = append(list, p.parseExpr(Lowest))

	for p.peekTokenTypeIs(token.Comma) {
		p.nextToken()
		if p.peekTokenTypeIs(end) {
			p.errorAt(p.currentToken, diag.E0209, "unexpected trailing comma", "remove this comma")
			p.nextToken()
			return list
		}
		p.nextToken()
		list = append(list, p.parseExpr(Lowest))
	}

	if !p.expectPeekType(end) {
		return nil
	}

	return list
}

func (p *Parser) parsePrefixExpression() ast.Expression {
	expr := &ast.PrefixExpression{
		Token:    p.currentToken,
		Operator: p.currentToken.Literal,
	}

	p.nextToken()
	expr.Right = p.parseExpr(Prefix)

	return expr
}

func (p *Parser) parseInfixExpression(left ast.Expression) ast.Expression {
	expr := &ast.InfixExpression{
		Token:    p.currentToken,
		Operator: p.currentToken.Literal,
		Left:     left,
	}

	precedence := p.currentTokenPrecedence()
	p.nextToken()
	expr.Right = p.parseExpr(precedence)

	return expr
}

func (p *Parser) parsePostfixExpression() ast.Expression {
	return &ast.PostfixExpression{
		Token:    p.prevToken,
		Operator: p.currentToken.Literal,
	}
}

func (p *Parser) registerPrefix(tokenType token.Type, fn prefixParseFunc) {
	p.prefixParseFuncs[tokenType] = fn
}

func (p *Parser) registerInfix(tokenType token.Type, fn infixParseFunc) {
	p.infixParseFuncs[tokenType] = fn
}

func (p *Parser) registerPostfix(tokenType token.Type, fn postfixParseFunc) {
	p.postfixParseFuncs[tokenType] = fn
}

func (p *Parser) noPrefixParseFuncError(t token.Type) {
	switch t {
	case token.Illegal:
		return
	case token.Import:
		p.errorAt(p.currentToken, diag.E0210, "`import` is a statement, not an expression", "import cannot be used here")
	case token.Use:
		p.errorAt(p.currentToken, diag.E0213, "`use` is a statement, not an expression", "use cannot be used here")
	default:
		p.errorAt(p.currentToken, diag.E0202, "expected expression", "expected an expression")
	}
}
