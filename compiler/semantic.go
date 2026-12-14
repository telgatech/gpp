package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type SemanticModel struct {
	Packages map[string]*PackageSymbols
}

type PackageSymbols struct {
	Name            string
	Files           []*File
	Classes         map[string]*ClassDecl
	Enums           map[string]*EnumDecl
	Embeds          map[string]EmbedEntry
	Templates       map[string]*TemplateDecl
	TemplateOrder   []*TemplateDecl
	Imports         map[string]string
	ImportedClasses map[string]*ClassDecl
	ImportedEnums   map[string]*EnumDecl
	Types           map[string]bool
	TypeAliases     map[string]string
	Values          map[string]bool
	Extensions      []*ExtendDecl
	Annotations     map[string]*AnnotationDecl
	Functions       map[string]bool
}

func classLocation(class *ClassDecl) string {
	if class.SourceLine > 0 {
		return fmt.Sprintf("%s:%d", class.SourceFile, class.SourceLine)
	}
	return class.SourceFile
}

func rawTypeNamesAST(declaration ast.Decl) map[string]bool {
	result := map[string]bool{}
	group, ok := declaration.(*ast.GenDecl)
	if !ok || group.Tok != token.TYPE {
		return result
	}
	for _, spec := range group.Specs {
		if typeSpec, ok := spec.(*ast.TypeSpec); ok {
			result[typeSpec.Name.Name] = true
		}
	}
	return result
}

func collectPackageTypeAliases(pkg *PackageSymbols, declarations []ast.Decl) {
	if pkg == nil || len(declarations) == 0 {
		return
	}
	for _, declaration := range declarations {
		group, ok := declaration.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE {
			continue
		}
		for _, specification := range group.Specs {
			typeSpec, ok := specification.(*ast.TypeSpec)
			if !ok || !typeSpec.Assign.IsValid() {
				continue
			}
			if target := goTypeExpressionName(typeSpec.Type); target != "" {
				pkg.TypeAliases[typeSpec.Name.Name] = target
			}
		}
	}
}

func ResolveProgram(program *Program) (*SemanticModel, error) {
	return ResolveProgramWithModulePath(program, "")
}

// ResolveProgramWithModulePath resolves GPP package imports that point to
// packages in the current module as well as bundled standard-library packages.
func ResolveProgramWithModulePath(program *Program, modulePath string) (*SemanticModel, error) {
	var importDiagnostics []error
	for _, file := range program.Files {
		if err := validateImportNames(file); err != nil {
			importDiagnostics = append(importDiagnostics, err)
		}
	}
	if err := NewDiagnosticErrors(importDiagnostics); err != nil {
		return nil, err
	}

	model := &SemanticModel{
		Packages: map[string]*PackageSymbols{},
	}

	var declarationDiagnostics []error
	for _, file := range program.Files {
		pkg, ok := model.Packages[file.Package]
		if !ok {
			pkg = &PackageSymbols{
				Name:            file.Package,
				Classes:         map[string]*ClassDecl{},
				Enums:           map[string]*EnumDecl{},
				Embeds:          map[string]EmbedEntry{},
				Templates:       map[string]*TemplateDecl{},
				TemplateOrder:   []*TemplateDecl{},
				Imports:         map[string]string{},
				ImportedClasses: map[string]*ClassDecl{},
				ImportedEnums:   map[string]*EnumDecl{},
				Types:           map[string]bool{},
				TypeAliases:     map[string]string{},
				Values:          map[string]bool{},
				Extensions:      []*ExtendDecl{},
				Annotations:     map[string]*AnnotationDecl{},
				Functions:       map[string]bool{},
			}
			model.Packages[file.Package] = pkg
		}
		pkg.Files = append(pkg.Files, file)

		for _, decl := range file.Decls {
			if annotation, ok := decl.(*AnnotationDecl); ok {
				annotation.Package = file.Package
				if previous, exists := pkg.Annotations[annotation.Name]; exists {
					declarationDiagnostics = append(declarationDiagnostics, annotationDeclarationDiagnostic(annotation, fmt.Errorf("duplicate annotation %s in package %s; first declared in %s", annotation.Name, file.Package, annotationLocation(previous))))
					continue
				}
				pkg.Annotations[annotation.Name] = annotation
				continue
			}
			if raw, ok := decl.(*MixedDecl); ok {
				tokens := raw.Tokens
				types := rawTypeNamesTokens(tokens)
				if len(raw.GoASTDecls) > 0 {
					types = map[string]bool{}
					for _, declaration := range raw.GoASTDecls {
						for name := range rawTypeNamesAST(declaration) {
							types[name] = true
						}
					}
				}
				for name := range types {
					pkg.Types[name] = true
				}
				values := rawPackageNamesTokens(tokens)
				if len(raw.GoASTDecls) > 0 {
					values = map[string]bool{}
					for _, declaration := range raw.GoASTDecls {
						for name := range rawPackageNamesAST(declaration) {
							values[name] = true
						}
					}
				}
				for name := range values {
					pkg.Values[name] = true
				}
				collectPackageTypeAliases(pkg, raw.GoASTDecls)
			}
			if goDecl, ok := decl.(*GoDecl); ok {
				collectPackageTypeAliases(pkg, goDecl.Declarations)
				for _, declaration := range goDecl.Declarations {
					for name := range rawTypeNamesAST(declaration) {
						pkg.Types[name] = true
					}
					for name := range rawPackageNamesAST(declaration) {
						pkg.Values[name] = true
					}
				}
			}
			if valueDecl, ok := decl.(*ValueDecl); ok {
				for _, name := range valueDecl.Names {
					pkg.Values[name.Text] = true
				}
			}
			if embed, ok := decl.(*EmbedDecl); ok {
				for _, entry := range embed.Entries {
					if previous, exists := pkg.Embeds[entry.Name]; exists {
						declarationDiagnostics = append(declarationDiagnostics, embedEntryDiagnostic(entry, fmt.Errorf("duplicate embed symbol %s in package %s; first declared in %s", entry.Name, file.Package, embedEntryLocation(previous))))
						continue
					}
					pkg.Embeds[entry.Name] = entry
				}
				continue
			}
			if template, ok := decl.(*TemplateDecl); ok {
				if previous, exists := pkg.Templates[template.Name]; exists {
					declarationDiagnostics = append(declarationDiagnostics, templateDiagnosticf(template, "duplicate template %s in package %s; first declared in %s:%d", template.Name, file.Package, previous.SourceFile, previous.SourceLine))
					continue
				}
				pathConflict := false
				if currentPath := templatePath(template); currentPath != "" {
					for _, previous := range pkg.TemplateOrder {
						previousPath := templatePath(previous)
						if previousPath == "" || !sameTemplatePathPattern(currentPath, previousPath) {
							continue
						}
						declarationDiagnostics = append(declarationDiagnostics, templatePathDiagnostic(template, fmt.Errorf("duplicate template path %q; conflicts with %s at %s", normalizeTemplatePathPattern(currentPath), previous.Name, templatePathLocation(previous))))
						pathConflict = true
						break
					}
				}
				if pathConflict {
					continue
				}
				pkg.Templates[template.Name] = template
				pkg.TemplateOrder = append(pkg.TemplateOrder, template)
				continue
			}
			if extension, ok := decl.(*ExtendDecl); ok {
				pkg.Extensions = append(pkg.Extensions, extension)
				continue
			}
			if enum, ok := decl.(*EnumDecl); ok {
				if _, exists := pkg.Enums[enum.Name]; exists || pkg.Classes[enum.Name] != nil {
					declarationDiagnostics = append(declarationDiagnostics, diagnosticAt(enum.SourceFile, enum.Span(), fmt.Errorf("duplicate type %s in package %s", enum.Name, file.Package)))
					continue
				}
				pkg.Enums[enum.Name] = enum
				pkg.Types[enum.Name] = true
				continue
			}
			class, ok := decl.(*ClassDecl)
			if !ok {
				continue
			}

			if _, exists := pkg.Enums[class.Name]; exists {
				declarationDiagnostics = append(declarationDiagnostics, classDiagnosticf(class, "duplicate type %s in package %s", class.Name, file.Package))
				continue
			}

			if previous, exists := pkg.Classes[class.Name]; exists {
				relatedFile := previous.SourceFile
				if previous.Owner != nil && previous.Owner.SourcePath != "" {
					relatedFile = previous.Owner.SourcePath
				}
				cause := fmt.Errorf("duplicate class %s in package %s; first declared in %s", class.Name, file.Package, classLocation(previous))
				declarationDiagnostics = append(declarationDiagnostics, NewDiagnosticErrorWithRelated(class.SourceFile, completeSpan(class.Span(), class.SourceLine), cause, []RelatedDiagnostic{{File: relatedFile, Span: completeSpan(previous.Span(), previous.SourceLine), Message: "first declaration is here"}}))
				continue
			}

			pkg.Classes[class.Name] = class
		}
		if imports, err := goImports(file); err == nil {
			for _, spec := range imports {
				importPath, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					continue
				}
				alias := path.Base(importPath)
				if spec.Name != nil {
					alias = spec.Name.Name
				}
				if alias != "_" && alias != "." {
					pkg.Imports[alias] = importPath
				}
			}
		}
		for _, file := range program.Files {
			if file.Package != pkg.Name {
				continue
			}
			for _, decl := range file.Decls {
				if function, ok := decl.(*FunctionDecl); ok {
					pkg.Functions[function.Name] = true
					continue
				}
				if raw, ok := decl.(*MixedDecl); ok {
					tokens := raw.Tokens
					functions := []string{}
					if len(raw.Functions) > 0 {
						functions = make([]string, 0, len(raw.Functions))
						for _, function := range raw.Functions {
							functions = append(functions, function.Name)
						}
					} else {
						if len(raw.GoASTDecls) > 0 {
							for _, declaration := range raw.GoASTDecls {
								functions = append(functions, rawFunctionNamesAST(declaration)...)
							}
						} else {
							functions = rawFunctionNamesTokens(tokens)
						}
					}
					for _, signature := range functions {
						pkg.Functions[signature] = true
					}
				}
			}
		}
	}
	if err := NewDiagnosticErrors(declarationDiagnostics); err != nil {
		return nil, err
	}
	for _, pkg := range model.Packages {
		for alias, importPath := range pkg.Imports {
			logical, ok := logicalPackageForImport(importPath, modulePath, model)
			if !ok {
				continue
			}
			imported := model.Packages[logical]
			if imported == nil {
				continue
			}
			for className, class := range imported.Classes {
				pkg.ImportedClasses[alias+"."+className] = class
			}
			for enumName, enum := range imported.Enums {
				pkg.ImportedEnums[alias+"."+enumName] = enum
			}
		}
	}

	var diagnostics []error
	packageNames := make([]string, 0, len(model.Packages))
	for name := range model.Packages {
		packageNames = append(packageNames, name)
	}
	sort.Strings(packageNames)
	for _, packageName := range packageNames {
		pkg := model.Packages[packageName]
		if len(pkg.Templates) > 0 &&
			(pkg.Classes["TypedTemplates"] != nil || pkg.Enums["TypedTemplates"] != nil ||
				pkg.Types["TypedTemplates"] || pkg.Values["TypedTemplates"] ||
				pkg.Functions["TypedTemplates"] || pkg.Imports["TypedTemplates"] != "") {
			template := pkg.TemplateOrder[0]
			diagnostics = append(diagnostics, templateDiagnosticf(template,
				"generated TypedTemplates namespace conflicts with a declaration in package %s", pkg.Name))
		}
		templateNames := make([]string, 0, len(pkg.Templates))
		for name := range pkg.Templates {
			templateNames = append(templateNames, name)
		}
		sort.Strings(templateNames)
		for _, name := range templateNames {
			template := pkg.Templates[name]
			_, embedExists := pkg.Embeds[name]
			if pkg.Classes[name] != nil || pkg.Enums[name] != nil || pkg.Types[name] || pkg.Values[name] || embedExists {
				diagnostics = append(diagnostics, templateDiagnosticf(template, "duplicate template %s in package %s", name, pkg.Name))
			}
			if _, imported := pkg.Imports[name]; imported {
				diagnostics = append(diagnostics, templateDiagnosticf(template, "template %s conflicts with import in package %s", name, pkg.Name))
			}
			if template.Layout != "" {
				layout, exists := pkg.Templates[template.Layout]
				if !exists {
					diagnostics = append(diagnostics, templateDiagnosticf(template, "layout template %s does not exist in package %s", template.Layout, pkg.Name))
				} else {
					if layout.Name == template.Name {
						diagnostics = append(diagnostics, templateDiagnosticf(template, "template cannot use itself as a layout"))
					}
					if len(layout.ParameterAST) > 0 {
						diagnostics = append(diagnostics, templateDiagnosticf(template, "layout template %s must not declare parameters", template.Layout))
					}
				}
			}
		}
		embedNames := make([]string, 0, len(pkg.Embeds))
		for name := range pkg.Embeds {
			embedNames = append(embedNames, name)
		}
		sort.Strings(embedNames)
		for _, name := range embedNames {
			entry := pkg.Embeds[name]
			_, templateExists := pkg.Templates[name]
			if pkg.Classes[name] != nil || pkg.Enums[name] != nil || pkg.Types[name] || pkg.Values[name] || templateExists {
				diagnostics = append(diagnostics, embedEntryDiagnostic(entry, fmt.Errorf("duplicate embed symbol %s in package %s", name, pkg.Name)))
			}
			if _, imported := pkg.Imports[name]; imported {
				diagnostics = append(diagnostics, embedEntryDiagnostic(entry, fmt.Errorf("embed symbol %s conflicts with import in package %s", name, pkg.Name)))
			}
		}
		classNames := make([]string, 0, len(pkg.Classes))
		for name := range pkg.Classes {
			classNames = append(classNames, name)
		}
		sort.Strings(classNames)
		var classDiagnostics []error
		for _, name := range classNames {
			if err := validateClass(pkg, pkg.Classes[name]); err != nil {
				classDiagnostics = append(classDiagnostics, err)
			}
		}
		diagnostics = append(diagnostics, classDiagnostics...)
		if len(classDiagnostics) == 0 {
			if err := validateInheritanceCycles(pkg); err != nil {
				diagnostics = append(diagnostics, err)
			} else {
				for _, name := range classNames {
					if err := validateAmbiguousMemberAccess(model, pkg, pkg.Classes[name]); err != nil {
						diagnostics = append(diagnostics, err)
						continue
					}
					if err := validatePrivateInheritedMemberAccess(model, pkg, pkg.Classes[name]); err != nil {
						diagnostics = append(diagnostics, err)
					}
				}
			}
		}

		if err := validateExtensions(pkg); err != nil {
			diagnostics = append(diagnostics, DiagnosticsOf(err)...)
		}
		if err := validateAnnotationDeclarations(pkg); err != nil {
			diagnostics = append(diagnostics, err)
		}
		for _, file := range program.Files {
			if file.Package != pkg.Name {
				continue
			}
			if err := validateFileEnumSwitches(file, pkg, model, modulePath); err != nil {
				diagnostics = append(diagnostics, DiagnosticsOf(err)...)
			}
			if err := validateFileMemberVisibility(model, pkg, file); err != nil {
				diagnostics = append(diagnostics, err)
			}
			if err := validateFileAnnotations(file, pkg, pkg.Annotations, true); err != nil {
				diagnostics = append(diagnostics, err)
			}
		}
	}
	if err := validateHTTPDocumentation(program, model); err != nil {
		diagnostics = append(diagnostics, err)
	}
	if err := NewDiagnosticErrors(diagnostics); err != nil {
		return nil, err
	}

	return model, nil
}

