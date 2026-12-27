package command

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/build"
	"go/format"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"

	"github.com/telgatech/gpp/compiler"
)

func gppVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return "development"
	}
	return info.Main.Version
}

const minimumGoMinor = 27

type compileFlags struct {
	module      string
	output      string
	development bool
	noPrelude   bool
	noStdlib    bool
	warnings    bool
	emitGo      bool
	binaryPath  string
	test        testSelection
}

type testSelection struct {
	suites   stringList
	tags     stringList
	tagsAll  string
	priority string
	run      string
	list     bool
	failFast bool
	cover    bool
	race     bool
}

type stringList []string

func (values *stringList) String() string { return strings.Join(*values, ",") }

func (values *stringList) Set(value string) error {
	*values = append(*values, value)
	return nil
}

func Run(args []string) int {
	if len(args) == 0 {
		printHelp()
		return 0
	}

	commandName := args[0]
	commandArgs := args[1:]
	switch commandName {
	case "init":
		return runInit(commandArgs)
	case "build":
		return runBuild(commandArgs)
	case "run":
		return runRun(commandArgs)
	case "clean":
		return runClean(commandArgs)
	case "fmt":
		return runFmt(commandArgs)
	case "fiximports":
		return runFixImports(commandArgs)
	case "test":
		return runTest(commandArgs)
	case "doc":
		return runDoc(commandArgs)
	case "env":
		return runEnv(commandArgs)
	case "doctor":
		return runDoctor(commandArgs)
	case "version":
		return runVersion(commandArgs)
	case "lsp":
		return runLSP(commandArgs)
	case "compile":
		return runCompile(commandArgs)
	case "help", "-h", "--help":
		if len(commandArgs) > 0 {
			return commandHelp(commandArgs[0])
		}
		printHelp()
		return 0
	}

	// Preserve the original transpiler invocation while the subcommand CLI is
	// adopted: `gpp file.gpp` and `gpp -module example.com/app file.gpp`.
	if isGPPSource(commandName) || strings.HasPrefix(commandName, "-") {
		return runCompile(args)
	}

	fatalf("unknown command %q; run `gpp --help` for usage", commandName)
	return 2
}

func printHelp() {
	fmt.Println("GPP compiler and toolchain")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("    gpp <command> [arguments]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("    init       create a GPP project")
	fmt.Println("    compile    compile GPP source to Go")
	fmt.Println("    build      build a GPP program")
	fmt.Println("    run        build and run a GPP program")
	fmt.Println("    clean      remove generated build artifacts")
	fmt.Println("    fmt        format GPP source")
	fmt.Println("    fiximports add and remove imports, resolve package-name clashes")
	fmt.Println("    test       run GPP tests")
	fmt.Println("    doc        show GPP source documentation")
	fmt.Println("    env        show environment information")
	fmt.Println("    doctor     diagnose the toolchain")
	fmt.Println("    version    show version information")
	fmt.Println("    lsp        start the Language Server Protocol service")
}

func commandHelp(name string) int {
	switch name {
	case "compile":
		fmt.Println("Usage: gpp [options] <file.gpp|file.gpp.tpl|directory>")
		printCompileFlags()
	case "init":
		fmt.Println("Usage: gpp init [-module path] [directory]")
		fmt.Println("  -module path  Go module path (defaults to example.com/<directory>)")
	case "build":
		fmt.Println("Usage: gpp build [Go build flags] [package|file.go|file.gpp|directory]")
		fmt.Println("  defaults to the current directory when no source is given")
		fmt.Println("  Go package patterns and Go-only packages are passed to `go build`")
		fmt.Println("  standard Go build flags work unchanged for Go targets")
		fmt.Println("  pass a .gpp file or a directory containing GPP source to compile GPP")
		fmt.Println("  -o path          output executable path")
		fmt.Println("  -emit-go         retain and report generated Go source")
		printCompileFlags()
	case "run":
		fmt.Println("Usage: gpp run [options] [file.gpp|file.gpp.tpl|file.go|directory|-] [-- program arguments]")
		fmt.Println("  defaults to the current directory when no source is given")
		fmt.Println("  Go-only targets are passed to `go run` with Go flags and program arguments")
		fmt.Println("  `-` reads GPP source from stdin until EOF; the program cannot then read that same stdin")
		printCompileFlags()
	case "clean":
		fmt.Println("Usage: gpp clean [-output directory]")
	case "fmt":
		fmt.Println("Usage: gpp fmt [--check] [--stdout] [file.gpp|file.gpp.tpl|directory ...]")
		fmt.Println("  --check       report files that need formatting without changing them")
		fmt.Println("  --stdout      write formatted output to stdout (exactly one file)")
	case "fiximports":
		fmt.Println("Usage: gpp fiximports [--check] [--stdout] [file.gpp|file.gpp.tpl|directory ...]")
		fmt.Println("  --check       report files needing import fixes without changing them")
		fmt.Println("  --stdout      write fixed output to stdout (exactly one file)")
	case "test":
		fmt.Println("Usage: gpp test [Go test flags|GPP test options] [directory|./...]")
		fmt.Println("  Go-only targets are passed to `go test` with Go flags unchanged")
		printCompileFlags()
	case "doc":
		fmt.Println("Usage: gpp doc [options] [symbol]")
		fmt.Println("  --all            include private declarations")
		fmt.Println("  --json           emit machine-readable documentation")
		fmt.Println("  --location       show source locations")
		fmt.Println("  --source         show source-level declaration signatures")
		fmt.Println("  --search, -s     search symbol names")
		fmt.Println("  --verbose, -v    include additional metadata")
	case "env":
		fmt.Println("Usage: gpp env")
	case "doctor":
		fmt.Println("Usage: gpp doctor")
	case "version":
		fmt.Println("Usage: gpp version")
	case "lsp":
		fmt.Println("Usage: gpp lsp [--log[=path]]")
	default:
		fatalf("unknown command %q; run `gpp --help` for usage", name)
		return 2
	}
	return 0
}

func printCompileFlags() {
	fmt.Println("  -module path      module path for generated Go code")
	fmt.Println("  -output directory generated workspace (default: system cache)")
	fmt.Println("  GPP_CACHE         environment variable for the cache root")
	fmt.Println("  -no-prelude       disable the implicit GPP prelude")
	fmt.Println("  -no-stdlib        disable bundled official GPP packages")
	fmt.Println("  -warnings         show compiler warnings")
}

func parseCompileFlags(name string, args []string, allowOutputBinary bool) (compileFlags, []string, []string, int) {
	args = reorderCompileArgs(args, allowOutputBinary, name == "test")
	flags := flag.NewFlagSet("gpp "+name, flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	result := compileFlags{}
	flags.StringVar(&result.module, "module", "generated", "module path for generated Go code")
	flags.StringVar(&result.output, "output", "", "directory for generated Go code (defaults to the system cache)")
	flags.BoolVar(&result.noPrelude, "no-prelude", false, "disable the implicit GPP prelude")
	flags.BoolVar(&result.noStdlib, "no-stdlib", false, "disable bundled official GPP packages")
	flags.BoolVar(&result.warnings, "warnings", false, "show compiler warnings")
	if allowOutputBinary {
		flags.StringVar(&result.binaryPath, "o", "", "output executable path")
		flags.BoolVar(&result.emitGo, "emit-go", false, "retain and report generated Go source")
	}
	if name == "test" {
		flags.Var(&result.test.suites, "suite", "select a GPP test suite (repeatable)")
		flags.Var(&result.test.tags, "tag", "select a GPP test tag (repeatable)")
		flags.StringVar(&result.test.tagsAll, "tags-all", "", "require all comma-separated GPP tags")
		flags.StringVar(&result.test.priority, "priority", "", "select GPP priorities: high,medium,low")
		flags.StringVar(&result.test.run, "run", "", "select test cases by name")
		flags.BoolVar(&result.test.list, "list", false, "list discovered tests without running them")
		flags.BoolVar(&result.test.failFast, "fail-fast", false, "stop after the first failed test phase")
		flags.BoolVar(&result.test.cover, "cover", false, "enable Go coverage")
		flags.BoolVar(&result.test.race, "race", false, "enable the Go race detector")
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return result, nil, nil, 0
		}
		return result, nil, []string{err.Error()}, 2
	}
	if result.module == "generated" && !hasModuleFlag(args) {
		if projectModule := modulePathFromGoMod(); projectModule != "" {
			result.module = projectModule
		}
	}
	return result, flags.Args(), nil, -1
}

// Go's flag package stops parsing at the first positional argument. The CLI
// accepts the natural `gpp build . -o app` form as well as flags-first, so
// move known compile flags ahead of source paths before parsing them.
func reorderCompileArgs(args []string, allowOutputBinary, testing bool) []string {
	var flags, positional []string
	for index := 0; index < len(args); index++ {
		arg := args[index]
		if arg == "--" {
			positional = append(positional, args[index:]...)
			break
		}
		name := strings.TrimPrefix(arg, "--")
		name = strings.TrimPrefix(name, "-")
		known := name == "module" || name == "output" || name == "no-prelude" || name == "no-stdlib" || name == "warnings" || (allowOutputBinary && (name == "o" || name == "emit-go"))
		if testing {
			known = known || name == "suite" || name == "tag" || name == "tags-all" || name == "priority" || name == "run" || name == "list" || name == "fail-fast" || name == "cover" || name == "race"
		}
		if !known {
			positional = append(positional, arg)
			continue
		}
		flags = append(flags, arg)
		if name == "module" || name == "output" || name == "suite" || name == "tag" || name == "tags-all" || name == "priority" || name == "run" || (allowOutputBinary && name == "o") {
			if index+1 < len(args) && !strings.Contains(arg, "=") {
				index++
				flags = append(flags, args[index])
			}
		}
	}
	return append(flags, positional...)
}

func runCompile(args []string) int {
	if wantsHelp(args) {
		return commandHelp("compile")
	}
	options, positional, parseErrors, code := parseCompileFlags("compile", args, false)
	if code >= 0 {
		if code != 0 {
			for _, message := range parseErrors {
				reportErrorText(message, code)
			}
		}
		return code
	}
	if len(positional) == 0 {
		fatalf("no GPP source files supplied; run `gpp --help` for usage")
		return 1
	}
	sources, err := discoverSources(positional)
	if err != nil {
		return reportError(err)
	}
	if err := setDefaultOutput(&options, sources); err != nil {
		return reportError(err)
	}
	if _, err := compileSources(sources, options, false, false); err != nil {
		return reportError(err)
	}
	return 0
}

func runBuild(args []string) int {
	if wantsHelp(args) {
		return commandHelp("build")
	}
	if shouldDelegateNativeGoBuild(args) {
		return runNativeGoBuild(args)
	}
	options, positional, parseErrors, code := parseCompileFlags("build", args, true)
	if code >= 0 {
		if code != 0 {
			for _, message := range parseErrors {
				reportErrorText(message, code)
			}
		}
		return code
	}
	if len(positional) == 0 {
		positional = []string{"."}
	}
	if err := requireSupportedGo(); err != nil {
		return reportError(err)
	}
	sources, err := discoverSources(positional)
	if err != nil {
		return reportError(err)
	}
	if err := setDefaultOutput(&options, sources); err != nil {
		return reportError(err)
	}
	cache, err := compileSources(sources, options, true, false)
	if err != nil {
		return reportError(err)
	}
	if options.emitGo {
		fmt.Printf("generated Go: %s\n", options.output)
	}

	binaryPath := options.binaryPath
	if binaryPath == "" {
		binaryPath = defaultBuildBinaryNameForInputs(positional, sources, buildTargetOS())
	}
	absoluteBinary, err := filepath.Abs(binaryPath)
	if err != nil {
		return reportError(err)
	}
	if err := os.MkdirAll(filepath.Dir(absoluteBinary), 0755); err != nil {
		return reportError(err)
	}
	if err := runGoModTidyCached(options.output, cache.Key); err != nil {
		return reportError(err)
	}
	goIdentity, err := currentGoBuildIdentity()
	if err != nil {
		return reportError(err)
	}
	artifactKey, err := buildArtifactKey(cache.Key, options.output, absoluteBinary, goIdentity)
	if err != nil {
		return reportError(err)
	}
	if !cachedArtifact(options.output, absoluteBinary, artifactKey) {
		if err := runGoCommand(options.output, "build", "-o", absoluteBinary, "."); err != nil {
			return reportError(err)
		}
		if err := writeArtifactCache(options.output, absoluteBinary, artifactKey); err != nil {
			return reportError(err)
		}
	}
	return 0
}

func runRun(args []string) int {
	if wantsHelp(args) {
		return commandHelp("run")
	}
	separator := len(args)
	for index, arg := range args {
		if arg == "--" {
			separator = index
			break
		}
	}
	if shouldDelegateNativeGoRun(args[:separator]) {
		return runNativeGoCommand("run", args)
	}
	options, positional, parseErrors, code := parseCompileFlags("run", args[:separator], false)
	if code >= 0 {
		if code != 0 {
			for _, message := range parseErrors {
				reportErrorText(message, code)
			}
		}
		return code
	}
	options.development = true
	if len(positional) == 0 {
		positional = []string{"."}
	}
	if err := requireSupportedGo(); err != nil {
		return reportError(err)
	}
	programArgs := []string(nil)
	if separator < len(args) {
		programArgs = args[separator+1:]
	}
	stdinSource := false
	for _, positionalSource := range positional {
		if positionalSource == "-" {
			stdinSource = true
			break
		}
	}
	if stdinSource {
		if len(positional) != 1 {
			return reportError(errors.New("stdin source `-` must be the only source passed to `gpp run`"))
		}
		sourcePath, cleanupSource, err := writeStdinSource()
		if err != nil {
			return reportError(err)
		}
		defer cleanupSource()
		positional = []string{sourcePath}
	}
	sources, err := discoverRunSources(positional)
	if err != nil {
		return reportError(err)
	}
	if !hasModuleFlag(args[:separator]) {
		if module := modulePathForMixedSources(sources); module != "" {
			options.module = module
		}
	}
	if stdinSource && options.output == "" {
		output, err := os.MkdirTemp("", "gpp-run-stdin-")
		if err != nil {
			return reportError(fmt.Errorf("create temporary GPP workspace: %w", err))
		}
		options.output = output
		defer os.RemoveAll(output)
	} else {
		if err := setDefaultOutput(&options, sources); err != nil {
			return reportError(err)
		}
	}
	cache, err := compileSources(sources, options, true, false)
	if err != nil {
		return reportError(err)
	}
	if err := runGoModTidyCached(options.output, cache.Key); err != nil {
		return reportError(err)
	}
	workingDirectory, err := os.Getwd()
	if err != nil {
		return reportError(err)
	}
	if err := runGoProgramIn(options.output, workingDirectory, programArgs); err != nil {
		return reportError(err)
	}
	return 0
}

func writeStdinSource() (string, func(), error) {
	directory, err := os.MkdirTemp(".", ".gpp-stdin-")
	if err != nil {
		return "", nil, fmt.Errorf("create temporary GPP source directory beside the current project: %w", err)
	}
	path := filepath.Join(directory, "stdin.gpp")
	cleanup := func() { _ = os.RemoveAll(directory) }
	file, err := os.Create(path)
	if err != nil {
		cleanup()
		return "", nil, fmt.Errorf("create temporary GPP source: %w", err)
	}
	if _, err := io.Copy(file, os.Stdin); err != nil {
		_ = file.Close()
		cleanup()
		return "", nil, fmt.Errorf("read GPP source from stdin: %w", err)
	}
	if err := file.Close(); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("finish temporary GPP source: %w", err)
	}
	return path, cleanup, nil
}

