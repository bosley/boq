package lexer

import (
	"fmt"
	"testing"

	"github.com/bosley/boq/token"
)

func TestNextToken(t *testing.T) {
	input := `
let five = 5;
let ten = 10;
let add = func(x, y) {
	x + y;
};
let result = add(five, ten);

!-*/5;
5 < 10 > 5;

if (5 < 10) {
	return true;
} else {
	return false;
}

10 == 10;
10 != 9;

"foobar"
"foo bar"

/* multiline comment */

[1, 2];

{"foo": "bar"}

true && false;
true || false;

// This is a comment above the number 10
10

10 // This is a comment to the right of 10

const cantChangeMe = "neato";

10 % 3;

five++
five--

5 >= 5;
5 <= 5;

/*
	multiline comment
*/

let snake_case_with_question_mark? = true;
`

	tests := []struct {
		expectedType    token.Type
		expectedLiteral string
		expectedLine    int
	}{
		{token.Let, "let", 2},
		{token.Identifier, "five", 2},
		{token.Equal, "=", 2},
		{token.Integer, "5", 2},
		{token.Semicolon, ";", 2},
		{token.Let, "let", 3},
		{token.Identifier, "ten", 3},
		{token.Equal, "=", 3},
		{token.Integer, "10", 3},
		{token.Semicolon, ";", 3},
		{token.Let, "let", 4},
		{token.Identifier, "add", 4},
		{token.Equal, "=", 4},
		{token.Function, "func", 4},
		{token.LeftParen, "(", 4},
		{token.Identifier, "x", 4},
		{token.Comma, ",", 4},
		{token.Identifier, "y", 4},
		{token.RightParen, ")", 4},
		{token.LeftBrace, "{", 4},
		{token.Identifier, "x", 5},
		{token.Plus, "+", 5},
		{token.Identifier, "y", 5},
		{token.Semicolon, ";", 5},
		{token.RightBrace, "}", 6},
		{token.Semicolon, ";", 6},
		{token.Let, "let", 7},
		{token.Identifier, "result", 7},
		{token.Equal, "=", 7},
		{token.Identifier, "add", 7},
		{token.LeftParen, "(", 7},
		{token.Identifier, "five", 7},
		{token.Comma, ",", 7},
		{token.Identifier, "ten", 7},
		{token.RightParen, ")", 7},
		{token.Semicolon, ";", 7},
		{token.Bang, "!", 9},
		{token.Minus, "-", 9},
		{token.Star, "*", 9},
		{token.Slash, "/", 9},
		{token.Integer, "5", 9},
		{token.Semicolon, ";", 9},
		{token.Integer, "5", 10},
		{token.Less, "<", 10},
		{token.Integer, "10", 10},
		{token.Greater, ">", 10},
		{token.Integer, "5", 10},
		{token.Semicolon, ";", 10},
		{token.If, "if", 12},
		{token.LeftParen, "(", 12},
		{token.Integer, "5", 12},
		{token.Less, "<", 12},
		{token.Integer, "10", 12},
		{token.RightParen, ")", 12},
		{token.LeftBrace, "{", 12},
		{token.Return, "return", 13},
		{token.True, "true", 13},
		{token.Semicolon, ";", 13},
		{token.RightBrace, "}", 14},
		{token.Else, "else", 14},
		{token.LeftBrace, "{", 14},
		{token.Return, "return", 15},
		{token.False, "false", 15},
		{token.Semicolon, ";", 15},
		{token.RightBrace, "}", 16},
		{token.Integer, "10", 18},
		{token.EqualEqual, "==", 18},
		{token.Integer, "10", 18},
		{token.Semicolon, ";", 18},
		{token.Integer, "10", 19},
		{token.BangEqual, "!=", 19},
		{token.Integer, "9", 19},
		{token.Semicolon, ";", 19},
		{token.String, "foobar", 21},
		{token.String, "foo bar", 22},
		{token.LeftBracket, "[", 26},
		{token.Integer, "1", 26},
		{token.Comma, ",", 26},
		{token.Integer, "2", 26},
		{token.RightBracket, "]", 26},
		{token.Semicolon, ";", 26},
		{token.LeftBrace, "{", 28},
		{token.String, "foo", 28},
		{token.Colon, ":", 28},
		{token.String, "bar", 28},
		{token.RightBrace, "}", 28},
		{token.True, "true", 30},
		{token.And, "&&", 30},
		{token.False, "false", 30},
		{token.Semicolon, ";", 30},
		{token.True, "true", 31},
		{token.Or, "||", 31},
		{token.False, "false", 31},
		{token.Semicolon, ";", 31},
		{token.Integer, "10", 34},
		{token.Integer, "10", 36},
		{token.Const, "const", 38},
		{token.Identifier, "cantChangeMe", 38},
		{token.Equal, "=", 38},
		{token.String, "neato", 38},
		{token.Semicolon, ";", 38},
		{token.Integer, "10", 40},
		{token.Mod, "%", 40},
		{token.Integer, "3", 40},
		{token.Semicolon, ";", 40},
		{token.Identifier, "five", 42},
		{token.PlusPlus, "++", 42},
		{token.Identifier, "five", 43},
		{token.MinusMinus, "--", 43},
		{token.Integer, "5", 45},
		{token.GreaterEqual, ">=", 45},
		{token.Integer, "5", 45},
		{token.Semicolon, ";", 45},
		{token.Integer, "5", 46},
		{token.LessEqual, "<=", 46},
		{token.Integer, "5", 46},
		{token.Semicolon, ";", 46},
		{token.Let, "let", 52},
		{token.Identifier, "snake_case_with_question_mark?", 52},
		{token.Equal, "=", 52},
		{token.True, "true", 52},
		{token.Semicolon, ";", 52},
		{token.EOF, "", 53},
	}

	l := New(input)

	for i, tt := range tests {
		token := l.NextToken()
		fmt.Printf("Line: %d: Expected: %d", token.Line, tt.expectedLine)
		if token.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. Expected: %q, Got: %q", i, tt.expectedType, token.Type)
		}

		if token.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. Expected: %q, Got: %q", i, tt.expectedLiteral, token.Literal)
		}

		if token.Line != tt.expectedLine {
			t.Fatalf("tests[%d] - line wrong. Expected: %q, Got: %q", i, tt.expectedLine, token.Line)
		}
	}
}

