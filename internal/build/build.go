package build

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/internal/diag"
	"github.com/bosley/boq/internal/object"
	"github.com/bosley/boq/internal/project"
	"github.com/bosley/boq/internal/trace"
	"github.com/bosley/boq/internal/vm"
	"github.com/bosley/boq/parser"
)

const formatVersion = "boq-unit-4"

// Result is a completed directory build.
type Result struct {
	Kind     string
	Name     string
	Dir      string
	Artifact string
	Bytecode compiler.Bytecode
}

type manifest struct {
	Format string            `json:"format"`
	Hash   string            `json:"hash"`
	Name   string            `json:"name"`
	Files  map[string]string `json:"files"`
	Deps   map[string]string `json:"deps"`
}

type cacheLoader struct {
	building  map[string]bool
	libraries project.LibrarySet
	modules   []string
	rootDir   string
	trace     *trace.Logger
}

func (l *cacheLoader) LoadLibrary(name string) (*compiler.Bytecode, error) {
	dir, err := l.libraries.Dir(name)
	if err != nil {
		l.trace.Printf("    lookup %s failed: %s", name, err)
		return nil, err
	}
	l.trace.Printf("    lookup %s -> %s", name, dir)
	result, err := l.buildLibrary(dir)
	if err != nil {
		return nil, err
	}
	return &result.Bytecode, nil
}

// BuildDir builds an app or library directory, using build/ caches.
// libraries are the library directories given for import("name") resolution.
func BuildDir(dir string, libraries project.LibrarySet) (*Result, error) {
	return BuildDirTrace(dir, libraries, nil)
}

// BuildDirTrace builds a directory with optional verbose logging.
func BuildDirTrace(dir string, libraries project.LibrarySet, log *trace.Logger) (*Result, error) {
	return BuildDirTraceModules(dir, libraries, nil, log)
}

// BuildDirTraceModules builds a directory with native module names for `use`.
func BuildDirTraceModules(dir string, libraries project.LibrarySet, modules []string, log *trace.Logger) (*Result, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	kind, err := project.EntryKind(abs)
	if err != nil {
		return nil, err
	}
	log.Printf("directory %s (%s)", abs, kind)
	libs := libraries.Clone()
	if kind == "library" {
		if name, err := project.LibraryName(filepath.Join(abs, project.LibFile)); err == nil {
			if err := libs.Register(name, abs); err != nil {
				return nil, err
			}
			log.Printf("registered library %s -> %s", name, abs)
		}
	}
	if kind == "app" {
		local, err := project.DiscoverAppLibrariesTrace(abs, log)
		if err != nil {
			return nil, err
		}
		for name, dir := range local {
			if err := libs.Register(name, dir); err != nil {
				return nil, err
			}
			log.Printf("registered internal library %s -> %s", name, dir)
		}
	}
	if err := rejectNativeLibraryNames(libs, modules); err != nil {
		return nil, err
	}
	loader := &cacheLoader{building: map[string]bool{}, libraries: libs, modules: append([]string(nil), modules...), rootDir: abs, trace: log}
	if kind == "library" {
		return loader.buildLibrary(abs)
	}
	return loader.buildApp(abs)
}

func (l *cacheLoader) buildLibrary(dir string) (*Result, error) {
	name, err := project.LibraryName(filepath.Join(dir, project.LibFile))
	if err != nil {
		return nil, err
	}
	if l.building[dir] {
		return nil, &compiler.CycleError{Name: name}
	}
	l.building[dir] = true
	defer delete(l.building, dir)

	l.trace.Printf("library %s in %s", name, dir)
	hash, files, deps, err := unitHash(dir, project.LibFile, l)
	if err != nil {
		return nil, err
	}
	artifact := l.artifactPath(name)
	manifestPath := l.manifestPath(dir, name)
	if cached, ok := loadCached(manifestPath, artifact, hash); ok {
		l.trace.Printf("library %s cache hit, reusing %s", name, artifact)
		return &Result{Kind: compiler.KindLibrary, Name: name, Dir: dir, Artifact: artifact, Bytecode: cached}, nil
	}
	l.trace.Printf("library %s cache miss (%s), compiling", name, cacheMissReason(manifestPath, artifact, hash))

	bc, err := compiler.CompileLibraryDirWithLoaderTraceModules(dir, l, l.libraries, l.modules, l.trace)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(l.rootDir, "build"), 0755); err != nil {
		return nil, err
	}
	l.trace.Printf("  write %s", artifact)
	if err := bc.Save(artifact); err != nil {
		return nil, err
	}
	l.trace.Printf("  write %s", manifestPath)
	if err := writeManifest(manifestPath, hash, bc.Name, files, deps); err != nil {
		return nil, err
	}
	return &Result{Kind: compiler.KindLibrary, Name: bc.Name, Dir: dir, Artifact: artifact, Bytecode: *bc}, nil
}

