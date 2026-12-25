package command

import (
	"errors"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var goCommandValueFlags = map[string]bool{
	"asmflags":      true,
	"bench":         true,
	"benchtime":     true,
	"buildmode":     true,
	"compiler":      true,
	"count":         true,
	"covermode":     true,
	"coverpkg":      true,
	"coverprofile":  true,
	"cpu":           true,
	"exec":          true,
	"fuzz":          true,
	"fuzztime":      true,
	"gccgoflags":    true,
	"gcflags":       true,
	"installsuffix": true,
	"ldflags":       true,
	"list":          true,
	"mod":           true,
	"modfile":       true,
	"o":             true,
	"overlay":       true,
	"parallel":      true,
	"p":             true,
	"pkgdir":        true,
	"run":           true,
	"shuffle":       true,
	"tags":          true,
	"timeout":       true,
	"toolexec":      true,
	"vet":           true,
}

// shouldDelegateNativeGoBuild keeps native Go packages on the standard Go
// build path. Explicit GPP sources and packages with GPP files stay on the
// compiler path.
func shouldDelegateNativeGoBuild(args []string) bool {
	return shouldDelegateNativeGo(args, false)
}

func shouldDelegateNativeGoRun(args []string) bool {
	return shouldDelegateNativeGo(args, true)
}

func shouldDelegateNativeGo(args []string, detectGPPInGoFiles bool) bool {
	var targets []string
	workingDirectory, err := os.Getwd()
	if err != nil {
		return false
	}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		if arg == "-" {
			// `gpp run -` is GPP source from stdin, not a Go flag or a
			// request to run the current native Go package.
			return false
		}
		if arg == "--" {
			targets = append(targets, args[index+1:]...)
			break
		}
		if arg == "-C" {
			if index+1 >= len(args) {
				return false
			}
			workingDirectory = args[index+1]
			index++
			continue
		}
		if strings.HasPrefix(arg, "-C=") {
			workingDirectory = strings.TrimPrefix(arg, "-C=")
			continue
		}
		if strings.HasPrefix(arg, "-") {
			name, _, hasValue := strings.Cut(strings.TrimLeft(arg, "-"), "=")
			if name == "module" || name == "output" || name == "no-prelude" || name == "no-stdlib" || name == "warnings" || name == "emit-go" || name == "suite" || name == "tag" || name == "tags-all" || name == "priority" || name == "fail-fast" {
				return false
			}
			if goCommandValueFlags[name] && !hasValue && index+1 < len(args) {
				index++
			}
			continue
		}
		if isGPPSource(arg) {
			return false
		}
		targets = append(targets, arg)
	}

	if !filepath.IsAbs(workingDirectory) {
		workingDirectory, err = filepath.Abs(workingDirectory)
		if err != nil {
			return false
		}
	}
	if len(targets) == 0 {
		targets = []string{"."}
	}

	for _, target := range targets {
		if filepath.Ext(target) == ".go" {
			if detectGPPInGoFiles && goFileUsesGPPOnlySyntax(target) {
				return false
			}
			continue
		}
		root := target
		if strings.Contains(root, "...") {
			// Package patterns are Go's package-selection syntax. Keep them on
			// the Go path; users can select GPP projects with a directory or a
			// .gpp source file.
			return true
		}
		if !filepath.IsAbs(root) {
			root = filepath.Join(workingDirectory, root)
		}
		if info, statErr := os.Stat(root); statErr == nil && !info.IsDir() {
			root = filepath.Dir(root)
		}
		if directoryHasGPPSource(root) || (detectGPPInGoFiles && directoryHasGPPOnlyGoSyntax(root)) {
			return false
		}
	}
	return true
}

func directoryHasGPPOnlyGoSyntax(root string) bool {
	found := false
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && path != root {
			return filepath.SkipDir
		}
		if entry.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		matches, err := nativeGoFileMatchesBuild(root, filepath.Base(path))
		if err != nil || !matches {
			return err
		}
		if goFileUsesGPPOnlySyntax(path) {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

func goFileUsesGPPOnlySyntax(path string) bool {
	_, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.AllErrors|parser.ParseComments)
	return err != nil
}

func directoryHasGPPSource(root string) bool {
	found := false
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && path != root {
			return filepath.SkipDir
		}
		if !entry.IsDir() && isGPPSource(path) {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

func runNativeGoBuild(args []string) int {
	return runNativeGoCommand("build", args)
}

func runNativeGoCommand(name string, args []string) int {
	goPath, err := findGo()
	if err != nil {
		return reportError(err)
	}
	workingDirectory, err := os.Getwd()
	if err != nil {
		return reportError(err)
	}
	goArgs := []string{name}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		if arg == "--" && name == "run" {
			programArgs := args[index+1:]
			if !hasGoRunTarget(goArgs[1:]) {
				goArgs = append(goArgs, ".")
			}
			goArgs = append(goArgs, programArgs...)
			break
		}
		if arg == "-C" && index+1 < len(args) {
			workingDirectory = args[index+1]
			index++
			continue
		}
		if strings.HasPrefix(arg, "-C=") {
			workingDirectory = strings.TrimPrefix(arg, "-C=")
			continue
		}
		goArgs = append(goArgs, arg)
	}
	if name == "run" && !hasGoRunTarget(goArgs[1:]) {
		goArgs = append(goArgs, ".")
	}
	command := exec.Command(goPath, goArgs...)
	command.Dir = workingDirectory
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		var exitError *exec.ExitError
		if errors.As(err, &exitError) {
			return exitError.ExitCode()
		}
		return reportError(err)
	}
	return 0
}

func hasGoRunTarget(args []string) bool {
	for index := 0; index < len(args); index++ {
		arg := args[index]
		if strings.HasPrefix(arg, "-") {
			name, _, hasValue := strings.Cut(strings.TrimLeft(arg, "-"), "=")
			if goCommandValueFlags[name] && !hasValue && index+1 < len(args) {
				index++
			}
			continue
		}
		return true
	}
	return false
}
