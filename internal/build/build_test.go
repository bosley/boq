package build

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/internal/project"
	"github.com/bosley/boq/internal/vm"
)

func TestBuildLibraryAndApp(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "libs", "math")
	appDir := filepath.Join(root, "app")
	writeLib(t, libDir)
	writeApp(t, appDir)

	lib, err := BuildDir(libDir, nil)
	if err != nil {
		t.Fatalf("library build: %s", err)
	}
	if lib.Name != "math" {
		t.Fatalf("library name = %q", lib.Name)
	}
	if len(lib.Bytecode.Exports) == 0 {
		t.Fatal("expected library exports")
	}
	if err := RunLibraryTests(libDir, "math", &lib.Bytecode, nil); err != nil {
		t.Fatalf("library tests: %s", err)
	}

	libs, err := project.LoadLibrarySet([]string{libDir})
	if err != nil {
		t.Fatal(err)
	}
	app, err := BuildDir(appDir, libs)
	if err != nil {
		t.Fatalf("app build: %s", err)
	}
	machine := vm.New(&app.Bytecode)
	if err := machine.Run(); err != nil {
		t.Fatalf("app run: %s", err)
	}
	if _, err := os.Stat(filepath.Join(appDir, "build", "math.boqc")); err != nil {
		t.Fatalf("expected library artifact in app build dir: %s", err)
	}
	if _, err := os.Stat(filepath.Join(appDir, "build", "demo.boqc")); err != nil {
		t.Fatalf("expected app artifact in app build dir: %s", err)
	}
}

func TestIncrementalLibraryReuse(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "libs", "math")
	writeLib(t, libDir)

	first, err := BuildDir(libDir, nil)
	if err != nil {
		t.Fatalf("first build: %s", err)
	}
	info, err := os.Stat(first.Artifact)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)

	second, err := BuildDir(libDir, nil)
	if err != nil {
		t.Fatalf("second build: %s", err)
	}
	info2, err := os.Stat(second.Artifact)
	if err != nil {
		t.Fatal(err)
	}
	if !info2.ModTime().Equal(info.ModTime()) {
		t.Fatal("expected unchanged library artifact to be reused")
	}

	if err := os.WriteFile(filepath.Join(libDir, "add.boq"), []byte("export add = func(a, b) { return a + b + 0; };\n"), 0644); err != nil {
		t.Fatal(err)
	}
	third, err := BuildDir(libDir, nil)
	if err != nil {
		t.Fatalf("rebuild: %s", err)
	}
	info3, err := os.Stat(third.Artifact)
	if err != nil {
		t.Fatal(err)
	}
	if !info3.ModTime().After(info.ModTime()) {
		t.Fatal("expected edited library source to rebuild")
	}
}

func TestLibraryTestFailure(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "math")
	writeLib(t, libDir)
	if err := os.WriteFile(filepath.Join(libDir, "tests", "bad.boq"), []byte("print(missing);\n"), 0644); err != nil {
		t.Fatal(err)
	}
	lib, err := BuildDir(libDir, nil)
	if err != nil {
		t.Fatalf("build: %s", err)
	}
	if err := RunLibraryTests(libDir, "math", &lib.Bytecode, nil); err == nil {
		t.Fatal("expected failing library test")
	}
}

func TestAppBuildReusesLocalLibraryUntilChange(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "libs", "math")
	appDir := filepath.Join(root, "app")
	writeLib(t, libDir)
	writeApp(t, appDir)

	libs, err := project.LoadLibrarySet([]string{libDir})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildDir(appDir, libs); err != nil {
		t.Fatalf("first app build: %s", err)
	}

	libArtifact := filepath.Join(appDir, "build", "math.boqc")
	appArtifact := filepath.Join(appDir, "build", "demo.boqc")
	libInfo, err := os.Stat(libArtifact)
	if err != nil {
		t.Fatal(err)
	}
	appInfo, err := os.Stat(appArtifact)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)

	if _, err := BuildDir(appDir, libs); err != nil {
		t.Fatalf("second app build: %s", err)
	}
	libInfo2, err := os.Stat(libArtifact)
	if err != nil {
		t.Fatal(err)
	}
	appInfo2, err := os.Stat(appArtifact)
	if err != nil {
		t.Fatal(err)
	}
	if !libInfo2.ModTime().Equal(libInfo.ModTime()) {
		t.Fatal("expected unchanged library artifact in the app build dir to be reused")
	}
	if !appInfo2.ModTime().Equal(appInfo.ModTime()) {
		t.Fatal("expected unchanged app artifact to be reused")
	}

	if err := os.WriteFile(filepath.Join(appDir, "app.boq"), []byte("app \"demo\";\nversion \"0.1.0\";\nauthor \"Boq\";\nimport(\"math\");\nprint(add(2, 3));\nprint(add(1, 1));\n"), 0644); err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	if _, err := BuildDir(appDir, libs); err != nil {
		t.Fatalf("app rebuild: %s", err)
	}
	libInfo3, err := os.Stat(libArtifact)
	if err != nil {
		t.Fatal(err)
	}
	appInfo3, err := os.Stat(appArtifact)
	if err != nil {
		t.Fatal(err)
	}
	if !libInfo3.ModTime().Equal(libInfo.ModTime()) {
		t.Fatal("expected app-only change to keep the local library artifact")
	}
	if !appInfo3.ModTime().After(appInfo.ModTime()) {
		t.Fatal("expected app source change to rebuild the app artifact")
	}

	if err := os.WriteFile(filepath.Join(libDir, "add.boq"), []byte("export add = func(a, b) { return a + b + 0; };\n"), 0644); err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	if _, err := BuildDir(appDir, libs); err != nil {
		t.Fatalf("library rebuild through app: %s", err)
	}
	libInfo4, err := os.Stat(libArtifact)
	if err != nil {
		t.Fatal(err)
	}
	appInfo4, err := os.Stat(appArtifact)
	if err != nil {
		t.Fatal(err)
	}
	if !libInfo4.ModTime().After(libInfo.ModTime()) {
		t.Fatal("expected library source change to rebuild the local library artifact")
	}
	if !appInfo4.ModTime().After(appInfo3.ModTime()) {
		t.Fatal("expected library change to relink the app artifact")
	}
}