func validateLocalModuleImports(program *Program, model *SemanticModel, options CompileOptions) error {
	if program == nil || options.ModulePath == "" {
		return nil
	}
	root := options.ProjectRoot
	if root == "" {
		for _, file := range program.Files {
			if file.SourcePath == "" {
				continue
			}
			for directory := filepath.Dir(file.SourcePath); ; directory = filepath.Dir(directory) {
				if _, err := os.Stat(filepath.Join(directory, "go.mod")); err == nil {
					root = directory
					break
				}
				parent := filepath.Dir(directory)
				if parent == directory {
					break
				}
			}
			if root != "" {
				break
			}
		}
	}
	if root == "" {
		return nil
	}
	prefix := options.ModulePath + "/"
	for _, file := range program.Files {
		for _, imported := range file.Imports {
			if !strings.HasPrefix(imported.Path, prefix) {
				continue
			}
			alias := imported.Alias
			if alias == "" {
				alias = path.Base(imported.Path)
			}
			if alias != "_" && alias != "." && !sourceImportAliasUsed(file, alias) {
				continue
			}
			if _, ok := logicalPackageForImport(imported.Path, options.ModulePath, model); ok {
				continue
			}
			relative := strings.TrimPrefix(imported.Path, prefix)
			directory := filepath.Join(root, filepath.FromSlash(relative))
			entries, err := os.ReadDir(directory)
			packageExists := false
			if err == nil {
				for _, entry := range entries {
					if entry.IsDir() {
						continue
					}
					extension := filepath.Ext(entry.Name())
					if extension == ".go" || extension == ".gpp" || strings.HasSuffix(entry.Name(), ".gpp.tpl") {
						packageExists = true
						break
					}
				}
			}
			if packageExists {
				continue
			}
			name := file.SourcePath
			if name == "" {
				name = file.Name
			}
			return diagnosticAt(name, imported.Span(), fmt.Errorf("undefined package %s", imported.Path))
		}
	}
	return nil
}

func embedLocation(embed *EmbedDecl) string {
	if embed.SourceLine > 0 {
		return fmt.Sprintf("%s:%d", embed.SourceFile, embed.SourceLine)
	}
	return embed.SourceFile
}

func embedEntryLocation(entry EmbedEntry) string {
	if entry.SourceLine > 0 {
		return fmt.Sprintf("%s:%d", entry.SourceFile, entry.SourceLine)
	}
	if entry.SourceFile != "" {
		return entry.SourceFile
	}
	return "embed"
}

func templateLocation(template *TemplateDecl) string {
	if template.SourceLine > 0 {
		return fmt.Sprintf("%s:%d", template.SourceFile, template.SourceLine)
	}
	return template.SourceFile
}

func templatePathLocation(template *TemplateDecl) string {
	for _, annotation := range template.Annotations {
		if annotation.Name == "Path" || strings.HasSuffix(annotation.Name, ".Path") {
			return annotationUseLocation(annotation)
		}
	}
	return templateLocation(template)
}

func templatePathDiagnostic(template *TemplateDecl, err error) error {
	for _, annotation := range template.Annotations {
		if annotation.Name == "Path" || strings.HasSuffix(annotation.Name, ".Path") {
			return annotationDiagnostic(annotation, err)
		}
	}
	return templateDiagnostic(template, err)
}

func normalizeTemplatePathPattern(value string) string {
	if value == "" {
		return ""
	}
	value = "/" + strings.Trim(value, "/")
	if value == "/" {
		return "/"
	}
	value = strings.TrimSuffix(value, "/")
	parts := strings.Split(strings.Trim(value, "/"), "/")
	for index, part := range parts {
		if name, ok := templatePathPatternParameter(part); ok {
			parts[index] = "{" + name + "}"
		}
	}
	return "/" + strings.Join(parts, "/")
}