func runTest(args []string) int {
	if wantsHelp(args) {
		return commandHelp("test")
	}
	if shouldDelegateNativeGoBuild(args) {
		return runNativeGoCommand("test", args)
	}
	options, positional, parseErrors, code := parseCompileFlags("test", args, false)
	if code >= 0 {
		if code != 0 {
			for _, message := range parseErrors {
				reportErrorText(message, code)
			}
		}
		return code
	}
	pattern := "."
	sourceArgs := positional
	nativeRoot := ""
	if len(positional) > 0 && !isSourcePath(positional[0]) {
		pattern = positional[0]
		sourceArgs = nil
	}
	if len(sourceArgs) == 0 {
		if root := moduleRoot(); root != "" {
			sourceArgs = []string{root}
			pattern = "./..."
			nativeRoot = root
		} else {
			sourceArgs = []string{"."}
		}
	}
	if err := requireSupportedGo(); err != nil {
		return reportError(err)
	}
	sources, err := discoverSources(sourceArgs)
	if err != nil {
		return reportError(err)
	}
	if err := setDefaultOutput(&options, sources); err != nil {
		return reportError(err)
	}
	selection, err := discoverTestSelection(sources, options.test)
	if err != nil {
		return reportError(err)
	}
	if options.test.list {
		cache, err := compileSources(sources, options, true, true, selection)
		if err != nil {
			return reportError(err)
		}
		if nativeRoot != "" {
			if err := copyNativeGoTree(nativeRoot, options.output); err != nil {
				return reportError(err)
			}
		}
		if err := runGoModTidyCached(options.output, cache.Key); err != nil {
			return reportError(err)
		}
		printTestList(selection)
		if !selection.hasMetadataFilter() {
			nativeTests, err := listNativeGoTests(options.output, pattern, options.test.run)
			if err != nil {
				return reportError(err)
			}
			if len(nativeTests) > 0 {
				if len(selection.Cases) > 0 {
					fmt.Println("Go tests")
				}
				for _, name := range nativeTests {
					fmt.Println("    " + name)
				}
			}
		}
		return 0
	}
	cache, err := compileSources(sources, options, true, true, selection)
	if err != nil {
		return reportError(err)
	}
	if nativeRoot != "" {
		if err := copyNativeGoTree(nativeRoot, options.output); err != nil {
			return reportError(err)
		}
	}
	if err := runGoModTidyCached(options.output, cache.Key); err != nil {
		return reportError(err)
	}
	goArgs := []string{"test"}
	if options.test.cover {
		goArgs = append(goArgs, "-cover")
	}
	if options.test.race {
		goArgs = append(goArgs, "-race")
	}
	if options.test.failFast {
		goArgs = append(goArgs, "-failfast")
	}
	if selection.hasMetadataFilter() {
		goArgs = append(goArgs, "-run", "^TestGPP_")
	} else if options.test.run != "" {
		goArgs = append(goArgs, "-run", goRunPattern(options.test.run))
	}
	goArgs = append(goArgs, pattern)
	if err := runGoCommand(options.output, goArgs...); err != nil {
		return reportError(err)
	}
	return 0
}

