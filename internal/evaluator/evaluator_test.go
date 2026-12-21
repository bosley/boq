package evaluator

import (
	"testing"

	"github.com/bosley/boq/internal/object"
	"github.com/bosley/boq/lexer"
	"github.com/bosley/boq/parser"
)

func TestEvalIntegerExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"5", 5},
		{"10", 10},
		{"-5", -5},
		{"-10", -10},
		{"5 + 5 + 5 + 5 - 10", 10},
		{"2 * 2 * 2 * 2 * 2", 32},
		{"-50 + 100 + -50", 0},
		{"5 * 2 + 10", 20},
		{"5 + 2 * 10", 25},
		{"20 + 2 * -10", 0},
		{"50 / 2 * 2 + 10", 60},
		{"2 * (5 + 10)", 30},
		{"3 * 3 * 3 + 10", 37},
		{"3 * (3 * 3) + 10", 37},
		{"(5 + 10 * 2 + 15 / 3) * 2 + -10", 50},
		{"10 % 3", 1},
		{"(10 % 3) + 8 % 3", 3},
		{"let five = 5; five++; five", 6},
		{"let five = 5; five--; five", 4},
		{"let five = 5; five++", 5},
		{"let x = 0; false && (x++); x", 0},
		{"let x = 0; true || (x++); x", 0},
		{"let x = 0; true && (x++); x", 1},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}
}

func TestEvalFloatExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected float64
	}{
		{"1.5", 1.5},
		{"0.5", 0.5},
		{".5", 0.5},
		{"1.5 + 2.5", 4.0},
		{"5.5 - 2.0", 3.5},
		{"1.5 * 2.0", 3.0},
		{"5.0 / 2.0", 2.5},
		{"5 / 2.0", 2.5},
		{"1 + 1.5", 2.5},
		{"1.5 + 1", 2.5},
		{"-1.5", -1.5},
		{"-1.5 + 2.0", 0.5},
		{"5.5 % 2.0", 1.5},
		{"5 % 2.0", 1.0},
		{"let x = 1.5; x++; x", 2.5},
		{"let x = 1.5; x--; x", 0.5},
		{"let x = 1.5; x++", 1.5},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testFloatObject(t, evaluated, tt.expected)
	}
}

func TestEvalBooleanExpression(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"true", true},
		{"false", false},
		{"1 < 2", true},
		{"1 > 2", false},
		{"1 < 1", false},
		{"1 > 1", false},
		{"1 == 1", true},
		{"1 != 1", false},
		{"1 == 2", false},
		{"1 != 2", true},
		{"true == true", true},
		{"false == false", true},
		{"true == false", false},
		{"true != false", true},
		{"false != true", true},
		{"\"monkey\" == \"monkey\"", true},
		{"\"lang\" != \"langs\"", true},
		{"(1 < 2) == true", true},
		{"(1 < 2) == false", false},
		{"(1 > 2) == true", false},
		{"(1 > 2) == false", true},
		{"(2 >= 2) == true", true},
		{"(2 >= 2) == false", false},
		{"(2 <= 2) == true", true},
		{"(2 <= 2) == false", false},
		{"true && true", true},
		{"true && false", false},
		{"false && false", false},
		{"true || true", true},
		{"true || false", true},
		{"false || true", true},
		{"!false && true", true},
		{"true && \"\"", false},
		{"true && \"monkey\"", true},
		{"true && 0", false},
		{"true && 1", true},
		{"true && []", false},
		{"true && [1, 2]", true},
		{"true && {}", false},
		{"true && { \"key\": \"value\" }", true},
		{"1 == 1 && 2 == 2", true},
		{"1 == 2 || 3 == 3", true},
		{"0 && true", false},
		{"1 || false", true},
		{"1.5 < 2.5", true},
		{"1.5 > 2.5", false},
		{"1.5 == 1.5", true},
		{"1.5 != 1.5", false},
		{"1 == 1.0", true},
		{"1.0 == 1", true},
		{"1 < 1.5", true},
		{"2.5 >= 2", true},
		{"true && 0.0", false},
		{"0.0 || true", true},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testBooleanObject(t, evaluated, tt.expected)
	}
}

func TestStringLiteral(t *testing.T) {
	input := `"Hello World!"`
	evaluated := testEval(input)

	str, ok := evaluated.(*object.String)
	if !ok {
		t.Fatalf("object is not a String. Got: %T (%+v)", evaluated, evaluated)
	}

	if str.Value != "Hello World!" {
		t.Errorf("String has wrong value. Got: %q", str.Value)
	}
}