func (l *cacheLoader) buildApp(dir string) (*Result, error) {
	l.trace.Printf("hash app sources in %s", dir)
	hash, files, deps, err := unitHash(dir, project.AppFile, l)
	if err != nil {
		return nil, err
	}
	manifestPath := filepath.Join(l.rootDir, "build", "manifest.json")
	if cached, name, artifact, ok := loadRootCached(manifestPath, l.rootDir, hash); ok {
		l.trace.Printf("app %s cache hit, reusing %s", name, artifact)
		return &Result{Kind: compiler.KindApp, Name: name, Dir: dir, Artifact: artifact, Bytecode: cached}, nil
	}
	l.trace.Printf("app cache miss (%s), compiling", rootCacheMissReason(manifestPath, l.rootDir, hash))
	bc, err := compiler.CompileAppDirWithLoaderTraceModules(dir, l, l.libraries, l.modules, l.trace)
	if err != nil {
		return nil, err
	}
	name := bc.Name
	if name == "" {
		name = "app"
	}
	artifact := l.artifactPath(name)
	if err := os.MkdirAll(filepath.Join(dir, "build"), 0755); err != nil {
		return nil, err
	}
	l.trace.Printf("  write %s", artifact)
	if err := bc.Save(artifact); err != nil {
		return nil, err
	}
	l.trace.Printf("  write %s", manifestPath)
	if err := writeManifest(manifestPath, hash, name, files, deps); err != nil {
		return nil, err
	}
	return &Result{Kind: compiler.KindApp, Name: name, Dir: dir, Artifact: artifact, Bytecode: *bc}, nil
}

// RunLibraryTests runs tests/*.boq against a compiled library.
func RunLibraryTests(dir, name string, lib *compiler.Bytecode, libraries project.LibrarySet) error {
	return RunLibraryTestsTrace(dir, name, lib, libraries, nil)
}

// RunLibraryTestsTrace runs library tests with optional verbose logging.
func RunLibraryTestsTrace(dir, name string, lib *compiler.Bytecode, libraries project.LibrarySet, log *trace.Logger) error {
	return RunLibraryTestsTraceModules(dir, name, lib, libraries, nil, nil, log)
}

// RunLibraryTestsTraceModules runs library tests with native modules.
func RunLibraryTestsTraceModules(dir, name string, lib *compiler.Bytecode, libraries project.LibrarySet, moduleNames []string, modules map[string]object.Object, log *trace.Logger) error {
	pattern := filepath.Join(dir, "tests", "*.boq")
	log.Printf("library tests %s", pattern)
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return err
	}
	sort.Strings(matches)
	if len(matches) == 0 {
		log.Printf("  no library tests")
	}
	libs := libraries.Clone()
	if err := libs.Register(name, dir); err != nil {
		return err
	}
	for _, path := range matches {
		log.Printf("  run test %s", path)
		if err := runLibraryTest(path, dir, name, lib, libs, moduleNames, modules, log); err != nil {
			return &LibraryTestError{Path: path, Err: err}
		}
	}
	return nil
}

// LibraryTestError is a failure in one tests/*.boq file.
type LibraryTestError struct {
	Path string
	Err  error
}

func (e *LibraryTestError) Error() string {
	if e == nil {
		return "library test failed"
	}
	if e.Err == nil {
		return "library test failed: " + e.Path
	}
	return fmt.Sprintf("library test failed: %s: %s", e.Path, e.Err)
}