func compileSources(sources []string, options compileFlags, clean bool, includeTests bool, selections ...testSelectionResult) (buildCacheState, error) {
	state := buildCacheState{}
	cacheable := clean && !includeTests
	if cacheable {
		key, err := buildInputKey(sources, options, selections...)
		if err != nil {
			return state, err
		}
		if key != "" {
			state.Key = key
			manifest, hit, err := loadBuildCache(options.output, key)
			if err != nil {
				return state, err
			}
			state.Hit = hit
			if hit {
				state.Warn = manifest.Warnings
			}
		}
	}

	var warnings []unusedLocalWarning
	if !state.Hit {
		compilerIdentity := ""
		if clean {
			identity, err := currentCompilerIdentity()
			if err != nil {
				return state, err
			}
			compilerIdentity = identity
		}
		if err := compiler.CompileFilesWithOptions(sources, options.output, compiler.CompileOptions{
			ModulePath:        options.module,
			ProjectRoot:       sourceProjectRoot(sources),
			CompilerIdentity:  compilerIdentity,
			Development:       options.development,
			NoPrelude:         options.noPrelude,
			NoStdlib:          options.noStdlib,
			CleanOutput:       clean && !cacheable,
			IncrementalOutput: cacheable,
		}); err != nil {
			return state, err
		}
		if err := copyNativeGoFiles(sources, options.output); err != nil {
			return state, err
		}
		var err error
		warnings, err = suppressUnusedLocalErrorsWithRescan(options.output, true)
		if err != nil {
			return state, err
		}
		for _, warning := range warnings {
			state.Warn = append(state.Warn, warning.String())
		}
		importWarnings, err := unusedImportWarnings(sources)
		if err != nil {
			return state, err
		}
		state.Warn = append(state.Warn, importWarnings...)
	}
	if options.warnings {
		for _, warning := range state.Warn {
			reportWarningText(warning)
		}
	}
	if includeTests {
		if len(selections) != 1 {
			return state, errors.New("internal error: missing GPP test selection")
		}
		if err := emitTestWrappers(selections[0], options.output); err != nil {
			return state, err
		}
	}
	if cacheable && state.Key != "" && !state.Hit {
		if err := writeBuildCache(options.output, state.Key, state.Warn); err != nil {
			return state, err
		}
	}
	return state, nil
}

// copyNativeGoFiles keeps uncompiled Go helpers usable beside compiled inputs.
// The compiler owns the generated workspace, so native files are copied from
// each source directory unless that file was already compiled by GPP.
func copyNativeGoFiles(sources []string, output string) error {
	directories := map[string]bool{}
	compiledSources := map[string]bool{}
	currentCopies := map[string]bool{}
	previousCopies, err := loadNativeGoFilesManifest(output)
	if err != nil {
		return err
	}
	for _, source := range sources {
		directories[filepath.Dir(source)] = true
		absolute, err := filepath.Abs(source)
		if err != nil {
			return err
		}
		compiledSources[absolute] = true
	}
	for directory := range directories {
		entries, err := os.ReadDir(directory)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if entry.IsDir() || filepath.Ext(entry.Name()) != ".go" {
				continue
			}
			matches, err := nativeGoFileMatchesBuild(directory, entry.Name())
			if err != nil {
				return fmt.Errorf("inspect native Go file %s: %w", filepath.Join(directory, entry.Name()), err)
			}
			if !matches {
				continue
			}
			source := filepath.Join(directory, entry.Name())
			absolute, err := filepath.Abs(source)
			if err != nil {
				return err
			}
			if compiledSources[absolute] {
				continue
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, source, nil, parser.PackageClauseOnly)
			if err != nil {
				return fmt.Errorf("parse native Go file %s: %w", source, err)
			}
			destinationDir := output
			if file.Name.Name != "main" {
				destinationDir = filepath.Join(output, file.Name.Name)
			}
			if err := os.MkdirAll(destinationDir, 0755); err != nil {
				return err
			}
			destination := filepath.Join(destinationDir, entry.Name())
			relative, err := filepath.Rel(output, destination)
			if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) || filepath.IsAbs(relative) {
				return fmt.Errorf("native Go destination %s is outside generated output %s", destination, output)
			}
			currentCopies[filepath.ToSlash(relative)] = true
			if existing, err := os.ReadFile(destination); err == nil {
				copyMarker := []byte("//line " + filepath.ToSlash(source) + ":1")
				if !bytes.Contains(existing, copyMarker) {
					return fmt.Errorf("native Go file %s conflicts with generated output %s", source, destination)
				}
			} else if !os.IsNotExist(err) {
				return err
			}
			data, err := os.ReadFile(source)
			if err != nil {
				return err
			}
			packageOffset := fset.Position(file.Package).Offset
			lineDirective := []byte(fmt.Sprintf("//line %s:1\n", filepath.ToSlash(source)))
			mappedData := make([]byte, 0, len(data)+len(lineDirective))
			mappedData = append(mappedData, data[:packageOffset]...)
			mappedData = append(mappedData, lineDirective...)
			mappedData = append(mappedData, data[packageOffset:]...)
			if existing, err := os.ReadFile(destination); err == nil && bytes.Equal(existing, mappedData) {
				continue
			}
			if err := os.WriteFile(destination, mappedData, 0644); err != nil {
				return err
			}
		}
	}
	for oldPath := range previousCopies {
		if currentCopies[oldPath] {
			continue
		}
		stale := filepath.Join(output, filepath.FromSlash(oldPath))
		if err := os.Remove(stale); err != nil && !os.IsNotExist(err) {
			return err
		}
		removeEmptyCacheParents(filepath.Dir(stale), output)
	}
	return writeNativeGoFilesManifest(output, currentCopies)
}

func copyNativeGoTree(root, output string) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	output, err = filepath.Abs(output)
	if err != nil {
		return err
	}
	return filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != root && (entry.Name() == ".gpp" || entry.Name() == ".git" || entry.Name() == "vendor") {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		matches, err := nativeGoFileMatchesBuild(filepath.Dir(path), entry.Name())
		if err != nil {
			return fmt.Errorf("inspect native Go file %s: %w", path, err)
		}
		if !matches {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		destination := filepath.Join(output, relative)
		if filepath.Clean(path) == filepath.Clean(destination) {
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
			return err
		}
		if _, err := os.Stat(destination); err == nil {
			return fmt.Errorf("native Go file %s conflicts with generated output %s", path, destination)
		} else if !os.IsNotExist(err) {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(destination, data, 0644)
	})
}

func nativeGoFileMatchesBuild(directory, name string) (bool, error) {
	context := build.Default
	if goos := os.Getenv("GOOS"); goos != "" {
		context.GOOS = goos
	}
	if goarch := os.Getenv("GOARCH"); goarch != "" {
		context.GOARCH = goarch
	}
	return context.MatchFile(directory, name)
}

type testSelectionResult struct {
	Suites           []discoveredSuite
	Cases            []discoveredTestCase
	MetadataFiltered bool
}

type discoveredSuite struct {
	Package string
	Name    string
	Tags    []string
	Cases   []discoveredTestCase
}

type discoveredTestCase struct {
	Package  string
	Suite    string
	Method   string
	Priority string
	Tags     []string
}

func (selection testSelectionResult) hasMetadataFilter() bool {
	return selection.MetadataFiltered
}

func discoverTestSelection(sources []string, filters testSelection) (testSelectionResult, error) {
	classes := map[string]*compiler.ClassDecl{}
	packages := map[string]string{}
	for _, source := range sources {
		data, err := os.ReadFile(source)
		if err != nil {
			return testSelectionResult{}, err
		}
		file, err := compiler.ParseFile(filepath.Base(source), string(data))
		if err != nil {
			return testSelectionResult{}, err
		}
		for _, declaration := range file.Decls {
			class, ok := declaration.(*compiler.ClassDecl)
			if !ok {
				continue
			}
			key := file.Package + "." + class.Name
			classes[key] = class
			packages[key] = file.Package
		}
	}

	var suites []discoveredSuite
	for key, class := range classes {
		packageName := packages[key]
		if !isSuiteClass(class, packageName, classes, map[string]bool{}) {
			continue
		}
		cases := effectiveTestCases(class, packageName, classes, map[string]bool{})
		if len(cases) == 0 {
			continue
		}
		suite := discoveredSuite{
			Package: packageName,
			Name:    class.Name,
			Tags:    classTags(class, packageName, classes, map[string]bool{}),
			Cases:   cases,
		}
		for index := range suite.Cases {
			suite.Cases[index].Package = packageName
			suite.Cases[index].Suite = class.Name
			if suite.Cases[index].Priority == "" {
				suite.Cases[index].Priority = classPriority(class, packageName, classes, map[string]bool{})
			}
			if suite.Cases[index].Priority == "" {
				suite.Cases[index].Priority = "medium"
			}
			suite.Cases[index].Tags = appendUniqueStrings(suite.Tags, suite.Cases[index].Tags...)
		}
		suites = append(suites, suite)
	}
	sort.Slice(suites, func(left, right int) bool {
		return suites[left].Package+"."+suites[left].Name < suites[right].Package+"."+suites[right].Name
	})

	validPriorities, err := selectedPriorities(filters.priority)
	if err != nil {
		return testSelectionResult{}, err
	}
	requestedSuite := map[string]bool{}
	for _, name := range filters.suites {
		requestedSuite[name] = true
	}
	result := testSelectionResult{MetadataFiltered: len(requestedSuite) > 0 || len(filters.tags) > 0 || filters.tagsAll != "" || filters.priority != ""}
	for _, suite := range suites {
		for _, testCase := range suite.Cases {
			qualified := suite.Name + "." + testCase.Method
			qualifiedPackage := suite.Package + "." + qualified
			if len(requestedSuite) > 0 && !requestedSuite[suite.Name] && !requestedSuite[qualified] && !requestedSuite[qualifiedPackage] {
				continue
			}
			if len(filters.tags) > 0 && !anyTag(testCase.Tags, filters.tags) {
				continue
			}
			if filters.tagsAll != "" && !allTags(testCase.Tags, splitCSV(filters.tagsAll)) {
				continue
			}
			if len(validPriorities) > 0 && !validPriorities[testCase.Priority] {
				continue
			}
			if filters.run != "" && !strings.Contains(strings.ToLower(qualified), strings.ToLower(filters.run)) {
				continue
			}
			result.Cases = append(result.Cases, testCase)
		}
	}
	if len(requestedSuite) > 0 {
		for requested := range requestedSuite {
			found := false
			for _, suite := range suites {
				if requested == suite.Name || requested == suite.Package+"."+suite.Name {
					found = true
					break
				}
			}
			if !found {
				return testSelectionResult{}, fmt.Errorf("suite not found: %s", requested)
			}
		}
	}
	if (len(filters.tags) > 0 || filters.tagsAll != "" || filters.priority != "" || filters.run != "") && len(result.Cases) == 0 {
		return testSelectionResult{}, errors.New("no GPP test cases matched the requested filters")
	}
	result.Suites = suites
	return result, nil
}