func templatePathPatternParameter(segment string) (string, bool) {
	if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") && len(segment) > 2 {
		return segment[1 : len(segment)-1], true
	}
	if strings.HasPrefix(segment, ":") && len(segment) > 1 {
		return strings.TrimPrefix(segment, ":"), true
	}
	return "", false
}

func sameTemplatePathPattern(left, right string) bool {
	leftParts := strings.Split(strings.Trim(normalizeTemplatePathPattern(left), "/"), "/")
	rightParts := strings.Split(strings.Trim(normalizeTemplatePathPattern(right), "/"), "/")
	if len(leftParts) != len(rightParts) {
		return false
	}
	for index := range leftParts {
		_, leftParameter := templatePathPatternParameter(leftParts[index])
		_, rightParameter := templatePathPatternParameter(rightParts[index])
		if leftParameter && rightParameter {
			continue
		}
		if leftParameter || rightParameter || leftParts[index] != rightParts[index] {
			return false
		}
	}
	return true
}

func annotationLocation(annotation *AnnotationDecl) string {
	if annotation.SourceLine > 0 {
		return fmt.Sprintf("%s:%d", annotation.SourceFile, annotation.SourceLine)
	}
	return annotation.SourceFile
}

func rawFunctionNamesAST(declaration ast.Decl) []string {
	function, ok := declaration.(*ast.FuncDecl)
	if !ok || function.Recv != nil {
		return nil
	}
	return []string{function.Name.Name}
}

func rawPackageNamesAST(declaration ast.Decl) map[string]bool {
	result := map[string]bool{}
	switch declaration := declaration.(type) {
	case *ast.FuncDecl:
		if declaration.Recv == nil {
			result[declaration.Name.Name] = true
		}
	case *ast.GenDecl:
		for _, spec := range declaration.Specs {
			switch spec := spec.(type) {
			case *ast.TypeSpec:
				result[spec.Name.Name] = true
			case *ast.ValueSpec:
				for _, name := range spec.Names {
					result[name.Name] = true
				}
			}
		}
	}
	return result
}

func rawFunctionNamesTokens(tokens []Token) []string {
	result := []string{}
	braceDepth := 0
	for index := 0; index < len(tokens); index++ {
		token := tokens[index]
		if token.Kind == TokenComment || token.Kind == TokenNewline || token.Kind == TokenEOF {
			continue
		}
		if token.Text == "{" {
			braceDepth++
			continue
		}
		if token.Text == "}" {
			if braceDepth > 0 {
				braceDepth--
			}
			continue
		}
		if braceDepth != 0 || token.Text != "func" {
			continue
		}
		index = nextSemanticToken(tokens, index+1)
		if index >= len(tokens) || tokens[index].Text == "(" {
			// A leading parenthesized token is a method receiver, not a
			// package-level function declaration.
			continue
		}
		if tokens[index].Kind == TokenIdentifier || tokens[index].Kind == TokenKeyword {
			result = append(result, tokens[index].Text)
		}
	}
	return result
}

// rawTypeNamesTokens discovers type declarations without reparsing a mixed
// GPP declaration as Go. The token stream is lossless and already scoped to
// this MixedDecl, so a top-level type name is unambiguous even when a nearby
// function has GPP syntax such as defaults or lambdas.
func rawTypeNamesTokens(tokens []Token) map[string]bool {
	result := map[string]bool{}
	braceDepth := 0
	for index := 0; index < len(tokens); index++ {
		token := tokens[index]
		if token.Kind == TokenComment || token.Kind == TokenNewline || token.Kind == TokenEOF {
			continue
		}
		if token.Text == "{" {
			braceDepth++
			continue
		}
		if token.Text == "}" {
			if braceDepth > 0 {
				braceDepth--
			}
			continue
		}
		if braceDepth != 0 || token.Text != "type" {
			continue
		}
		index++
		for index < len(tokens) && (tokens[index].Kind == TokenComment || tokens[index].Kind == TokenNewline) {
			index++
		}
		if index < len(tokens) && tokens[index].Text == "(" {
			index++
			for index < len(tokens) {
				if tokens[index].Text == ")" {
					break
				}
				if tokens[index].Kind == TokenIdentifier || tokens[index].Kind == TokenKeyword {
					result[tokens[index].Text] = true
					for index < len(tokens) && tokens[index].Text != "\n" && tokens[index].Text != ";" {
						index++
					}
				}
				index++
			}
			continue
		}
		if index < len(tokens) && (tokens[index].Kind == TokenIdentifier || tokens[index].Kind == TokenKeyword) {
			result[tokens[index].Text] = true
		}
	}
	return result
}

// rawPackageNamesTokens provides the small amount of top-level symbol
// discovery needed by semantic resolution for mixed declarations. It does not
// interpret executable expressions; it only records declaration names.
func rawPackageNamesTokens(tokens []Token) map[string]bool {
	result := map[string]bool{}
	braceDepth := 0
	for index := 0; index < len(tokens); index++ {
		token := tokens[index]
		if token.Kind == TokenComment || token.Kind == TokenEOF {
			continue
		}
		if token.Text == "{" {
			braceDepth++
			continue
		}
		if token.Text == "}" {
			if braceDepth > 0 {
				braceDepth--
			}
			continue
		}
		if braceDepth != 0 {
			continue
		}
		switch token.Text {
		case "func":
			index = nextSemanticToken(tokens, index+1)
			if index < len(tokens) && tokens[index].Text == "(" {
				index = skipSemanticBalanced(tokens, index, "(", ")")
				index = nextSemanticToken(tokens, index+1)
			}
			if index < len(tokens) && (tokens[index].Kind == TokenIdentifier || tokens[index].Kind == TokenKeyword) {
				result[tokens[index].Text] = true
			}
		case "type":
			index = nextSemanticToken(tokens, index+1)
			if index < len(tokens) && (tokens[index].Kind == TokenIdentifier || tokens[index].Kind == TokenKeyword) {
				result[tokens[index].Text] = true
			}
		case "var", "const":
			index = nextSemanticToken(tokens, index+1)
			if index >= len(tokens) {
				continue
			}
			if tokens[index].Text == "(" {
				end := skipSemanticBalanced(tokens, index, "(", ")")
				for cursor := index + 1; cursor < end; cursor++ {
					if cursor == index+1 || tokens[cursor-1].Kind == TokenNewline || tokens[cursor-1].Text == ";" {
						cursor = nextSemanticToken(tokens, cursor)
						if cursor < end && (tokens[cursor].Kind == TokenIdentifier || tokens[cursor].Kind == TokenKeyword) {
							result[tokens[cursor].Text] = true
						}
					}
				}
				index = end
				continue
			}
			if tokens[index].Kind == TokenIdentifier || tokens[index].Kind == TokenKeyword {
				result[tokens[index].Text] = true
			}
		}
	}
	return result
}

func nextSemanticToken(tokens []Token, index int) int {
	for index < len(tokens) && tokens[index].Kind == TokenComment {
		index++
	}
	return index
}

func skipSemanticBalanced(tokens []Token, open int, opening, closing string) int {
	depth := 0
	for index := open; index < len(tokens); index++ {
		switch tokens[index].Text {
		case opening:
			depth++
		case closing:
			depth--
			if depth == 0 {
				return index
			}
		}
	}
	return len(tokens)
}

func validateExtensions(pkg *PackageSymbols) error {
	seen := map[string]bool{}
	var diagnostics []error
	for _, extension := range pkg.Extensions {
		targetNames := extensionTargetNames(extension)
		if len(targetNames) == 0 {
			diagnostics = append(diagnostics, extensionDiagnosticf(extension, "extension target cannot be empty"))
			continue
		}
		targets := map[string]bool{}
		uniqueTargets := make([]string, 0, len(targetNames))
		for _, rawTarget := range targetNames {
			target := strings.TrimSpace(rawTarget)
			if target == "" {
				diagnostics = append(diagnostics, extensionDiagnosticf(extension, "extension target cannot be empty"))
				continue
			}
			normalized := normalizeExtensionTarget(target)
			if targets[normalized] {
				diagnostics = append(diagnostics, extensionDiagnosticf(extension, "duplicate extension target %s", target))
				continue
			}
			targets[normalized] = true
			uniqueTargets = append(uniqueTargets, target)
		}
		for _, method := range extension.Methods {
			parameters, err := parameterInfosForMethod(method)
			if err != nil {
				diagnostics = append(diagnostics, extensionDiagnosticf(extension, "extension %s.%s has invalid parameters: %w", strings.Join(targetNames, ", "), method.Name, err))
				continue
			}
			for _, target := range uniqueTargets {
				key := normalizeExtensionTarget(target) + "/" + method.Name + "/" + parameterSignatureKey(parameters)
				if seen[key] {
					diagnostics = append(diagnostics, extensionDiagnosticf(extension, "extension method %s for %s is declared more than once with parameter types %s", method.Name, target, parameterSignatureKey(parameters)))
					continue
				}
				seen[key] = true
			}
		}
	}
	return NewDiagnosticErrors(diagnostics)
}

func normalizeExtensionTarget(target string) string {
	target = strings.TrimSpace(target)
	if tokens, err := LexSource("extension target", target); err == nil {
		if typeNode, err := ParseTypeTokens(tokens); err == nil && typeNode != nil {
			if formatted, err := typeNodeSource(typeNode); err == nil {
				return strings.TrimSpace(formatted)
			}
		}
	}
	return strings.Join(strings.Fields(target), " ")
}