func TestNestedImportInvalidatesHash(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "libs", "math")
	appDir := filepath.Join(root, "app")
	writeLib(t, libDir)
	if err := os.MkdirAll(appDir, 0755); err != nil {
		t.Fatal(err)
	}
	src := "app \"demo\";\nversion \"0.1.0\";\nauthor \"Boq\";\nif (true) {\n  import(\"math\");\n  print(add(2, 3));\n}\n"
	if err := os.WriteFile(filepath.Join(appDir, "app.boq"), []byte(src), 0644); err != nil {
		t.Fatal(err)
	}

	libs, err := project.LoadLibrarySet([]string{libDir})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildDir(appDir, libs); err != nil {
		t.Fatalf("first build: %s", err)
	}
	libArtifact := filepath.Join(appDir, "build", "math.boqc")
	info, err := os.Stat(libArtifact)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)

	if err := os.WriteFile(filepath.Join(libDir, "add.boq"), []byte("export add = func(a, b) { return a + b + 0; };\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := BuildDir(appDir, libs); err != nil {
		t.Fatalf("rebuild: %s", err)
	}
	info2, err := os.Stat(libArtifact)
	if err != nil {
		t.Fatal(err)
	}
	if !info2.ModTime().After(info.ModTime()) {
		t.Fatal("expected nested import to rebuild the library artifact")
	}
}

func TestLibraryOfLibraryAppBuild(t *testing.T) {
	root := t.TempDir()
	coreDir := filepath.Join(root, "core")
	wrapDir := filepath.Join(root, "wrap")
	appDir := filepath.Join(root, "app")
	writeNamedLib(t, coreDir, "core", "export add = func(a, b) { return a + b; };\n")
	writeNamedLib(t, wrapDir, "wrap", "import(\"core\");\nexport plus = add;\n")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "app.boq"), []byte("app \"demo\";\nversion \"0.1.0\";\nauthor \"Boq\";\nimport(\"wrap\");\nprint(plus(2, 3));\n"), 0644); err != nil {
		t.Fatal(err)
	}
	libs, err := project.LoadLibrarySet([]string{coreDir, wrapDir})
	if err != nil {
		t.Fatal(err)
	}
	app, err := BuildDir(appDir, libs)
	if err != nil {
		t.Fatalf("app build: %s", err)
	}
	machine := vm.New(&app.Bytecode)
	if err := machine.Run(); err != nil {
		t.Fatalf("app run: %s", err)
	}
}

func TestLibraryCycleUsesName(t *testing.T) {
	root := t.TempDir()
	aDir := filepath.Join(root, "a")
	bDir := filepath.Join(root, "b")
	appDir := filepath.Join(root, "app")
	writeNamedLib(t, aDir, "a", "import(\"b\");\nexport n = 1;\n")
	writeNamedLib(t, bDir, "b", "import(\"a\");\nexport m = 2;\n")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "app.boq"), []byte("app \"demo\";\nversion \"0.1.0\";\nauthor \"Boq\";\nimport(\"a\");\nprint(n);\n"), 0644); err != nil {
		t.Fatal(err)
	}
	libs, err := project.LoadLibrarySet([]string{aDir, bDir})
	if err != nil {
		t.Fatal(err)
	}
	_, err = BuildDir(appDir, libs)
	if err == nil {
		t.Fatal("expected library cycle")
	}
	var cycle *compiler.CycleError
	if !errors.As(err, &cycle) || cycle.Name != "a" && cycle.Name != "b" {
		t.Fatalf("cycle error = %v", err)
	}
}

