package langtest

import (
	"strings"
	"testing"
)

type corpusCase struct {
	name      string
	source    string
	files     map[string]string
	stdout    string
	inspect   string
	wantError bool
	vmOnly    bool
}

func TestLanguageCorpus(t *testing.T) {
	cases := []corpusCase{
		{
			name:    "bindings",
			source:  "let x = 1;\nconst y = 2;\nx = x + y;\nx;\n",
			inspect: "3",
		},
		{
			name:    "numbers",
			source:  "print(5 / 2);\nprint(5 / 2.0);\nprint(1.5 + 2.5);\n1 == 1.0;\n",
			stdout:  "2\n2.5\n4.0\n",
			inspect: "true",
		},
		{
			name:    "operators",
			source:  "print(1 == 1 && 2 == 2);\nprint(1 == 2 || 3 == 3);\nlet skipped = 0;\nfalse && (skipped++);\ntrue || (skipped++);\nskipped;\n",
			stdout:  "true\ntrue\n",
			inspect: "0",
		},
		{
			name: "control flow",
			source: `
let sum = 0;
for (let i = 1; i < 5; i = i + 1) {
  sum = sum + i;
}
let hits = 0;
for (let i = 0; i < 3; i++) {
  if (i == 1) { continue; }
  hits = hits + 1;
}
print(sum);
print(hits);
if (sum > 0) { "positive" } else { "other" };
`,
			stdout:  "10\n2\n",
			inspect: "positive",
		},
		{
			name: "functions and closures",
			source: `
let makeCounter = func() {
  let n = 0;
  return func() {
    n++;
    return n;
  };
};
let counter = makeCounter();
print(counter());
counter();
`,
			stdout:  "1\n",
			inspect: "2",
		},
		{
			name:    "collections",
			source:  "let xs = [1, 2, 3];\nprint(xs[1]);\nprint({\"name\": \"boq\"}[\"name\"]);\npush(xs, 4);\n",
			stdout:  "2\nboq\n",
			inspect: "[1, 2, 3, 4]",
		},
		{
			name:    "builtins",
			source:  "print(join(split(\"a b c\", \" \"), \"-\"));\nlen(\"boq\");\n",
			stdout:  "a-b-c\n",
			inspect: "3",
		},
		{
			name: "bytes",
			source: `
let payload = bytes("hello");
print(len(payload));
print(payload[1]);
print(string(payload + bytes("!")));
print(payload == bytes([104, 101, 108, 108, 111]));
payload;
`,
			stdout:  "5\n101\nhello!\ntrue\n",
			inspect: `bytes("hello")`,
		},
		{
			name: "env",
			source: `
let prefix = "hi";
let myObject = env({
  let name = "secret";
  export setName = func(n) { name = n; };
  export getName = func() { return name; };
  export greet = func() { return prefix; };
});
myObject.setName("josh");
print(myObject.getName());
myObject.greet();
`,
			stdout:  "josh\n",
			inspect: "hi",
		},
		{
			name: "import",
			files: map[string]string{
				"mod.boq": "export n = 7;\nexport const label = \"mod\";\n",
			},
			source:  "import(\"mod.boq\");\nprint(label);\nn;\n",
			stdout:  "mod\n",
			inspect: "7",
		},
		{
			name:      "parse error",
			source:    "let x = ;\n",
			wantError: true,
		},
		{
			name:      "compile or runtime error",
			source:    "const x = 1;\nx = 2;\n",
			wantError: true,
		},
		{
			name:      "runtime type error",
			source:    "5 + true;\n",
			wantError: true,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			WriteFiles(t, dir, tt.files)

			vmResult := RunVM(t, tt.source, dir)
			assertResult(t, "vm", tt, vmResult)

			if tt.vmOnly {
				return
			}

			evalResult := RunEval(t, tt.source, dir)
			assertResult(t, "eval", tt, evalResult)

			if !tt.wantError {
				if vmResult.Inspect != evalResult.Inspect {
					t.Fatalf("backend mismatch: vm=%q eval=%q", vmResult.Inspect, evalResult.Inspect)
				}
				if tt.stdout != "" && vmResult.Stdout != evalResult.Stdout {
					t.Fatalf("stdout mismatch: vm=%q eval=%q", vmResult.Stdout, evalResult.Stdout)
				}
			}
		})
	}
}

func assertResult(t *testing.T, backend string, tt corpusCase, got Result) {
	t.Helper()

	if tt.wantError {
		if got.Err == "" {
			t.Fatalf("%s: expected error, got inspect=%q stdout=%q", backend, got.Inspect, got.Stdout)
		}
		return
	}
	if got.Err != "" {
		t.Fatalf("%s: unexpected error: %s", backend, got.Err)
	}
	if got.Stdout != tt.stdout {
		t.Fatalf("%s: stdout = %q, want %q", backend, got.Stdout, tt.stdout)
	}
	if tt.inspect != "" && got.Inspect != tt.inspect {
		t.Fatalf("%s: inspect = %q, want %q", backend, got.Inspect, tt.inspect)
	}
	if strings.Contains(got.Inspect, "Error:") && !tt.wantError {
		t.Fatalf("%s: unexpected error object %q", backend, got.Inspect)
	}
}