func TestLineNumbersStartAtOne(t *testing.T) {
	l := New("let x = 1;\nx + 1")

	tests := []struct {
		expectedType token.Type
		expectedLine int
	}{
		{token.Let, 1},
		{token.Identifier, 1},
		{token.Equal, 1},
		{token.Integer, 1},
		{token.Semicolon, 1},
		{token.Identifier, 2},
		{token.Plus, 2},
		{token.Integer, 2},
		{token.EOF, 2},
	}

	for i, tt := range tests {
		tok := l.NextToken()
		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. Expected: %q, Got: %q", i, tt.expectedType, tok.Type)
		}
		if tok.Line != tt.expectedLine {
			t.Fatalf("tests[%d] - line wrong. Expected: %d, Got: %d", i, tt.expectedLine, tok.Line)
		}
	}
}

func TestMultiLineCommentCountsNewlines(t *testing.T) {
	l := New("1\n/*\ncomment\n*/\n2")

	first := l.NextToken()
	if first.Type != token.Integer || first.Literal != "1" || first.Line != 1 {
		t.Fatalf("first token wrong. Got type=%q literal=%q line=%d", first.Type, first.Literal, first.Line)
	}

	second := l.NextToken()
	if second.Type != token.Integer || second.Literal != "2" || second.Line != 5 {
		t.Fatalf("token after multiline comment wrong. Got type=%q literal=%q line=%d", second.Type, second.Literal, second.Line)
	}
}

func TestForKeyword(t *testing.T) {
	l := New("for (let x = 1; x < 2; x++) { x }")

	tests := []struct {
		expectedType    token.Type
		expectedLiteral string
	}{
		{token.For, "for"},
		{token.LeftParen, "("},
		{token.Let, "let"},
		{token.Identifier, "x"},
		{token.Equal, "="},
		{token.Integer, "1"},
		{token.Semicolon, ";"},
		{token.Identifier, "x"},
		{token.Less, "<"},
		{token.Integer, "2"},
		{token.Semicolon, ";"},
		{token.Identifier, "x"},
		{token.PlusPlus, "++"},
		{token.RightParen, ")"},
		{token.LeftBrace, "{"},
		{token.Identifier, "x"},
		{token.RightBrace, "}"},
		{token.EOF, ""},
	}

	for i, tt := range tests {
		tok := l.NextToken()
		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. Expected: %q, Got: %q", i, tt.expectedType, tok.Type)
		}
		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. Expected: %q, Got: %q", i, tt.expectedLiteral, tok.Literal)
		}
	}
}

func TestBreakAndContinueKeywords(t *testing.T) {
	l := New("break; continue;")

	tests := []struct {
		expectedType    token.Type
		expectedLiteral string
	}{
		{token.Break, "break"},
		{token.Semicolon, ";"},
		{token.Continue, "continue"},
		{token.Semicolon, ";"},
		{token.EOF, ""},
	}

	for i, tt := range tests {
		tok := l.NextToken()
		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. Expected: %q, Got: %q", i, tt.expectedType, tok.Type)
		}
		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. Expected: %q, Got: %q", i, tt.expectedLiteral, tok.Literal)
		}
	}
}