func validateClass(pkg *PackageSymbols, class *ClassDecl) error {
	for _, reserved := range []string{"GppClass", "GppField", "GppType"} {
		if class.Name == reserved {
			return classDiagnosticf(class, "class name %s is reserved for GPP introspection metadata", class.Name)
		}
	}
	fields := map[string]bool{}
	for _, field := range class.Fields {
		if field.Name == "GppDynamicClass" || field.Name == "GppDynamicObject" {
			return fieldDiagnosticf(class, &field, "class %s field %s is reserved for GPP runtime metadata", class.Name, field.Name)
		}
		if fields[field.Name] {
			return fieldDiagnosticf(class, &field, "class %s declares field %s more than once", class.Name, field.Name)
		}
		fields[field.Name] = true
	}

	type methodEntry struct {
		index        int
		arity        int
		typeKey      string
		genericArity int
		parameter    []parameterInfo
	}
	methods := map[string][]methodEntry{}
	classTypes := map[string]*ClassDecl{}
	for name, candidate := range pkg.Classes {
		classTypes[name] = candidate
	}
	for name, candidate := range pkg.ImportedClasses {
		classTypes[name] = candidate
	}
	for index, method := range class.Methods {
		if method.Name == "_afterInit" {
			if method.IsStatic {
				return methodDiagnosticf(class, &method, "class lifecycle hook `_afterInit` cannot be static")
			}
			if methodParametersSource(method) != "" || len(method.TypeParamsAST) > 0 {
				return methodDiagnosticf(class, &method, "class lifecycle hook `_afterInit` must not take parameters")
			}
			if strings.TrimSpace(methodResultSource(method)) != "" {
				return methodDiagnosticf(class, &method, "class lifecycle hook `_afterInit` must not return values")
			}
		}
		if method.Name == "init" {
			if method.IsStatic {
				return methodDiagnosticf(class, &method, "class %s initializer `init` cannot be static", class.Name)
			}
			result := strings.TrimSpace(methodResultSource(method))
			if result != "" && result != "error" {
				return methodDiagnosticf(class, &method, "class %s initializer `init` must return no values or error", class.Name)
			}
		}
		if method.IsStatic && tokensContainIdentifier(methodBodyTokens(method), "this") {
			return methodDiagnosticf(class, &method, "static method %s has no this", method.Name)
		}
		if method.Name == "GppRuntimeClass" || method.Name == "GppRuntimeObject" ||
			strings.HasPrefix(method.Name, "GppInitialize") || strings.HasPrefix(method.Name, "__gppInit") {
			return methodDiagnosticf(class, &method, "class %s method %s is reserved for GPP generated methods", class.Name, method.Name)
		}
		if fields[method.Name] {
			return methodDiagnosticf(class, &method, "class %s declares field and method %s with the same name", class.Name, method.Name)
		}
		arity, err := parameterCount(methodParametersSource(method))
		if err != nil {
			return methodDiagnosticf(class, &method, "class %s method %s has invalid parameters: %w", class.Name, method.Name, err)
		}

		parameters, err := parameterInfosForMethod(method)
		if err != nil {
			return methodDiagnosticf(class, &method, "class %s method %s has invalid parameters: %w", class.Name, method.Name, err)
		}
		typeKey := methodParameterIdentityKeyForClass(method, class, classTypes)
		genericArity := len(method.TypeParamsAST)
		methodKey := method.Name
		if method.IsStatic {
			methodKey += "\x00static"
		}
		for _, previous := range methods[methodKey] {
			if previous.typeKey == typeKey && previous.genericArity == genericArity {
				return methodDiagnosticf(class, &method, "class %s declares method %s more than once with parameter types %s", class.Name, method.Name, typeKey)
			}
		}
		methods[methodKey] = append(methods[methodKey], methodEntry{
			index:        index,
			arity:        arity,
			typeKey:      typeKey,
			genericArity: genericArity,
			parameter:    parameters,
		})
	}
	for _, classMethods := range methods {
		if len(classMethods) < 2 {
			continue
		}
		arityCounts := map[int]int{}
		for _, method := range classMethods {
			arityCounts[method.arity]++
		}
		for _, method := range classMethods {
			name := class.Methods[method.index].Name
			goName := overloadedName(name, method.arity)
			if arityCounts[method.arity] > 1 {
				goName = overloadedMethodGoName(name, method.arity, method.typeKey, method.genericArity)
			}
			class.Methods[method.index].GoName = goName
		}
	}
	if err := validateInitializerDelegation(class, pkg.Classes); err != nil {
		return err
	}

	parents := map[string]bool{}
	parentTypes := class.ParentAST
	parentNames := classParentNames(class)
	for index, parentName := range parentNames {
		if parents[parentName] {
			return classDiagnosticf(class, "class %s lists parent %s more than once", class.Name, parentName)
		}
		parents[parentName] = true

		parent, ok := pkg.Classes[parentName]
		if !ok {
			parent = pkg.ImportedClasses[parentName]
		}
		if parent == nil {
			if _, imported := pkg.ImportedClasses[parentName]; imported {
				continue
			}
			return classDiagnosticf(class, "class %s has unresolved parent %s in package %s", class.Name, parentName, pkg.Name)
		}
		if index < len(parentTypes) {
			instantiated, ok := parentTypes[index].(*NamedType)
			if !ok {
				return classDiagnosticf(class, "parent %s must be a named class type", parentName)
			}
			if len(instantiated.Arguments) != len(parent.TypeParamsAST) {
				return classDiagnosticf(class, "parent %s expects %d type arguments, got %d", parentName, len(parent.TypeParamsAST), len(instantiated.Arguments))
			}
		}
	}

	return nil
}

func validateInitializerDelegation(class *ClassDecl, classes map[string]*ClassDecl) error {
	initializers := classInitializers(class)
	if len(initializers) == 0 {
		return nil
	}
	context := constructorContext{
		Targets:      map[string]constructorTarget{},
		CurrentClass: class.Name,
	}
	for name, declaration := range classes {
		context.Targets[name] = constructorTarget{Class: declaration, Classes: classes}
	}
	target := context.Targets[class.Name]
	delegates := map[string]string{}
	for _, method := range initializers {
		if method.BodyAST == nil {
			continue
		}
		delegationIndex := -1
		var delegation *CallExpr
		for index, statement := range method.BodyAST.Statements {
			expression, ok := statement.(*ExpressionStmt)
			if !ok {
				continue
			}
			call, ok := expression.Expression.(*CallExpr)
			if !ok {
				continue
			}
			name, ok := call.Callee.(*NameExpr)
			if !ok || name.Name != "this" {
				continue
			}
			if delegationIndex >= 0 {
				return methodDiagnosticf(class, method, "initializer delegation this(...) may appear only once")
			}
			delegationIndex, delegation = index, call
		}
		if delegationIndex < 0 {
			continue
		}
		if delegationIndex != 0 {
			return methodDiagnosticf(class, method, "initializer delegation this(...) must be the first statement")
		}
		context.CurrentParameterTypes = parameterTypeMapFromNodes(method.ParameterAST)
		_, selected, err := resolveClassInitializerCall(delegation, target, initializers, context)
		if err != nil {
			return methodDiagnosticf(class, method, "initializer delegation: %v", err)
		}
		delegates[methodOutputName(*method)] = methodOutputName(*selected)
	}
	for start := range delegates {
		seen := map[string]bool{}
		for current := start; current != ""; current = delegates[current] {
			if seen[current] {
				return classDiagnosticf(class, "class %s has a cycle in its init constructor delegation", class.Name)
			}
			seen[current] = true
		}
	}
	return nil
}

func sourceContainsIdentifier(source, wanted string) bool {
	for index := 0; index < len(source); {
		if end, ok, _ := copyIgnoredSource(source, index, &strings.Builder{}); ok {
			index = end
			continue
		}
		name, length := readIdent(source[index:])
		if length > 0 {
			if name == wanted {
				return true
			}
			index += length
			continue
		}
		index++
	}
	return false
}

func tokensContainIdentifier(tokens []Token, wanted string) bool {
	for _, token := range tokens {
		if (token.Kind == TokenIdentifier || token.Kind == TokenKeyword) && token.Text == wanted {
			return true
		}
	}
	return false
}

func parameterCount(params string) (int, error) {
	parameters, err := parseParameterInfos(params)
	if err != nil {
		return 0, err
	}
	return len(parameters), nil
}

func overloadedName(name string, arity int) string {
	return fmt.Sprintf("%s__gpp_%d", name, arity)
}

func overloadedTypedName(name string, arity int, typeKey string) string {
	return fmt.Sprintf("%s__gpp_%d_%s", name, arity, mangleTypeKey(typeKey))
}

func overloadedMethodGoName(name string, arity int, typeKey string, genericArity int) string {
	if genericArity > 0 {
		typeKey += fmt.Sprintf("\x00generic_%d", genericArity)
	}
	return overloadedTypedName(name, arity, typeKey)
}

func mangleTypeKey(typeKey string) string {
	result := strings.Builder{}
	for _, r := range typeKey {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			result.WriteRune(r)
			continue
		}
		result.WriteByte('_')
	}
	if result.Len() == 0 {
		return "value"
	}
	return result.String()
}

func validateInheritanceCycles(pkg *PackageSymbols) error {
	state := map[string]uint8{}
	stack := []string{}

	var visit func(string) error
	visit = func(className string) error {
		switch state[className] {
		case 1:
			start := 0
			for index, name := range stack {
				if name == className {
					start = index
					break
				}
			}

			cycle := append(append([]string(nil), stack[start:]...), className)
			return classDiagnosticf(pkg.Classes[className], "inheritance cycle in package %s: %s", pkg.Name, joinNames(cycle))
		case 2:
			return nil
		}

		state[className] = 1
		stack = append(stack, className)

		for _, parentName := range classParentNames(pkg.Classes[className]) {
			if _, local := pkg.Classes[parentName]; local {
				if err := visit(parentName); err != nil {
					return err
				}
			}
		}

		stack = stack[:len(stack)-1]
		state[className] = 2
		return nil
	}

	for className := range pkg.Classes {
		if err := visit(className); err != nil {
			return err
		}
	}

	return nil
}