func emitTestWrappers(selection testSelectionResult, output string) error {
	byPackage := map[string][]discoveredTestCase{}
	for _, testCase := range selection.Cases {
		byPackage[testCase.Package] = append(byPackage[testCase.Package], testCase)
	}
	for packageName, cases := range byPackage {
		directory := output
		for _, segment := range strings.Split(packageName, ".") {
			if segment != "main" {
				directory = filepath.Join(directory, segment)
			}
		}
		if err := os.MkdirAll(directory, 0755); err != nil {
			return err
		}
		sort.Slice(cases, func(left, right int) bool {
			if cases[left].Priority != cases[right].Priority {
				return priorityRank(cases[left].Priority) < priorityRank(cases[right].Priority)
			}
			return cases[left].Suite+"."+cases[left].Method < cases[right].Suite+"."+cases[right].Method
		})
		var source strings.Builder
		fmt.Fprintf(&source, "package %s\n\nimport \"testing\"\n\n", goPackageName(packageName))
		source.WriteString("func __gppRunSuiteCase(t *testing.T, setup, body, teardown func()) {\n")
		source.WriteString("\tdefer func() {\n")
		source.WriteString("\t\tprimary := recover()\n")
		source.WriteString("\t\tvar cleanup any\n")
		source.WriteString("\t\tfunc() { defer func() { cleanup = recover() }(); teardown() }()\n")
		source.WriteString("\t\tif primary != nil { if thrown, ok := primary.(interface{ GppThrownError() error }); ok { t.Errorf(\"GPP test failed: %v\", thrown.GppThrownError()) } else { panic(primary) } }\n")
		source.WriteString("\t\tif cleanup != nil { if thrown, ok := cleanup.(interface{ GppThrownError() error }); ok { t.Errorf(\"GPP teardown failed: %v\", thrown.GppThrownError()) } else { panic(cleanup) } }\n")
		source.WriteString("\t}()\n\tsetup()\n\tbody()\n}\n\n")
		for _, testCase := range cases {
			// The numeric prefix makes Go's test discovery preserve GPP's
			// priority phases even though the underlying runner only sees Go
			// test functions. High, medium, and low therefore sort as 0, 1, 2.
			functionName := fmt.Sprintf("TestGPP_%d_%s_%s_%s", priorityRank(testCase.Priority), testCase.Priority, testCase.Suite, testCase.Method)
			fmt.Fprintf(&source, "func %s(t *testing.T) {\n", functionName)
			fmt.Fprintf(&source, "\tsuite := &%s{}\n", testCase.Suite)
			source.WriteString("\tsuite.Attach(t)\n")
			source.WriteString("\t__gppRunSuiteCase(t, suite.GppProtected_setup, suite.")
			source.WriteString(testCase.Method)
			source.WriteString(", suite.GppProtected_teardown)\n}\n\n")
		}
		if err := os.WriteFile(filepath.Join(directory, "gpp_suites_test.go"), []byte(source.String()), 0644); err != nil {
			return err
		}
	}
	return nil
}

func priorityRank(priority string) int {
	switch priority {
	case "high":
		return 0
	case "low":
		return 2
	default:
		return 1
	}
}

func printTestList(selection testSelectionResult) {
	selected := map[string][]discoveredTestCase{}
	for _, testCase := range selection.Cases {
		key := testCase.Package + "." + testCase.Suite
		selected[key] = append(selected[key], testCase)
	}
	for _, suite := range selection.Suites {
		cases := selected[suite.Package+"."+suite.Name]
		if len(cases) == 0 {
			continue
		}
		if suite.Package == "main" {
			fmt.Println(suite.Name)
		} else {
			fmt.Printf("%s.%s\n", suite.Package, suite.Name)
		}
		for _, testCase := range cases {
			fmt.Printf("    %-20s %-7s %s\n", testCase.Method, testCase.Priority, strings.Join(testCase.Tags, ","))
		}
	}
	if len(selection.Cases) == 0 && len(selection.Suites) == 0 {
		fmt.Println("Go tests")
	}
}

func listNativeGoTests(directory, packagePattern, run string) ([]string, error) {
	goPath, err := findGo()
	if err != nil {
		return nil, err
	}
	listPattern := "."
	if run != "" {
		listPattern = goRunPattern(run)
	}
	command := exec.Command(goPath, "test", "-list", listPattern, packagePattern)
	command.Dir = directory
	output, err := command.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("go test -list failed: %w: %s", err, strings.TrimSpace(string(output)))
	}

	seen := map[string]bool{}
	var tests []string
	for _, line := range strings.Split(string(output), "\n") {
		name := strings.TrimSpace(line)
		if name == "" || strings.HasPrefix(name, "TestGPP_") {
			continue
		}
		if strings.HasPrefix(name, "Test") || strings.HasPrefix(name, "Benchmark") || strings.HasPrefix(name, "Fuzz") {
			if !seen[name] {
				seen[name] = true
				tests = append(tests, name)
			}
		}
	}
	sort.Strings(tests)
	return tests, nil
}

func isSuiteClass(class *compiler.ClassDecl, packageName string, classes map[string]*compiler.ClassDecl, visiting map[string]bool) bool {
	key := packageName + "." + class.Name
	if visiting[key] {
		return false
	}
	visiting[key] = true
	defer delete(visiting, key)
	for _, parent := range class.ParentNames() {
		if parent == "test.Suite" || strings.HasSuffix(parent, ".Suite") {
			return true
		}
		if base := classes[packageName+"."+parent]; base != nil && isSuiteClass(base, packageName, classes, visiting) {
			return true
		}
		for candidateKey, candidate := range classes {
			if strings.HasSuffix(candidateKey, "."+parent) && isSuiteClass(candidate, packagesForClass(candidateKey), classes, visiting) {
				return true
			}
		}
	}
	return false
}

func packagesForClass(key string) string {
	index := strings.LastIndex(key, ".")
	if index < 0 {
		return "main"
	}
	return key[:index]
}

func effectiveTestCases(class *compiler.ClassDecl, packageName string, classes map[string]*compiler.ClassDecl, visiting map[string]bool) []discoveredTestCase {
	key := packageName + "." + class.Name
	if visiting[key] {
		return nil
	}
	visiting[key] = true
	defer delete(visiting, key)
	methods := map[string]compiler.Method{}
	for _, parent := range class.ParentNames() {
		if base := classes[packageName+"."+parent]; base != nil {
			for _, testCase := range effectiveMethods(base, packageName, classes, visiting) {
				methods[testCase.Method] = testCaseMethod(testCase)
			}
		}
	}
	for _, method := range class.Methods {
		methods[method.Name] = method
	}
	var result []discoveredTestCase
	for _, method := range methods {
		if method.IsStatic || len(method.ParameterAST) > 0 || method.ResultAST != nil || !isPublicTestName(method.Name) || reservedTestMethod(method.Name) {
			continue
		}
		result = append(result, discoveredTestCase{Method: method.Name, Priority: annotationPriority(method.Annotations), Tags: annotationTags(method.Annotations)})
	}
	sort.Slice(result, func(left, right int) bool { return result[left].Method < result[right].Method })
	return result
}

func effectiveMethods(class *compiler.ClassDecl, packageName string, classes map[string]*compiler.ClassDecl, visiting map[string]bool) []discoveredTestCase {
	return effectiveTestCases(class, packageName, classes, visiting)
}

func testCaseMethod(testCase discoveredTestCase) compiler.Method {
	return compiler.Method{Name: testCase.Method, Annotations: nil}
}

