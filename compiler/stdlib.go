package compiler

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
)

// officialStdlib contains the compiler-distributed GPP standard packages.
// They are embedded so official imports never require a network lookup.
//
//go:embed stdlib/gpp/*/*.gpp stdlib/gpp/exp/*/*.gpp stdlib/gpp/http/assets/swagger/*
var officialStdlib embed.FS

// EmbeddedStdlibAvailable reports whether the compiler was built with its
// compiler-owned GPP standard library resources.
func EmbeddedStdlibAvailable() bool {
	entries, err := fs.Glob(officialStdlib, "stdlib/gpp/*/*.gpp")
	if err != nil {
		return false
	}
	nested, err := fs.Glob(officialStdlib, "stdlib/gpp/exp/*/*.gpp")
	if err != nil {
		return false
	}
	return err == nil && len(entries)+len(nested) > 0
}

// OfficialStdlibPackages returns the compiler-shipped GPP package paths that
// can be inspected by source-level tooling such as `gpp doc`.
func OfficialStdlibPackages() []string {
	return []string{"gpp/container", "gpp/cron", "gpp/csv", "gpp/encoding", "gpp/exp/cache", "gpp/exp/http", "gpp/exp/queue", "gpp/exp/workflow", "gpp/http", "gpp/orm", "gpp/sql", "gpp/std", "gpp/test", "gpp/tpl"}
}

// LoadOfficialPackage exposes the embedded source model to documentation and
// other read-only tooling without requiring generated Go output.
func LoadOfficialPackage(importPath string) ([]*File, error) {
	return loadOfficialPackage(importPath)
}

func appendOfficialStdlib(program *Program) error {
	loaded := map[string]bool{}
	for _, file := range program.Files {
		for _, declaration := range file.Decls {
			if _, ok := declaration.(*TemplateDecl); ok {
				loaded["gpp/tpl"] = true
				files, err := loadOfficialPackage("gpp/tpl")
				if err != nil {
					return err
				}
				program.Files = append(program.Files, files...)
				break
			}
		}
		if loaded["gpp/tpl"] {
			break
		}
	}
	for index := 0; index < len(program.Files); index++ {
		imports, err := goImports(program.Files[index])
		if err != nil {
			continue
		}
		for _, spec := range imports {
			importPath, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				continue
			}
			if !strings.HasPrefix(importPath, "gpp/") || loaded[importPath] {
				continue
			}
			loaded[importPath] = true

			files, err := loadOfficialPackage(importPath)
			if err != nil {
				return err
			}
			program.Files = append(program.Files, files...)
		}
	}
	return nil
}

func loadOfficialPackage(importPath string) ([]*File, error) {
	if importPath != "gpp/container" && importPath != "gpp/cron" && importPath != "gpp/csv" && importPath != "gpp/encoding" && importPath != "gpp/exp/cache" && importPath != "gpp/exp/http" && importPath != "gpp/exp/queue" && importPath != "gpp/exp/workflow" && importPath != "gpp/http" && importPath != "gpp/orm" && importPath != "gpp/sql" && importPath != "gpp/std" && importPath != "gpp/test" && importPath != "gpp/tpl" {
		return nil, fmt.Errorf("official package %q is not bundled with this compiler", importPath)
	}

	directory := path.Join("stdlib", importPath)
	entries, err := fs.Glob(officialStdlib, directory+"/*.gpp")
	if err != nil {
		return nil, err
	}
	sort.Strings(entries)
	if len(entries) == 0 {
		return nil, fmt.Errorf("official package %q has no bundled source", importPath)
	}

	files := make([]*File, 0, len(entries))
	for _, entry := range entries {
		data, err := officialStdlib.ReadFile(entry)
		if err != nil {
			return nil, err
		}
		file, err := ParseFile(path.Base(entry), string(data))
		if err != nil {
			return nil, fmt.Errorf("load official package %s: %w", importPath, err)
		}
		file.Official = true
		file.OfficialPackage = importPath
		files = append(files, file)
	}
	return files, nil
}