func joinNames(names []string) string {
	result := ""
	for index, name := range names {
		if index > 0 {
			result += " -> "
		}
		result += name
	}
	return result
}

func constructorContextForFile(file *File, model *SemanticModel, modulePath string) (constructorContext, error) {
	localClasses := model.Packages[file.Package].Classes
	context := localConstructorContext(localClasses)
	for name := range model.Packages[file.Package].Types {
		context.KnownTypes[name] = true
	}
	context.StructConstructors = namedStructConstructors(model.Packages[file.Package].Files)
	context.GlobalValueTypes = globalValueTypesForFile(file)
	context.Package = file.Package
	context.Annotations, _ = annotationScopeForFile(file, model, modulePath)
	context.Extensions = extensionMethodsForDeclarations(model.Packages[file.Package].Extensions, "")
	context.ImportedTypes = map[string]map[string]bool{}
	context.ImportedPackageNames = map[string]string{}
	context.ImportedPackageTypes = map[string]map[string]bool{}

	if modulePath == "" {
		return context, nil
	}

	imports, err := goImports(file)
	if err != nil {
		return context, nil
	}

	for _, spec := range imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}

		logicalPackage, ok := logicalPackageForImport(
			importPath,
			modulePath,
			model,
		)
		if !ok {
			continue
		}

		pkg := model.Packages[logicalPackage]
		alias := path.Base(importPath)
		if spec.Name != nil {
			alias = spec.Name.Name
		}

		if alias == "_" {
			continue
		}
		qualifier := alias
		if alias == "." {
			qualifier = ""
		}
		if alias != "_" {
			context.ImportedTypes[alias] = pkg.Types
		}
		for typeName, fields := range namedStructConstructors(pkg.Files) {
			constructorName := typeName
			if qualifier != "" {
				constructorName = qualifier + "." + typeName
			}
			exportedFields := make([]constructorField, 0, len(fields))
			for _, field := range fields {
				if ast.IsExported(field.Name) {
					exportedFields = append(exportedFields, field)
				}
			}
			context.StructConstructors[constructorName] = exportedFields
		}

		for className, class := range pkg.Classes {
			key := alias + "." + className
			if alias == "." {
				key = className
			}

			context.Targets[key] = constructorTarget{
				Class:         class,
				Classes:       pkg.Classes,
				Qualifier:     qualifier,
				InterfaceName: "Gpp" + className,
			}
			methodKey := key
			if alias == "." {
				methodKey = className
			}
			context.ClassMethodSignatures[methodKey] = methodSignaturesForClass(
				class,
				pkg.Classes,
				map[*ClassDecl]bool{},
			)
			context.StaticMethodSignatures[methodKey] = staticMethodSignaturesForClass(
				class,
				pkg.Classes,
				map[*ClassDecl]bool{},
			)
			context.Overloads.ClassMethods[methodKey] = methodOverloadsForClass(
				class,
				pkg.Classes,
				map[*ClassDecl]bool{},
			)
			context.Overloads.ClassMethodTypes[methodKey] = methodOverloadTypesForClass(
				class,
				pkg.Classes,
				map[*ClassDecl]bool{},
			)
			fieldTypes := classFieldTypesForClass(class, pkg.Classes, map[*ClassDecl]bool{})
			if qualifier != "" {
				importedTypes := map[string]map[string]bool{qualifier: pkg.Types}
				for fieldName, typeName := range fieldTypes {
					fieldTypes[fieldName] = qualifyImportedTypeNames(typeName, qualifier+"._", pkg.Classes, importedTypes)
				}
			}
			context.Overloads.ClassFieldTypes[methodKey] = fieldTypes
			addMethodOverload(&context.Overloads, class, key)
		}
		importedExtensions := extensionMethodsForDeclarations(pkg.Extensions, alias)
		if qualifier != "" {
			importedTypes := map[string]map[string]bool{qualifier: pkg.Types}
			for index := range importedExtensions {
				// These are copied into the importing package and then qualified;
				// detach source-backed spans before replacing their typed nodes.
				method := &importedExtensions[index].Method
				structured := len(method.ParameterAST) > 0 || method.ResultAST != nil
				parameters := ""
				result := ""
				if !structured {
					parameters = methodParametersSource(*method)
					result = methodResultSource(*method)
				}
				if structured {
					parameters := append([]ParameterNode(nil), method.ParameterAST...)
					for parameterIndex := range parameters {
						parameters[parameterIndex].Type = qualifyImportedTypeNode(parameters[parameterIndex].Type, qualifier+"._", pkg.Classes, importedTypes)
					}
					method.ParameterAST = parameters
					method.ResultAST = qualifyImportedTypeNode(method.ResultAST, qualifier+"._", pkg.Classes, importedTypes)
					resultFields := append([]ParameterNode(nil), method.ResultFieldsAST...)
					for resultIndex := range resultFields {
						resultFields[resultIndex].Type = qualifyImportedTypeNode(resultFields[resultIndex].Type, qualifier+"._", pkg.Classes, importedTypes)
					}
					method.ResultFieldsAST = resultFields
					typeParameters := append([]TypeParameterNode(nil), method.TypeParamsAST...)
					for typeParameterIndex := range typeParameters {
						typeParameters[typeParameterIndex].Constraint = qualifyImportedTypeNode(typeParameters[typeParameterIndex].Constraint, qualifier+"._", pkg.Classes, importedTypes)
					}
					method.TypeParamsAST = typeParameters
				}
				// Detach source-backed spans after replacing their typed nodes.
				importedExtensions[index].Method.Owner = nil
				importedExtensions[index].Method.ParametersSpan = Span{}
				importedExtensions[index].Method.ResultSpan = Span{}
				if !structured {
					qualifiedParameters := qualifyImportedTypeNames(parameters, qualifier+"._", pkg.Classes, importedTypes)
					qualifiedResult := qualifyImportedTypeNames(result, qualifier+"._", pkg.Classes, importedTypes)
					importedExtensions[index].Method.ParameterAST = parseParameterNodes(qualifiedParameters)
					importedExtensions[index].Method.ResultAST = parseTypeText(qualifiedResult)
				}
			}
			for index := range importedExtensions {
				baseTarget := strings.TrimPrefix(importedExtensions[index].Target, "*")
				if _, ok := pkg.Classes[baseTarget]; !ok {
					continue
				}
				importedExtensions[index].Target = qualifier + "." + importedExtensions[index].Target
				if strings.HasPrefix(importedExtensions[index].ReceiverType, "*") {
					importedExtensions[index].ReceiverType = "*" + qualifier + "." + strings.TrimPrefix(importedExtensions[index].ReceiverType, "*")
				} else {
					importedExtensions[index].ReceiverType = qualifier + "." + importedExtensions[index].ReceiverType
				}
			}
		}
		context.Extensions = append(context.Extensions, importedExtensions...)
	}

	// Constructor calls may target a class imported from another package whose
	// own parent classes are imported in that package's source file. Resolve
	// those parent targets too, so lowering can include inherited fields when
	// the caller constructs the qualified class directly.
	for {
		targetCount := len(context.Targets)
		for _, target := range context.Targets {
			if target.Class == nil {
				continue
			}
			if err := addClassParentTargets(&context, target.Class, model, modulePath); err != nil {
				return context, err
			}
		}
		if len(context.Targets) == targetCount {
			break
		}
	}
	for key, target := range context.Targets {
		if target.Class == nil || target.Qualifier == "" {
			continue
		}
		context.ClassMethodSignatures[key] = methodSignaturesForClass(
			target.Class,
			classesForClass(context, target.Class),
			map[*ClassDecl]bool{},
		)
	}

	for name, class := range localClasses {
		context.ClassMethodSignatures[name] = methodSignaturesForClass(
			class,
			classesForClass(context, class),
			map[*ClassDecl]bool{},
		)
		context.StaticMethodSignatures[name] = staticMethodSignaturesForClass(
			class,
			classesForClass(context, class),
			map[*ClassDecl]bool{},
		)
	}
	for alias, importPath := range availableImportsForFile(file, model, modulePath) {
		if alias == "" || alias == "_" || alias == "." {
			continue
		}
		logicalPackage, ok := logicalPackageForImport(importPath, modulePath, model)
		if !ok {
			continue
		}
		pkg := model.Packages[logicalPackage]
		if pkg == nil {
			continue
		}
		context.ImportedPackageNames[alias] = logicalPackage
		types := map[string]bool{}
		for name := range pkg.Types {
			types[name] = true
		}
		for name := range pkg.Classes {
			types[name] = true
		}
		context.ImportedPackageTypes[alias] = types
	}
	mergeImportedParentFieldTypes(&context, localClasses)

	return context, nil
}

// mergeImportedParentFieldTypes adds imported inherited fields to each local
// class's shared field-type metadata. This keeps receiver type inference
// consistent for every expression and statement lowering path.
func mergeImportedParentFieldTypes(context *constructorContext, localClasses map[string]*ClassDecl) {
	if context == nil {
		return
	}
	for className, class := range localClasses {
		if class == nil {
			continue
		}
		fieldTypes := context.Overloads.ClassFieldTypes[className]
		if fieldTypes == nil {
			fieldTypes = map[string]string{}
		}
		for _, parentName := range classParentNames(class) {
			parentTypes := context.Overloads.ClassFieldTypes[parentName]
			parentClass := (*ClassDecl)(nil)
			if parent, found := context.Targets[parentName]; found {
				parentClass = parent.Class
			}
			for fieldName, typeName := range parentTypes {
				if parentClass != nil && !classMemberVisibleToSubclass(parentClass, fieldName) {
					continue
				}
				if _, exists := fieldTypes[fieldName]; !exists {
					fieldTypes[fieldName] = typeName
				}
			}
		}
		context.Overloads.ClassFieldTypes[className] = fieldTypes
		context.Overloads.ClassFieldTypes["__gpp_"+className] = fieldTypes
	}
}