func classTags(class *compiler.ClassDecl, packageName string, classes map[string]*compiler.ClassDecl, visiting map[string]bool) []string {
	key := packageName + "." + class.Name
	if visiting[key] {
		return nil
	}
	visiting[key] = true
	defer delete(visiting, key)
	result := annotationTags(class.Annotations)
	for _, parent := range class.ParentNames() {
		if base := classes[packageName+"."+parent]; base != nil {
			result = appendUniqueStrings(result, classTags(base, packageName, classes, visiting)...)
		}
	}
	return result
}

func classPriority(class *compiler.ClassDecl, packageName string, classes map[string]*compiler.ClassDecl, visiting map[string]bool) string {
	if priority := annotationPriority(class.Annotations); priority != "" {
		return priority
	}
	for _, parent := range class.ParentNames() {
		if base := classes[packageName+"."+parent]; base != nil {
			if priority := classPriority(base, packageName, classes, visiting); priority != "" {
				return priority
			}
		}
	}
	return ""
}

func annotationTags(annotations []compiler.AnnotationUse) []string {
	var result []string
	for _, annotation := range annotations {
		if annotation.Name != "Tag" && !strings.HasSuffix(annotation.Name, ".Tag") {
			continue
		}
		args := annotation.ArgumentTexts()
		if len(args) == 0 {
			continue
		}
		value := strings.TrimSpace(args[0])
		if unquoted, err := strconv.Unquote(value); err == nil {
			value = unquoted
		}
		if value != "" {
			result = appendUniqueStrings(result, strings.ToLower(value))
		}
	}
	return result
}

func annotationPriority(annotations []compiler.AnnotationUse) string {
	for _, annotation := range annotations {
		if annotation.Name != "Priority" && !strings.HasSuffix(annotation.Name, ".Priority") {
			continue
		}
		args := annotation.ArgumentTexts()
		if len(args) == 0 {
			continue
		}
		value := strings.TrimSpace(args[0])
		if index := strings.LastIndex(value, "."); index >= 0 {
			value = value[index+1:]
		}
		return strings.ToLower(value)
	}
	return ""
}

func isPublicTestName(name string) bool {
	return name != "" && name[0] >= 'A' && name[0] <= 'Z'
}

func reservedTestMethod(name string) bool {
	switch name {
	case "Setup", "Teardown", "Attach", "Equal", "NotEqual", "True", "False", "Nil", "NotNil", "Same", "NotSame", "Includes", "NotIncludes", "Empty", "NotEmpty", "Match", "NotMatch", "InDelta", "Fail", "Skip", "Throws", "Log", "Logf", "TempDir", "Parallel", "Helper", "Cleanup", "Name":
		return true
	default:
		return false
	}
}

func selectedPriorities(value string) (map[string]bool, error) {
	selected := map[string]bool{}
	for _, priority := range splitCSV(value) {
		priority = strings.ToLower(priority)
		if priority != "high" && priority != "medium" && priority != "low" {
			return nil, fmt.Errorf("unknown test priority %q", priority)
		}
		selected[priority] = true
	}
	return selected, nil
}

func splitCSV(value string) []string {
	var result []string
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, item)
		}
	}
	return result
}

func anyTag(actual []string, requested []string) bool {
	for _, want := range requested {
		for _, have := range actual {
			if strings.EqualFold(want, have) {
				return true
			}
		}
	}
	return false
}

func allTags(actual []string, requested []string) bool {
	return len(requested) > 0 && func() bool {
		for _, want := range requested {
			found := false
			for _, have := range actual {
				if strings.EqualFold(want, have) {
					found = true
				}
			}
			if !found {
				return false
			}
		}
		return true
	}()
}

func goRunPattern(pattern string) string {
	return strings.ReplaceAll(pattern, ".", "[_\\.]")
}

func moduleRoot() string {
	working, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		if _, err := os.Stat(filepath.Join(working, "go.mod")); err == nil {
			return working
		}
		parent := filepath.Dir(working)
		if parent == working {
			return ""
		}
		working = parent
	}
}

func modulePathFromGoMod() string {
	root := moduleRoot()
	if root == "" {
		return ""
	}
	contents, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(contents), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != "module" {
			continue
		}
		return strings.Trim(fields[1], "\"`")
	}
	return ""
}

func hasModuleFlag(args []string) bool {
	for _, arg := range args {
		if arg == "-module" || arg == "--module" || strings.HasPrefix(arg, "-module=") || strings.HasPrefix(arg, "--module=") {
			return true
		}
	}
	return false
}

func gppCacheDirectory() (string, error) {
	if configured := strings.TrimSpace(os.Getenv("GPP_CACHE")); configured != "" {
		return filepath.Abs(configured)
	}
	userCache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(userCache, "gpp"), nil
}

func currentProjectRoot() string {
	if root := moduleRoot(); root != "" {
		return root
	}
	working, err := os.Getwd()
	if err != nil {
		return "."
	}
	return working
}

func setDefaultOutput(options *compileFlags, sources []string) error {
	if options.output != "" {
		return nil
	}
	root := sourceProjectRoot(sources)
	output, err := defaultOutputForRoot(root)
	if err != nil {
		return err
	}
	options.output = output
	return nil
}

func defaultOutputForRoot(root string) (string, error) {
	if root == "" {
		root = currentProjectRoot()
	}
	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	cache, err := gppCacheDirectory()
	if err != nil {
		return "", fmt.Errorf("resolve GPP cache directory: %w", err)
	}
	digest := sha256.Sum256([]byte(filepath.Clean(absoluteRoot)))
	return filepath.Join(cache, "workspaces", hex.EncodeToString(digest[:12])), nil
}

func sourceProjectRoot(sources []string) string {
	if len(sources) == 0 {
		return currentProjectRoot()
	}
	var module string
	allShareModule := true
	for _, source := range sources {
		root := nearestModuleRoot(filepath.Dir(source))
		if root == "" {
			allShareModule = false
			break
		}
		if module == "" {
			module = root
		} else if module != root {
			allShareModule = false
			break
		}
	}
	if allShareModule && module != "" {
		return module
	}
	if working, err := os.Getwd(); err == nil {
		allWithinWorking := true
		for _, source := range sources {
			if !isWithin(working, source) {
				allWithinWorking = false
				break
			}
		}
		if allWithinWorking {
			return working
		}
	}
	root := filepath.Dir(sources[0])
	for _, source := range sources[1:] {
		directory := filepath.Dir(source)
		for root != directory && !isWithin(root, directory) {
			parent := filepath.Dir(root)
			if parent == root {
				return currentProjectRoot()
			}
			root = parent
		}
		for !isWithin(root, directory) {
			root = filepath.Dir(root)
		}
	}
	return root
}

func nearestModuleRoot(directory string) string {
	for {
		if _, err := os.Stat(filepath.Join(directory, "go.mod")); err == nil {
			return directory
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return ""
		}
		directory = parent
	}
}