func TestStringConcatenation(t *testing.T) {
	input := `"Hello" + " " + "World!"`
	evaluated := testEval(input)

	str, ok := evaluated.(*object.String)
	if !ok {
		t.Fatalf("object is not String. Got: %T (%+v)", evaluated, evaluated)
	}

	if str.Value != "Hello World!" {
		t.Errorf("String has wrong value. Got: %q", str.Value)
	}
}

func TestBangOperator(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"!true", false},
		{"!false", true},
		{"!5", false},
		{"!!true", true},
		{"!!false", false},
		{"!!5", true},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testBooleanObject(t, evaluated, tt.expected)
	}
}

func TestIfElseExpressions(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		{"if (true) { 10 }", 10},
		{"if (false) { 10 }", nil},
		{"if (1) { 10 }", 10},
		{"if (1 < 2) { 10 }", 10},
		{"if (1 > 2) { 10 }", nil},
		{"if (1 > 2) { 10 } else { 20 }", 20},
		{"if (1 < 2) { 10 } else { 20 }", 10},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		integer, ok := tt.expected.(int)

		if ok {
			testIntegerObject(t, evaluated, int64(integer))
		} else {
			testNullObject(t, evaluated)
		}
	}
}

func TestReturnStatements(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"return 10;", 10},
		{"return 10; 9;", 10},
		{"return 2 * 5; 9;", 10},
		{"9; return 2 * 5; 9;", 10},
		{
			`
if (10 > 1) {
  if (10 > 1) {
    return 10;
  }

  return 1;
}
`,
			10,
		},
		{
			`
		let f = func(x) {
		  return x;
		  x + 10;
		};
		f(10);`,
			10,
		},
		{
			`
		let f = func(x) {
		   let result = x + 10;
		   return result;
		   return 10;
		};
		f(10);`,
			20,
		},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		testIntegerObject(t, evaluated, tt.expected)
	}
}