func TestLibraryDirRegistersSelfForCycle(t *testing.T) {
	root := t.TempDir()
	aDir := filepath.Join(root, "a")
	bDir := filepath.Join(root, "b")
	writeNamedLib(t, aDir, "a", "import(\"b\");\nexport n = 1;\n")
	writeNamedLib(t, bDir, "b", "import(\"a\");\nexport m = 2;\n")
	libs, err := project.LoadLibrarySet([]string{bDir})
	if err != nil {
		t.Fatal(err)
	}
	_, err = BuildDir(aDir, libs)
	if err == nil {
		t.Fatal("expected library cycle")
	}
	var cycle *compiler.CycleError
	if !errors.As(err, &cycle) {
		t.Fatalf("expected cycle, got %v", err)
	}
	if cycle.Name != "a" && cycle.Name != "b" {
		t.Fatalf("cycle name = %q", cycle.Name)
	}
}

func TestNestedSourceImportInvalidatesHash(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "math")
	appDir := filepath.Join(root, "app")
	if err := os.MkdirAll(filepath.Join(libDir, "tests"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(appDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(libDir, "add.boq"), []byte("export add = func(a, b) { return a + b; };\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(libDir, "lib.boq"), []byte("library \"math\";\nversion \"0.1.0\";\nauthor \"Boq\";\nif (true) {\n  import(\"add.boq\");\n}\nexport n = 1;\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "app.boq"), []byte("app \"demo\";\nversion \"0.1.0\";\nauthor \"Boq\";\nimport(\"math\");\nprint(n);\n"), 0644); err != nil {
		t.Fatal(err)
	}
	libs, err := project.LoadLibrarySet([]string{libDir})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildDir(appDir, libs); err != nil {
		t.Fatalf("first build: %s", err)
	}
	artifact := filepath.Join(appDir, "build", "math.boqc")
	info, err := os.Stat(artifact)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	if err := os.WriteFile(filepath.Join(libDir, "add.boq"), []byte("export add = func(a, b) { return a + b + 0; };\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := BuildDir(appDir, libs); err != nil {
		t.Fatalf("rebuild: %s", err)
	}
	info2, err := os.Stat(artifact)
	if err != nil {
		t.Fatal(err)
	}
	if !info2.ModTime().After(info.ModTime()) {
		t.Fatal("expected nested source import to rebuild the library artifact")
	}
}

func TestAppBuildDiscoversInternalLibrary(t *testing.T) {
	root := t.TempDir()
	appDir := filepath.Join(root, "demo")
	libDir := filepath.Join(appDir, "person")
	if err := os.MkdirAll(libDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(libDir, "lib.boq"), []byte("library \"person\";\nversion \"0.1.0\";\nauthor \"Boq\";\nexport Person = func(name) { return env({ export greet = func() { return \"Hello, \" + name + \"!\"; }; }); };\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "main.boq"), []byte("import(\"person\");\nexport main = env({\n  export run = func() {\n    let ada = Person(\"Ada\");\n    print(ada.greet());\n  };\n});\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "app.boq"), []byte("app \"demo\";\nversion \"0.1.0\";\nauthor \"Boq\";\nimport(\"main.boq\");\nmain.run();\n"), 0644); err != nil {
		t.Fatal(err)
	}

	app, err := BuildDir(appDir, nil)
	if err != nil {
		t.Fatalf("app build: %s", err)
	}
	machine := vm.New(&app.Bytecode)
	if err := machine.Run(); err != nil {
		t.Fatalf("app run: %s", err)
	}
	if _, err := os.Stat(filepath.Join(appDir, "build", "person.boqc")); err != nil {
		t.Fatalf("expected internal library artifact: %s", err)
	}
}

func TestAppBuildRequiresLibraryPath(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "libs", "math")
	appDir := filepath.Join(root, "app")
	writeLib(t, libDir)
	writeApp(t, appDir)

	if _, err := BuildDir(appDir, nil); err == nil {
		t.Fatal("expected app build without a library path to fail")
	}
}

func writeLib(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "tests"), 0755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"add.boq":       "export add = func(a, b) { return a + b; };\n",
		"lib.boq":       "library \"math\";\nversion \"0.1.0\";\nauthor \"Boq\";\nimport(\"add.boq\");\nexport add = add;\n",
		"tests/add.boq": "import(\"math\");\nprint(add(2, 3));\n",
	}
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func writeApp(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	src := "app \"demo\";\nversion \"0.1.0\";\nauthor \"Boq\";\nimport(\"math\");\nprint(add(2, 3));\n"
	if err := os.WriteFile(filepath.Join(dir, "app.boq"), []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
}

func writeNamedLib(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	src := "library \"" + name + "\";\nversion \"0.1.0\";\nauthor \"Boq\";\n" + body
	if err := os.WriteFile(filepath.Join(dir, "lib.boq"), []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
}