func namedStructConstructors(files []*File) map[string][]constructorField {
	result := map[string][]constructorField{}
	var addDeclarations func([]ast.Decl, *token.FileSet)
	addDeclarations = func(declarations []ast.Decl, fileSet *token.FileSet) {
		for _, declaration := range declarations {
			group, ok := declaration.(*ast.GenDecl)
			if !ok || group.Tok != token.TYPE {
				continue
			}
			for _, specification := range group.Specs {
				typeSpec, ok := specification.(*ast.TypeSpec)
				if !ok {
					continue
				}
				structure, ok := typeSpec.Type.(*ast.StructType)
				if !ok || structure.Fields == nil {
					continue
				}
				fields := []constructorField{}
				for _, field := range structure.Fields.List {
					fieldType := formatGoDocNode(fileSet, field.Type)
					if fieldType == "" {
						continue
					}
					for _, name := range field.Names {
						fields = append(fields, constructorField{Name: name.Name, Type: fieldType})
					}
				}
				result[typeSpec.Name.Name] = fields
			}
		}
	}
	for _, file := range files {
		if file == nil {
			continue
		}
		for _, declaration := range file.Decls {
			switch value := declaration.(type) {
			case *GoDecl:
				addDeclarations(value.Declarations, value.FileSet)
			case *MixedDecl:
				addDeclarations(value.GoASTDecls, value.GoASTFileSet)
			}
		}
	}
	return result
}

func addClassParentTargets(context *constructorContext, class *ClassDecl, model *SemanticModel, modulePath string) error {
	if context == nil || class == nil || class.Owner == nil || model == nil {
		return nil
	}
	for _, parentName := range classParentNames(class) {
		dot := strings.IndexByte(parentName, '.')
		if dot <= 0 || dot == len(parentName)-1 {
			continue
		}
		alias := parentName[:dot]
		className := parentName[dot+1:]
		if _, exists := context.Targets[parentName]; exists {
			continue
		}
		importPath := importPathForAlias(class.Owner, alias)
		if importPath == "" {
			continue
		}
		logicalPackage, ok := logicalPackageForImport(importPath, modulePath, model)
		if !ok {
			continue
		}
		pkg := model.Packages[logicalPackage]
		if pkg == nil {
			continue
		}
		parent := pkg.Classes[className]
		if parent == nil {
			continue
		}
		for importedName, importedClass := range pkg.Classes {
			key := alias + "." + importedName
			context.Targets[key] = constructorTarget{
				Class:         importedClass,
				Classes:       pkg.Classes,
				Qualifier:     alias,
				InterfaceName: "Gpp" + importedName,
			}
			context.ClassMethodSignatures[key] = methodSignaturesForClass(importedClass, pkg.Classes, map[*ClassDecl]bool{})
			context.StaticMethodSignatures[key] = staticMethodSignaturesForClass(importedClass, pkg.Classes, map[*ClassDecl]bool{})
		}
	}
	return nil
}

func globalValueTypesForFile(file *File) map[string]string {
	result := map[string]string{}
	if file == nil {
		return result
	}
	for _, declaration := range file.Decls {
		switch value := declaration.(type) {
		case *ValueDecl:
			declaredType := ""
			if value.Type != nil {
				if typeName, err := typeNodeSource(value.Type); err == nil {
					declaredType = strings.TrimSpace(typeName)
				}
			}
			for index, name := range value.Names {
				typeName := declaredType
				if typeName == "" && index < len(value.Values) {
					typeName = staticExpressionTypeNode(value.Values[index], constructorContext{}, result)
				}
				if typeName != "" {
					result[name.Text] = strings.TrimSpace(typeName)
				}
			}
		case *MixedDecl:
			collectGlobalValueTypesFromAST(value.GoASTDecls, result)
		case *GoDecl:
			collectGlobalValueTypesFromAST(value.Declarations, result)
		}
	}
	return result
}

func addMethodOverload(overloads *overloadContext, class *ClassDecl, className string) {
	if overloads.ClassMethods == nil {
		overloads.ClassMethods = map[string]map[string]map[int]string{}
	}
	if overloads.ClassMethods[className] == nil {
		overloads.ClassMethods[className] = map[string]map[int]string{}
	}
	interfaceName := className
	if dot := strings.LastIndex(interfaceName, "."); dot >= 0 {
		interfaceName = interfaceName[:dot+1] + "Gpp" + interfaceName[dot+1:]
	} else {
		interfaceName = "Gpp" + interfaceName
	}
	if overloads.ClassMethods[interfaceName] == nil {
		overloads.ClassMethods[interfaceName] = map[string]map[int]string{}
	}

	for _, method := range class.Methods {
		if method.GoName == "" || method.IsStatic {
			continue
		}
		arity, err := parameterCount(methodParametersSource(method))
		if err != nil {
			continue
		}
		if overloads.Methods[method.Name] == nil {
			overloads.Methods[method.Name] = map[int]string{}
		}
		overloads.Methods[method.Name][arity] = method.GoName
		if overloads.ClassMethods[className][method.Name] == nil {
			overloads.ClassMethods[className][method.Name] = map[int]string{}
		}
		overloads.ClassMethods[className][method.Name][arity] = method.GoName
		if overloads.ClassMethods[interfaceName][method.Name] == nil {
			overloads.ClassMethods[interfaceName][method.Name] = map[int]string{}
		}
		overloads.ClassMethods[interfaceName][method.Name][arity] = method.GoName
	}
}

func addFunctionOverloads(context *constructorContext, file *File) error {
	signatures, err := functionSignaturesForFile(file)
	if err != nil {
		return err
	}
	context.FunctionSignatures = signatures
	return configureFunctionOverloads(&context.Overloads, signatures)
}

func astParameterCount(functionType *ast.FuncType) (int, error) {
	if functionType.Params == nil {
		return 0, nil
	}

	count := 0
	for _, field := range functionType.Params.List {
		if len(field.Names) == 0 {
			count++
		} else {
			count += len(field.Names)
		}
	}
	return count, nil
}

func goImports(file *File) ([]*ast.ImportSpec, error) {
	imports := []*ast.ImportSpec{}
	for _, decl := range file.Decls {
		if goDecl, ok := decl.(*GoDecl); ok {
			for _, declaration := range goDecl.Declarations {
				if group, ok := declaration.(*ast.GenDecl); ok && group.Tok == token.IMPORT {
					for _, spec := range group.Specs {
						if importSpec, ok := spec.(*ast.ImportSpec); ok {
							imports = append(imports, importSpec)
						}
					}
				}
			}
			continue
		}
		raw, ok := decl.(*MixedDecl)
		if !ok {
			continue
		}
		// Ordinary Go declarations, including imports, are represented by their
		// Go AST. Other compatibility declarations must not force us to
		// concatenate and reparse executable source just to discover imports.
		for _, declaration := range raw.GoASTDecls {
			if group, ok := declaration.(*ast.GenDecl); ok && group.Tok == token.IMPORT {
				for _, spec := range group.Specs {
					if importSpec, ok := spec.(*ast.ImportSpec); ok {
						imports = append(imports, importSpec)
					}
				}
			}
		}
		if len(raw.GoASTDecls) == 0 {
			tokenImports, err := importSpecsFromTokens(raw.Tokens)
			if err != nil {
				return nil, err
			}
			imports = append(imports, tokenImports...)
		}
	}
	return imports, nil
}

// importSpecsFromTokens extracts ordinary Go import declarations without
// reparsing a compatibility declaration's executable source. A MixedDecl can
// contain GPP syntax (for example default parameters) that Go's parser must
// reject, while its import tokens remain fully unambiguous.
func importSpecsFromTokens(tokens []Token) ([]*ast.ImportSpec, error) {
	imports := []*ast.ImportSpec{}
	for index := 0; index < len(tokens); index++ {
		if tokens[index].Text != "import" {
			continue
		}
		index++
		index = nextSignificantToken(tokens, index)
		if index >= len(tokens) || tokens[index].Text != "(" {
			name, importPath, next, _, ok := sourceImportSpec(tokens, index)
			if !ok {
				return nil, fmt.Errorf("invalid import declaration")
			}
			imports = append(imports, newImportSpec(name, importPath))
			index = next - 1
			continue
		}

		index++
		for {
			index = nextSignificantToken(tokens, index)
			if index >= len(tokens) {
				return nil, fmt.Errorf("unterminated import group")
			}
			if tokens[index].Text == ")" {
				break
			}
			name, importPath, next, _, ok := sourceImportSpec(tokens, index)
			if !ok {
				return nil, fmt.Errorf("invalid import declaration")
			}
			imports = append(imports, newImportSpec(name, importPath))
			index = next
		}
	}
	return imports, nil
}