func isWithin(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func goPackageName(packageName string) string {
	parts := strings.Split(packageName, ".")
	return parts[len(parts)-1]
}

func appendUniqueStrings(values []string, additions ...string) []string {
	for _, addition := range additions {
		found := false
		for _, value := range values {
			if value == addition {
				found = true
				break
			}
		}
		if !found {
			values = append(values, addition)
		}
	}
	return values
}

func discoverSources(args []string) ([]string, error) {
	var sources []string
	seen := map[string]bool{}
	for _, arg := range args {
		info, err := os.Stat(arg)
		if err != nil {
			return nil, fmt.Errorf("source path %q: %w", arg, err)
		}
		if !info.IsDir() {
			if !isGPPSource(arg) {
				return nil, fmt.Errorf("source file %q is not a .gpp or .gpp.tpl file", arg)
			}
			absolute, err := filepath.Abs(arg)
			if err != nil {
				return nil, err
			}
			if !seen[absolute] {
				sources = append(sources, absolute)
				seen[absolute] = true
			}
			continue
		}
		err = filepath.WalkDir(arg, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				if path != arg && (entry.Name() == ".gpp" || entry.Name() == ".git" || entry.Name() == "vendor") {
					return filepath.SkipDir
				}
				return nil
			}
			if !isGPPSource(path) {
				return nil
			}
			absolute, err := filepath.Abs(path)
			if err != nil {
				return err
			}
			if !seen[absolute] {
				sources = append(sources, absolute)
				seen[absolute] = true
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(sources)
	if len(sources) == 0 {
		return nil, fmt.Errorf("no .gpp or .gpp.tpl source files found")
	}
	return sources, nil
}

// discoverRunSources accepts GPP inputs and Go files. In mixed directories,
// native Go files must also be compiler inputs so GPP can resolve their full
// signatures, including trailing errors that become GPP exceptions.
func discoverRunSources(args []string) ([]string, error) {
	var gppSources, goSources []string
	seenGPP := map[string]bool{}
	seenGo := map[string]bool{}
	add := func(path string, target *[]string, seen map[string]bool) error {
		absolute, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		if !seen[absolute] {
			*target = append(*target, absolute)
			seen[absolute] = true
		}
		return nil
	}
	for _, arg := range args {
		info, err := os.Stat(arg)
		if err != nil {
			return nil, fmt.Errorf("source path %q: %w", arg, err)
		}
		if !info.IsDir() {
			switch {
			case isGPPSource(arg):
				if err := add(arg, &gppSources, seenGPP); err != nil {
					return nil, err
				}
			case filepath.Ext(arg) == ".go":
				if err := add(arg, &goSources, seenGo); err != nil {
					return nil, err
				}
			default:
				return nil, fmt.Errorf("source file %q is not a .gpp, .gpp.tpl, or .go file", arg)
			}
			continue
		}
		err = filepath.WalkDir(arg, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				if path != arg && (entry.Name() == ".gpp" || entry.Name() == ".git" || entry.Name() == "vendor") {
					return filepath.SkipDir
				}
				return nil
			}
			if isGPPSource(path) {
				return add(path, &gppSources, seenGPP)
			}
			if filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			matches, err := nativeGoFileMatchesBuild(filepath.Dir(path), filepath.Base(path))
			if err != nil || !matches {
				return err
			}
			return add(path, &goSources, seenGo)
		})
		if err != nil {
			return nil, err
		}
	}
	sources := gppSources
	if len(gppSources) == 0 {
		sources = goSources
	} else {
		sources = append(sources, goSources...)
	}
	uniqueSources := make([]string, 0, len(sources))
	seenSources := map[string]bool{}
	for _, source := range sources {
		if !seenSources[source] {
			uniqueSources = append(uniqueSources, source)
			seenSources[source] = true
		}
	}
	sources = uniqueSources
	sort.Strings(sources)
	if len(sources) == 0 {
		return nil, fmt.Errorf("no .gpp, .gpp.tpl, or .go source files found")
	}
	return sources, nil
}

func modulePathForMixedSources(sources []string) string {
	hasGPP, hasGo := false, false
	moduleRoot := ""
	for _, source := range sources {
		switch {
		case isGPPSource(source):
			hasGPP = true
		case filepath.Ext(source) == ".go":
			hasGo = true
		default:
			continue
		}
		root := nearestModuleRoot(filepath.Dir(source))
		if root == "" {
			return ""
		}
		if moduleRoot == "" {
			moduleRoot = root
		} else if moduleRoot != root {
			return ""
		}
	}
	if !hasGPP || !hasGo {
		return ""
	}
	return modulePathAt(moduleRoot)
}

func isSourcePath(path string) bool {
	if isGPPSource(path) {
		return true
	}
	_, err := os.Stat(path)
	return err == nil
}

func isGPPSource(path string) bool {
	return strings.HasSuffix(path, ".gpp") || strings.HasSuffix(path, ".gpp.tpl")
}

func runGoCommand(directory string, args ...string) error {
	goPath, err := findGo()
	if err != nil {
		return err
	}
	command := exec.Command(goPath, args...)
	command.Dir = directory
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		if stdout.Len() > 0 {
			_, _ = os.Stdout.Write(stdout.Bytes())
		}
		if output := cleanBackendOutput(stderr.String(), directory); output != "" {
			return newBackendDiagnosticErrorInDirectory(output, directory)
		}
		return fmt.Errorf("Go backend failed: %w", err)
	}
	if stdout.Len() > 0 {
		_, _ = os.Stdout.Write(stdout.Bytes())
	}
	if stderr.Len() > 0 {
		_, _ = os.Stderr.Write(stderr.Bytes())
	}
	return nil
}

// runGoProgram builds the generated package with captured compiler output,
// then streams the running program directly to the terminal. Capturing `go
// run` as one command hides output from long-running processes (including HTTP
// server startup logs) until they exit.
func runGoProgram(directory string, arguments []string) error {
	return runGoProgramIn(directory, directory, arguments)
}

func runGoProgramIn(directory string, workingDirectory string, arguments []string) error {
	goPath, err := findGo()
	if err != nil {
		return err
	}
	binary, err := os.CreateTemp("", buildBinaryName("gpp-run-*", runtime.GOOS))
	if err != nil {
		return err
	}
	binaryPath := binary.Name()
	if err := binary.Close(); err != nil {
		_ = os.Remove(binaryPath)
		return err
	}
	defer os.Remove(binaryPath)

	var stdout, stderr bytes.Buffer
	build := exec.Command(goPath, "build", "-o", binaryPath, ".")
	build.Dir = directory
	build.Stdout = &stdout
	build.Stderr = &stderr
	if err := build.Run(); err != nil {
		if stdout.Len() > 0 {
			_, _ = os.Stdout.Write(stdout.Bytes())
		}
		if output := cleanBackendOutput(stderr.String(), directory); output != "" {
			return newBackendDiagnosticErrorInDirectory(output, directory)
		}
		return fmt.Errorf("Go backend failed: %w", err)
	}

	program := exec.Command(binaryPath, arguments...)
	program.Dir = workingDirectory
	program.Stdout = os.Stdout
	program.Stderr = os.Stderr
	if err := program.Run(); err != nil {
		var exitError *exec.ExitError
		if errors.As(err, &exitError) {
			return fmt.Errorf("program exited with status %d", exitError.ExitCode())
		}
		return err
	}
	return nil
}

type backendDiagnosticError struct {
	lines []backendOutputLine
}

type backendOutputLine struct {
	text       string
	diagnostic error
}

func (err backendDiagnosticError) Error() string {
	lines := make([]string, len(err.lines))
	for index, line := range err.lines {
		if line.diagnostic != nil {
			lines[index] = compiler.FormatError(line.diagnostic)
		} else {
			lines[index] = line.text
		}
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

func (err backendDiagnosticError) Unwrap() []error {
	diagnostics := make([]error, 0, len(err.lines))
	for _, line := range err.lines {
		if line.diagnostic != nil {
			diagnostics = append(diagnostics, line.diagnostic)
		}
	}
	return diagnostics
}

var backendPositionedDiagnostic = regexp.MustCompile(`^(.+):([0-9]+):([0-9]+): (.*)$`)
var backendLineDiagnostic = regexp.MustCompile(`^(.+):([0-9]+): (.*)$`)
var backendGeneratedExtensionName = regexp.MustCompile(`\bGpp(?:Prelude)?Ext_[A-Za-z0-9_]+_[0-9a-f]{8}\b`)
var backendAmbiguousInterfaceArgument = regexp.MustCompile(`^cannot use (.+?) \(variable of type .+?\) as (.+?) value in argument to [^:]+: .* does not implement .* \(ambiguous selector (?:[^.)]*\.)?([A-Za-z_][A-Za-z0-9_]*)\)$`)
var backendGeneratedRecordMismatch = regexp.MustCompile(`^cannot use __gpp_record_[0-9a-f]+(?:\{…\})? \(value of struct type (__gpp_record_[0-9a-f]+)\) as (__gpp_record_[0-9a-f]+) value in argument to (.+)$`)

func sourceFacingBackendMessage(message string, recordShapes map[string]string) string {
	message = backendAmbiguousInterfaceArgument.ReplaceAllString(message, "cannot use $1 as $2: ambiguous selector $3")
	if match := backendGeneratedRecordMismatch.FindStringSubmatch(message); match != nil {
		actual, expected := recordShapes[match[1]], recordShapes[match[2]]
		if actual == "" {
			actual = match[1]
		}
		if expected == "" {
			expected = match[2]
		}
		message = fmt.Sprintf("cannot use %s as %s in argument to %s", actual, expected, match[3])
	}
	return backendGeneratedExtensionName.ReplaceAllStringFunc(message, func(generated string) string {
		name := strings.TrimPrefix(generated, "GppPreludeExt_")
		name = strings.TrimPrefix(name, "GppExt_")
		if hashSeparator := strings.LastIndexByte(name, '_'); hashSeparator >= 0 {
			name = name[:hashSeparator]
		}
		if methodSeparator := strings.LastIndexByte(name, '_'); methodSeparator >= 0 {
			name = name[methodSeparator+1:]
		}
		return name
	})
}

func newBackendDiagnosticError(output string) backendDiagnosticError {
	return parseBackendDiagnosticError(output, nil)
}

func newBackendDiagnosticErrorInDirectory(output, directory string) backendDiagnosticError {
	return parseBackendDiagnosticError(output, generatedRecordShapes(directory))
}

func parseBackendDiagnosticError(output string, recordShapes map[string]string) backendDiagnosticError {
	result := backendDiagnosticError{}
	seenDiagnostics := map[struct {
		file    string
		line    int
		column  int
		message string
	}]bool{}
	for _, line := range strings.Split(output, "\n") {
		if match := backendPositionedDiagnostic.FindStringSubmatch(line); match != nil {
			lineNumber, _ := strconv.Atoi(match[2])
			column, _ := strconv.Atoi(match[3])
			message := sourceFacingBackendMessage(match[4], recordShapes)
			key := struct {
				file    string
				line    int
				column  int
				message string
			}{match[1], lineNumber, column, message}
			if seenDiagnostics[key] {
				continue
			}
			seenDiagnostics[key] = true
			result.lines = append(result.lines, backendOutputLine{diagnostic: compiler.NewDiagnosticError(
				match[1],
				compiler.Span{Line: lineNumber, Column: column},
				errors.New(message),
			)})
			continue
		}
		if match := backendLineDiagnostic.FindStringSubmatch(line); match != nil {
			lineNumber, _ := strconv.Atoi(match[2])
			message := sourceFacingBackendMessage(match[3], recordShapes)
			key := struct {
				file    string
				line    int
				column  int
				message string
			}{match[1], lineNumber, 0, message}
			if seenDiagnostics[key] {
				continue
			}
			seenDiagnostics[key] = true
			result.lines = append(result.lines, backendOutputLine{diagnostic: compiler.DiagnosticError{
				File:  match[1],
				Span:  compiler.Span{Line: lineNumber},
				Cause: errors.New(message),
			}})
			continue
		}
		result.lines = append(result.lines, backendOutputLine{text: sourceFacingBackendMessage(line, recordShapes)})
	}
	return result
}

func generatedRecordShapes(directory string) map[string]string {
	shapes := map[string]string{}
	_ = filepath.WalkDir(directory, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || filepath.Ext(path) != ".go" {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, source, 0)
		if err != nil {
			return nil
		}
		for _, declaration := range file.Decls {
			group, ok := declaration.(*ast.GenDecl)
			if !ok || group.Tok != token.TYPE {
				continue
			}
			for _, specification := range group.Specs {
				typeSpec, ok := specification.(*ast.TypeSpec)
				if !ok || !strings.HasPrefix(typeSpec.Name.Name, "__gpp_record_") {
					continue
				}
				structure, ok := typeSpec.Type.(*ast.StructType)
				if !ok {
					continue
				}
				fields := make([]string, 0, len(structure.Fields.List))
				for _, field := range structure.Fields.List {
					if len(field.Names) == 0 {
						continue
					}
					var fieldType bytes.Buffer
					if format.Node(&fieldType, token.NewFileSet(), field.Type) != nil {
						continue
					}
					for _, name := range field.Names {
						fields = append(fields, name.Name+": "+fieldType.String())
					}
				}
				shapes[typeSpec.Name.Name] = "struct(" + strings.Join(fields, ", ") + ")"
			}
		}
		return nil
	})
	return shapes
}

func cleanBackendOutput(output, directory string) string {
	lines := strings.Split(output, "\n")
	filtered := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "# generated") {
			continue
		}
		line = normalizeBackendLocation(line, directory)
		filtered = append(filtered, line)
	}
	output = strings.TrimRight(strings.Join(filtered, "\n"), "\n")
	return output
}