func (e *LibraryTestError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func runLibraryTest(path, libDir, name string, lib *compiler.Bytecode, libraries project.LibrarySet, moduleNames []string, modules map[string]object.Object, log *trace.Logger) error {
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	program, errs := parser.ParseFile(path, string(src))
	if len(errs) > 0 {
		return diag.Errors(errs)
	}
	c := compiler.NewWithFile(path)
	c.SetSource(path, string(src))
	c.SetLibraries(libraries)
	c.SetModules(moduleNames)
	c.SetTrace(log)
	c.SetLibraryLoader(&testLoader{name: name, dir: libDir, lib: lib, libraries: libraries, modules: moduleNames, trace: log})
	if err := c.Compile(program); err != nil {
		return err
	}
	machine := vm.NewWithModules(c.Bytecode(), modules)
	return machine.Run()
}

func rejectNativeLibraryNames(libs project.LibrarySet, modules []string) error {
	if len(modules) == 0 {
		return nil
	}
	native := map[string]bool{}
	for _, name := range modules {
		native[name] = true
	}
	for name := range libs {
		if native[name] {
			return fmt.Errorf("library `%s` conflicts with a native module", name)
		}
	}
	return nil
}

type testLoader struct {
	name      string
	dir       string
	lib       *compiler.Bytecode
	libraries project.LibrarySet
	modules   []string
	rest      cacheLoader
	trace     *trace.Logger
}

func (l *testLoader) LoadLibrary(name string) (*compiler.Bytecode, error) {
	if name == l.name {
		l.trace.Printf("    test import %s uses the library under test", name)
		return l.lib, nil
	}
	if l.rest.building == nil {
		l.rest.building = map[string]bool{}
	}
	l.rest.libraries = l.libraries
	l.rest.modules = l.modules
	l.rest.rootDir = l.dir
	l.rest.trace = l.trace
	return l.rest.LoadLibrary(name)
}

func (l *cacheLoader) artifactPath(name string) string {
	return filepath.Join(l.rootDir, "build", name+".boqc")
}

func (l *cacheLoader) manifestPath(unitDir, name string) string {
	if unitDir == l.rootDir {
		return filepath.Join(l.rootDir, "build", "manifest.json")
	}
	return filepath.Join(l.rootDir, "build", name+".manifest.json")
}

func unitHash(dir, entry string, loader *cacheLoader) (string, map[string]string, map[string]string, error) {
	files := map[string]string{}
	deps := map[string]string{}
	loader.trace.Printf("hash %s", filepath.Join(dir, entry))
	if err := walkUnit(dir, filepath.Join(dir, entry), files, deps, loader, map[string]bool{}); err != nil {
		return "", nil, nil, err
	}
	h := sha256.New()
	h.Write([]byte(formatVersion))
	moduleNames := append([]string(nil), loader.modules...)
	sort.Strings(moduleNames)
	for _, name := range moduleNames {
		h.Write([]byte(name))
		h.Write([]byte{0})
	}
	keys := sortedKeys(files)
	for _, key := range keys {
		h.Write([]byte(key))
		h.Write([]byte(files[key]))
	}
	depKeys := sortedKeys(deps)
	for _, key := range depKeys {
		h.Write([]byte(key))
		h.Write([]byte(deps[key]))
	}
	return hex.EncodeToString(h.Sum(nil)), files, deps, nil
}

func walkUnit(root, path string, files, deps map[string]string, loader *cacheLoader, seen map[string]bool) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if seen[abs] {
		return nil
	}
	seen[abs] = true
	loader.trace.Printf("  source %s", abs)
	src, err := os.ReadFile(abs)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(src)
	rel, relErr := filepath.Rel(root, abs)
	if relErr != nil {
		rel = abs
	}
	files[rel] = hex.EncodeToString(sum[:])

	program, errs := parser.ParseFile(abs, string(src))
	if len(errs) > 0 {
		return diag.Errors(errs)
	}
	for _, importPath := range collectImportPaths(program) {
		if project.IsSourceImport(importPath) {
			next := importPath
			if !filepath.IsAbs(next) {
				next = filepath.Join(filepath.Dir(abs), next)
			}
			loader.trace.Printf("  import %s -> %s", importPath, next)
			if err := walkUnit(root, next, files, deps, loader, seen); err != nil {
				return err
			}
			continue
		}
		libDir, err := loader.libraries.Dir(importPath)
		if err != nil {
			loader.trace.Printf("  import %s lookup failed: %s", importPath, err)
			return err
		}
		loader.trace.Printf("  import %s -> %s", importPath, libDir)
		built, err := loader.buildLibrary(libDir)
		if err != nil {
			return err
		}
		deps[importPath] = builtHash(built)
	}
	return nil
}

func builtHash(result *Result) string {
	data, err := os.ReadFile(result.Artifact)
	if err != nil {
		return result.Bytecode.Name + result.Bytecode.Version
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func loadCached(manifestPath, artifact, hash string) (compiler.Bytecode, bool) {
	man, err := readManifest(manifestPath)
	if err != nil || man.Hash != hash || man.Format != formatVersion {
		return compiler.Bytecode{}, false
	}
	var bc compiler.Bytecode
	if err := bc.Load(artifact); err != nil {
		return compiler.Bytecode{}, false
	}
	return bc, true
}

func cacheMissReason(manifestPath, artifact, hash string) string {
	man, err := readManifest(manifestPath)
	if err != nil {
		return "no manifest"
	}
	if man.Format != formatVersion {
		return "format changed"
	}
	if man.Hash != hash {
		return "hash changed"
	}
	if _, err := os.Stat(artifact); err != nil {
		return "artifact missing"
	}
	return "artifact unreadable"
}

func loadRootCached(manifestPath, rootDir, hash string) (compiler.Bytecode, string, string, bool) {
	man, err := readManifest(manifestPath)
	if err != nil || man.Hash != hash || man.Format != formatVersion || man.Name == "" {
		return compiler.Bytecode{}, "", "", false
	}
	artifact := filepath.Join(rootDir, "build", man.Name+".boqc")
	bc, ok := loadCached(manifestPath, artifact, hash)
	if !ok {
		return compiler.Bytecode{}, "", "", false
	}
	return bc, man.Name, artifact, true
}

func rootCacheMissReason(manifestPath, rootDir, hash string) string {
	man, err := readManifest(manifestPath)
	if err != nil {
		return "no manifest"
	}
	if man.Format != formatVersion {
		return "format changed"
	}
	if man.Name == "" {
		return "manifest has no name"
	}
	if man.Hash != hash {
		return "hash changed"
	}
	return cacheMissReason(manifestPath, filepath.Join(rootDir, "build", man.Name+".boqc"), hash)
}

func writeManifest(path, hash, name string, files, deps map[string]string) error {
	man := manifest{Format: formatVersion, Hash: hash, Name: name, Files: files, Deps: deps}
	data, err := json.MarshalIndent(man, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func readManifest(path string) (*manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var man manifest
	if err := json.Unmarshal(data, &man); err != nil {
		return nil, err
	}
	return &man, nil
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