func importNodesFromTokens(tokens []Token) ([]ImportDecl, error) {
	imports := []ImportDecl{}
	for index := 0; index < len(tokens); index++ {
		if tokens[index].Text != "import" {
			continue
		}
		index = nextSignificantToken(tokens, index+1)
		if index >= len(tokens) {
			return nil, fmt.Errorf("import declaration is missing a path")
		}
		if tokens[index].Text != "(" {
			name, importPath, next, logical, ok := sourceImportSpec(tokens, index)
			if !ok {
				return nil, fmt.Errorf("invalid import declaration")
			}
			declaration, err := tokenImportNode(name, importPath, logical, tokens[index], tokens[next-1])
			if err != nil {
				return nil, err
			}
			imports = append(imports, declaration)
			index = next - 1
			continue
		}

		index++
		for {
			index = nextSignificantToken(tokens, index)
			if index >= len(tokens) {
				return nil, fmt.Errorf("unterminated import group")
			}
			if tokens[index].Text == ")" {
				break
			}
			name, importPath, next, logical, ok := sourceImportSpec(tokens, index)
			if !ok {
				return nil, fmt.Errorf("invalid import declaration")
			}
			declaration, err := tokenImportNode(name, importPath, logical, tokens[index], tokens[next-1])
			if err != nil {
				return nil, err
			}
			imports = append(imports, declaration)
			index = next
		}
	}
	return imports, nil
}

func validateImportNames(file *File) error {
	seen := map[string]bool{}
	for _, imported := range file.Imports {
		name := imported.Alias
		if name == "" {
			name = path.Base(imported.Path)
		}
		if name == "_" || name == "." {
			continue
		}
		if seen[name] {
			return diagnosticAt(file.Name, imported.Span(), fmt.Errorf("%s redeclared in this block", name))
		}
		seen[name] = true
	}
	return nil
}

func tokenImportNode(name *ast.Ident, importPath string, logical bool, startToken, endToken Token) (ImportDecl, error) {
	if importPath == "" {
		return ImportDecl{}, fmt.Errorf("import path cannot be empty")
	}
	if strings.HasPrefix(importPath, "generated/") {
		return ImportDecl{}, fmt.Errorf("generated import paths are internal and cannot be imported directly; use the logical package name")
	}
	alias := ""
	if name != nil {
		alias = name.Name
	}
	return ImportDecl{Alias: alias, Path: importPath, LogicalPackage: logical, SpanValue: Span{
		Start:  startToken.Span.Start,
		End:    endToken.Span.End,
		Line:   startToken.Span.Line,
		Column: startToken.Span.Column,
	}}, nil
}

// sourceImportSpec accepts regular Go import specs and GPP logical imports
// such as `import foo.bar`. Logical imports are normalized to a quoted path
// for semantic analysis and later lowered to the module's generated path.
func sourceImportSpec(tokens []Token, index int) (*ast.Ident, string, int, bool, bool) {
	name, pathIndex, next, ok := importTokenSpec(tokens, index)
	if ok {
		importPath, err := strconv.Unquote(tokens[pathIndex].Text)
		if err != nil {
			return nil, "", next, false, false
		}
		return name, importPath, next, false, true
	}

	index = nextSignificantToken(tokens, index)
	if index >= len(tokens) || tokens[index].Kind != TokenIdentifier {
		return nil, "", index, false, false
	}
	parts := []string{tokens[index].Text}
	index++
	for {
		dot := nextSignificantToken(tokens, index)
		if dot >= len(tokens) || tokens[dot].Text != "." {
			break
		}
		part := nextSignificantToken(tokens, dot+1)
		if part >= len(tokens) || tokens[part].Kind != TokenIdentifier {
			return nil, "", part, false, false
		}
		parts = append(parts, tokens[part].Text)
		index = part + 1
	}
	logical := strings.Join(parts, ".")
	return &ast.Ident{Name: parts[len(parts)-1]}, logical, index, true, true
}

func newImportSpec(name *ast.Ident, importPath string) *ast.ImportSpec {
	return &ast.ImportSpec{Name: name, Path: &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(importPath)}}
}

func nextSignificantToken(tokens []Token, index int) int {
	for index < len(tokens) {
		if tokens[index].Kind != TokenComment && tokens[index].Kind != TokenNewline && tokens[index].Kind != TokenEOF {
			return index
		}
		index++
	}
	return index
}

func importTokenSpec(tokens []Token, index int) (*ast.Ident, int, int, bool) {
	index = nextSignificantToken(tokens, index)
	if index >= len(tokens) {
		return nil, 0, index, false
	}
	if tokens[index].Kind == TokenString {
		return nil, index, index + 1, true
	}
	name := tokens[index].Text
	if tokens[index].Kind != TokenIdentifier && name != "." && name != "_" {
		return nil, 0, index, false
	}
	pathIndex := nextSignificantToken(tokens, index+1)
	if pathIndex >= len(tokens) || tokens[pathIndex].Kind != TokenString {
		return nil, 0, pathIndex, false
	}
	return &ast.Ident{Name: name}, pathIndex, pathIndex + 1, true
}

func logicalPackageForImport(importPath, modulePath string, model *SemanticModel) (string, bool) {
	if _, exists := model.Packages[importPath]; exists {
		return importPath, true
	}
	if logical, ok := officialLogicalPackage(importPath); ok {
		if _, exists := model.Packages[logical]; exists {
			return logical, true
		}
	}
	prefix := modulePath + "/"
	if !strings.HasPrefix(importPath, prefix) {
		return "", false
	}

	relative := strings.TrimPrefix(importPath, prefix)
	logical := strings.ReplaceAll(relative, "/", ".")
	if _, ok := model.Packages[logical]; !ok {
		return "", false
	}

	return logical, true
}

func officialLogicalPackage(importPath string) (string, bool) {
	if !strings.HasPrefix(importPath, "gpp/") {
		return "", false
	}
	return "gpp." + strings.ReplaceAll(strings.TrimPrefix(importPath, "gpp/"), "/", "."), true
}

func validateAmbiguousMemberAccess(model *SemanticModel, pkg *PackageSymbols, class *ClassDecl) error {
	ambiguous, err := ambiguousMembers(model, pkg, class, map[*ClassDecl]map[string][]string{}, map[*ClassDecl]bool{})
	if err != nil {
		return err
	}

	for _, method := range class.Methods {
		member := findAmbiguousThisMemberTokens(methodBodyTokens(method), ambiguous)
		if member == "" {
			continue
		}

		paths := ambiguous[member]
		qualifiers := []string{}
		seen := map[string]bool{}
		for _, memberPath := range paths {
			qualifier := strings.Split(memberPath, ".")[0]
			if !seen[qualifier] {
				seen[qualifier] = true
				qualifiers = append(qualifiers, qualifier)
			}
		}

		access := make([]string, 0, len(qualifiers))
		for _, qualifier := range qualifiers {
			access = append(access, "this."+qualifier+"."+member)
		}

		return classDiagnosticf(class, "ambiguous selector this.%s; qualify as %s", member, strings.Join(access, " or "))
	}

	return nil
}

func validatePrivateInheritedMemberAccess(model *SemanticModel, pkg *PackageSymbols, class *ClassDecl) error {
	privateMembers := map[string]bool{}
	visiting := map[*ClassDecl]bool{}
	var collect func(*ClassDecl) error
	collect = func(current *ClassDecl) error {
		if current == nil || visiting[current] {
			return nil
		}
		visiting[current] = true
		defer delete(visiting, current)
		for _, parentName := range classParentNames(current) {
			parent := pkg.Classes[parentName]
			if parent == nil {
				parent = pkg.ImportedClasses[parentName]
			}
			if parent == nil && model != nil && current.Owner != nil {
				if ownerPackage := model.Packages[current.Owner.Package]; ownerPackage != nil {
					parent = ownerPackage.Classes[parentName]
					if parent == nil {
						parent = ownerPackage.ImportedClasses[parentName]
					}
				}
			}
			if parent == nil {
				continue
			}
			for _, field := range parent.Fields {
				if !memberVisibleToSubclass(field.Name) {
					privateMembers[field.Name] = true
				}
			}
			for _, method := range parent.Methods {
				if !memberVisibleToSubclass(method.Name) {
					privateMembers[method.Name] = true
				}
			}
			if err := collect(parent); err != nil {
				return err
			}
		}
		return nil
	}
	if err := collect(class); err != nil {
		return err
	}
	for _, field := range class.Fields {
		delete(privateMembers, field.Name)
	}
	for _, method := range class.Methods {
		delete(privateMembers, method.Name)
	}
	if len(privateMembers) == 0 {
		return nil
	}
	classTypes := semanticClassLineage(model, pkg, class, map[*ClassDecl]bool{})
	for _, method := range class.Methods {
		typedReceivers := map[string]bool{"this": true}
		for classType := range classTypes {
			typedReceivers[classType] = true
		}
		for _, parameter := range method.ParameterAST {
			if parameter.Name == "" {
				continue
			}
			typeName, err := typeNodeSource(parameter.Type)
			if err == nil && semanticTypeInClassLineage(typeName, classTypes) {
				typedReceivers[parameter.Name] = true
			}
		}
		if member := findPrivateMemberSelectorTokens(methodBodyTokens(method), privateMembers, typedReceivers, classTypes); member != "" {
			return methodDiagnosticf(class, &method, "class %s method %s cannot access private inherited member %s", class.Name, method.Name, member)
		}
	}
	return nil
}

func semanticClassLineage(model *SemanticModel, pkg *PackageSymbols, class *ClassDecl, visiting map[*ClassDecl]bool) map[string]bool {
	result := map[string]bool{}
	var collect func(*ClassDecl)
	collect = func(current *ClassDecl) {
		if current == nil || visiting[current] {
			return
		}
		visiting[current] = true
		defer delete(visiting, current)
		result[current.Name] = true
		for _, parentName := range classParentNames(current) {
			result[parentName] = true
			parent := pkg.Classes[parentName]
			if parent == nil {
				parent = pkg.ImportedClasses[parentName]
			}
			if parent == nil && model != nil && current.Owner != nil {
				if ownerPackage := model.Packages[current.Owner.Package]; ownerPackage != nil {
					parent = ownerPackage.Classes[parentName]
					if parent == nil {
						parent = ownerPackage.ImportedClasses[parentName]
					}
				}
			}
			collect(parent)
		}
	}
	collect(class)
	return result
}