func normalizeBackendLocation(line, directory string) string {
	colon := strings.IndexByte(line, ':')
	if colon <= 0 || colon+1 >= len(line) || line[colon+1] < '0' || line[colon+1] > '9' {
		return line
	}
	location := line[:colon]
	working, err := os.Getwd()
	if err != nil {
		return line
	}
	base, err := filepath.Abs(directory)
	if err != nil {
		return line
	}
	absolute := location
	if !filepath.IsAbs(absolute) {
		absolute = filepath.Join(base, filepath.FromSlash(absolute))
	}
	relative, err := filepath.Rel(working, absolute)
	if err != nil {
		return line
	}
	return filepath.ToSlash(relative) + line[colon:]
}

func findGo() (string, error) {
	goPath, err := exec.LookPath("go")
	if err != nil {
		return "", errors.New("Go compiler not found; install Go and ensure `go` is available on PATH")
	}
	return goPath, nil
}

func goVersion() (string, error) {
	goPath, err := findGo()
	if err != nil {
		return "", err
	}
	output, err := exec.Command(goPath, "version").Output()
	if err != nil {
		return "", fmt.Errorf("could not determine Go version: %w", err)
	}
	fields := strings.Fields(string(output))
	if len(fields) < 3 {
		return "", fmt.Errorf("unexpected Go version output %q", strings.TrimSpace(string(output)))
	}
	return fields[2], nil
}

func supportedGo(version string) bool {
	version = strings.TrimPrefix(version, "go")
	parts := strings.Split(version, ".")
	if len(parts) < 2 {
		return false
	}
	major, majorErr := strconv.Atoi(parts[0])
	minor, minorErr := strconv.Atoi(parts[1])
	if majorErr != nil || minorErr != nil {
		return false
	}
	return major > 1 || (major == 1 && minor >= minimumGoMinor)
}

func requireSupportedGo() error {
	version, err := goVersion()
	if err != nil {
		return err
	}
	if !supportedGo(version) {
		return fmt.Errorf("Go %s is unsupported; Go 1.%d or newer is required", version, minimumGoMinor)
	}
	return nil
}

func defaultBinaryName(sources []string) string {
	if len(sources) == 1 {
		name := filepath.Base(sources[0])
		if strings.HasSuffix(name, ".gpp.tpl") {
			name = strings.TrimSuffix(name, ".gpp.tpl")
		} else {
			name = strings.TrimSuffix(name, filepath.Ext(name))
		}
		if name != "" && name != "." {
			return name
		}
	}
	return filepath.Base(mustGetwd())
}

func defaultBuildBinaryName(sources []string, targetOS string) string {
	name := defaultBinaryName(sources)
	return buildBinaryName(name, targetOS)
}

func defaultBuildBinaryNameForInputs(inputs, sources []string, targetOS string) string {
	if len(inputs) == 1 {
		if info, err := os.Stat(inputs[0]); err == nil && info.IsDir() {
			if absolute, err := filepath.Abs(inputs[0]); err == nil {
				return buildBinaryName(filepath.Base(absolute), targetOS)
			}
		}
	}
	return defaultBuildBinaryName(sources, targetOS)
}

func buildBinaryName(name, targetOS string) string {
	if name == "." || name == string(filepath.Separator) || name == "" {
		name = "gpp-app"
	}
	if strings.EqualFold(targetOS, "windows") && !strings.HasSuffix(strings.ToLower(name), ".exe") {
		name += ".exe"
	}
	return name
}

func buildTargetOS() string {
	if target := strings.TrimSpace(os.Getenv("GOOS")); target != "" {
		return target
	}
	return runtime.GOOS
}

func runInit(args []string) int {
	modulePath := ""
	target := "."
	targetSet := false
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "-h" || arg == "--help":
			return commandHelp("init")
		case arg == "-module" || arg == "--module":
			if index+1 >= len(args) {
				return reportError(errors.New("-module requires a module path"))
			}
			index++
			modulePath = args[index]
		case strings.HasPrefix(arg, "-module=") || strings.HasPrefix(arg, "--module="):
			modulePath = strings.SplitN(arg, "=", 2)[1]
		case strings.HasPrefix(arg, "-"):
			return reportError(fmt.Errorf("unknown init option %q", arg))
		default:
			if targetSet {
				return reportError(errors.New("init accepts at most one directory"))
			}
			target = arg
			targetSet = true
		}
	}
	if err := os.MkdirAll(target, 0755); err != nil {
		return reportError(err)
	}
	absoluteTarget, err := filepath.Abs(target)
	if err != nil {
		return reportError(err)
	}
	mainPath := filepath.Join(absoluteTarget, "main.gpp")
	if _, err := os.Stat(mainPath); err == nil {
		return reportError(fmt.Errorf("refusing to overwrite existing %s", mainPath))
	} else if !os.IsNotExist(err) {
		return reportError(err)
	}
	goModPath := filepath.Join(absoluteTarget, "go.mod")
	if _, err := os.Stat(goModPath); err == nil {
		return reportError(fmt.Errorf("refusing to overwrite existing %s", goModPath))
	} else if !os.IsNotExist(err) {
		return reportError(err)
	}
	if err := requireSupportedGo(); err != nil {
		return reportError(err)
	}
	if _, err := exec.LookPath("git"); err != nil {
		return reportError(fmt.Errorf("gpp init requires Git to initialize the project: %w", err))
	}
	if modulePath == "" {
		modulePath = defaultProjectModulePath(absoluteTarget)
	}
	if err := runGoCommand(absoluteTarget, "mod", "init", modulePath); err != nil {
		return reportError(err)
	}
	const starter = "import \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello from GPP\")\n}\n"
	if err := os.WriteFile(mainPath, []byte(starter), 0644); err != nil {
		return reportError(err)
	}
	if err := ensureProjectGitignore(absoluteTarget); err != nil {
		return reportError(err)
	}
	gitRoot := findGitRoot(absoluteTarget)
	if gitRoot == "" {
		if err := runGitCommand(absoluteTarget, "init"); err != nil {
			return reportError(err)
		}
		files := []string{"main.gpp", "go.mod", ".gitignore"}
		if _, err := os.Stat(filepath.Join(absoluteTarget, "go.sum")); err == nil {
			files = append(files, "go.sum")
		}
		if err := runGitCommand(absoluteTarget, append([]string{"add", "--"}, files...)...); err != nil {
			return reportError(err)
		}
		if err := runGitCommand(absoluteTarget, "commit", "-m", "init"); err != nil {
			return reportError(fmt.Errorf("project created and staged, but the initial Git commit failed: %w", err))
		}
	} else {
		fmt.Printf("using existing Git repository at %s; leaving its history unchanged\n", gitRoot)
	}
	fmt.Printf("created %s\n", mainPath)
	return 0
}

func defaultProjectModulePath(directory string) string {
	name := strings.ToLower(filepath.Base(filepath.Clean(directory)))
	name = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-' {
			return r
		}
		return '-'
	}, name)
	name = strings.Trim(name, ".-_")
	if name == "" {
		name = "app"
	}
	return "example.com/" + name
}