func TestErrorHandling(t *testing.T) {
	tests := []struct {
		input           string
		expectedMessage string
	}{
		{
			"5 + true;",
			"Line 1: Type mismatch: INTEGER + BOOLEAN",
		},
		{
			"5 + true; 5;",
			"Line 1: Type mismatch: INTEGER + BOOLEAN",
		},
		{
			"-true",
			"Line 1: Unknown operator: -BOOLEAN",
		},
		{
			"true + false;",
			"Line 1: Unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			"5; true + false; 5",
			"Line 1: Unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			"if (10 > 1) { true + false; }",
			"Line 1: Unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			`
if (10 > 1) {
  if (10 > 1) {
    return true + false;
  }

  return 1;
}
`,
			"Line 4: Unknown operator: BOOLEAN + BOOLEAN",
		},
		{
			"foobar",
			"Line 1: Identifier not found: foobar",
		},
		{
			`"Hello" - "World"`,
			"Line 1: Unknown operator: STRING - STRING",
		},
		{
			`{"name": "Monkey"}[func(x) { x }];`,
			"Line 1: Unusable as a hash key: FUNCTION",
		},
		{
			"1 / 0",
			"Line 1: division by zero",
		},
		{
			"1 % 0",
			"Line 1: modulo by zero",
		},
		{
			"1.0 / 0.0",
			"Line 1: division by zero",
		},
		{
			"1.0 % 0.0",
			"Line 1: modulo by zero",
		},
		{
			"1 / 0.0",
			"Line 1: division by zero",
		},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)

		errObj, ok := evaluated.(*object.Error)
		if !ok {
			t.Errorf("No error object returned. Got: %T(%+v)", evaluated, evaluated)
			continue
		}

		if errObj.Message != tt.expectedMessage {
			t.Errorf("Wrong error message. Expected: %q, Got: %q", tt.expectedMessage, errObj.Message)
		}
	}
}

func TestLetStatements(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"let a = 5; a;", 5},
		{"let a = 5 * 5; a", 25},
		{"let a = 5; let b = a; b;", 5},
		{"let a = 5; let b = a; let c = a + b + 5; c", 15},
	}

	for _, tt := range tests {
		testIntegerObject(t, testEval(tt.input), tt.expected)
	}
}

func TestForLoops(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		{`
			let sum = 0;
			for (let x = 1; x < 5; x = x + 1) {
				sum = sum + x;
			}
			sum;
		`, 10},
		{`
			let x = 0;
			let sum = 0;
			for (x = 1; x < 4; x++) {
				sum = sum + x;
			}
			sum;
		`, 6},
		{`
			let sum = 0;
			for (let i = 0; i < 3; i = i + 1) {
				for (let j = 0; j < 2; j = j + 1) {
					sum = sum + 1;
				}
			}
			sum;
		`, 6},
		{`
			let f = func() {
				for (let x = 0; x < 10; x = x + 1) {
					if (x == 3) {
						return x;
					}
				}
				return 0;
			};
			f();
		`, 3},
		{`
			let n = 0;
			for (let x = 0; x < 3; x = x + 1) {
				let x = 10;
				n = n + 1;
			}
			n;
		`, 3},
		{`
			for (let x = 1; x < 2; x = x + 1) { }
			x;
		`, "Line 3: Identifier not found: x"},
		{`
			let i = 0;
			for (i = 0; i < 10; i = i + 1) {
				if (i == 3) {
					break;
				}
			}
			i;
		`, 3},
		{`
			let sum = 0;
			for (let i = 0; i < 5; i = i + 1) {
				if (i == 2) {
					continue;
				}
				sum = sum + i;
			}
			sum;
		`, 8},
		{`
			let hits = 0;
			for (let i = 0; i < 3; i = i + 1) {
				for (let j = 0; j < 3; j = j + 1) {
					if (j == 1) {
						break;
					}
					hits = hits + 1;
				}
			}
			hits;
		`, 3},
		{`
			let hits = 0;
			for (let i = 0; i < 3; i = i + 1) {
				for (let j = 0; j < 3; j = j + 1) {
					if (j == 1) {
						continue;
					}
					hits = hits + 1;
				}
			}
			hits;
		`, 6},
		{`
			let hits = 0;
			for (let i = 0; i < 3; i = i + 1) {
				if (i == 1) {
					continue;
				}
				for (let j = 0; j < 2; j = j + 1) {
					hits = hits + 1;
				}
			}
			hits;
		`, 4},
		{`
			let hits = 0;
			for (let i = 0; i < 3; i = i + 1) {
				for (let j = 0; j < 3; j = j + 1) {
					if (j == 1) {
						continue;
					}
					if (i == 2) {
						break;
					}
					hits = hits + 1;
				}
			}
			hits;
		`, 4},
		{`break;`, "break outside of loop"},
		{`continue;`, "continue outside of loop"},
		{`if (true) { break; }`, "break outside of loop"},
		{`
			let f = func() {
				break;
			};
			let n = 0;
			for (let i = 0; i < 3; i = i + 1) {
				f();
				n = n + 1;
			}
			n;
		`, "break outside of loop"},
		{`
			let f = func() {
				continue;
			};
			f();
		`, "continue outside of loop"},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		switch expected := tt.expected.(type) {
		case int:
			testIntegerObject(t, evaluated, int64(expected))
		case string:
			testErrorObject(t, evaluated, expected)
		}
	}
}

func TestBlockScope(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		{`
			let x = 1;
			if (true) {
				x = 2;
			}
			x;
		`, 2},
		{`
			let x = 1;
			let y = 0;
			if (true) {
				let x = 2;
				y = x;
			}
			x + y;
		`, 3},
		{`
			if (true) {
				let x = 1;
			}
			x;
		`, "Line 5: Identifier not found: x"},
		{`
			if (false) {
				let x = 1;
			} else {
				let x = 2;
			}
			x;
		`, "Line 7: Identifier not found: x"},
		{`
			let f = func() { 0 };
			if (true) {
				let x = 5;
				f = func() { x };
			}
			f();
		`, 5},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		switch expected := tt.expected.(type) {
		case int:
			testIntegerObject(t, evaluated, int64(expected))
		case string:
			testErrorObject(t, evaluated, expected)
		}
	}
}

func TestAssignStatements(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"let a = 5; a = 2; a;", 2},
		{"let a = 5; a = a + 3; a", 8},
		{"let a = 1; let f = func() { a = 2; }; f(); a;", 2},
		{"let f = func() { let n = 1; let g = func() { n = 2; }; g(); n; }; f();", 2},
		{"let makeCounter = func() { let n = 0; return func() { n = n + 1; n; }; }; let counter = makeCounter(); counter(); counter();", 2},
	}

	for _, tt := range tests {
		testIntegerObject(t, testEval(tt.input), tt.expected)
	}

	evaluated := testEval("a = 2;")
	testErrorObject(t, evaluated, "Line 1: Identifier not found: a")
}

func TestConstMutationErrors(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"const a = 5; a = 2; a;", "Line 1: Cannot assign to const: a"},
		{"const a = 5; a++; a;", "Line 1: Cannot assign to const: a"},
		{"const a = 5; a--; a;", "Line 1: Cannot assign to const: a"},
		{"const a = 1; let f = func() { a = 2; }; f();", "Line 1: Cannot assign to const: a"},
		{"let f = func() { const n = 1; n = 2; }; f();", "Line 1: Cannot assign to const: n"},
	}

	for _, tt := range tests {
		testErrorObject(t, testEval(tt.input), tt.expected)
	}
}

func TestConstStatements(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"const a = 5; a;", 5},
		{"const a = 5 * 5; a", 25},
		{"const a = 5; const b = a; b;", 5},
		{"const a = 5; const b = a; let c = a + b + 5; c", 15},
	}

	for _, tt := range tests {
		testIntegerObject(t, testEval(tt.input), tt.expected)
	}
}

func TestFunctionObject(t *testing.T) {
	input := "func(x) { x + 2; };"
	evaluated := testEval(input)

	fn, ok := evaluated.(*object.Function)
	if !ok {
		t.Fatalf("Object is not Function. Got: %T (%+v)", evaluated, evaluated)
	}

	if len(fn.Parameters) != 1 {
		t.Fatalf("Function has wrong amount of parameters. Got: %+v", fn.Parameters)
	}

	if fn.Parameters[0].String() != "x" {
		t.Fatalf("Parameter is not 'x'. Got: %q", fn.Parameters[0])
	}

	expectedBody := "(x + 2)"

	if fn.Body.String() != expectedBody {
		t.Fatalf("Body is not %q. Got: %q", expectedBody, fn.Body.String())
	}
}

func TestFunctionApplication(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"let identity = func(x) { x; }; identity(5);", 5},
		{"let identity = func(x) { return x; }; identity(5);", 5},
		{"let double = func(x) { x * 2; }; double(5);", 10},
		{"let add = func(x, y) { x + y; }; add(5, 5);", 10},
		{"let add = func(x, y) { x + y; }; add(5 + 5, add(5, 5));", 20},
		{"func(x) { x; }(5)", 5},
	}

	for _, tt := range tests {
		testIntegerObject(t, testEval(tt.input), tt.expected)
	}
}

func TestRecursiveFunctions(t *testing.T) {
	input := `
let fibonacci = func(x) {
  if (x == 0) {
    0
  } else {
    if (x == 1) {
      1
    } else {
      fibonacci(x - 1) + fibonacci(x - 2);
    }
  }
};
fibonacci(6);
`
	testIntegerObject(t, testEval(input), 8)
}

func TestFirstClassFunctions(t *testing.T) {
	input := `
let apply = func(f, x) { f(x) };
apply(func(n) { n + 1 }, 4);
`
	testIntegerObject(t, testEval(input), 5)
}

func TestClosures(t *testing.T) {
	input := `
let newAdder = func(x) {
	func(y) { x + y };
};

let addTwo = newAdder(2);
addTwo(2);
`

	testIntegerObject(t, testEval(input), 4)
}

func TestEnclosingEnvironments(t *testing.T) {
	input := `
let first = 10;
let second = 10;
let third = 10;

let ourFunction = func(first) {
  let second = 20;

  first + second + third;
};

ourFunction(20) + first + second;`

	testIntegerObject(t, testEval(input), 70)
}

func TestBuiltinFunctions(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		{`len("")`, 0},
		{`len("four")`, 4},
		{`len("hello world")`, 11},
		{`len(1)`, "Argument to `len` not supported. Got: INTEGER"},
		{`len("one", "two")`, "Wrong number of arguments. Got: 2, Expected: 1"},
		{`len([1, 2, 3])`, 3},
		{`len([])`, 0},
		{`print("hello", "world!")`, nil},
		{`first([1, 2, 3])`, 1},
		{`first([])`, nil},
		{`first(1)`, "Argument to `first` must be an Array. Got: INTEGER"},
		{`last([1, 2, 3])`, 3},
		{`last([])`, nil},
		{`last(1)`, "Argument to `last` must be an Array. Got: INTEGER"},
		{`rest([1, 2, 3])`, []int{2, 3}},
		{`rest([])`, nil},
		{`rest([])`, nil},
		{`push([], 1)`, []int{1}},
		{`push(1, 1)`, "Argument to `push` must be an Array. Got: INTEGER"},
		{`pop([7, 8, 9])`, []int{7, 8}},
		{`pop(["monkey", "lang"])`, []string{"monkey"}},
		{`pop([])`, Null},
		{`pop(1)`, "Argument to `pop` must be an Array. Got: INTEGER"},
		{`pop([1, 2], [1, 2])`, "Wrong number of arguments. Got: 2, Expected: 1"},
		{`split("My name is brad")`, "Wrong number of arguments. Got: 1, Expected: 2"},
		{`split("My name is brad", " ")`, []string{"My", "name", "is", "brad"}},
		{`split("", " ")`, []string{""}},
		{`join([])`, "Wrong number of arguments. Got: 1, Expected: 2"},
		{`join([], "")`, ""},
		{`join(["My", "name", "is", "brad"], " ")`, "My name is brad"},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)

		switch expected := tt.expected.(type) {
		case int:
			testIntegerObject(t, evaluated, int64(expected))
		case nil:
			testNullObject(t, evaluated)
		case *object.Null:
			testNullObject(t, evaluated)
		case string:
			if errObj, ok := evaluated.(*object.Error); ok {
				if errObj.Message != expected {
					t.Errorf("Wrong error message. Expected: %q, Got: %q",
						expected, errObj.Message)
				}
				continue
			}
			str, ok := evaluated.(*object.String)
			if !ok {
				t.Errorf("Object is not String or Error. Got: %T (%+v)",
					evaluated, evaluated)
				continue
			}
			if str.Value != expected {
				t.Errorf("Wrong string value. Expected: %q, Got: %q",
					expected, str.Value)
			}
		case []int:
			array, ok := evaluated.(*object.Array)
			if !ok {
				t.Errorf("obj not Array. got=%T (%+v)", evaluated, evaluated)
				continue
			}

			if len(array.Elements) != len(expected) {
				t.Errorf("wrong num of elements. want=%d, got=%d",
					len(expected), len(array.Elements))
				continue
			}

			for i, expectedElem := range expected {
				testIntegerObject(t, array.Elements[i], int64(expectedElem))
			}
		case []string:
			array, ok := evaluated.(*object.Array)
			if !ok {
				t.Errorf("obj not Array. got=%T (%+v)", evaluated, evaluated)
				continue
			}

			if len(array.Elements) != len(expected) {
				t.Errorf("wrong num of elements. want=%d, got=%d",
					len(expected), len(array.Elements))
				continue
			}

			for i, expectedElem := range expected {
				str, ok := array.Elements[i].(*object.String)
				if !ok {
					t.Errorf("element %d not String. got=%T (%+v)", i, array.Elements[i], array.Elements[i])
					continue
				}
				if str.Value != expectedElem {
					t.Errorf("element %d wrong value. want=%q, got=%q", i, expectedElem, str.Value)
				}
			}
		default:
			t.Errorf("unhandled expected type %T for input %q", expected, tt.input)
		}
	}
}

func TestArrayIndexExpressions(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		{
			"[1, 2, 3][0]",
			1,
		},
		{
			"[1, 2, 3][1]",
			2,
		},
		{
			"[1, 2, 3][2]",
			3,
		},
		{
			"let i = 0; [1][i];",
			1,
		},
		{
			"[1, 2, 3][1 + 1];",
			3,
		},
		{
			"let myArray = [1, 2, 3]; myArray[2];",
			3,
		},
		{
			"let myArray = [1, 2, 3]; myArray[0] + myArray[1] + myArray[2];",
			6,
		},
		{
			"let myArray = [1, 2, 3]; let i = myArray[0]; myArray[i]",
			2,
		},
		{
			"[1, 2, 3][3]",
			nil,
		},
		{
			"[1, 2, 3][-1]",
			nil,
		},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		integer, ok := tt.expected.(int)
		if ok {
			testIntegerObject(t, evaluated, int64(integer))
		} else {
			testNullObject(t, evaluated)
		}
	}
}

func TestArrayLiterals(t *testing.T) {
	input := "[1, 2 * 2, 3 + 3]"
	evaluated := testEval(input)

	result, ok := evaluated.(*object.Array)
	if !ok {
		t.Fatalf("Object is not an Array. Got: %T (%+v)", evaluated, evaluated)
	}

	if len(result.Elements) != 3 {
		t.Fatalf("Array has wrong num of elements. Got:%d", len(result.Elements))
	}

	testIntegerObject(t, result.Elements[0], 1)
	testIntegerObject(t, result.Elements[1], 4)
	testIntegerObject(t, result.Elements[2], 6)
}

func TestHashLiterals(t *testing.T) {
	input := `let two = "two";
	{
		"one": 10 - 9,
		two: 1 + 1,
		"thr" + "ee": 6 / 2,
		4: 4,
		true: 5,
		false: 6
	}`

	evaluated := testEval(input)

	result, ok := evaluated.(*object.Hash)
	if !ok {
		t.Fatalf("Eval didn't return a Hash. Got: %T (%+v)", evaluated, evaluated)
	}

	expected := map[object.HashKey]int64{
		(&object.String{Value: "one"}).HashKey():   1,
		(&object.String{Value: "two"}).HashKey():   2,
		(&object.String{Value: "three"}).HashKey(): 3,
		(&object.Integer{Value: 4}).HashKey():      4,
		True.HashKey():                             5,
		False.HashKey():                            6,
	}

	if len(result.Pairs) != len(expected) {
		t.Fatalf("Hash has wrong num of pairs. Got: %d", len(result.Pairs))
	}

	for expectedKey, expectedValue := range expected {
		pair, ok := result.Pairs[expectedKey]
		if !ok {
			t.Errorf("No pair for given key in Pairs")
		}

		testIntegerObject(t, pair.Value, expectedValue)
	}
}

func TestHashIndexExpressions(t *testing.T) {
	tests := []struct {
		input    string
		expected interface{}
	}{
		{
			`{"foo": 5}["foo"]`,
			5,
		},
		{
			`{"foo": 5}["bar"]`,
			nil,
		},
		{
			`let key = "foo"; {"foo": 5}[key]`,
			5,
		},
		{
			`{}["foo"]`,
			nil,
		},
		{
			`func(){}(1)`,
			"Line 1: Wrong number of arguments: expected 0, got 1",
		},
		{
			`func(a){a}(0, 0, 0, 0, 0)`,
			"Line 1: Wrong number of arguments: expected 1, got 5",
		},
		{
			`func(a, b){a + b}()`,
			"Line 1: Wrong number of arguments: expected 2, got 0",
		},
		{
			`{5: 5}[5]`,
			5,
		},
		{
			`{true: 5}[true]`,
			5,
		},
		{
			`{false: 5}[false]`,
			5,
		},
	}

	for _, tt := range tests {
		evaluated := testEval(tt.input)
		integer, ok := tt.expected.(int)
		if ok {
			testIntegerObject(t, evaluated, int64(integer))
		} else if errorMsg, ok := tt.expected.(string); ok {
			testErrorObject(t, evaluated, errorMsg)
		} else {
			testNullObject(t, evaluated)
		}
	}
}

func testEval(input string) object.Object {
	l := lexer.New(input)
	p := parser.New(l)
	program := p.ParseProgram()
	env := object.NewEnvironment()

	return Eval(program, env)
}

func testIntegerObject(t *testing.T, obj object.Object, expected int64) bool {
	result, ok := obj.(*object.Integer)
	if !ok {
		t.Errorf("object is not an Integer. Got: %T (%+v)", obj, obj)
		return false
	}
	if result.Value != expected {
		t.Errorf("object has wrong value. Expected: %d, Got: %d", result.Value, expected)
		return false
	}

	return true
}

func testFloatObject(t *testing.T, obj object.Object, expected float64) bool {
	result, ok := obj.(*object.Float)
	if !ok {
		t.Errorf("object is not a Float. Got: %T (%+v)", obj, obj)
		return false
	}
	if result.Value != expected {
		t.Errorf("object has wrong value. Expected: %f, Got: %f", expected, result.Value)
		return false
	}

	return true
}

func testNullObject(t *testing.T, obj object.Object) bool {
	if obj != Null {
		t.Errorf("object is not Null. Got: %T (%+v)", obj, obj)
		return false
	}
	return true
}

func testBooleanObject(t *testing.T, obj object.Object, expected bool) bool {
	result, ok := obj.(*object.Boolean)
	if !ok {
		t.Errorf("object is not a Boolean. Got: %T (%+v)", obj, obj)
		return false
	}
	if result.Value != expected {
		t.Errorf("object has wrong value. Expected: %t, Got: %t", result.Value, expected)
		return false
	}

	return true
}

func testErrorObject(t *testing.T, obj object.Object, expected string) bool {
	result, ok := obj.(*object.Error)
	if !ok {
		t.Errorf("object is not an Error. Got: %T (%+v)", obj, obj)
		return false
	}
	if result.Message != expected {
		t.Errorf("object has wrong value. Expected: %q, Got: %q", result.Message, expected)
		return false
	}

	return true
}
