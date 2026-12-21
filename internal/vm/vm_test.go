package vm

import (
	"fmt"
	"testing"

	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/internal/object"
	"github.com/bosley/boq/lexer"
	"github.com/bosley/boq/parser"
)

func TestIntegerArithmetic(t *testing.T) {
	tests := []vmTestCase{
		{"1", 1},
		{"2", 2},
		{"1 + 2", 3},
		{"1 - 2", -1},
		{"1 * 2", 2},
		{"4 / 2", 2},
		{"50 / 2 * 2 + 10 - 5", 55},
		{"5 + 5 + 5 + 5 - 10", 10},
		{"2 * 2 * 2 * 2 * 2", 32},
		{"5 * 2 + 10", 20},
		{"5 + 2 * 10", 25},
		{"5 * (2 + 10)", 60},
		{"-5", -5},
		{"-10", -10},
		{"-50 + 100 + -50", 0},
		{"(5 + 10 * 2 + 15 / 3) * 2 + -10", 50},
		{"10 % 3", 1},
		{"(10 % 3) + 8 % 3", 3},
	}

	runVMTests(t, tests)
}

func TestFloatArithmetic(t *testing.T) {
	tests := []vmTestCase{
		{"1.5", 1.5},
		{"0.5", 0.5},
		{".5", 0.5},
		{"1.5 + 2.5", 4.0},
		{"5.5 - 2.0", 3.5},
		{"1.5 * 2.0", 3.0},
		{"5.0 / 2.0", 2.5},
		{"5 / 2", 2},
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

	runVMTests(t, tests)
}

func TestDivisionAndModuloByZero(t *testing.T) {
	tests := []struct {
		input   string
		message string
	}{
		{"1 / 0", "division by zero"},
		{"1 % 0", "modulo by zero"},
		{"1.0 / 0.0", "division by zero"},
		{"1.0 % 0.0", "modulo by zero"},
		{"1 / 0.0", "division by zero"},
	}

	for _, tt := range tests {
		program := parse(tt.input)
		comp := compiler.New()
		err := comp.Compile(program)
		if err != nil {
			t.Fatalf("compiler error: %s", err)
		}

		machine := New(comp.Bytecode())
		err = machine.Run()
		if err == nil {
			t.Fatalf("expected VM error for %q", tt.input)
		}
		if err.Error() != tt.message {
			t.Fatalf("wrong VM error for %q. Want: %q. Got: %q", tt.input, tt.message, err.Error())
		}
	}
}

func TestBooleanExpressions(t *testing.T) {
	tests := []vmTestCase{
		{"true", true},
		{"false", false},
		{"1 < 2", true},
		{"1 > 2", false},
		{"1 < 1", false},
		{"1 > 1", false},
		{"2 <= 2", true},
		{"2 >= 2", true},
		{"1 == 1", true},
		{"1 != 1", false},
		{"1 == 2", false},
		{"1 != 2", true},
		{"true == true", true},
		{"false == false", true},
		{"true == false", false},
		{"true != false", true},
		{"false != true", true},
		{"\"monkey\" != \"monkey\"", false},
		{"\"monkey\" == \"monkey\"", true},
		{"(1 < 2) == true", true},
		{"(1 < 2) == false", false},
		{"(1 > 2) == true", false},
		{"(1 > 2) == false", true},
		{"(2 <= 2) == true", true},
		{"(2 <= 2) == false", false},
		{"(2 >= 2) == true", true},
		{"(2 >= 2) == false", false},
		{"!true", false},
		{"!false", true},
		{"!5", false},
		{"!!true", true},
		{"!!false", false},
		{"!!5", true},
		{"!(if (false) { 5; })", true},
		{"true && true", true},
		{"true && false", false},
		{"true || false", true},
		{"!(true || false)", false},
		{"!(if (true && false) { 5; })", true},
		{"true && 1", true},
		{"true && 0", false},
		{"0 && true", false},
		{"1 || false", true},
		{"1 == 1 && 2 == 2", true},
		{"1 == 2 || 3 == 3", true},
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

	runVMTests(t, tests)
}

func TestConditionals(t *testing.T) {
	tests := []vmTestCase{
		{"if (true) { 10 }", 10},
		{"if (true) { 10 } else { 20 }", 10},
		{"if (false) { 10 } else { 20 } ", 20},
		{"if (1) { 10 }", 10},
		{"if (1 < 2) { 10 }", 10},
		{"if (1 < 2) { 10 } else { 20 }", 10},
		{"if (1 > 2) { 10 } else { 20 }", 20},
		{"if (1 > 2) { 10 }", Null},
		{"if (false) { 10 }", Null},
		{"if ((if (false) { 10 })) { 10 } else { 20 }", 20},
	}

	runVMTests(t, tests)
}

func TestGlobalLetStatements(t *testing.T) {
	tests := []vmTestCase{
		{"let one = 1; one", 1},
		{"let one = 1; let two = 2; one + two", 3},
		{"let one = 1; let two = one + one; one + two", 3},
		{"let one = 1; one++; one;", 2},
		{"let one = 1; one--; one;", 0},
	}

	runVMTests(t, tests)
}

func TestForLoops(t *testing.T) {
	tests := []vmTestCase{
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
	}

	runVMTests(t, tests)

	program := parse(`
		for (let x = 1; x < 2; x = x + 1) { }
		x
	`)
	comp := compiler.New()
	if err := comp.Compile(program); err == nil {
		t.Fatal("expected compiler error for loop binding used after the loop")
	}

	for _, input := range []string{
		"break;",
		"continue;",
		"if (true) { break; }",
		`
			let f = func() {
				break;
			};
			for (let i = 0; i < 3; i = i + 1) {
				f();
			}
		`,
		`
			let f = func() {
				continue;
			};
			f();
		`,
	} {
		program := parse(input)
		comp := compiler.New()
		if err := comp.Compile(program); err == nil {
			t.Fatalf("expected compiler error for %q", input)
		}
	}
}

func TestBlockScope(t *testing.T) {
	tests := []vmTestCase{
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
				let x = 5;
				x
			}
		`, 5},
		{`
			let f = func() { 0 };
			if (true) {
				let x = 5;
				f = func() { x };
			}
			f();
		`, 5},
		{`
			let f = func() {
				let n = 1;
				if (true) {
					let n = 2;
					n;
				}
				n;
			};
			f();
		`, 1},
	}

	runVMTests(t, tests)

	for _, input := range []string{
		"if (true) { let x = 1; } x",
		"if (false) { let x = 1; } else { let x = 2; } x",
	} {
		program := parse(input)
		comp := compiler.New()
		if err := comp.Compile(program); err == nil {
			t.Fatalf("expected compiler error for %q", input)
		}
	}
}

func TestAssignStatements(t *testing.T) {
	tests := []vmTestCase{
		{"let x = 1; x = 2; x", 2},
		{"let x = 1; x = x + 3; x", 4},
		{`
			let assignLocal = func() {
				let x = 1;
				x = 2;
				x
			};
			assignLocal();
		`, 2},
		{`
			let assignParam = func(x) {
				x = 2;
				x
			};
			assignParam(1);
		`, 2},
		{`
			let outer = func() {
				let n = 1;
				let inner = func() { n = 2; };
				inner();
				n;
			};
			outer();
		`, 2},
		{`
			let makeCounter = func() {
				let n = 0;
				return func() { n = n + 1; n; };
			};
			let counter = makeCounter();
			counter();
			counter();
		`, 2},
	}

	runVMTests(t, tests)
}

func TestConstMutationErrors(t *testing.T) {
	tests := []string{
		"const x = 1; x = 2; x",
		"const x = 1; x++; x",
		"const x = 1; x--; x",
		`
			let assignConst = func() {
				const x = 1;
				x = 2;
			};
			assignConst();
		`,
		`
			const n = 1;
			let inner = func() { n = 2; };
			inner();
		`,
	}

	for _, input := range tests {
		program := parse(input)
		comp := compiler.New()
		err := comp.Compile(program)
		if err == nil {
			t.Fatalf("expected compiler error for %q", input)
		}
	}
}

func TestGlobalConstStatements(t *testing.T) {
	tests := []vmTestCase{
		{"const one = 1; one", 1},
		{"const one = 1; const two = 2; one + two", 3},
		{"const one = 1; const two = one + one; one + two", 3},
	}

	runVMTests(t, tests)
}

func TestStringExpressions(t *testing.T) {
	tests := []vmTestCase{
		{`"monkey"`, "monkey"},
		{`"mon" + "key"`, "monkey"},
		{`"mon" + "key" + "banana"`, "monkeybanana"},
	}

	runVMTests(t, tests)
}

func TestArrayLiterals(t *testing.T) {
	tests := []vmTestCase{
		{"[]", []int{}},
		{"[1, 2, 3]", []int{1, 2, 3}},
		{"[1 + 2, 3 * 4, 5 + 6]", []int{3, 12, 11}},
	}

	runVMTests(t, tests)
}

func TestHashLiterals(t *testing.T) {
	tests := []vmTestCase{
		{
			"{}", map[object.HashKey]int64{},
		},
		{
			"{1: 2, 2: 3}",
			map[object.HashKey]int64{
				(&object.Integer{Value: 1}).HashKey(): 2,
				(&object.Integer{Value: 2}).HashKey(): 3,
			},
		},
		{
			"{1 + 1: 2 * 2, 3 + 3: 4 * 4}",
			map[object.HashKey]int64{
				(&object.Integer{Value: 2}).HashKey(): 4,
				(&object.Integer{Value: 6}).HashKey(): 16,
			},
		},
	}

	runVMTests(t, tests)
}

func TestIndexExpressions(t *testing.T) {
	tests := []vmTestCase{
		{"[1, 2, 3][1]", 2},
		{"[1, 2, 3][0 + 2]", 3},
		{"[[1, 1, 1]][0][0]", 1},
		{"[][0]", Null},
		{"[1, 2, 3][99]", Null},
		{"[1][-1]", Null},
		{"{1: 1, 2: 2}[1]", 1},
		{"{1: 1, 2: 2}[2]", 2},
		{"{1: 1}[0]", Null},
		{"{}[0]", Null},
	}

	runVMTests(t, tests)
}

func TestCallingFunctionsWithoutArguments(t *testing.T) {
	tests := []vmTestCase{
		{
			input: `
				let fivePlusTen = func() { 5 + 10; };
				fivePlusTen();
		`,
			expected: 15,
		},
		{
			input: `
				let one = func() { 1; };
				let two = func() { 2; };
				one() + two()
		`,
			expected: 3,
		},
		{
			input: `
				let a = func() { 1 };
				let b = func() { a() + 1 };
				let c = func() { b() + 1 };
				c();
		`,
			expected: 3,
		},
	}

	runVMTests(t, tests)
}

func TestFunctionsWithReturnStatement(t *testing.T) {
	tests := []vmTestCase{
		{
			input: `
				let earlyExit = func() { return 99; 100; };
				earlyExit();
		`,
			expected: 99,
		},
		{
			input: `
				let earlyExit = func() { return 99; return 100; };
				earlyExit();
		`,
			expected: 99,
		},
		{
			input: `
				let postfixReturn = func() { let one = 1; one++; return one };
				postfixReturn();
		`,
			expected: 2,
		},
		{
			input: `
				let one = 1;
				one++;
		`,
			expected: 1,
		},
		{
			input: `
				let one = 1;
				let old = one++;
				old;
		`,
			expected: 1,
		},
		{
			input: `
				let one = 1;
				one++;
				one;
		`,
			expected: 2,
		},
		{
			input: `
				let outer = func() {
					let n = 1;
					let inner = func() { n++; };
					let old = inner();
					old + n;
				};
				outer();
		`,
			expected: 3,
		},
		{
			input: `
				let makeCounter = func() {
					let n = 0;
					return func() { n++; n; };
				};
				let counter = makeCounter();
				counter();
				counter();
		`,
			expected: 2,
		},
		{
			input: `
				let x = 0;
				false && (x++);
				x;
		`,
			expected: 0,
		},
		{
			input: `
				let x = 0;
				true || (x++);
				x;
		`,
			expected: 0,
		},
		{
			input: `
				let x = 0;
				true && (x++);
				x;
		`,
			expected: 1,
		},
	}

	runVMTests(t, tests)
}

func TestFunctionsWithoutReturnValue(t *testing.T) {
	tests := []vmTestCase{
		{
			input: `
				let noReturn = func() { };
				noReturn();
		`,
			expected: Null,
		},
		{
			input: `
				let noReturn = func() { };
				let noReturnTwo = func() { noReturn(); };
				noReturn();
				noReturnTwo();
		`,
			expected: Null,
		},
	}

	runVMTests(t, tests)
}

func TestFirstClassFunctions(t *testing.T) {
	tests := []vmTestCase{
		{
			input: `
				let returnsOne = func() { 1; };
				let returnsOneReturner = func() { returnsOne; };
				returnsOneReturner()();
		`,
			expected: 1,
		},
		{
			input: `
				let returnsOneReturner = func() {
					let returnsOne = func() { 1; };
					returnsOne;
				};
				returnsOneReturner()();
		`,
			expected: 1,
		},
	}

	runVMTests(t, tests)
}

func TestCallingFunctionsWithBindings(t *testing.T) {
	tests := []vmTestCase{
		{
			input: `
				let one = func() { let one = 1; one };
				one();
		`,
			expected: 1,
		},
		{
			input: `
				let oneAndTwo = func() { let one = 1; let two = 2; one + two; };
				oneAndTwo();
		`,
			expected: 3,
		},
		{
			input: `
				let oneAndTwo = func() { let one = 1; let two = 2; one + two; };
				let threeAndFour = func() { let three = 3; let four = 4; three + four; };
				oneAndTwo() + threeAndFour();
		`,
			expected: 10,
		},
		{
			input: `
				let firstFoobar = func() { let foobar = 50; foobar; };
				let secondFoobar = func() { let foobar = 100; foobar; };
				firstFoobar() + secondFoobar();
		`,
			expected: 150,
		},
		{
			input: `
				let globalSeed = 50;
				let minusOne = func() {
					let num = 1;
					globalSeed - num;
				}
				let minusTwo = func() {
					let num = 2;
					globalSeed - num;
				}
				minusOne() + minusTwo();
		`,
			expected: 97,
		},
	}

	runVMTests(t, tests)
}

func TestCallingFunctionsWithArgumentsAndBindings(t *testing.T) {
	tests := []vmTestCase{
		{
			input: `
				let identity = func(a) { a; };
				identity(4);
		`,
			expected: 4,
		},
		{
			input: `
				let sum = func(a, b) { a + b; };
				sum(1, 2);
		`,
			expected: 3,
		},
		{
			input: `
				let sum = func(a, b) {
					let c = a + b;
					c;
				};
				sum(1, 2);
		`,
			expected: 3,
		},
		{
			input: `
				let sum = func(a, b) {
					let c = a + b;
					c;
				};
				sum(1, 2) + sum(3, 4);`,
			expected: 10,
		},
		{
			input: `
				let sum = func(a, b) {
					let c = a + b;
					c;
				};
				let outer = func() {
					sum(1, 2) + sum(3, 4);
				};
				outer();
		`,
			expected: 10,
		},
		{
			input: `
				let globalNum = 10;

				let sum = func(a, b) {
					let c = a + b;
					c + globalNum;
				};

				let outer = func() {
					sum(1, 2) + sum(3, 4) + globalNum;
				};

				outer() + globalNum;
		`,
			expected: 50,
		},
	}

	runVMTests(t, tests)
}

func TestCallingFunctionsWithWrongArguments(t *testing.T) {
	tests := []vmTestCase{
		{
			input:    `func() { 1; }(1);`,
			expected: `wrong number of arguments. Expected: 0. Got: 1`,
		},
		{
			input:    `func(a) { a; }();`,
			expected: `wrong number of arguments. Expected: 1. Got: 0`,
		},
		{
			input:    `func(a, b) { a + b; }(1);`,
			expected: `wrong number of arguments. Expected: 2. Got: 1`,
		},
	}

	for _, tt := range tests {
		program := parse(tt.input)

		comp := compiler.New()
		err := comp.Compile(program)
		if err != nil {
			t.Fatalf("compiler error: %s", err)
		}

		vm := New(comp.Bytecode())
		err = vm.Run()
		if err == nil {
			t.Fatalf("expected VM error but resulted in none.")
		}

		if err.Error() != tt.expected {
			t.Fatalf("wrong VM error. Want: %q. Got: %q", tt.expected, err)
		}
	}
}

func TestBuiltinFunctions(t *testing.T) {
	tests := []vmTestCase{
		{`len("")`, 0},
		{`len("four")`, 4},
		{`len("hello world")`, 11},
		{`len([1, 2, 3])`, 3},
		{`len([])`, 0},
		{`len(bytes("boq"))`, 3},
		{`print("hello", "world!")`, Null},
		{`first([1, 2, 3])`, 1},
		{`first([])`, Null},
		{`last([1, 2, 3])`, 3},
		{`last([])`, Null},
		{`rest([1, 2, 3])`, []int{2, 3}},
		{`rest([])`, Null},
		{`push([], 1)`, []int{1}},
		{`pop([1, 2, 3])`, []int{1, 2}},
		{`pop(["one", "two", "three"])`, []string{"one", "two"}},
		{`pop([])`, Null},
		{`split("My name is brad", " ")`, []string{"My", "name", "is", "brad"}},
		{`split("", " ")`, []string{""}},
		{`join(["My", "name", "is", "brad"], " ")`, "My name is brad"},
		{`join([], " ")`, ""},
		{`string(bytes("hi"))`, "hi"},
		{`bytes("ab")[1]`, 98},
	}

	runVMTests(t, tests)
}

func TestBuiltinFunctionErrorsHalt(t *testing.T) {
	tests := []struct {
		input   string
		message string
	}{
		{`len(1)`, "Argument to `len` not supported. Got: INTEGER"},
		{`len("one", "two")`, "Wrong number of arguments. Got: 2, Expected: 1"},
		{`first(1)`, "Argument to `first` must be an Array. Got: INTEGER"},
		{`last(1)`, "Argument to `last` must be an Array. Got: INTEGER"},
		{`push(1, 1)`, "Argument to `push` must be an Array. Got: INTEGER"},
		{`pop([1, 2, 3], "anything else")`, "Wrong number of arguments. Got: 2, Expected: 1"},
		{`split("My name is brad")`, "Wrong number of arguments. Got: 1, Expected: 2"},
		{`join(["My", "name", "is", "brad"])`, "Wrong number of arguments. Got: 1, Expected: 2"},
	}

	for _, tt := range tests {
		program := parse(tt.input)
		comp := compiler.New()
		if err := comp.Compile(program); err != nil {
			t.Fatalf("compiler error for %q: %s", tt.input, err)
		}
		machine := New(comp.Bytecode())
		err := machine.Run()
		if err == nil {
			t.Fatalf("expected VM error for %q", tt.input)
		}
		if err.Error() != tt.message {
			t.Fatalf("wrong VM error for %q. Want: %q. Got: %q", tt.input, tt.message, err.Error())
		}
	}
}

func TestClosures(t *testing.T) {
	tests := []vmTestCase{
		{
			input: `
				let newClosure = func(a) {
					func() { a; };
				};
				let closure = newClosure(99);
				closure();
		`,
			expected: 99,
		},
		{
			input: `
				let newAdder = func(a, b) {
					func(c) { a + b + c };
				};
				let adder = newAdder(1, 2);
				adder(8);
		`,
			expected: 11,
		},
		{
			input: `
				let newAdder = func(a, b) {
					let c = a + b;
					func(d) { c + d };
				};
				let adder = newAdder(1, 2);
				adder(8);
		`,
			expected: 11,
		},
		{
			input: `
				let newAdderOuter = func(a, b) {
					let c = a + b;
					func(d) {
						let e = d + c;
						func(f) { e + f; };
					};
				};
				let newAdderInner = newAdderOuter(1, 2)
				let adder = newAdderInner(3);
				adder(8);
		`,
			expected: 14,
		},
		{
			input: `
				let a = 1;
				let newAdderOuter = func(b) {
					func(c) {
						func(d) { a + b + c + d };
					};
				};
				let newAdderInner = newAdderOuter(2)
				let adder = newAdderInner(3);
				adder(8);
		`,
			expected: 14,
		},
		{
			input: `
				let newClosure = func(a, b) {
					let one = func() { a; };
					let two = func() { b; };
					func() { one() + two(); };
				};
				let closure = newClosure(9, 90);
				closure();
		`,
			expected: 99,
		},
	}

	runVMTests(t, tests)
}

func TestRuntimeTypeErrors(t *testing.T) {
	tests := []struct {
		input   string
		message string
	}{
		{"5 + true", "unsupported types for binary operation: INTEGER BOOLEAN"},
		{`"hi"[0]`, "index operator not supported: STRING"},
		{"1.n", "member access not supported on INTEGER"},
		{"1()", "calling non-function and non-builtin"},
	}

	for _, tt := range tests {
		program := parse(tt.input)
		comp := compiler.New()
		if err := comp.Compile(program); err != nil {
			t.Fatalf("compiler error for %q: %s", tt.input, err)
		}

		machine := New(comp.Bytecode())
		err := machine.Run()
		if err == nil {
			t.Fatalf("expected VM error for %q", tt.input)
		}
		if err.Error() != tt.message {
			t.Fatalf("wrong VM error for %q. Want: %q. Got: %q", tt.input, tt.message, err.Error())
		}
	}
}

func TestRecursiveFunctions(t *testing.T) {
	tests := []vmTestCase{
		{
			input: `
				let countDown = func(x) {
					if (x == 0) {
						return 0;
					} else {
						countDown(x - 1);
					}
				};
				countDown(1);
		`,
			expected: 0,
		},
		{
			input: `
				let countDown = func(x) {
					if (x == 0) {
						return 0;
					} else {
						countDown(x - 1);
					}
				};
				let wrapper = func() {
					countDown(1);
				};
				wrapper();
		`,
			expected: 0,
		},
		{
			input: `
				let wrapper = func() {
					let countDown = func(x) {
						if (x == 0) {
							return 0;
						} else {
							countDown(x - 1);
						}
					};
					countDown(1);
				};
				wrapper();
		`,
			expected: 0,
		},
	}

	runVMTests(t, tests)
}

type vmTestCase struct {
	input    string
	expected interface{}
}

func runVMTests(t *testing.T, tests []vmTestCase) {
	t.Helper()

	for _, tt := range tests {
		program := parse(tt.input)
		comp := compiler.New()
		err := comp.Compile(program)
		if err != nil {
			t.Fatalf("compiler error: %s", err)
		}

		vm := New(comp.Bytecode())
		err = vm.Run()
		if err != nil {
			t.Fatalf("vm error: %s", err)
		}

		stackElem := vm.LastPoppedStackElement()

		testExpectedObject(t, tt.expected, stackElem)
	}
}

func parse(input string) *ast.RootNode {
	l := lexer.New(input)
	p := parser.New(l)
	return p.ParseProgram()
}

func testExpectedObject(t *testing.T, expected interface{}, actual object.Object) {
	t.Helper()

	switch expected := expected.(type) {
	case int:
		err := testIntegerObject(int64(expected), actual)
		if err != nil {
			t.Errorf("testIntegerObject failed: %s", err)
		}
	case float64:
		err := testFloatObject(expected, actual)
		if err != nil {
			t.Errorf("testFloatObject failed: %s", err)
		}
	case bool:
		err := testBooleanObject(bool(expected), actual)
		if err != nil {
			t.Errorf("testBooleanObject failed: %s", err)
		}
	case *object.Null:
		if actual != Null {
			t.Errorf("object is not Null : %T (%+v)", actual, actual)
		}
	case string:
		err := testStringObject(expected, actual)
		if err != nil {
			t.Errorf("testStringObject failed: %s", err)
		}
	case []int:
		array, ok := actual.(*object.Array)
		if !ok {
			t.Errorf("Object is not an Array: %T (%+v)", actual, actual)
			return
		}

		if len(array.Elements) != len(expected) {
			t.Errorf("Wrong num of elements. Want: %d. Got: %d", len(expected), len(array.Elements))
			return
		}

		for i, expectedElem := range expected {
			err := testIntegerObject(int64(expectedElem), array.Elements[i])
			if err != nil {
				t.Errorf("testIntegerObject failed: %s", err)
			}
		}
	case []string:
		array, ok := actual.(*object.Array)
		if !ok {
			t.Errorf("Object is not an Array: %T (%+v)", actual, actual)
			return
		}

		if len(array.Elements) != len(expected) {
			t.Errorf("Wrong num of elements. Want: %d. Got: %d", len(expected), len(array.Elements))
			return
		}

		for i, expectedElem := range expected {
			err := testStringObject(expectedElem, array.Elements[i])
			if err != nil {
				t.Errorf("testStringObject failed: %s", err)
			}
		}
	case map[object.HashKey]int64:
		hash, ok := actual.(*object.Hash)
		if !ok {
			t.Errorf("object is not Hash. got=%T (%+v)", actual, actual)
			return
		}

		if len(hash.Pairs) != len(expected) {
			t.Errorf("hash has wrong number of Pairs. want=%d, got=%d",
				len(expected), len(hash.Pairs))
			return
		}

		for expectedKey, expectedValue := range expected {
			pair, ok := hash.Pairs[expectedKey]
			if !ok {
				t.Errorf("no pair for given key in Pairs")
			}

			err := testIntegerObject(expectedValue, pair.Value)
			if err != nil {
				t.Errorf("testIntegerObject failed: %s", err)
			}
		}
	case *object.Error:
		errObj, ok := actual.(*object.Error)
		if !ok {
			t.Errorf("object is not Error: %T (%+v)", actual, actual)
			return
		}
		if errObj.Message != expected.Message {
			t.Errorf("Wrong error message. Expected: %q. Got: %q", expected.Message, errObj.Message)
		}
	default:
		t.Errorf("unhandled expected type %T", expected)
	}
}

func testIntegerObject(expected int64, actual object.Object) error {
	result, ok := actual.(*object.Integer)
	if !ok {
		return fmt.Errorf("object is not an Integer. Got: %T (%+v)", actual, actual)
	}

	if result.Value != expected {
		return fmt.Errorf("object has wrong value. Expected: %d. Got: %d", expected, result.Value)
	}

	return nil
}

func testFloatObject(expected float64, actual object.Object) error {
	result, ok := actual.(*object.Float)
	if !ok {
		return fmt.Errorf("object is not a Float. Got: %T (%+v)", actual, actual)
	}

	if result.Value != expected {
		return fmt.Errorf("object has wrong value. Expected: %f, Got: %f", expected, result.Value)
	}

	return nil
}

func testBooleanObject(expected bool, actual object.Object) error {
	result, ok := actual.(*object.Boolean)
	if !ok {
		return fmt.Errorf("Object is not Boolean. Got: %T (%+v)", actual, actual)
	}

	if result.Value != expected {
		return fmt.Errorf("Object has wrong value. Expected: %t, Got: %t", expected, result.Value)
	}

	return nil
}

func testStringObject(expected string, actual object.Object) error {
	result, ok := actual.(*object.String)
	if !ok {
		return fmt.Errorf("Object is not a String. Got: %T (%+v)", actual, actual)
	}

	if result.Value != expected {
		return fmt.Errorf("Object has wrong value. Expected: %q. Got: %q", expected, result.Value)
	}

	return nil
}