func ensureProjectGitignore(directory string) error {
	path := filepath.Join(directory, ".gitignore")
	contents, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	present := map[string]bool{}
	for _, line := range strings.Split(string(contents), "\n") {
		present[strings.TrimSpace(line)] = true
	}
	var missing []string
	for _, entry := range []string{".gpp/", "/main", "/main.exe"} {
		if !present[entry] && !(entry == ".gpp/" && present[".gpp"]) {
			missing = append(missing, entry)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	if len(contents) > 0 && contents[len(contents)-1] != '\n' {
		contents = append(contents, '\n')
	}
	contents = append(contents, []byte(strings.Join(missing, "\n")+"\n")...)
	return os.WriteFile(path, contents, 0644)
}

func findGitRoot(directory string) string {
	for current := filepath.Clean(directory); ; current = filepath.Dir(current) {
		if _, err := os.Stat(filepath.Join(current, ".git")); err == nil {
			return current
		}
		parent := filepath.Dir(current)
		if parent == current {
			return ""
		}
	}
}

func runGitCommand(directory string, args ...string) error {
	commandArgs := append([]string{"-C", directory}, args...)
	command := exec.Command("git", commandArgs...)
	output, err := command.CombinedOutput()
	if err != nil {
		message := strings.TrimSpace(string(output))
		if message != "" {
			return fmt.Errorf("git %s failed: %w: %s", strings.Join(args, " "), err, message)
		}
		return fmt.Errorf("git %s failed: %w", strings.Join(args, " "), err)
	}
	if len(output) > 0 {
		_, _ = os.Stdout.Write(output)
	}
	return nil
}

func runClean(args []string) int {
	flags := flag.NewFlagSet("gpp clean", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	output := ""
	flags.StringVar(&output, "output", output, "directory for generated Go code")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return commandHelp("clean")
		}
		return reportError(err)
	}
	if flags.NArg() != 0 {
		return reportError(errors.New("clean does not accept source paths"))
	}
	if output == "" {
		var err error
		output, err = defaultOutputForRoot(currentProjectRoot())
		if err != nil {
			return reportError(err)
		}
	}
	clean, err := filepath.Abs(output)
	if err != nil {
		return reportError(err)
	}
	working, err := filepath.Abs(".")
	if err != nil {
		return reportError(err)
	}
	if clean == working || clean == string(filepath.Separator) {
		return reportError(fmt.Errorf("refusing to clean unsafe directory %q", output))
	}
	if output != ".gpp" {
		marker := filepath.Join(clean, ".gpp-generated")
		if _, err := os.Stat(marker); err != nil {
			if os.IsNotExist(err) {
				if _, directoryErr := os.Stat(clean); os.IsNotExist(directoryErr) {
					fmt.Printf("cleaned %s\n", output)
					return 0
				}
				return reportError(fmt.Errorf("refusing to clean %q: it is not marked as GPP compiler output", output))
			}
			return reportError(err)
		}
	}
	if err := os.RemoveAll(clean); err != nil {
		return reportError(err)
	}
	fmt.Printf("cleaned %s\n", output)
	return 0
}

func runFmt(args []string) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		return commandHelp("fmt")
	}
	check := false
	stdout := false
	paths := []string{}
	for _, arg := range args {
		switch arg {
		case "--check":
			check = true
		case "--stdout":
			stdout = true
		case "-h", "--help":
			return commandHelp("fmt")
		default:
			if strings.HasPrefix(arg, "-") {
				return reportError(fmt.Errorf("unknown fmt option %q", arg))
			}
			paths = append(paths, arg)
		}
	}
	if check && stdout {
		return reportError(fmt.Errorf("--check and --stdout cannot be used together"))
	}
	if len(paths) == 0 {
		paths = []string{"."}
	}
	sources, err := discoverSources(paths)
	if err != nil {
		return reportError(err)
	}
	if stdout && len(sources) != 1 {
		return reportError(fmt.Errorf("--stdout requires exactly one GPP source file"))
	}
	needsFormatting := []string{}
	for _, source := range sources {
		data, err := os.ReadFile(source)
		if err != nil {
			return reportError(err)
		}
		formatted, err := compiler.FormatSourceFile(source, data)
		if err != nil {
			return reportError(err)
		}
		if stdout {
			_, _ = os.Stdout.Write(formatted)
			continue
		}
		if bytes.Equal(data, formatted) {
			continue
		}
		if check {
			needsFormatting = append(needsFormatting, source)
			continue
		}
		if err := atomicWriteFile(source, formatted); err != nil {
			return reportError(err)
		}
	}
	if len(needsFormatting) > 0 {
		fmt.Println("Needs formatting:")
		for _, source := range needsFormatting {
			fmt.Printf("    %s\n", source)
		}
		return 1
	}
	return 0
}

func atomicWriteFile(path string, contents []byte) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".gpp-fmt-*")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(info.Mode().Perm()); err != nil {
		_ = temporary.Close()
		return err
	}
	if _, err := temporary.Write(contents); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(temporaryPath, path)
}

func wantsHelp(args []string) bool {
	return len(args) == 1 && (args[0] == "-h" || args[0] == "--help")
}

func runEnv(args []string) int {
	if len(args) > 0 {
		if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
			return commandHelp("env")
		}
		return reportError(errors.New("env does not accept arguments"))
	}
	goPath, goErr := findGo()
	version, versionErr := goVersion()
	cache, cacheErr := gppCacheDirectory()
	if cacheErr != nil {
		cache = "<unavailable>"
	}
	if goErr != nil {
		goPath = "<not found>"
	}
	if versionErr != nil {
		version = "<unknown>"
	}
	fmt.Printf("GPP_VERSION=%q\nGPP_CACHE=%q\nGO=%q\nGO_VERSION=%q\nGOOS=%q\nGOARCH=%q\n",
		gppVersion(), cache, goPath, version, runtime.GOOS, runtime.GOARCH)
	if goPath != "<not found>" {
		if output, err := exec.Command(goPath, "env", "GOPATH", "GOROOT").Output(); err == nil {
			values := strings.Fields(string(output))
			if len(values) == 2 {
				fmt.Printf("GOPATH=%q\nGOROOT=%q\n", values[0], values[1])
			}
		}
	}
	return 0
}

func runDoctor(args []string) int {
	if len(args) > 0 {
		if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
			return commandHelp("doctor")
		}
		return reportError(errors.New("doctor does not accept arguments"))
	}
	fmt.Printf("GPP %s\n", gppVersion())
	failed := false
	goPath, err := findGo()
	if err != nil {
		reportErrorText(fmt.Sprintf("✗ %s", err), 1)
		return 1
	}
	fmt.Printf("✓ Go found: %s\n", goPath)
	version, err := goVersion()
	if err != nil || !supportedGo(version) {
		if err != nil {
			reportErrorText(fmt.Sprintf("✗ %s", err), 1)
		} else {
			reportErrorText(fmt.Sprintf("✗ Go %s is unsupported; Go 1.%d or newer is required", version, minimumGoMinor), 1)
		}
		failed = true
	} else {
		fmt.Printf("✓ Go version supported: %s\n", version)
	}
	cache, err := gppCacheDirectory()
	if err != nil {
		reportErrorText(fmt.Sprintf("✗ cache directory unavailable: %v", err), 1)
		failed = true
	} else {
		if err := os.MkdirAll(cache, 0755); err != nil {
			reportErrorText(fmt.Sprintf("✗ cache not writable: %v", err), 1)
			failed = true
		} else {
			fmt.Printf("✓ cache writable: %s\n", cache)
		}
	}
	if !compiler.EmbeddedStdlibAvailable() {
		reportErrorText("✗ embedded standard library unavailable", 1)
		failed = true
	} else {
		fmt.Println("✓ embedded standard library available")
	}
	temporary, err := os.MkdirTemp("", "gpp-doctor-")
	if err != nil {
		reportErrorText(fmt.Sprintf("✗ temporary build directory unavailable: %v", err), 1)
		failed = true
	} else {
		defer os.RemoveAll(temporary)
		source := filepath.Join(temporary, "main.gpp")
		if err := os.WriteFile(source, []byte("func main() {}\n"), 0644); err != nil {
			reportErrorText(fmt.Sprintf("✗ test source could not be created: %v", err), 1)
			failed = true
		} else if err := compiler.CompileFilesWithOptions([]string{source}, filepath.Join(temporary, ".gpp"), compiler.CompileOptions{ModulePath: "generated", NoStdlib: true, CleanOutput: true}); err != nil {
			reportErrorText(fmt.Sprintf("✗ test compilation failed: %v", err), 1)
			failed = true
		} else {
			fmt.Println("✓ test compilation succeeded")
		}
	}
	if failed {
		return 1
	}
	return 0
}

func runVersion(args []string) int {
	if len(args) > 0 {
		if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
			return commandHelp("version")
		}
		return reportError(errors.New("version does not accept arguments"))
	}
	version, err := goVersion()
	if err != nil {
		fmt.Printf("gpp %s\n", gppVersion())
		return 0
	}
	fmt.Printf("gpp %s\ngo %s\n%s/%s\n", gppVersion(), version, runtime.GOOS, runtime.GOARCH)
	return 0
}

func reportError(err error) int {
	return reportErrorWithCode(err, 1)
}

func reportErrorWithCode(err error, exitCode int) int {
	return reportErrorText(compiler.FormatError(err), exitCode)
}

func reportErrorText(message string, exitCode int) int {
	reportOutputText(message)
	return exitCode
}

func reportWarningText(message string) {
	reportOutputText(message)
}

func reportOutputText(message string) {
	fmt.Fprintln(os.Stderr, strings.TrimRight(message, "\n"))
}

func fatalf(format string, args ...any) {
	_ = reportErrorWithCode(fmt.Errorf(format, args...), 2)
}

func mustGetwd() string {
	working, err := os.Getwd()
	if err != nil {
		return "gpp-app"
	}
	return working
}