func semanticTypeInClassLineage(typeName string, classTypes map[string]bool) bool {
	typeName = strings.TrimSpace(typeName)
	for strings.HasPrefix(typeName, "*") {
		typeName = strings.TrimSpace(strings.TrimPrefix(typeName, "*"))
	}
	if bracket := strings.IndexByte(typeName, '['); bracket >= 0 {
		typeName = strings.TrimSpace(typeName[:bracket])
	}
	return classTypes[typeName]
}

func findPrivateMemberSelectorTokens(tokens []Token, privateMembers, typedReceivers, classTypes map[string]bool) string {
	for index, token := range tokens {
		if !typedReceivers[token.Text] || token.Kind != TokenIdentifier && token.Kind != TokenKeyword {
			continue
		}
		cursor := index + 1
		for cursor < len(tokens) && (tokens[cursor].Kind == TokenComment || tokens[cursor].Kind == TokenNewline) {
			cursor++
		}
		if cursor >= len(tokens) || tokens[cursor].Text != "." {
			continue
		}
		cursor++
		qualifier := ""
		for cursor < len(tokens) {
			for cursor < len(tokens) && (tokens[cursor].Kind == TokenComment || tokens[cursor].Kind == TokenNewline) {
				cursor++
			}
			if cursor >= len(tokens) || tokens[cursor].Kind != TokenIdentifier {
				break
			}
			member := tokens[cursor].Text
			if privateMembers[member] {
				return member
			}
			if qualifier == "" {
				qualifier = member
			} else {
				qualifier += "." + member
			}
			if !semanticClassTypePrefix(qualifier, classTypes) {
				break
			}
			cursor++
			for cursor < len(tokens) && (tokens[cursor].Kind == TokenComment || tokens[cursor].Kind == TokenNewline) {
				cursor++
			}
			if cursor >= len(tokens) || tokens[cursor].Text != "." {
				break
			}
			cursor++
		}
	}
	return ""
}

func semanticClassTypePrefix(prefix string, classTypes map[string]bool) bool {
	if classTypes[prefix] {
		return true
	}
	for classType := range classTypes {
		if strings.HasPrefix(classType, prefix+".") {
			return true
		}
	}
	return false
}

func ambiguousMembers(model *SemanticModel, pkg *PackageSymbols, class *ClassDecl, cache map[*ClassDecl]map[string][]string, visiting map[*ClassDecl]bool) (map[string][]string, error) {
	members, err := classMembers(model, pkg, class, cache, visiting)
	if err != nil {
		return nil, err
	}

	ambiguous := map[string][]string{}
	for name, paths := range members {
		if len(paths) > 1 && !distinctInheritedMethodOverloads(model, pkg, class, name, paths) {
			ambiguous[name] = paths
		}
	}

	return ambiguous, nil
}

func distinctInheritedMethodOverloads(model *SemanticModel, pkg *PackageSymbols, class *ClassDecl, name string, paths []string) bool {
	seenSignatures := map[string]bool{}
	classes := map[string]*ClassDecl{}
	if pkg != nil {
		for className, candidate := range pkg.Classes {
			classes[className] = candidate
		}
		for className, candidate := range pkg.ImportedClasses {
			classes[className] = candidate
		}
	}
	for _, path := range paths {
		owner, ok := inheritedMemberPathOwner(model, pkg, class, path)
		if !ok {
			return false
		}
		for _, field := range owner.Fields {
			if field.Name == name {
				return false
			}
		}
		foundMethod := false
		for _, method := range owner.Methods {
			if method.Name != name || method.IsStatic {
				continue
			}
			foundMethod = true
			signature := methodIdentityKeyForClass(method, class, classes)
			if seenSignatures[signature] {
				return false
			}
			seenSignatures[signature] = true
		}
		if !foundMethod {
			return false
		}
	}
	return len(seenSignatures) > 1
}

func inheritedMemberPathOwner(model *SemanticModel, pkg *PackageSymbols, class *ClassDecl, path string) (*ClassDecl, bool) {
	for _, parentName := range classParentNames(class) {
		prefix := parentName + "."
		if !strings.HasPrefix(path, prefix) {
			continue
		}
		parent := pkg.Classes[parentName]
		if parent == nil {
			parent = pkg.ImportedClasses[parentName]
		}
		if parent == nil && model != nil && class.Owner != nil {
			if ownerPackage := model.Packages[class.Owner.Package]; ownerPackage != nil {
				parent = ownerPackage.Classes[parentName]
				if parent == nil {
					parent = ownerPackage.ImportedClasses[parentName]
				}
			}
		}
		if parent == nil {
			return nil, false
		}
		remainder := strings.TrimPrefix(path, prefix)
		if !strings.Contains(remainder, ".") {
			return parent, true
		}
		return inheritedMemberPathOwner(model, pkg, parent, remainder)
	}
	return nil, false
}

func classMembers(model *SemanticModel, pkg *PackageSymbols, class *ClassDecl, cache map[*ClassDecl]map[string][]string, visiting map[*ClassDecl]bool) (map[string][]string, error) {
	if members, ok := cache[class]; ok {
		return members, nil
	}
	if visiting[class] {
		return nil, classDiagnosticf(class, "inheritance cycle involving class %s", class.Name)
	}

	visiting[class] = true
	defer delete(visiting, class)

	members := map[string][]string{}
	direct := map[string]bool{}
	for _, field := range class.Fields {
		direct[field.Name] = true
		members[field.Name] = []string{field.Name}
	}
	for _, method := range class.Methods {
		direct[method.Name] = true
		members[method.Name] = []string{method.Name}
	}

	for _, parentName := range classParentNames(class) {
		parent := pkg.Classes[parentName]
		if parent == nil {
			parent = pkg.ImportedClasses[parentName]
		}
		if parent == nil && model != nil && class.Owner != nil {
			if ownerPackage := model.Packages[class.Owner.Package]; ownerPackage != nil {
				parent = ownerPackage.Classes[parentName]
				if parent == nil {
					parent = ownerPackage.ImportedClasses[parentName]
				}
			}
		}
		if parent == nil {
			return nil, fmt.Errorf("class %s has unresolved parent %s", class.Name, parentName)
		}
		parentMembers, err := classMembers(model, pkg, parent, cache, visiting)
		if err != nil {
			return nil, err
		}

		for name, paths := range parentMembers {
			if !classMemberVisibleToSubclass(parent, name) {
				continue
			}
			if direct[name] {
				continue
			}

			for _, memberPath := range paths {
				members[name] = append(
					members[name],
					parentName+"."+memberPath,
				)
			}
		}
	}

	cache[class] = members
	return members, nil
}

// classMemberVisibleToSubclass applies visibility to a directly declared
// member. If the member is inherited, classMembers has already removed
// private declarations from the inherited set.
func classMemberVisibleToSubclass(class *ClassDecl, name string) bool {
	if class == nil {
		return false
	}
	for _, field := range class.Fields {
		if field.Name == name {
			return memberVisibleToSubclass(field.Name)
		}
	}
	for _, method := range class.Methods {
		if method.Name == name {
			return memberVisibleToSubclass(method.Name)
		}
	}
	return true
}

func findAmbiguousThisMember(src string, ambiguous map[string][]string) string {
	for i := 0; i < len(src); {
		switch src[i] {
		case '"', '\'':
			end, err := skipQuoted(src, i, src[i])
			if err != nil {
				return ""
			}
			i = end + 1
			continue
		case '`':
			end := strings.IndexByte(src[i+1:], '`')
			if end < 0 {
				return ""
			}
			i += end + 2
			continue
		case '/':
			if i+1 < len(src) && src[i+1] == '/' {
				end := strings.IndexByte(src[i+2:], '\n')
				if end < 0 {
					return ""
				}
				i += end + 2
				continue
			}
			if i+1 < len(src) && src[i+1] == '*' {
				end := strings.Index(src[i+2:], "*/")
				if end < 0 {
					return ""
				}
				i += end + 4
				continue
			}
		}

		name, n := readIdent(src[i:])
		if n == 0 {
			i++
			continue
		}
		if name == "this" {
			dot := skipSpace(src, i+n)
			if dot < len(src) && src[dot] == '.' {
				member, memberLength := readIdent(src[dot+1:])
				if memberLength > 0 {
					if _, ok := ambiguous[member]; ok {
						return member
					}
				}
			}
		}
		i += n
	}

	return ""
}

func findAmbiguousThisMemberTokens(tokens []Token, ambiguous map[string][]string) string {
	for index := 0; index < len(tokens); index++ {
		if tokens[index].Text != "this" || (tokens[index].Kind != TokenIdentifier && tokens[index].Kind != TokenKeyword) {
			continue
		}
		memberIndex := index + 1
		for memberIndex < len(tokens) && (tokens[memberIndex].Kind == TokenComment || tokens[memberIndex].Kind == TokenNewline) {
			memberIndex++
		}
		if memberIndex >= len(tokens) || (tokens[memberIndex].Text != "." && tokens[memberIndex].Text != "?.") {
			continue
		}
		memberIndex++
		for memberIndex < len(tokens) && (tokens[memberIndex].Kind == TokenComment || tokens[memberIndex].Kind == TokenNewline) {
			memberIndex++
		}
		if memberIndex < len(tokens) {
			member := tokens[memberIndex].Text
			if _, ok := ambiguous[member]; ok && (tokens[memberIndex].Kind == TokenIdentifier || tokens[memberIndex].Kind == TokenKeyword) {
				return member
			}
		}
	}
	return ""
}