func TestFloatLiterals(t *testing.T) {
	l := New("3.14 0.5 .5 5 10")

	tests := []struct {
		expectedType    token.Type
		expectedLiteral string
	}{
		{token.Float, "3.14"},
		{token.Float, "0.5"},
		{token.Float, ".5"},
		{token.Integer, "5"},
		{token.Integer, "10"},
		{token.EOF, ""},
	}

	for i, tt := range tests {
		tok := l.NextToken()
		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. Expected: %q, Got: %q", i, tt.expectedType, tok.Type)
		}
		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. Expected: %q, Got: %q", i, tt.expectedLiteral, tok.Literal)
		}
	}
}

func TestEnvExportImportAndPeriod(t *testing.T) {
	l := New(`env export import use extern library app version author obj.member .5`)

	tests := []struct {
		expectedType    token.Type
		expectedLiteral string
	}{
		{token.Env, "env"},
		{token.Export, "export"},
		{token.Import, "import"},
		{token.Use, "use"},
		{token.Extern, "extern"},
		{token.Library, "library"},
		{token.App, "app"},
		{token.Version, "version"},
		{token.Author, "author"},
		{token.Identifier, "obj"},
		{token.Period, "."},
		{token.Identifier, "member"},
		{token.Float, ".5"},
		{token.EOF, ""},
	}

	for i, tt := range tests {
		tok := l.NextToken()
		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. Expected: %q, Got: %q", i, tt.expectedType, tok.Type)
		}
		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. Expected: %q, Got: %q", i, tt.expectedLiteral, tok.Literal)
		}
	}
}

func TestIllegalAmpersandAndPipe(t *testing.T) {
	l := New("& |")

	amp := l.NextToken()
	if amp.Type != token.Illegal || amp.Literal != "&" || amp.Line != 1 {
		t.Fatalf("expected illegal '&', got type=%q literal=%q line=%d", amp.Type, amp.Literal, amp.Line)
	}

	pipe := l.NextToken()
	if pipe.Type != token.Illegal || pipe.Literal != "|" || pipe.Line != 1 {
		t.Fatalf("expected illegal '|', got type=%q literal=%q line=%d", pipe.Type, pipe.Literal, pipe.Line)
	}

	if !hasLexCode(l, "E0101") {
		t.Fatalf("expected E0101 for illegal characters, got %v", l.Errors())
	}
}

func TestUnterminatedString(t *testing.T) {
	l := New(`"hello`)

	tok := l.NextToken()
	if tok.Type != token.String || tok.Literal != "hello" {
		t.Fatalf("unterminated string token wrong. Got type=%q literal=%q", tok.Type, tok.Literal)
	}

	eof := l.NextToken()
	if eof.Type != token.EOF {
		t.Fatalf("expected EOF after unterminated string, got %q", eof.Type)
	}

	if !hasLexCode(l, "E0102") {
		t.Fatalf("expected E0102 for unterminated string, got %v", l.Errors())
	}
}

func TestUnterminatedBlockComment(t *testing.T) {
	l := New("/* still open")
	tok := l.NextToken()
	if tok.Type != token.EOF {
		t.Fatalf("expected EOF after unclosed comment, got %q", tok.Type)
	}
	if !hasLexCode(l, "E0103") {
		t.Fatalf("expected E0103 for unterminated comment, got %v", l.Errors())
	}
}

func TestTokenColumns(t *testing.T) {
	l := New("let x = 1;")

	letTok := l.NextToken()
	if letTok.Column != 1 || letTok.Length != 3 {
		t.Fatalf("let span = col %d len %d, want col 1 len 3", letTok.Column, letTok.Length)
	}

	ident := l.NextToken()
	if ident.Column != 5 || ident.Length != 1 {
		t.Fatalf("x span = col %d len %d, want col 5 len 1", ident.Column, ident.Length)
	}
}

func hasLexCode(l *Lexer, code string) bool {
	for _, err := range l.Errors() {
		if string(err.Code) == code {
			return true
		}
	}
	return false
}

func TestTrailingDotIsIntegerThenPeriod(t *testing.T) {
	l := New("5.")

	integer := l.NextToken()
	if integer.Type != token.Integer || integer.Literal != "5" {
		t.Fatalf("expected integer 5, got type=%q literal=%q", integer.Type, integer.Literal)
	}

	dot := l.NextToken()
	if dot.Type != token.Period || dot.Literal != "." {
		t.Fatalf("expected period '.', got type=%q literal=%q", dot.Type, dot.Literal)
	}
}

func TestIdentifierStopsAtDigit(t *testing.T) {
	l := New("x1")

	ident := l.NextToken()
	if ident.Type != token.Identifier || ident.Literal != "x" {
		t.Fatalf("expected identifier x, got type=%q literal=%q", ident.Type, ident.Literal)
	}

	integer := l.NextToken()
	if integer.Type != token.Integer || integer.Literal != "1" {
		t.Fatalf("expected integer 1, got type=%q literal=%q", integer.Type, integer.Literal)
	}
}
