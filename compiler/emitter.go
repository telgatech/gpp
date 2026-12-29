package compiler

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	htmltemplate "html/template"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func Emit(file *File) ([]byte, error) {
	return EmitWithOptions(file, CompileOptions{})
}

func EmitWithOptions(file *File, options CompileOptions) ([]byte, error) {
	atExit, err := validateAtExit(&Program{Files: []*File{file}})
	if err != nil {
		return nil, err
	}
	model, err := ResolveProgram(&Program{Files: []*File{file}})
	if err != nil {
		return nil, err
	}
	addDefaultObjectMethods(model)
	model, err = ResolveProgram(&Program{Files: []*File{file}})
	if err != nil {
		return nil, err
	}
	scope, err := annotationScopeForFile(file, model, "")
	if err != nil {
		return nil, err
	}
	if err := validateFileAnnotations(file, model.Packages[file.Package], scope, false); err != nil {
		return nil, err
	}

	context := localConstructorContext(model.Packages[file.Package].Classes)
	for name := range model.Packages[file.Package].Types {
		context.KnownTypes[name] = true
	}
	context.StructConstructors = namedStructConstructors([]*File{file})
	context.Enums = model.Packages[file.Package].Enums
	context.Annotations = model.Packages[file.Package].Annotations
	context.Package = file.Package
	context.AtExit = atExit
	context.Development = options.Development
	context.Templates = model.Packages[file.Package].Templates
	context.Ternary = &ternaryContext{}
	context.Records = newRecordContext()
	context.AvailableImports = map[string]string{}
	context.GlobalValueTypes = globalValueTypesForFile(file)
	if imports, importErr := goImports(file); importErr == nil {
		for _, spec := range imports {
			importPath, unquoteErr := strconv.Unquote(spec.Path.Value)
			if unquoteErr != nil {
				continue
			}
			alias := path.Base(importPath)
			if spec.Name != nil {
				alias = spec.Name.Name
			}
			if alias != "_" && alias != "." {
				context.AvailableImports[alias] = importPath
			}
		}
	}
	for _, class := range model.Packages[file.Package].Classes {
		if class.Owner == file && class.SerializationQualifier != "" {
			context.AvailableImports[class.SerializationQualifier] = "gpp/encoding"
		}
	}
	context.Introspection.Enabled = context.Introspection.Enabled || fileUsesIntrospection(file)
	context.Extensions = extensionMethodsForDeclarations(model.Packages[file.Package].Extensions, "")
	if !options.NoPrelude {
		if err := configurePrelude(&context, true); err != nil {
			return nil, err
		}
	}
	configureNativeExtensionMethods(&context, file)
	if err := addFunctionOverloads(&context, file); err != nil {
		return nil, err
	}
	functionSignatures, err := functionSignaturesForFile(file)
	if err != nil {
		return nil, err
	}
	context.FunctionSignatures = functionSignatures
	configureEnumSignatures(&context)

	code, err := emitFile(file, context)
	if err != nil {
		return nil, diagnosticAt(file.Name, Span{}, err)
	}
	return code, nil
}

type constructorTarget struct {
	Class         *ClassDecl
	Classes       map[string]*ClassDecl
	Qualifier     string
	InterfaceName string
}

type overloadContext struct {
	Functions             map[string]map[int]string
	FunctionTypes         map[string]map[string]string
	NativeFunctionReturns map[string][]string
	Methods               map[string]map[int]string
	MethodTypes           map[string]map[string]string
	ClassMethods          map[string]map[string]map[int]string
	ClassMethodTypes      map[string]map[string]map[string]string
	ClassFieldTypes       map[string]map[string]string
	Classes               map[string]*ClassDecl
	LocalTypes            map[string]string
	CurrentClass          string
}

type constructorContext struct {
	Targets                    map[string]constructorTarget
	KnownTypes                 map[string]bool
	StructConstructors         map[string][]constructorField
	Enums                      map[string]*EnumDecl
	Overloads                  overloadContext
	FunctionSignatures         map[string][]callableSignature
	ImportedFunctionSignatures map[string]map[string][]callableSignature
	MethodSignatures           map[string][]callableSignature
	ClassMethodSignatures      map[string]map[string][]callableSignature
	StaticMethodSignatures     map[string]map[string][]callableSignature
	Records                    *recordContext
	Introspection              *introspectionContext
	Extensions                 []extensionMethod
	PreludeExtensions          []extensionMethod
	PreludeExtensionsNeeded    map[string]bool
	PreludeImports             []string
	EmitPrelude                bool
	EmitPreludeAll             bool
	Annotations                map[string]*AnnotationDecl
	Package                    string
	AtExit                     bool
	ModulePath                 string
	Development                bool
	AvailableImports           map[string]string
	GlobalValueTypes           map[string]string
	Embeds                     []compiledEmbed
	Templates                  map[string]*TemplateDecl
	TemplateNamespaceOwner     bool
	IntrospectionRuntimeImport string
	Exceptions                 *exceptionContext
	Ternary                    *ternaryContext
	GeneratedFilePath          string
	ImportedTypes              map[string]map[string]bool
	ImportedPackageNames       map[string]string
	ImportedPackageTypes       map[string]map[string]bool
	NativeMethods              map[string]map[string]bool
	CurrentClass               string
	CurrentMethod              string
	DeferConstructorLowering   bool
	CurrentResultAST           TypeNode
	CurrentExtensionReceiver   string
	CurrentParameterTypes      map[string]string
	CurrentParameterAST        map[string]TypeNode
	SourceTokenFile            *token.File
	SourceBodyLine             int
	CurrentIntrospectionKinds  map[string]int
	RecordValueTypes           map[string]string
	RecordOnlyLowering         bool
	InterpolationName          string
	StaticSelfSpecializations  *map[string]staticSelfSpecialization
}

func collectGlobalValueTypesFromAST(declarations []ast.Decl, output map[string]string) {
	for _, declaration := range declarations {
		group, ok := declaration.(*ast.GenDecl)
		if !ok || group.Tok != token.VAR {
			continue
		}
		for _, spec := range group.Specs {
			value, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for index, name := range value.Names {
				typeName := ""
				if value.Type != nil {
					typeName = strings.TrimSpace(safeASTTypeName(value.Type))
				} else if index < len(value.Values) {
					typeName = safeASTInitializerTypeName(value.Values[index])
				}
				if typeName != "" {
					output[name.Name] = typeName
				}
			}
		}
	}
}

func safeASTInitializerTypeName(expression ast.Expr) string {
	if address, ok := expression.(*ast.UnaryExpr); ok && address.Op == token.AND {
		if typeName := safeASTTypeName(address.X); typeName != "" {
			return "*" + typeName
		}
	}
	return safeASTTypeName(expression)
}

func (context constructorContext) currentResultText() string {
	if context.CurrentResultAST == nil {
		return ""
	}
	text, err := typeNodeSource(context.CurrentResultAST)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(text)
}

func localConstructorContext(classes map[string]*ClassDecl) constructorContext {
	targets := map[string]constructorTarget{}
	for name, class := range classes {
		targets[name] = constructorTarget{
			Class:         class,
			Classes:       classes,
			InterfaceName: "__gpp_" + name,
		}
	}

	context := constructorContext{
		Targets:    targets,
		KnownTypes: map[string]bool{},
		Enums:      map[string]*EnumDecl{},
		Overloads: overloadContext{
			Functions:             map[string]map[int]string{},
			FunctionTypes:         map[string]map[string]string{},
			NativeFunctionReturns: map[string][]string{},
			Methods:               map[string]map[int]string{},
			MethodTypes:           map[string]map[string]string{},
			ClassMethods:          map[string]map[string]map[int]string{},
			ClassMethodTypes:      map[string]map[string]map[string]string{},
			ClassFieldTypes:       map[string]map[string]string{},
			Classes:               classes,
		},
		FunctionSignatures:        map[string][]callableSignature{},
		MethodSignatures:          map[string][]callableSignature{},
		ClassMethodSignatures:     map[string]map[string][]callableSignature{},
		StaticMethodSignatures:    map[string]map[string][]callableSignature{},
		Introspection:             newIntrospectionContext(classes),
		Exceptions:                &exceptionContext{},
		Annotations:               map[string]*AnnotationDecl{},
		StaticSelfSpecializations: &map[string]staticSelfSpecialization{},
	}

	for _, class := range classes {
		methodSet := methodOverloadsForClass(
			class,
			classes,
			map[*ClassDecl]bool{},
		)
		context.Overloads.ClassMethods[class.Name] = methodSet
		context.Overloads.ClassMethods["__gpp_"+class.Name] = methodSet
		typeSet := methodOverloadTypesForClass(class, classes, map[*ClassDecl]bool{})
		context.Overloads.ClassMethodTypes[class.Name] = typeSet
		context.Overloads.ClassMethodTypes["__gpp_"+class.Name] = typeSet
		fieldTypes := classFieldTypesForClass(class, classes, map[*ClassDecl]bool{})
		context.Overloads.ClassFieldTypes[class.Name] = fieldTypes
		context.Overloads.ClassFieldTypes["__gpp_"+class.Name] = fieldTypes
		context.ClassMethodSignatures[class.Name] = methodSignaturesForClass(
			class,
			classes,
			map[*ClassDecl]bool{},
		)
		context.StaticMethodSignatures[class.Name] = staticMethodSignaturesForClass(
			class,
			classes,
			map[*ClassDecl]bool{},
		)
		for _, method := range class.Methods {
			if method.GoName == "" || method.IsStatic {
				continue
			}
			arity, err := parameterCount(methodParametersSource(method))
			if err != nil {
				continue
			}
			if context.Overloads.Methods[method.Name] == nil {
				context.Overloads.Methods[method.Name] = map[int]string{}
			}
			context.Overloads.Methods[method.Name][arity] = method.GoName
		}
	}

	return context
}

func emitFile(file *File, context constructorContext) ([]byte, error) {
	resolveBracketLiteralCandidates(file, context)
	var out strings.Builder
	if context.Overloads.NativeFunctionReturns == nil {
		context.Overloads.NativeFunctionReturns = nativeFunctionReturnTypes(file)
	}

	fmt.Fprintf(&out, "package %s\n\n", goPackageName(file.Package))
	regexAlias := ""
	if fileUsesRegexpBuiltin(file) {
		regexAlias = regexpBuiltinImportAlias(context.AvailableImports)
		context.AvailableImports[regexAlias] = "regexp"
	}

	interpolationName, needsFmtImport, err := interpolationImport(file)
	if err != nil {
		return nil, err
	}
	context.InterpolationName = interpolationName
	if tokenSequence(file.Tokens, "struct", "(") || tokenSequence(file.Tokens, "let") {
		if err := prepareRecordContextAST(file, context); err != nil {
			return nil, err
		}
	}

	declarations, err := emitDeclChunks(file, context, interpolationName)
	if err != nil {
		return nil, err
	}
	specializations, err := emitStaticSelfSpecializationChunks(context, interpolationName)
	if err != nil {
		return nil, err
	}
	declarations = append(declarations, specializations...)
	body, err := renderGeneratedGoChunks(declarations)
	if err != nil {
		return nil, err
	}
	embedImports, embedDefinitions, err := emitEmbedDeclarations(context.Embeds, body)
	if err != nil {
		return nil, err
	}
	embedImportSource, err := formatGoDeclarations(embedImports)
	if err != nil {
		return nil, err
	}
	body = insertAfterImports(body, embedImportSource)
	templateImports, templateDefinitions, err := emitTemplateDeclarations(file, context, body)
	if err != nil {
		return nil, err
	}
	body = insertAfterImports(body, templateImports)
	body = rewriteLogicalPackageImports(body, file.Imports, context.ModulePath)
	if regexAlias != "" {
		sourceKey := file.SourcePath
		if sourceKey == "" {
			sourceKey = file.Name
		}
		body, err = rewriteRegexpBuiltins(body, regexAlias, sourceKey)
		if err != nil {
			return nil, diagnosticAt(file.Name, Span{}, err)
		}
	}
	body = ensureGeneratedImports(body, context)
	body = rewriteOfficialImports(body, context.ModulePath)
	enumErrorAlias, enumNeedsErrorImport := enumErrorImport(file)
	enumJSONAlias, enumNeedsJSONImport := enumJSONImport(file)
	enumDriverAlias, enumNeedsDriverImport := enumDriverImport(file)
	if hasEnumDeclarations(file) && enumNeedsErrorImport {
		body = insertAfterImports(body, fmt.Sprintf("import %s %q\n\n", enumErrorAlias, "errors"))
	}
	if hasEnumDeclarations(file) && enumNeedsJSONImport {
		body = insertAfterImports(body, fmt.Sprintf("import %s %q\n\n", enumJSONAlias, "encoding/json"))
	}
	if hasEnumDeclarations(file) && enumNeedsDriverImport {
		body = insertAfterImports(body, fmt.Sprintf("import %s %q\n\n", enumDriverAlias, "database/sql/driver"))
	}
	if context.Introspection != nil &&
		(len(context.Introspection.Classes) > 0 || len(context.Annotations) > 0 || fileUsesIntrospection(file)) &&
		(context.IntrospectionRuntimeImport != "" &&
			(!context.Introspection.RuntimeEmitted || strings.Contains(body, "gppRuntime."))) {
		body = ensureIntrospectionRuntimeImport(body, context.IntrospectionRuntimeImport)
	}
	if context.EmitPrelude {
		preludeBody, err := emitPreludeExtensions(context, body)
		if err != nil {
			return nil, err
		}
		preludeBody = rewritePreludeImportAliases(preludeBody, body, context.PreludeImports)
		body = prependPreludeImports(body, preludeImportsForBody(preludeBody, context.PreludeImports))
		body = insertAfterImports(body, preludeBody)
	}
	if needsFmtImport {
		body = insertAfterImports(body, "import \"fmt\"\n\n")
	}

	localRuntimeDefinitions := ""
	localRuntimeImports := ""
	if context.Introspection != nil && context.IntrospectionRuntimeImport == "" &&
		(len(context.Introspection.Classes) > 0 || len(context.Annotations) > 0 || fileUsesIntrospection(file)) &&
		!context.Introspection.RuntimeEmitted {
		runtimeImportBody := body
		fmtAlias, reflectAlias, strconvAlias, stringsAlias, imports := defaultObjectRuntimeImports(runtimeImportBody)
		localRuntimeImports = imports
		localRuntimeDefinitions = introspectionRuntimeDefinitionsWithAliases(
			fmtAlias,
			reflectAlias,
			strconvAlias,
			stringsAlias,
		)
	}

	runtimeChunks := make([]generatedGoChunk, 0, len(embedDefinitions)+4)
	for _, declaration := range embedDefinitions {
		runtimeChunks = append(runtimeChunks, generatedGoChunk{declaration: declaration})
	}
	if templateDefinitions != "" {
		runtimeChunks = append(runtimeChunks, generatedSourceChunk(templateDefinitions))
	}
	if (fileHasTernary(file) || fileHasTernary(&File{Source: body})) &&
		(context.Ternary == nil || !context.Ternary.RuntimeEmitted) {
		runtimeChunks = append(runtimeChunks, generatedGoChunk{declaration: ternaryRuntimeDeclaration()})
		if context.Ternary != nil {
			context.Ternary.RuntimeEmitted = true
		}
	}
	if context.Exceptions != nil && !context.Exceptions.RuntimeEmitted &&
		(exceptionRuntimeNeeded(body) || exceptionRuntimeNeeded(templateDefinitions)) {
		runtimeChunks = append(runtimeChunks, generatedSourceChunk(exceptionRuntimeSourceMarker+"\n"+exceptionRuntimeDefinitions()))
		context.Exceptions.RuntimeEmitted = true
	}
	if fileHasSafeAccess(file) {
		runtimeChunks = append(runtimeChunks, generatedGoChunk{declaration: safeAccessRuntimeDeclaration()})
	}
	if context.Records != nil {
		runtimeChunks = append(runtimeChunks, generatedSourceChunk(context.Records.definitions()))
	}
	if context.Introspection != nil && (len(context.Introspection.Classes) > 0 || len(context.Annotations) > 0 || fileUsesIntrospection(file)) &&
		!context.Introspection.RuntimeEmitted {
		if context.IntrospectionRuntimeImport == "" {
			runtimeChunks = append(runtimeChunks, generatedSourceChunk(localRuntimeDefinitions))
		} else {
			runtimeChunks = append(runtimeChunks, generatedSourceChunk(introspectionRuntimeAliases()))
		}
		context.Introspection.RuntimeEmitted = true
	}
	annotationDescriptors := annotationDescriptorDeclarations(file, context)
	for _, declaration := range annotationDescriptors {
		runtimeChunks = append(runtimeChunks, generatedGoChunk{declaration: declaration})
	}
	if len(annotationDescriptors) > 0 {
		runtimeChunks = append(runtimeChunks, generatedSourceChunk("\n"))
	}
	runtimeSource, err := renderGeneratedGoChunks(runtimeChunks)
	if err != nil {
		return nil, err
	}
	declarationsPrefix := localRuntimeImports + runtimeSource
	out.WriteString(insertAfterImports(body, declarationsPrefix))

	generated := out.String()
	generated, err = pruneUnusedImports(generated)
	if err != nil {
		return []byte(generated), err
	}
	result, err := format.Source([]byte(generated))

	if err != nil {
		return []byte(generated), fmt.Errorf(
			"generated invalid Go: %w",
			err,
		)
	}
	result = mapGeneratedSourceLocations(result, context.GeneratedFilePath)

	return result, nil
}

func nativeFunctionReturnTypes(file *File) map[string][]string {
	returns := map[string][]string{}
	ambiguous := map[string]bool{}
	if file == nil {
		return returns
	}
	addFunction := func(name string, results []string) {
		if name == "" || len(results) == 0 || ambiguous[name] {
			return
		}
		for index := range results {
			results[index] = strings.TrimSpace(results[index])
		}
		if previous, exists := returns[name]; exists {
			if !sameOverloadTypes(previous, results) {
				delete(returns, name)
				ambiguous[name] = true
			}
			return
		}
		returns[name] = append([]string(nil), results...)
	}
	add := func(declaration ast.Decl, fileSet *token.FileSet) {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Recv != nil || function.Type == nil || function.Type.Results == nil {
			return
		}
		if fileSet == nil {
			fileSet = token.NewFileSet()
		}
		results := []string{}
		for _, result := range function.Type.Results.List {
			var source strings.Builder
			if err := format.Node(&source, fileSet, result.Type); err != nil {
				continue
			}
			count := len(result.Names)
			if count == 0 {
				count = 1
			}
			for range count {
				results = append(results, strings.TrimSpace(source.String()))
			}
		}
		addFunction(function.Name.Name, results)
	}
	for _, declaration := range file.Decls {
		switch value := declaration.(type) {
		case *FunctionDecl:
			results := []string{}
			for _, result := range value.Method.ResultFieldsAST {
				if result.Type == nil {
					continue
				}
				if typeName, err := typeNodeSource(result.Type); err == nil {
					results = append(results, typeName)
				}
			}
			if len(value.Method.ResultFieldsAST) == 0 && value.Method.ResultAST != nil {
				if typeName, err := typeNodeSource(value.Method.ResultAST); err == nil {
					results = append(results, typeName)
				}
			}
			addFunction(value.Name, results)
		case *GoDecl:
			for _, node := range value.Declarations {
				add(node, value.FileSet)
			}
		case *MixedDecl:
			for _, node := range value.GoASTDecls {
				add(node, value.GoASTFileSet)
			}
		}
	}
	return returns
}

func sameOverloadTypes(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func mergeNativeFunctionReturnTypes(target map[string][]string, ambiguous map[string]bool, incoming map[string][]string) {
	for name, results := range incoming {
		if ambiguous[name] {
			continue
		}
		previous, exists := target[name]
		if !exists {
			target[name] = append([]string(nil), results...)
			continue
		}
		if !sameOverloadTypes(previous, results) {
			delete(target, name)
			ambiguous[name] = true
		}
	}
}

func fileHasTernary(file *File) bool {
	if file == nil {
		return false
	}
	tokens, err := LexSource(file.Name, file.Source)
	if err != nil {
		return false
	}
	for _, token := range tokens {
		if token.Text == "__gppTernary" || token.Text == "?" && token.Kind == TokenPunctuation {
			return true
		}
	}
	return false
}

func ternaryRuntimeDeclaration() ast.Decl {
	return &ast.FuncDecl{
		Name: ast.NewIdent("__gppTernary"),
		Type: &ast.FuncType{
			TypeParams: &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{ast.NewIdent("T")}, Type: ast.NewIdent("any")}}},
			Params: &ast.FieldList{List: []*ast.Field{
				{Names: []*ast.Ident{ast.NewIdent("condition")}, Type: ast.NewIdent("bool")},
				{Names: []*ast.Ident{ast.NewIdent("whenTrue")}, Type: &ast.FuncType{Params: &ast.FieldList{}, Results: &ast.FieldList{List: []*ast.Field{{Type: ast.NewIdent("T")}}}}},
				{Names: []*ast.Ident{ast.NewIdent("whenFalse")}, Type: &ast.FuncType{Params: &ast.FieldList{}, Results: &ast.FieldList{List: []*ast.Field{{Type: ast.NewIdent("T")}}}}},
			}},
			Results: &ast.FieldList{List: []*ast.Field{{Type: ast.NewIdent("T")}}},
		},
		Body: &ast.BlockStmt{List: []ast.Stmt{
			&ast.IfStmt{Cond: ast.NewIdent("condition"), Body: &ast.BlockStmt{List: []ast.Stmt{&ast.ReturnStmt{Results: []ast.Expr{&ast.CallExpr{Fun: ast.NewIdent("whenTrue")}}}}}},
			&ast.ReturnStmt{Results: []ast.Expr{&ast.CallExpr{Fun: ast.NewIdent("whenFalse")}}},
		}},
	}
}

func safeAccessRuntimeDeclaration() ast.Decl {
	return &ast.FuncDecl{
		Name: ast.NewIdent("__gpp_safe"),
		Type: &ast.FuncType{
			TypeParams: &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{ast.NewIdent("R")}, Type: ast.NewIdent("any")}}},
			Params: &ast.FieldList{List: []*ast.Field{
				{Names: []*ast.Ident{ast.NewIdent("isNil")}, Type: ast.NewIdent("bool")},
				{Names: []*ast.Ident{ast.NewIdent("access")}, Type: &ast.FuncType{Params: &ast.FieldList{}, Results: &ast.FieldList{List: []*ast.Field{{Type: ast.NewIdent("R")}}}}},
			}},
			Results: &ast.FieldList{List: []*ast.Field{{Type: ast.NewIdent("R")}}},
		},
		Body: &ast.BlockStmt{List: []ast.Stmt{
			&ast.IfStmt{Cond: ast.NewIdent("isNil"), Body: &ast.BlockStmt{List: []ast.Stmt{
				&ast.DeclStmt{Decl: &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("zero")}, Type: ast.NewIdent("R")}}}},
				&ast.ReturnStmt{Results: []ast.Expr{ast.NewIdent("zero")}},
			}}},
			&ast.ReturnStmt{Results: []ast.Expr{&ast.CallExpr{Fun: ast.NewIdent("access")}}},
		}},
	}
}

func mapGeneratedSourceLocations(source []byte, generatedPath string) []byte {
	lines := bytes.Split(source, []byte("\n"))
	needsMapping := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(string(line))
		if trimmed == exceptionRuntimeSourceMarker || strings.HasPrefix(trimmed, exceptionGeneratedLineMarkerPrefix) {
			needsMapping = true
			break
		}
	}
	if !needsMapping {
		return source
	}
	if generatedPath == "" {
		generatedPath = "gpp-generated-exceptions.go"
	}
	if absolute, err := filepath.Abs(generatedPath); err == nil {
		generatedPath = absolute
	}
	generatedPath = filepath.ToSlash(generatedPath)
	for index, line := range lines {
		trimmed := strings.TrimSpace(string(line))
		generatedMarker := strings.HasPrefix(trimmed, exceptionGeneratedLineMarkerPrefix) &&
			(strings.HasSuffix(trimmed, "()") || strings.HasSuffix(trimmed, "();"))
		if trimmed == exceptionRuntimeSourceMarker || generatedMarker {
			lines[index] = []byte(fmt.Sprintf("//line %s:%d", generatedPath, index+2))
		}
	}
	return bytes.Join(lines, []byte("\n"))
}

func emitEmbedDeclarations(embeds []compiledEmbed, body string) ([]ast.Decl, []ast.Decl, error) {
	if len(embeds) == 0 {
		return nil, nil, nil
	}
	embedAlias := generatedImportAlias(body, "gppEmbed")
	needsFS := false
	for _, embed := range embeds {
		if embed.Directory {
			needsFS = true
			break
		}
	}
	fsAlias := ""
	if needsFS {
		fsAlias = generatedImportAlias(body, "gppFS")
	}

	imports := []ast.Decl{generatedImportDecl(embedAlias, "embed")}
	if needsFS {
		imports = append(imports, generatedImportDecl(fsAlias, "io/fs"))
	}

	embedFSType := &ast.CompositeLit{Type: &ast.SelectorExpr{X: ast.NewIdent(embedAlias), Sel: ast.NewIdent("FS")}}
	definitions := []ast.Decl{&ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("_")}, Values: []ast.Expr{embedFSType}}}}}
	for _, embed := range embeds {
		if !embed.Directory {
			definitions = append(definitions, generatedEmbedVariable(embed.Path, embed.Name, &ast.ArrayType{Elt: ast.NewIdent("byte")}))
			continue
		}
		internal := "__gppEmbed_" + embed.Name
		embedFSType := &ast.SelectorExpr{X: ast.NewIdent(embedAlias), Sel: ast.NewIdent("FS")}
		definitions = append(definitions, generatedEmbedVariable(embed.Path, internal, embedFSType))
		fsType := &ast.SelectorExpr{X: ast.NewIdent(fsAlias), Sel: ast.NewIdent("FS")}
		function := &ast.FuncLit{
			Type: &ast.FuncType{Params: &ast.FieldList{}, Results: &ast.FieldList{List: []*ast.Field{{Type: fsType}}}},
			Body: &ast.BlockStmt{List: []ast.Stmt{
				&ast.AssignStmt{
					Lhs: []ast.Expr{ast.NewIdent("result"), ast.NewIdent("err")}, Tok: token.DEFINE,
					Rhs: []ast.Expr{&ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent(fsAlias), Sel: ast.NewIdent("Sub")}, Args: []ast.Expr{ast.NewIdent(internal), &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(embed.Path)}}}},
				},
				&ast.IfStmt{Cond: &ast.BinaryExpr{X: ast.NewIdent("err"), Op: token.NEQ, Y: ast.NewIdent("nil")}, Body: &ast.BlockStmt{List: []ast.Stmt{&ast.ExprStmt{X: &ast.CallExpr{Fun: ast.NewIdent("panic"), Args: []ast.Expr{ast.NewIdent("err")}}}}}},
				&ast.ReturnStmt{Results: []ast.Expr{ast.NewIdent("result")}},
			}},
		}
		definitions = append(definitions, &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{&ast.ValueSpec{
			Names: []*ast.Ident{ast.NewIdent(embed.Name)}, Type: fsType,
			Values: []ast.Expr{&ast.CallExpr{Fun: function}},
		}}})
	}
	return imports, definitions, nil
}

func generatedImportDecl(alias, importPath string) ast.Decl {
	var name *ast.Ident
	if alias != "" && alias != path.Base(importPath) {
		name = ast.NewIdent(alias)
	}
	return &ast.GenDecl{Tok: token.IMPORT, Specs: []ast.Spec{&ast.ImportSpec{
		Name: name,
		Path: &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(importPath)},
	}}}
}

func generatedEmbedVariable(pattern, name string, typeExpr ast.Expr) ast.Decl {
	directive := &ast.CommentGroup{List: []*ast.Comment{{Slash: token.Pos(1), Text: "//go:embed " + pattern}}}
	return &ast.GenDecl{
		Doc:    directive,
		Tok:    token.VAR,
		TokPos: token.Pos(2),
		Specs: []ast.Spec{&ast.ValueSpec{
			Names: []*ast.Ident{ast.NewIdent(name)},
			Type:  typeExpr,
		}},
	}
}

func formatGoDeclarations(declarations []ast.Decl) (string, error) {
	var output strings.Builder
	fileSet := token.NewFileSet()
	positionFile := fileSet.AddFile("generated.go", fileSet.Base(), 2)
	positionFile.SetLines([]int{0, 1})
	for _, declaration := range declarations {
		if err := format.Node(&output, fileSet, declaration); err != nil {
			return "", err
		}
		output.WriteString("\n\n")
	}
	return output.String(), nil
}

func templateParameterInfos(template *TemplateDecl) ([]parameterInfo, error) {
	if template != nil {
		return parameterInfosFromNodes(template.ParameterAST)
	}
	return nil, nil
}

func emitTemplateDeclarations(file *File, context constructorContext, body string) (string, string, error) {
	var templates []*TemplateDecl
	for _, declaration := range file.Decls {
		template, ok := declaration.(*TemplateDecl)
		if ok {
			templates = append(templates, template)
		}
	}
	if len(templates) == 0 {
		return "", "", nil
	}
	allNames := make([]string, 0, len(context.Templates))
	for name := range context.Templates {
		allNames = append(allNames, name)
	}
	sort.Strings(allNames)
	for _, template := range templates {
		if err := validateTemplateBody(template, allNames, context); err != nil {
			return "", "", err
		}
	}

	htmlAlias := generatedImportAlias(body, "gppHTML")
	ioAlias := generatedImportAlias(body, "gppIO")
	bytesAlias := generatedImportAlias(body, "gppBytes")
	fmtAlias := generatedImportAlias(body, "gppFmt")
	tplAlias := generatedImportAlias(body, "gppTpl")
	runtimeImport := "gpp/tpl"
	if context.ModulePath != "" {
		runtimeImport = context.ModulePath + "/gpp/tpl"
	}
	imports := fmt.Sprintf(
		"import %s %q\nimport %s %q\nimport %s %q\nimport %s %q\nimport %s %q\n\n",
		htmlAlias, "html/template", ioAlias, "io", bytesAlias, "bytes", fmtAlias, "fmt", tplAlias, runtimeImport,
	)

	var definitions strings.Builder
	if context.TemplateNamespaceOwner {
		definitions.WriteString("type __gppTypedTemplateNamespace struct{}\n")
		definitions.WriteString("var TypedTemplates __gppTypedTemplateNamespace\n\n")
	}

	for _, template := range templates {
		parameters, err := templateParameterInfos(template)
		if err != nil {
			return "", "", err
		}
		parameterText := templateParameterText(parameters, context)
		dataExpression := templateDataExpression(parameters)
		managedDevelopment := context.Development && strings.HasSuffix(file.Name, ".gpp.tpl") && file.SourcePath != ""
		packageScope := templatePackageScope(context.ModulePath, context.Package)
		fmt.Fprintf(&definitions, "func __gpp_tpl_static_funcs_%s() %s.FuncMap {\n", template.Name, htmlAlias)
		fmt.Fprintf(&definitions, "\tfunctions := %s.FuncMap{}\n", htmlAlias)
		fmt.Fprintf(&definitions, "\tfor name, function := range %s.Funcs.Snapshot() { functions[name] = function }\n", tplAlias)
		fmt.Fprintf(&definitions, "\tfunctions[\"param\"] = %s.Param\n", tplAlias)
		fmt.Fprintf(&definitions, "\tfunctions[\"body\"] = func(args ...any) (%s.HTML, error) { return \"\", nil }\n", htmlAlias)
		for _, name := range allNames {
			fmt.Fprintf(&definitions, "\tfunctions[%q] = __gpp_tpl_call_%s\n", name, name)
		}
		definitions.WriteString("\treturn functions\n}\n\n")
		fmt.Fprintf(&definitions, "func __gpp_tpl_funcs_%s(params map[string]string) %s.FuncMap {\n", template.Name, htmlAlias)
		fmt.Fprintf(&definitions, "\tfunctions := %s.FuncMap{}\n", htmlAlias)
		fmt.Fprintf(&definitions, "\tfor name, function := range %s.Funcs.Snapshot() { functions[name] = function }\n", tplAlias)
		fmt.Fprintf(&definitions, "\tfunctions[\"param\"] = func(name string) string { return params[name] }\n")
		fmt.Fprintf(&definitions, "\tfunctions[\"body\"] = func(args ...any) (%s.HTML, error) { return \"\", nil }\n", htmlAlias)
		for _, name := range allNames {
			fmt.Fprintf(&definitions, "\tcurrent_%s := %q\n", name, name)
			fmt.Fprintf(&definitions, "\tfunctions[current_%s] = func(args ...any) (%s.HTML, error) { var buffer %s.Buffer; if err := __gpp_tpl_render_%s(&buffer, params, args...); err != nil { return \"\", err }; return %s.HTML(buffer.String()), nil }\n", name, htmlAlias, bytesAlias, name, htmlAlias)
		}
		definitions.WriteString("\treturn functions\n}\n\n")
		fmt.Fprintf(&definitions, "var __gpp_tpl_%s_template *%s.Template\n\n", template.Name, htmlAlias)
		if managedDevelopment {
			fmt.Fprintf(&definitions, "const __gpp_tpl_development_%s = true\n\n", template.Name)
		}
		fmt.Fprintf(&definitions, "func __gpp_tpl_%s(w %s.Writer%s) error {\n", template.Name, ioAlias, parameterText)
		if managedDevelopment && template.Layout == "" {
			fmt.Fprintf(&definitions, "\tif __gpp_tpl_development_%s { return %s.ExecuteIn(%q, w, %q", template.Name, tplAlias, packageScope, template.Name)
			for _, parameter := range parameters {
				fmt.Fprintf(&definitions, ", %s", parameter.Name)
			}
			definitions.WriteString(") }\n")
		}
		if template.Layout != "" {
			fmt.Fprintf(&definitions, "\treturn __gpp_tpl_render_%s(w, map[string]string{}", template.Name)
			for _, parameter := range parameters {
				fmt.Fprintf(&definitions, ", %s", parameter.Name)
			}
			definitions.WriteString(")\n}\n\n")
		} else {
			fmt.Fprintf(&definitions, "\treturn __gpp_tpl_%s_template.Execute(%s, %s)\n}\n\n", template.Name, "w", dataExpression)
		}
		fmt.Fprintf(&definitions, "func __gpp_tpl_execute_%s(w %s.Writer, params map[string]string%s) error {\n", template.Name, ioAlias, parameterText)
		fmt.Fprintf(&definitions, "\tparsed, err := %s.New(%q).Funcs(__gpp_tpl_funcs_%s(params)).Parse(%s)\n", htmlAlias, template.Name, template.Name, strconv.Quote(template.Body))
		definitions.WriteString("\tif err != nil { return err }\n")
		fmt.Fprintf(&definitions, "\treturn parsed.Execute(w, %s)\n}\n\n", dataExpression)
		if templateUsedAsLayout(template.Name, context.Templates) {
			fmt.Fprintf(&definitions, "func __gpp_tpl_execute_%s_with_body(w %s.Writer, params map[string]string, body func(...any) (%s.HTML, error)) error {\n", template.Name, ioAlias, htmlAlias)
			fmt.Fprintf(&definitions, "\tfunctions := __gpp_tpl_funcs_%s(params)\n", template.Name)
			definitions.WriteString("\tfunctions[\"body\"] = body\n")
			fmt.Fprintf(&definitions, "\tparsed, err := %s.New(%q).Funcs(functions).Parse(%s)\n", htmlAlias, template.Name, strconv.Quote(template.Body))
			definitions.WriteString("\tif err != nil { return err }\n")
			fmt.Fprintf(&definitions, "\treturn parsed.Execute(w, %s)\n}\n\n", dataExpression)
		}
		fmt.Fprintf(&definitions, "func __gpp_tpl_render_%s_body(w %s.Writer, params map[string]string, args ...any) error {\n", template.Name, ioAlias)
		if err := emitTemplateArguments(&definitions, template, parameters, context, fmtAlias, true); err != nil {
			return "", "", err
		}
		definitions.WriteString("\treturn __gpp_tpl_execute_")
		definitions.WriteString(template.Name)
		definitions.WriteString("(w, params")
		for _, parameter := range parameters {
			definitions.WriteString(", ")
			definitions.WriteString(parameter.Name)
		}
		definitions.WriteString(")\n")
		definitions.WriteString("}\n\n")
		fmt.Fprintf(&definitions, "func __gpp_tpl_render_%s(w %s.Writer, params map[string]string, args ...any) error {\n", template.Name, ioAlias)
		if template.Layout == "" {
			fmt.Fprintf(&definitions, "\treturn __gpp_tpl_render_%s_body(w, params, args...)\n", template.Name)
		} else {
			fmt.Fprintf(&definitions, "\tvar content %s.Buffer\n", bytesAlias)
			fmt.Fprintf(&definitions, "\tif err := __gpp_tpl_render_%s_body(&content, params, args...); err != nil { return err }\n", template.Name)
			fmt.Fprintf(&definitions, "\treturn __gpp_tpl_execute_%s_with_body(w, params, func(args ...any) (%s.HTML, error) { return %s.HTML(content.String()), nil })\n", template.Layout, htmlAlias, htmlAlias)
		}
		definitions.WriteString("}\n\n")
		fmt.Fprintf(&definitions, "func __gpp_tpl_call_%s(args ...any) (%s.HTML, error) {\n", template.Name, htmlAlias)
		if err := emitTemplateArguments(&definitions, template, parameters, context, fmtAlias, false); err != nil {
			return "", "", err
		}
		definitions.WriteString("\tvar buffer ")
		definitions.WriteString(bytesAlias)
		definitions.WriteString(".Buffer\n")
		definitions.WriteString("\tif err := __gpp_tpl_")
		definitions.WriteString(template.Name)
		definitions.WriteString("(&buffer")
		for _, parameter := range parameters {
			definitions.WriteString(", ")
			definitions.WriteString(parameter.Name)
		}
		definitions.WriteString("); err != nil { return \"\", err }\n")
		fmt.Fprintf(&definitions, "\treturn %s.HTML(buffer.String()), nil\n}\n\n", htmlAlias)
		fmt.Fprintf(&definitions, "func (__gppTypedTemplateNamespace) %s(w %s.Writer%s) error {\n", template.Name, ioAlias, parameterText)
		fmt.Fprintf(&definitions, "\treturn __gpp_tpl_%s(w", template.Name)
		for _, parameter := range parameters {
			fmt.Fprintf(&definitions, ", %s", parameter.Name)
		}
		definitions.WriteString(")\n}\n\n")
		if managedDevelopment {
			fmt.Fprintf(&definitions, "func init() {\n\tparsed, err := %s.New(%q).Funcs(__gpp_tpl_static_funcs_%s()).Parse(%s)\n\tif err != nil { panic(err) }\n\t__gpp_tpl_%s_template = parsed\n\tif err := %s.RegisterManagedIn(%q, %q, %q, %q, __gpp_tpl_render_%s); err != nil { panic(err) }\n}\n\n", htmlAlias, template.Name, template.Name, strconv.Quote(template.Body), template.Name, tplAlias, packageScope, template.Name, templatePath(template), file.SourcePath, template.Name)
		} else {
			fmt.Fprintf(&definitions, "func init() {\n\tparsed, err := %s.New(%q).Funcs(__gpp_tpl_static_funcs_%s()).Parse(%s)\n\tif err != nil { panic(err) }\n\t__gpp_tpl_%s_template = parsed\n\tif err := %s.RegisterIn(%q, %q, %q, __gpp_tpl_render_%s); err != nil { panic(err) }\n}\n\n", htmlAlias, template.Name, template.Name, strconv.Quote(template.Body), template.Name, tplAlias, packageScope, template.Name, templatePath(template), template.Name)
		}
	}
	return imports, definitions.String(), nil
}

func templatePackageScope(modulePath, packageName string) string {
	packagePath := strings.ReplaceAll(strings.TrimSpace(packageName), ".", "/")
	if packagePath == "" || packagePath == "main" {
		return strings.TrimSuffix(strings.TrimSpace(modulePath), "/")
	}
	modulePath = strings.TrimSuffix(strings.TrimSpace(modulePath), "/")
	if modulePath == "" {
		return packagePath
	}
	return modulePath + "/" + strings.TrimPrefix(packagePath, "/")
}

func validateTemplateBody(template *TemplateDecl, names []string, context constructorContext) error {
	functions := htmltemplate.FuncMap{
		"param": func(string) string { return "" },
		"body":  func(...any) (string, error) { return "", nil },
	}
	for _, name := range names {
		functions[name] = func(...any) (string, error) { return "", nil }
	}
	parsed, err := htmltemplate.New(template.Name).Funcs(functions).Parse(template.Body)
	if err != nil {
		return templateBodyParseError(template, err)
	}
	return validateTypedTemplateBody(template, parsed.Tree.Root, context)
}

func templateBodyParseError(template *TemplateDecl, err error) error {
	message := err.Error()
	line := 0
	for _, prefix := range []string{
		"template: " + template.Name + ":",
		"html/template: " + template.Name + ":",
	} {
		if !strings.HasPrefix(message, prefix) {
			continue
		}
		remainder := strings.TrimSpace(strings.TrimPrefix(message, prefix))
		lineText, detail, ok := strings.Cut(remainder, ":")
		if !ok {
			break
		}
		if parsedLine, parseErr := strconv.Atoi(strings.TrimSpace(lineText)); parseErr == nil {
			line = parsedLine
			message = strings.TrimSpace(detail)
		}
		break
	}
	if line > 0 {
		line = template.BodySpan.Line + line - 1
	} else {
		line = template.SourceLine
	}
	column := 1
	if line == template.BodySpan.Line && template.BodySpan.Column > 0 {
		column = template.BodySpan.Column
	}
	return sourceLineError(Span{Line: line, Column: column}, fmt.Errorf("invalid template body: %s", message))
}

func templateUsedAsLayout(name string, templates map[string]*TemplateDecl) bool {
	for _, template := range templates {
		if template.Layout == name {
			return true
		}
	}
	return false
}

func templateParameterText(parameters []parameterInfo, context constructorContext) string {
	if len(parameters) == 0 {
		return ""
	}
	parts := []string{}
	for _, parameter := range parameters {
		parts = append(parts, parameter.Name+" "+transformPolymorphicType(parameter.typeText(), context))
	}
	return ", " + strings.Join(parts, ", ")
}

func templateDataExpression(parameters []parameterInfo) string {
	if len(parameters) == 0 {
		return "nil"
	}
	if len(parameters) == 1 {
		return parameters[0].Name
	}
	var data strings.Builder
	data.WriteString("map[string]any{")
	for _, parameter := range parameters {
		fmt.Fprintf(&data, "%q: %s, ", parameter.Name, parameter.Name)
	}
	data.WriteString("}")
	return data.String()
}

func emitTemplateArguments(out *strings.Builder, template *TemplateDecl, parameters []parameterInfo, context constructorContext, fmtAlias string, render bool) error {
	if render {
		fmt.Fprintf(out, "\tif len(args) != %d { return %s.Errorf(%q) }\n", len(parameters), fmtAlias, "template "+template.Name+" received the wrong number of arguments")
	} else {
		fmt.Fprintf(out, "\tif len(args) != %d { return \"\", %s.Errorf(%q) }\n", len(parameters), fmtAlias, "template "+template.Name+" received the wrong number of arguments")
	}
	for index, parameter := range parameters {
		parameterType := transformPolymorphicType(parameter.typeText(), context)
		if render {
			fmt.Fprintf(out, "\t%s, ok := args[%d].(%s)\n\tif !ok { return %s.Errorf(%q, args[%d]) }\n", parameter.Name, index, parameterType, fmtAlias, "template "+template.Name+" argument "+parameter.Name+" has incompatible type %T", index)
		} else {
			fmt.Fprintf(out, "\t%s, ok := args[%d].(%s)\n\tif !ok { return \"\", %s.Errorf(%q, args[%d]) }\n", parameter.Name, index, parameterType, fmtAlias, "template "+template.Name+" argument "+parameter.Name+" has incompatible type %T", index)
		}
	}
	return nil
}

func templatePath(template *TemplateDecl) string {
	for _, annotation := range template.Annotations {
		if annotation.Name != "Path" && !strings.HasSuffix(annotation.Name, ".Path") {
			continue
		}
		args := annotationArgumentTexts(annotation)
		if len(args) == 1 {
			value, err := strconv.Unquote(strings.TrimSpace(args[0]))
			if err == nil {
				return value
			}
		}
	}
	return ""
}

func transformScopedTemplateCalls(src string, context constructorContext) (string, error) {
	if transformed, handled, err := transformScopedTemplateCallsAST(src, context); handled {
		return transformed, err
	}
	return src, nil
}

type generatedImport struct {
	Alias string
	Path  string
	Start int
	End   int
}

func generatedImports(body string) ([]generatedImport, int, bool) {
	tokens, err := LexSource("generated Go", body)
	if err != nil {
		return nil, 0, false
	}
	imports := []generatedImport{}
	lastEnd := -1
	for index := 0; index < len(tokens); index++ {
		if tokens[index].Text != "import" {
			continue
		}
		start := tokens[index].Span.Start
		next := nextSignificantToken(tokens, index+1)
		if next >= len(tokens) {
			return nil, 0, false
		}
		if tokens[next].Text == "(" {
			close := matchingToken(tokens, next, "(", ")")
			if close < 0 {
				return nil, 0, false
			}
			for cursor := nextSignificantToken(tokens, next+1); cursor < close; {
				name, pathIndex, after, ok := importTokenSpec(tokens, cursor)
				if !ok || after > close {
					return nil, 0, false
				}
				importPath, err := strconv.Unquote(tokens[pathIndex].Text)
				if err != nil {
					return nil, 0, false
				}
				alias := path.Base(importPath)
				if name != nil {
					alias = name.Name
				}
				imports = append(imports, generatedImport{Alias: alias, Path: importPath, Start: start, End: tokens[close].Span.End})
				cursor = nextSignificantToken(tokens, after)
			}
			lastEnd = tokens[close].Span.End
			index = close
			continue
		}
		name, pathIndex, after, ok := importTokenSpec(tokens, next)
		if !ok {
			return nil, 0, false
		}
		importPath, err := strconv.Unquote(tokens[pathIndex].Text)
		if err != nil {
			return nil, 0, false
		}
		alias := path.Base(importPath)
		if name != nil {
			alias = name.Name
		}
		imports = append(imports, generatedImport{Alias: alias, Path: importPath, Start: start, End: tokens[pathIndex].Span.End})
		lastEnd = tokens[pathIndex].Span.End
		index = after - 1
	}
	return imports, lastEnd, true
}

func generatedImportAlias(body, preferred string) string {
	imports, _, ok := generatedImports(body)
	if !ok {
		return preferred
	}
	used := map[string]bool{}
	for _, declaration := range imports {
		used[declaration.Alias] = true
	}
	if !used[preferred] {
		return preferred
	}
	for index := 2; ; index++ {
		candidate := fmt.Sprintf("%s%d", preferred, index)
		if !used[candidate] {
			return candidate
		}
	}
}

func insertAfterImports(body, insertion string) string {
	if insertion == "" {
		return body
	}
	_, lastEnd, ok := generatedImports(body)
	if !ok || lastEnd < 0 {
		return insertion + body
	}
	return body[:lastEnd] + "\n\n" + insertion + body[lastEnd:]
}

func defaultObjectRuntimeImports(body string) (string, string, string, string, string) {
	imports, _, ok := generatedImports(body)
	if !ok {
		return "gppFmt", "gppReflect", "gppStrconv", "gppStrings", "import (\n\tgppFmt \"fmt\"\n\tgppReflect \"reflect\"\n\tgppStrconv \"strconv\"\n\tgppStrings \"strings\"\n)\n\n"
	}

	existingNames := map[string]bool{}
	aliases := map[string]string{}
	for _, spec := range imports {
		existingNames[spec.Alias] = true
		if spec.Alias != "_" && spec.Alias != "." {
			aliases[spec.Path] = spec.Alias
		}
	}

	choose := func(importPath, preferred string) string {
		if alias := aliases[importPath]; alias != "" {
			return alias
		}
		alias := preferred
		for index := 2; existingNames[alias]; index++ {
			alias = fmt.Sprintf("%s%d", preferred, index)
		}
		existingNames[alias] = true
		return alias
	}

	fmtAlias := choose("fmt", "gppFmt")
	reflectAlias := choose("reflect", "gppReflect")
	strconvAlias := choose("strconv", "gppStrconv")
	stringsAlias := choose("strings", "gppStrings")

	runtimeImportPaths := []struct {
		path  string
		alias string
	}{
		{"fmt", fmtAlias},
		{"reflect", reflectAlias},
		{"strconv", strconvAlias},
		{"strings", stringsAlias},
	}
	var output strings.Builder
	for _, item := range runtimeImportPaths {
		if aliases[item.path] != "" {
			continue
		}
		fmt.Fprintf(&output, "\t%s %q\n", item.alias, item.path)
	}
	if output.Len() == 0 {
		return fmtAlias, reflectAlias, strconvAlias, stringsAlias, ""
	}
	return fmtAlias, reflectAlias, strconvAlias, stringsAlias, "import (\n" + output.String() + ")\n\n"
}

func rewriteLogicalPackageImports(body string, imports []ImportDecl, modulePath string) string {
	if modulePath == "" {
		return body
	}
	logicalPaths := map[string]bool{}
	for _, declaration := range imports {
		if declaration.LogicalPackage {
			logicalPaths[declaration.Path] = true
		}
	}
	if len(logicalPaths) == 0 {
		return body
	}
	specs, _, ok := generatedImports(body)
	if !ok {
		return body
	}
	type edit struct {
		start, end int
		text       string
	}
	edits := []edit{}
	for _, spec := range specs {
		if !logicalPaths[spec.Path] {
			continue
		}
		pathText := strconv.Quote(spec.Path)
		offset := strings.Index(body[spec.Start:spec.End], pathText)
		if offset < 0 {
			continue
		}
		start := spec.Start + offset
		logicalPath := strings.ReplaceAll(spec.Path, ".", "/")
		edits = append(edits, edit{start, start + len(pathText), strconv.Quote(modulePath + "/" + logicalPath)})
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].start > edits[j].start })
	for _, change := range edits {
		body = body[:change.start] + change.text + body[change.end:]
	}
	return body
}

func rewriteOfficialImports(body, modulePath string) string {
	if modulePath == "" {
		return body
	}
	imports, _, ok := generatedImports(body)
	if !ok {
		return body
	}
	type edit struct {
		start int
		end   int
		text  string
	}
	edits := []edit{}
	for _, spec := range imports {
		if !strings.HasPrefix(spec.Path, "gpp/") {
			continue
		}
		pathStart := strings.Index(body[spec.Start:spec.End], strconv.Quote(spec.Path))
		if pathStart < 0 {
			continue
		}
		start := spec.Start + pathStart
		end := start + len(strconv.Quote(spec.Path))
		edits = append(edits, edit{start: start, end: end, text: strconv.Quote(modulePath + "/" + spec.Path)})
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].start > edits[j].start })
	for _, change := range edits {
		body = body[:change.start] + change.text + body[change.end:]
	}
	return body
}

func ensureGeneratedImports(body string, context constructorContext) string {
	if len(context.AvailableImports) == 0 {
		return body
	}
	imports, _, ok := generatedImports(body)
	if !ok {
		return body
	}
	existing := map[string]bool{}
	for _, spec := range imports {
		existing[spec.Alias] = true
	}

	aliases := make([]string, 0)
	for alias := range context.AvailableImports {
		if existing[alias] || !containsPackageSelector(body, alias) {
			continue
		}
		aliases = append(aliases, alias)
	}
	if len(aliases) == 0 {
		return body
	}
	sort.Strings(aliases)
	var importBlock strings.Builder
	importBlock.WriteString("import (\n")
	for _, alias := range aliases {
		importPath := context.AvailableImports[alias]
		if alias == path.Base(importPath) {
			fmt.Fprintf(&importBlock, "\t%q\n", importPath)
		} else {
			fmt.Fprintf(&importBlock, "\t%s %q\n", alias, importPath)
		}
	}
	importBlock.WriteString(")\n\n")
	return importBlock.String() + body
}

func containsPackageSelector(body, alias string) bool {
	tokens, err := LexSource("generated Go", body)
	if err != nil {
		return false
	}
	for index := 0; index+2 < len(tokens); index++ {
		if tokens[index].Text == alias && tokens[index+1].Text == "." &&
			(tokens[index+2].Kind == TokenIdentifier || tokens[index+2].Kind == TokenKeyword) {
			return true
		}
	}
	return false
}

// emitSourceDirective attaches a generated declaration to its GPP source
// location. Go's compiler understands these directives and will report
// backend errors against the original source file instead of the generated
// workspace.
func emitSourceDirective(out *strings.Builder, sourcePath string, line int) {
	if sourcePath == "" || line <= 0 {
		return
	}
	sourcePath = filepath.ToSlash(sourcePath)
	fmt.Fprintf(out, "//line %s:%d\n", sourcePath, line)
}

func sourceDirectivePath(file *File) string {
	if file == nil {
		return ""
	}
	sourcePath := file.SourcePath
	if sourcePath == "" {
		sourcePath = file.Name
	}
	if absolute, err := filepath.Abs(sourcePath); err == nil {
		sourcePath = absolute
	}
	return filepath.ToSlash(sourcePath)
}

type generatedGoChunk struct {
	declaration ast.Decl
	context     *constructorContext
	source      string
	sourcePath  string
	sourceLine  int
}

func generatedSourceChunk(source string) generatedGoChunk {
	return generatedGoChunk{source: source}
}

func generatedDeclarationChunk(declaration ast.Decl, file *File, line int, context *constructorContext) generatedGoChunk {
	return generatedGoChunk{
		declaration: declaration,
		context:     context,
		sourcePath:  sourceDirectivePath(file),
		sourceLine:  line,
	}
}

func renderGeneratedGoChunks(chunks []generatedGoChunk) (string, error) {
	var output strings.Builder
	for _, chunk := range chunks {
		if chunk.sourcePath != "" && chunk.sourceLine > 0 {
			emitSourceDirective(&output, chunk.sourcePath, chunk.sourceLine)
		}
		if chunk.declaration != nil {
			if function, ok := chunk.declaration.(*ast.FuncDecl); ok && chunk.context != nil {
				source, _, err := formatDirectFunctionNode(function, *chunk.context)
				if err != nil {
					return "", err
				}
				output.WriteString(source)
			} else {
				source, err := formatGoDeclarations([]ast.Decl{chunk.declaration})
				if err != nil {
					return "", err
				}
				output.WriteString(source)
			}
		} else {
			output.WriteString(chunk.source)
		}
		if output.Len() > 0 && !strings.HasSuffix(output.String(), "\n") {
			output.WriteByte('\n')
		}
	}
	return output.String(), nil
}

// emitDecls is a source adapter retained for emitter-focused callers. The
// compiler's file path uses emitDeclChunks and keeps structured declarations
// as AST nodes until file composition.
func emitDecls(file *File, context constructorContext, interpolationName string) (string, error) {
	chunks, err := emitDeclChunks(file, context, interpolationName)
	if err != nil {
		return "", err
	}
	return renderGeneratedGoChunks(chunks)
}

func emitDeclChunks(file *File, context constructorContext, interpolationName string) ([]generatedGoChunk, error) {
	chunks := make([]generatedGoChunk, 0, len(file.Decls))
	enumErrorAlias, _ := enumErrorImport(file)
	enumJSONAlias, _ := enumJSONImport(file)
	enumDriverAlias, _ := enumDriverImport(file)

	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *EnumDecl:
			declarations, err := emitEnumDecls(d, enumErrorAlias, enumJSONAlias, enumDriverAlias)
			if err != nil {
				return nil, err
			}
			for _, declaration := range declarations {
				chunks = append(chunks, generatedDeclarationChunk(declaration, file, d.SourceLine, nil))
			}

		case *MixedDecl:
			if structured, ok, err := emitStructuredMixedFunctionChunks(file, d, context, interpolationName); err != nil {
				return nil, err
			} else if ok {
				chunks = append(chunks, structured...)
				continue
			}
			if structured, ok, err := emitStructuredMixedFunctions(file, d, context, interpolationName); err != nil {
				return nil, err
			} else if ok {
				chunks = append(chunks, generatedSourceChunk(structured))
				continue
			}
			if structured, ok, err := emitStructuredMixedGoDeclChunks(file, d, context, interpolationName); err != nil {
				return nil, err
			} else if ok {
				chunks = append(chunks, structured...)
				continue
			}
			span := d.SourceSpan
			if span.Line <= 0 || span.Column <= 0 {
				span = Span{Line: d.SourceLine, Column: 1}
			}
			return nil, diagnosticAt(d.SourceFile, span, fmt.Errorf("declaration has no structured AST representation"))

		case *FunctionDecl:
			if err := validateHookCallsFromFunction(d, context); err != nil {
				return nil, err
			}
			// Keep directly lowered functions as Go AST nodes until this output
			// boundary. Functions that need the source-based compatibility passes
			// continue through transformTopLevelDeclSource below.
			if !(d.Name == "main" && file.Package == "main" && context.AtExit) {
				declaration, handled, err := directFunctionDecl(d, context)
				if err != nil {
					return nil, err
				}
				if handled {
					annotationRegistration, err := annotatedFunctionRegistrationSource(d, context)
					if err != nil {
						return nil, err
					}
					functionContext := context
					functionContext.CurrentParameterTypes = parameterTypeMapFromNodes(d.Method.ParameterAST)
					functionContext.CurrentParameterAST = parameterTypeNodeMapFromNodes(d.Method.ParameterAST)
					functionContext.CurrentResultAST = d.Method.ResultAST
					configureSourcePositions(&functionContext, d.Method)
					chunks = append(chunks, generatedDeclarationChunk(declaration, file, d.SourceLine, &functionContext))
					if annotationRegistration != "" {
						chunks = append(chunks, generatedSourceChunk(annotationRegistration))
					}
					continue
				}
			}
			code, err := transformTopLevelDeclSourceFallback(d, context, interpolationName)
			if err != nil {
				return nil, err
			}
			if d.Name == "main" && file.Package == "main" && context.AtExit {
				code, err = injectAtExitDefer(code)
				if err != nil {
					return nil, err
				}
			}
			annotationRegistration, err := annotatedFunctionRegistrationSource(d, context)
			if err != nil {
				return nil, err
			}
			if !strings.HasSuffix(code, "\n") {
				code += "\n"
			}
			chunks = append(chunks, generatedGoChunk{source: code + annotationRegistration, sourcePath: sourceDirectivePath(file), sourceLine: d.SourceLine})

		case *GoDecl:
			structured, err := emitStructuredGoDeclChunks(file, d, context, interpolationName)
			if err != nil {
				return nil, err
			}
			chunks = append(chunks, structured...)

		case *ValueDecl:
			if direct, handled, err := directValueDeclNode(d, context); handled {
				if err != nil {
					return nil, err
				}
				chunks = append(chunks, generatedDeclarationChunk(direct, file, d.SourceLine, nil))
				continue
			}
			source, err := valueDeclASTSource(d)
			if err != nil {
				return nil, err
			}
			code, err := transformGoDeclSource(source, context, interpolationName)
			if err != nil {
				return nil, err
			}
			chunks = append(chunks, generatedGoChunk{source: code, sourcePath: sourceDirectivePath(file), sourceLine: d.SourceLine})

		case *ClassDecl:
			var source strings.Builder
			if err := emitClass(&source, file, d, context, interpolationName); err != nil {
				return nil, err
			}
			chunks = append(chunks, generatedSourceChunk(source.String()))

		case *ExtendDecl:
			structured, err := emitExtensionChunks(file, d, context, interpolationName)
			if err != nil {
				return nil, err
			}
			chunks = append(chunks, structured...)
		}
	}

	return chunks, nil
}

func emitStructuredMixedFunctionChunks(file *File, declaration *MixedDecl, context constructorContext, interpolationName string) ([]generatedGoChunk, bool, error) {
	if file == nil || declaration == nil || declaration.Owner != file || len(declaration.Functions) == 0 || len(declaration.GoASTDecls) == 0 || declaration.GoASTFileSet == nil {
		return nil, false, nil
	}
	type item struct {
		line     int
		order    int
		function *FunctionDecl
		goDecl   ast.Decl
	}
	items := make([]item, 0, len(declaration.Functions)+len(declaration.GoASTDecls))
	order := 0
	for _, function := range declaration.Functions {
		if function == nil {
			continue
		}
		items = append(items, item{line: function.SourceLine, order: order, function: function})
		order++
	}
	for _, node := range declaration.GoASTDecls {
		if node == nil {
			continue
		}
		if _, isFunction := node.(*ast.FuncDecl); isFunction {
			continue
		}
		line := declaration.SourceLine
		if position := declaration.GoASTFileSet.Position(node.Pos()); position.IsValid() && position.Line > 1 {
			line += position.Line - 2
		}
		items = append(items, item{line: line, order: order, goDecl: node})
		order++
	}
	if len(items) == 0 {
		return nil, false, nil
	}
	sort.SliceStable(items, func(left, right int) bool {
		if items[left].line != items[right].line {
			return items[left].line < items[right].line
		}
		return items[left].order < items[right].order
	})
	chunks := make([]generatedGoChunk, 0, len(items))
	for _, current := range items {
		if current.function != nil {
			function := current.function
			if !(function.Name == "main" && file.Package == "main" && context.AtExit) {
				node, handled, err := directFunctionDecl(function, context)
				if err != nil {
					return nil, false, err
				}
				if handled {
					functionContext := context
					functionContext.CurrentParameterTypes = parameterTypeMapFromNodes(function.Method.ParameterAST)
					functionContext.CurrentParameterAST = parameterTypeNodeMapFromNodes(function.Method.ParameterAST)
					functionContext.CurrentResultAST = function.Method.ResultAST
					configureSourcePositions(&functionContext, function.Method)
					chunks = append(chunks, generatedDeclarationChunk(node, file, function.SourceLine, &functionContext))
					registration, err := annotatedFunctionRegistrationSource(function, context)
					if err != nil {
						return nil, false, err
					}
					if registration != "" {
						chunks = append(chunks, generatedSourceChunk(registration))
					}
					continue
				}
			}
			code, err := transformTopLevelDeclSource(function, context, interpolationName)
			if err != nil {
				return nil, false, err
			}
			chunks = append(chunks, generatedGoChunk{source: code, sourcePath: sourceDirectivePath(file), sourceLine: function.SourceLine})
			continue
		}
		if goASTNodeNeedsLowering(current.goDecl, declaration.AnnotationPlacements, context) {
			var source strings.Builder
			if err := format.Node(&source, declaration.GoASTFileSet, current.goDecl); err != nil {
				return nil, false, err
			}
			code, err := transformGoDeclSource(source.String(), context, interpolationName)
			if err != nil {
				return nil, false, err
			}
			chunks = append(chunks, generatedGoChunk{source: code, sourcePath: sourceDirectivePath(file), sourceLine: current.line})
			continue
		}
		chunks = append(chunks, generatedDeclarationChunk(current.goDecl, file, current.line, nil))
	}
	return chunks, true, nil
}

// emitStructuredGoDecls emits ordinary Go declarations from their parsed
// syntax trees. GoDecl retains the AST as the source representation; the
// owning File.Source buffer is only needed for lossless diagnostics and source
// mapping, not to recover executable declaration text during emission.
func emitStructuredGoDecls(file *File, declaration *GoDecl, context constructorContext, interpolationName string) (string, error) {
	chunks, err := emitStructuredGoDeclChunks(file, declaration, context, interpolationName)
	if err != nil {
		return "", err
	}
	return renderGeneratedGoChunks(chunks)
}

func emitStructuredGoDeclChunks(file *File, declaration *GoDecl, context constructorContext, interpolationName string) ([]generatedGoChunk, error) {
	if declaration == nil || len(declaration.Declarations) == 0 {
		return nil, nil
	}
	fileSet := declaration.FileSet
	if fileSet == nil {
		fileSet = token.NewFileSet()
	}
	chunks := make([]generatedGoChunk, 0, len(declaration.Declarations))
	for _, node := range declaration.Declarations {
		if node == nil {
			continue
		}
		line := declaration.SourceLine
		if position := fileSet.Position(node.Pos()); position.IsValid() && position.Line > 1 {
			line += position.Line - 2
		}
		if goDeclNeedsLowering(declaration, node, context) {
			var source strings.Builder
			if err := format.Node(&source, fileSet, node); err != nil {
				return nil, err
			}
			code := source.String()
			transformed, err := transformGoDeclSource(code, context, interpolationName)
			if err != nil {
				return nil, err
			}
			chunks = append(chunks, generatedGoChunk{source: transformed, sourcePath: sourceDirectivePath(file), sourceLine: line})
			continue
		}
		chunks = append(chunks, generatedDeclarationChunk(node, file, line, nil))
	}
	return chunks, nil
}

// emitStructuredMixedGoDecls handles compatibility declarations whose Go
// portion is already represented by go/ast. Formatting those nodes directly
// avoids recovering the declaration from File.Source merely because the
// parser retained a MixedDecl container for annotation/trivia compatibility.
func emitStructuredMixedGoDecls(file *File, declaration *MixedDecl, context constructorContext, interpolationName string) (string, bool, error) {
	chunks, handled, err := emitStructuredMixedGoDeclChunks(file, declaration, context, interpolationName)
	if err != nil || !handled {
		return "", handled, err
	}
	rendered, err := renderGeneratedGoChunks(chunks)
	return rendered, true, err
}

func emitStructuredMixedGoDeclChunks(file *File, declaration *MixedDecl, context constructorContext, interpolationName string) ([]generatedGoChunk, bool, error) {
	if declaration == nil || len(declaration.Functions) > 0 || len(declaration.GoASTDecls) == 0 {
		return nil, false, nil
	}
	fileSet := declaration.GoASTFileSet
	if fileSet == nil {
		fileSet = token.NewFileSet()
	}
	chunks := make([]generatedGoChunk, 0, len(declaration.GoASTDecls))
	for _, node := range declaration.GoASTDecls {
		if node == nil {
			continue
		}
		if goASTNodeNeedsLowering(node, declaration.AnnotationPlacements, context) {
			var source strings.Builder
			if err := format.Node(&source, fileSet, node); err != nil {
				return nil, false, err
			}
			code := source.String()
			transformed, err := transformGoDeclSource(code, context, interpolationName)
			if err != nil {
				return nil, false, err
			}
			chunks = append(chunks, generatedGoChunk{source: transformed, sourcePath: sourceDirectivePath(file), sourceLine: declaration.SourceLine})
			continue
		}
		chunks = append(chunks, generatedDeclarationChunk(node, file, declaration.SourceLine, nil))
	}
	return chunks, true, nil
}

// goDeclNeedsLowering keeps ordinary Go declarations on their existing Go AST
// all the way to the formatting boundary. A GoDecl can still contain
// GPP-compatible syntax that Go's parser accepts as ordinary identifiers or
// calls, so only those concrete markers opt it into the compatibility passes.
func goDeclNeedsLowering(declaration *GoDecl, node ast.Decl, context constructorContext) bool {
	if declaration != nil && len(declaration.AnnotationPlacements) > 0 {
		return true
	}
	if declaration != nil {
		for _, token := range declaration.Tokens {
			switch token.Text {
			case "record", "let", "try", "throw", "??", "?.", "=>":
				return true
			}
		}
		if tokenSequence(declaration.Tokens, "struct", "(") {
			return true
		}
		if tokensNeedInterpolationLowering(declaration.Tokens) {
			return true
		}
	}
	needs := false
	ast.Inspect(node, func(current ast.Node) bool {
		call, ok := current.(*ast.CallExpr)
		if !ok {
			return !needs
		}
		identifier, ok := call.Fun.(*ast.Ident)
		if ok && context.Targets[identifier.Name].Class != nil {
			needs = true
			return false
		}
		if selector, ok := call.Fun.(*ast.SelectorExpr); ok && overloadMethodNeedsLowering(selector.Sel.Name, context.Overloads) {
			needs = true
			return false
		}
		return !needs
	})
	return needs
}

func overloadMethodNeedsLowering(name string, overloads overloadContext) bool {
	for _, methods := range overloads.ClassMethods {
		for _, goName := range methods[name] {
			if goName != "" && goName != name {
				return true
			}
		}
	}
	for _, methods := range overloads.ClassMethodTypes {
		for _, goName := range methods[name] {
			if goName != "" && goName != name {
				return true
			}
		}
	}
	return false
}

// goASTNodeNeedsLowering applies the narrow feature check directly to a single
// Go AST declaration inside a MixedDecl. MixedDecl.Tokens cover the whole
// chunk and may include GPP syntax from a neighboring function; using them
// here would needlessly route otherwise ordinary Go declarations through every
// source compatibility pass. Walking the AST also avoids formatting the node
// merely to lex it again.
func goASTNodeNeedsLowering(node ast.Decl, placements []AnnotationPlacement, context constructorContext) bool {
	if node == nil {
		return false
	}
	if len(placements) > 0 {
		return true
	}
	needs := false
	ast.Inspect(node, func(current ast.Node) bool {
		if needs {
			return false
		}
		switch value := current.(type) {
		case *ast.BasicLit:
			if value.Kind == token.STRING && len(value.Value) >= 2 && value.Value[0] != '`' {
				content := value.Value[1 : len(value.Value)-1]
				needs = interpolationLiteralHasExpression(content) || strings.Contains(content, "{{{{") || strings.Contains(content, "}}}}") || strings.Contains(content, `\{{`)
			}
		case *ast.CallExpr:
			identifier, ok := value.Fun.(*ast.Ident)
			if ok && context.Targets[identifier.Name].Class != nil {
				needs = true
			}
			if selector, ok := value.Fun.(*ast.SelectorExpr); ok && overloadMethodNeedsLowering(selector.Sel.Name, context.Overloads) {
				needs = true
			}
		}
		return !needs
	})
	return needs
}

// emitStructuredMixedFunctions keeps compatibility declarations from sending
// already-parsed top-level functions back through the grouped source rewriter.
// A MixedDecl may still contain a non-function remainder (for example an
// unsupported grouped declaration), so only the exact function spans are
// routed through the structured FunctionDecl path.
func emitStructuredMixedFunctions(file *File, declaration *MixedDecl, context constructorContext, interpolationName string) (string, bool, error) {
	if file == nil || declaration == nil || declaration.Owner != file || len(declaration.Functions) == 0 {
		return "", false, nil
	}
	// parseGoDeclarations succeeds only when the complete mixed chunk is valid
	// ordinary Go after annotation syntax is masked. In that case every
	// non-function declaration already has a real go/ast node, so do not recover
	// it from File.Source. This is especially important for a GPP function next
	// to Go variables/imports: the function body is lowered structurally while
	// the surrounding Go declarations stay structurally owned by go/ast.
	if len(declaration.GoASTDecls) > 0 && declaration.GoASTFileSet != nil {
		type item struct {
			line     int
			order    int
			function *FunctionDecl
			goDecl   ast.Decl
		}
		items := make([]item, 0, len(declaration.Functions)+len(declaration.GoASTDecls))
		order := 0
		for _, function := range declaration.Functions {
			if function == nil {
				continue
			}
			items = append(items, item{line: function.SourceLine, order: order, function: function})
			order++
		}
		for _, node := range declaration.GoASTDecls {
			if node == nil {
				continue
			}
			if _, isFunction := node.(*ast.FuncDecl); isFunction {
				continue
			}
			line := declaration.SourceLine
			if position := declaration.GoASTFileSet.Position(node.Pos()); position.IsValid() && position.Line > 1 {
				line += position.Line - 2
			}
			items = append(items, item{line: line, order: order, goDecl: node})
			order++
		}
		if len(items) > 0 {
			sort.SliceStable(items, func(left, right int) bool {
				if items[left].line != items[right].line {
					return items[left].line < items[right].line
				}
				return items[left].order < items[right].order
			})
			var output strings.Builder
			for _, current := range items {
				if current.function != nil {
					code, err := transformTopLevelDeclSource(current.function, context, interpolationName)
					if err != nil {
						return "", false, err
					}
					emitSourceDirective(&output, sourceDirectivePath(file), current.function.SourceLine)
					output.WriteString(code)
					if !strings.HasSuffix(code, "\n") {
						output.WriteByte('\n')
					}
					continue
				}
				var source strings.Builder
				if err := format.Node(&source, declaration.GoASTFileSet, current.goDecl); err != nil {
					return "", false, err
				}
				code := source.String()
				if goASTNodeNeedsLowering(current.goDecl, declaration.AnnotationPlacements, context) {
					transformed, err := transformGoDeclSource(code, context, interpolationName)
					if err != nil {
						return "", false, err
					}
					code = transformed
				}
				emitSourceDirective(&output, sourceDirectivePath(file), current.line)
				output.WriteString(code)
				if !strings.HasSuffix(code, "\n") {
					output.WriteByte('\n')
				}
			}
			return output.String(), true, nil
		}
	}

	// If the Go parser could not represent the complete mixed chunk, retain the
	// lossless source-span fallback for the unsupported remainder. This branch
	// is compatibility behavior, not the normal AST emission path.
	start := declaration.SourceSpan.Start
	end := declaration.SourceSpan.End
	if start < 0 || end < start || end > len(file.Source) {
		return "", false, nil
	}

	var output strings.Builder
	cursor := start
	for _, function := range declaration.Functions {
		if function == nil || function.SourceSpan.Start < cursor || function.SourceSpan.End < function.SourceSpan.Start || function.SourceSpan.End > end {
			return "", false, nil
		}
		if cursor < function.SourceSpan.Start && strings.TrimSpace(file.Source[cursor:function.SourceSpan.Start]) != "" {
			segment, err := transformGoDeclSource(file.Source[cursor:function.SourceSpan.Start], context, interpolationName)
			if err != nil {
				return "", false, err
			}
			emitSourceDirective(&output, sourceDirectivePath(file), sourceLine(file.Source, cursor))
			output.WriteString(segment)
			if !strings.HasSuffix(segment, "\n") {
				output.WriteByte('\n')
			}
		}

		functionSourceText, err := transformTopLevelDeclSource(function, context, interpolationName)
		if err != nil {
			return "", false, err
		}
		emitSourceDirective(&output, sourceDirectivePath(file), function.SourceLine)
		output.WriteString(functionSourceText)
		if !strings.HasSuffix(functionSourceText, "\n") {
			output.WriteByte('\n')
		}
		cursor = function.SourceSpan.End
	}

	if cursor < end && strings.TrimSpace(file.Source[cursor:end]) != "" {
		segment, err := transformGoDeclSource(file.Source[cursor:end], context, interpolationName)
		if err != nil {
			return "", false, err
		}
		emitSourceDirective(&output, sourceDirectivePath(file), sourceLine(file.Source, cursor))
		output.WriteString(segment)
		if !strings.HasSuffix(segment, "\n") {
			output.WriteByte('\n')
		}
	}
	return output.String(), true, nil
}

func transformGoDeclSource(source string, context constructorContext, interpolationName string) (string, error) {
	code, err := transformInterpolationWithNameChecked(source, interpolationName)
	if err != nil {
		return "", err
	}
	code = stripAnnotationSyntaxPreserve(code)
	code, err = transformEnums(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformImplicitErrorPromotion(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformExceptions(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformLambdas(code, context)
	if err != nil {
		return "", err
	}
	code, err = stripDefaultParameterValues(code)
	if err != nil {
		return "", err
	}
	code, err = transformCallableCalls(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformImplicitErrorPromotion(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformConstructors(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformRecords(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformErrorCoalescing(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformSafeAccess(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformPolymorphicDeclarations(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformIntrospection(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformExtensions(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformOverloads(code, context.Overloads)
	if err != nil {
		return "", err
	}
	code, err = transformScopedTemplateCalls(code, context)
	if err != nil {
		return "", err
	}
	return transformExceptionABIBoundaries(code, context)
}

// transformTopLevelDeclSource is the transitional lowering path for a
// structured FunctionDecl. The declaration and body are already represented
// by FunctionDecl.Method and its BodyAST; this helper is kept isolated so the
// source-rewrite stages can be replaced by AST lowering without reintroducing
// MixedDecl storage.
func transformTopLevelDeclSource(function *FunctionDecl, context constructorContext, interpolationName string) (string, error) {
	if direct, handled, err := directFunctionSource(function, context); handled {
		return direct, err
	}
	return transformTopLevelDeclSourceFallback(function, context, interpolationName)
}

func transformTopLevelDeclSourceFallback(function *FunctionDecl, context constructorContext, interpolationName string) (string, error) {
	source := functionSource(function)
	if err := prepareRecordContextForFunction(function, context); err != nil {
		return "", err
	}
	code, err := transformInterpolationInFunctionSource(source, function, interpolationName)
	if err != nil {
		return "", err
	}
	code = stripAnnotationSyntaxPreserve(code)
	code, err = transformEnums(code, context)
	if err != nil {
		return "", err
	}
	hasExceptionSyntax := blockContainsExceptionSyntax(function.Method.BodyAST)
	lambdaTokens, lambdaLexErr := LexSource("exception lambdas", code)
	lambdasLoweredBeforeExceptions := hasExceptionSyntax && lambdaLexErr == nil && tokenSequence(lambdaTokens, "=>")
	if lambdasLoweredBeforeExceptions {
		code, err = transformLambdas(code, context)
		if err != nil {
			return "", err
		}
	}
	// Preserve local receiver types through callback inference, then lower
	// ordinary extensions before exception lowering wraps try blocks in Go
	// closures that obscure those types.
	code, err = transformExtensionsBeforeExceptions(code, context)
	if err != nil {
		return "", err
	}
	if !hasExceptionSyntax {
		code, err = transformImplicitErrorPromotion(code, context)
		if err != nil {
			return "", err
		}
	}
	if transformed, handled, exceptionErr := transformExceptionMethodBodyAST(code, &function.Method, context); handled {
		if exceptionErr != nil {
			return "", exceptionErr
		}
		code = transformed
	} else {
		code, err = transformExceptions(code, context)
		if err != nil {
			return "", err
		}
	}
	if !lambdasLoweredBeforeExceptions {
		code, err = transformLambdas(code, context)
		if err != nil {
			return "", err
		}
	}
	code, err = stripDefaultParameterValues(code)
	if err != nil {
		return "", err
	}
	code, err = transformCallableCalls(code, context)
	if err != nil {
		return "", rebaseDiagnosticToSource(err, function.SourceFile, function.SourceSpan)
	}
	code, err = transformImplicitErrorPromotion(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformConstructors(code, context)
	if err != nil {
		return "", rebaseDiagnosticToSource(err, function.SourceFile, function.SourceSpan)
	}
	code, err = transformRecords(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformErrorCoalescing(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformSafeAccessInFunctionSource(code, function, context)
	if err != nil {
		return "", err
	}
	code, err = transformSafeAccess(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformPolymorphicDeclarations(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformEnums(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformIntrospectionInFunctionSource(code, context)
	if err != nil {
		return "", err
	}
	code, err = transformExtensions(code, context)
	if err != nil {
		return "", err
	}
	// Overload resolution in a top-level function needs the function's
	// parameter types to distinguish GPP class receivers from unrelated Go
	// selectors (for example, ctx.Text versus ResponseWriter.Write).
	overloadContext := context.Overloads
	overloadContext.LocalTypes = parameterTypeMapFromNodes(function.Method.ParameterAST)
	code, err = transformOverloads(code, overloadContext)
	if err != nil {
		return "", err
	}
	code, err = transformScopedTemplateCalls(code, context)
	if err != nil {
		return "", err
	}
	return transformExceptionABIBoundaries(code, context)
}

func classStructDeclaration(class *ClassDecl, context constructorContext) (*ast.GenDecl, bool, error) {
	if class == nil {
		return nil, false, nil
	}
	typeParameters, err := directTypeParameterFields(class.TypeParamsAST)
	if err != nil {
		return nil, false, err
	}
	fields := make([]*ast.Field, 0, len(class.ParentAST)+len(class.Fields)+2)
	for _, parent := range class.ParentAST {
		parentType, err := goTypeExpr(parent)
		if err != nil {
			return nil, false, nil
		}
		fields = append(fields, &ast.Field{Type: parentType})
	}
	for _, field := range class.Fields {
		fieldType := field.TypeAST
		if fieldType == nil {
			return nil, false, nil
		}
		transformed, ok := transformPolymorphicTypeNode(fieldType, context)
		if !ok || transformed == nil {
			return nil, false, nil
		}
		fieldTypeExpr, err := goTypeExpr(transformed)
		if err != nil {
			return nil, false, nil
		}
		fieldNode := &ast.Field{Names: []*ast.Ident{ast.NewIdent(generatedMemberName(field.Name))}, Type: fieldTypeExpr}
		if tag := strings.Trim(strings.TrimSpace(serializationFieldTag(field.Annotations)), "`"); tag != "" {
			fieldNode.Tag = &ast.BasicLit{Kind: token.STRING, Value: "`" + tag + "`"}
		}
		fields = append(fields, fieldNode)
	}
	if context.Introspection != nil && context.Introspection.Enabled {
		fields = append(fields,
			&ast.Field{Names: []*ast.Ident{ast.NewIdent("GppDynamicClass")}, Type: &ast.StarExpr{X: ast.NewIdent("GppClass")}, Tag: &ast.BasicLit{Kind: token.STRING, Value: "`json:\"-\" yaml:\"-\"`"}},
			&ast.Field{Names: []*ast.Ident{ast.NewIdent("GppDynamicObject")}, Type: ast.NewIdent("any"), Tag: &ast.BasicLit{Kind: token.STRING, Value: "`json:\"-\" yaml:\"-\"`"}},
		)
	}
	return &ast.GenDecl{Tok: token.TYPE, Specs: []ast.Spec{&ast.TypeSpec{
		Name:       ast.NewIdent(class.Name),
		TypeParams: typeParameters,
		Type:       &ast.StructType{Fields: &ast.FieldList{List: fields}},
	}}}, true, nil
}

func emitClass(out *strings.Builder, file *File, class *ClassDecl, context constructorContext, interpolationName string) error {
	classes := classesForClass(context, class)
	for index := range class.Methods {
		method := &class.Methods[index]
		if err := validateHookCallsFromMethod(class, method, classes); err != nil {
			return err
		}
	}
	sourcePath := sourceDirectivePath(file)
	emitSourceDirective(out, sourcePath, class.SourceLine)
	classStruct, handled, err := classStructDeclaration(class, context)
	if err != nil {
		return err
	}
	if handled {
		if err := format.Node(out, token.NewFileSet(), classStruct); err != nil {
			return err
		}
		out.WriteString("\n\n")
	} else {
		classTypeParams, err := goTypeParameterNodesSource(class.TypeParamsAST)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "type %s%s struct {\n", class.Name, classTypeParams)
		for _, parent := range classParentTypeSources(class) {
			fmt.Fprintf(out, "\t%s\n", parent)
		}
		for _, field := range class.Fields {
			fieldType := transformPolymorphicType(fieldTypeSource(field), context)
			fmt.Fprintf(out, "\t%s %s%s\n", generatedMemberName(field.Name), fieldType, serializationFieldTag(field.Annotations))
		}
		if context.Introspection != nil && context.Introspection.Enabled {
			out.WriteString("\tGppDynamicClass *GppClass `json:\"-\" yaml:\"-\"`\n")
			out.WriteString("\tGppDynamicObject any `json:\"-\" yaml:\"-\"`\n")
		}
		out.WriteString("}\n\n")
	}
	if len(class.TypeParamsAST) == 0 {
		gobDeclarations, err := emitGeneratedGobSupport(class, context)
		if err != nil {
			return err
		}
		for _, declaration := range gobDeclarations {
			if err := format.Node(out, token.NewFileSet(), declaration); err != nil {
				return err
			}
			out.WriteString("\n\n")
		}
	}

	methods, err := interfaceMethods(class, classes, map[*ClassDecl]bool{})
	if err != nil {
		return err
	}
	for _, initializer := range classInitializers(class) {
		methods = append(methods, *initializer)
	}
	initializerParents := make(map[*Method][]initializerParentCall)
	for _, initializer := range classInitializers(class) {
		parentCalls, err := initializerParentCalls(class, *initializer, classes, context)
		if err != nil {
			return err
		}
		initializerParents[initializer] = parentCalls
	}

	for _, method := range class.Methods {
		if !method.IsStatic {
			continue
		}
		if method.ContextualSelf && methodHasSelfConstructor(method) {
			// A static method that constructs self must be specialized at each
			// concrete class call site; Go cannot invoke constructors on an
			// unconstrained type parameter.
			continue
		}
		if err := emitStaticMethod(out, sourcePath, class, method, context, interpolationName); err != nil {
			return err
		}
	}

	for methodIndex := range methods {
		method := methods[methodIndex]
		// Initializers are not inherited API methods. The class's own overloads
		// are emitted under generated names and reached through constructor calls.
		if method.Generated && isDefaultObjectMethod(method) {
			if len(class.TypeParamsAST) != 0 {
				continue
			}
			declaration, err := defaultObjectMethodDecl(class, method, context)
			if err != nil {
				return err
			}
			if err := format.Node(out, token.NewFileSet(), declaration); err != nil {
				return err
			}
			out.WriteString("\n\n")
			continue
		}
		if method.InheritedFromGeneric {
			parentName, ok := genericInheritedParentForMethod(class, method, classes)
			if !ok {
				return classDiagnosticf(class, "cannot find generic parent implementation for inherited method %s", method.Name)
			}
			if err := emitInheritedMethod(out, class, parentName, method, context); err != nil {
				return err
			}
			continue
		}
		if parentName, imported := importedParentForMethod(class, method, classes); imported {
			if err := emitInheritedMethod(out, class, parentName, method, context); err != nil {
				return err
			}
			continue
		}
		emitSourceDirective(out, sourcePath, methodSourceLine(method, class))
		methodName := methodOutputName(method)
		exceptionContext := contextForMethod(context, class, method.Name)
		exceptionContext.CurrentResultAST = methodResultTypeNode(method)
		if direct, handled, err := directMethodDecl(class, method, exceptionContext); handled {
			if err != nil {
				return err
			}
			code, _, err := formatDirectFunctionNode(direct, directMethodContext(class, method, exceptionContext))
			if err != nil {
				return err
			}
			out.WriteString(code)
			out.WriteByte('\n')
			continue
		}
		body, err := transformMethodInterpolation(method, interpolationName)
		if err != nil {
			return err
		}
		body, err = transformEnums(body, context)
		if err != nil {
			return err
		}
		body, err = transformImplicitErrorPromotion(body, context)
		if err != nil {
			return err
		}
		if transformed, handled, exceptionErr := transformExceptionMethodBodyAST(body, &method, exceptionContext); handled {
			if exceptionErr != nil {
				return exceptionErr
			}
			body = transformed
		} else {
			body, err = transformExceptions(body, context)
			if err != nil {
				return err
			}
		}
		methodResult, body, err := transformRecordMethodResult(methodResultSource(method), body, contextForMethod(context, class, method.Name))
		if err != nil {
			return err
		}
		parameters, err := transformParameterList(methodParametersSource(method), context)
		if err != nil {
			return err
		}
		fmt.Fprintf(
			out,
			"func (this %s) %s(%s)",
			methodReceiverType(class, method),
			methodName,
			parameters,
		)

		result := transformPolymorphicResultType(strings.TrimSpace(methodResult), context)
		if result != "" {
			fmt.Fprintf(out, " %s", result)
		}

		out.WriteString(" {\n")

		methodContext := context
		methodContext.CurrentClass = class.Name
		methodContext.CurrentMethod = method.Name
		methodContext.CurrentResultAST = methodResultTypeNode(method)
		methodContext.MethodSignatures = context.ClassMethodSignatures[class.Name]
		methodContext.CurrentParameterTypes = parameterTypeMapFromNodes(method.ParameterAST)
		methodContext.CurrentParameterTypes["this"] = "*" + class.Name + typeParameterNames(class.TypeParamsAST)
		body, err = transformLambdas(body, methodContext)
		if err != nil {
			return err
		}
		body, err = transformCallableCalls(body, methodContext)
		if err != nil {
			return err
		}
		body, err = transformImplicitErrorPromotion(body, methodContext)
		if err != nil {
			return err
		}
		body, err = transformConstructors(body, context)
		if err != nil {
			return err
		}
		body, err = transformErrorCoalescing(body, context)
		if err != nil {
			return err
		}
		body, err = transformSafeAccess(body, methodContext)
		if err != nil {
			return err
		}
		body, err = transformPolymorphicDeclarations(body, methodContext)
		if err != nil {
			return err
		}
		body, err = transformEnums(body, methodContext)
		if err != nil {
			return err
		}
		body, err = transformIntrospection(body, methodContext)
		if err != nil {
			return err
		}
		body, err = transformExtensions(body, methodContext)
		if err != nil {
			return err
		}
		body, err = transformErrorCoalescing(body, methodContext)
		if err != nil {
			return err
		}
		methodContext = context
		methodContext.Overloads.Methods = methodOverloadsForClass(
			class,
			classesForClass(context, class),
			map[*ClassDecl]bool{},
		)
		methodContext.Overloads.MethodTypes = methodOverloadTypesForClass(
			class,
			classesForClass(context, class),
			map[*ClassDecl]bool{},
		)
		methodContext.Overloads.CurrentClass = class.Name
		methodContext.Overloads.LocalTypes = parameterTypeMapFromNodes(method.ParameterAST)
		body, err = transformOverloads(body, methodContext.Overloads)
		if err != nil {
			return err
		}
		body, _ = wrapExceptionBoundaryBody(body, methodResult, methodContext)
		body = qualifyImplicitClassFields(body, class, classesForClass(context, class), method)
		body = rewriteProtectedMemberSource(body, class, classesForClass(context, class), method)

		out.WriteString(body)

		out.WriteString("\n}\n\n")
	}

	for _, initializer := range classInitializers(class) {
		parameters, arguments, err := initializerWrapperParameters(*initializer, context)
		if err != nil {
			return err
		}
		methodName := methodOutputName(*initializer)
		helperName := constructorInitializerHelperName(*initializer)
		fmt.Fprintf(out, "func (this *%s) %s(%s) error {\n", class.Name+typeParameterNames(class.TypeParamsAST), helperName, parameters)
		for _, parentCall := range initializerParents[initializer] {
			call := "this." + strings.Join(parentCall.path, ".") + "." + parentCall.helper + "(" + strings.Join(parentCall.arguments, ", ") + ")"
			fmt.Fprintf(out, "\tif err := %s; err != nil { return err }\n", call)
		}
		if strings.TrimSpace(methodResultSource(*initializer)) == "" {
			fmt.Fprintf(out, "\tthis.%s(%s)\n\treturn nil\n", methodName, strings.Join(arguments, ", "))
		} else {
			fmt.Fprintf(out, "\treturn this.%s(%s)\n", methodName, strings.Join(arguments, ", "))
		}
		out.WriteString("}\n\n")
	}

	// Runtime class descriptors describe concrete field and method types. A
	// generic declaration has no concrete Go type until instantiated.
	if len(class.TypeParamsAST) != 0 {
		return nil
	}

	emitSourceDirective(out, sourcePath, class.SourceLine)
	fmt.Fprintf(out, "type __gpp_%s interface {\n", class.Name)
	out.WriteString("\tGppRuntimeClass() *GppClass\n")
	out.WriteString("\tGppRuntimeObject() any\n")
	for _, method := range methods {
		// Go interfaces cannot require generic methods. Keep the method on the
		// concrete generated class, but omit it from the runtime class interface.
		if method.Name == "init" || len(method.TypeParamsAST) > 0 {
			continue
		}
		parameterSource := methodParametersSource(method)
		resultSource := methodResultSource(method)
		if parentName, inherited := importedParentForMethod(class, method, classes); inherited {
			parameterSource = qualifyInheritedMethodTypes(parameterSource, method, parentName, classes, context)
			resultSource = qualifyInheritedMethodTypes(resultSource, method, parentName, classes, context)
		}
		emitSourceDirective(out, sourcePath, methodSourceLine(method, class))
		parameters, err := transformParameterList(parameterSource, context)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "\t%s(%s)", methodOutputName(method), parameters)
		result := transformPolymorphicResultType(strings.TrimSpace(resultSource), context)
		if result != "" {
			fmt.Fprintf(out, " %s", result)
		}
		out.WriteByte('\n')
	}
	out.WriteString("}\n\n")
	fmt.Fprintf(out, "type Gpp%s = __gpp_%s\n\n", class.Name, class.Name)
	fmt.Fprintf(out, "func (this %s) GppRuntimeClass() *GppClass {\n", class.Name)
	if context.Introspection != nil && context.Introspection.Enabled {
		out.WriteString("\tif this.GppDynamicClass != nil { return this.GppDynamicClass }\n")
	}
	fmt.Fprintf(out, "\treturn Gpp%sClass\n}\n\n", class.Name)
	if context.Introspection != nil && context.Introspection.Enabled && len(class.TypeParamsAST) == 0 {
		fmt.Fprintf(out, "func (this *%s) GppCSVClass() *GppClass { return Gpp%sClass }\n\n", class.Name, class.Name)
	}
	fmt.Fprintf(out, "func (this *%s) GppRuntimeObject() any {\n", class.Name)
	out.WriteString("\tif this == nil { return nil }\n")
	if context.Introspection != nil && context.Introspection.Enabled {
		out.WriteString("\tif this.GppDynamicObject != nil { return this.GppDynamicObject }\n")
	}
	out.WriteString("\treturn this\n}\n\n")
	if err := emitClassDescriptor(out, class, classes, context); err != nil {
		return err
	}

	return nil
}

type initializerParentCall struct {
	path      []string
	helper    string
	arguments []string
}

func initializerParentCalls(class *ClassDecl, initializer Method, classes map[string]*ClassDecl, context constructorContext) ([]initializerParentCall, error) {
	if initializerDelegationCall(initializer) != nil {
		if initializerHasSuperInitializerCall(initializer) {
			return nil, methodDiagnosticf(class, &initializer, "an initializer cannot use both this(...) and super(...)")
		}
		return nil, nil
	}
	parents := classParentNames(class)
	if len(parents) == 0 {
		if initializerHasSuperInitializerCall(initializer) {
			return nil, methodDiagnosticf(class, &initializer, "class %s has no parent constructor to call", class.Name)
		}
		return nil, nil
	}
	explicit := map[string]*CallExpr{}
	if initializer.BodyAST != nil {
		seenBody := false
		for _, statement := range initializer.BodyAST.Statements {
			expression, ok := statement.(*ExpressionStmt)
			if !ok {
				if !seenBody {
					seenBody = true
				}
				continue
			}
			call, ok := expression.Expression.(*CallExpr)
			if !ok || !isSuperInitializerCall(call) {
				seenBody = true
				continue
			}
			if seenBody {
				return nil, methodDiagnosticf(class, &initializer, "super(...) constructor calls must appear before the initializer body")
			}
			parentName := ""
			switch callee := call.Callee.(type) {
			case *NameExpr:
				if len(parents) != 1 {
					return nil, methodDiagnosticf(class, &initializer, "use super[Parent](...) to select a parent constructor when the class has multiple parents")
				}
				parentName = parents[0]
			case *IndexExpr:
				base, baseOK := callee.Receiver.(*NameExpr)
				name, nameOK := callee.Index.(*NameExpr)
				if baseOK && base.Name == "super" && nameOK {
					parentName = name.Name
				}
			}
			if parentName == "" || !containsString(parents, parentName) {
				return nil, methodDiagnosticf(class, &initializer, "super constructor call must name a direct parent of %s", class.Name)
			}
			if explicit[parentName] != nil {
				return nil, methodDiagnosticf(class, &initializer, "parent %s constructor is called more than once", parentName)
			}
			explicit[parentName] = call
		}
	}
	if initializerSuperCallCount(initializer) != len(explicit) {
		return nil, methodDiagnosticf(class, &initializer, "super(...) constructor calls must appear before the initializer body")
	}

	context.CurrentClass = class.Name
	context.CurrentMethod = "init"
	context.CurrentParameterTypes = parameterTypeMapFromNodes(initializer.ParameterAST)
	result := make([]initializerParentCall, 0, len(parents))
	for _, parentName := range parents {
		parent := classes[parentName]
		if parent == nil {
			continue
		}
		methods := classInitializers(parent)
		if len(methods) == 0 {
			if explicit[parentName] != nil {
				return nil, methodDiagnosticf(class, &initializer, "parent %s has no init constructor", parentName)
			}
			if err := appendInheritedInitializerCalls(&result, parent, []string{parentName}, classes, context, map[*ClassDecl]bool{}); err != nil {
				return nil, err
			}
			continue
		}
		call := explicit[parentName]
		if call == nil {
			hasZeroArgumentInitializer := false
			for _, method := range methods {
				parameters, parseErr := parameterInfosForMethod(*method)
				if parseErr == nil && requiredParameterCount(callableSignature{Parameters: parameters}) == 0 {
					hasZeroArgumentInitializer = true
					break
				}
			}
			if !hasZeroArgumentInitializer {
				callSyntax := "super(...)"
				if len(parents) > 1 {
					callSyntax = "super[" + parentName + "](...)"
				}
				return nil, methodDiagnosticf(class, &initializer, "parent %s has no zero-argument constructor; call %s to pass its constructor arguments", parentName, callSyntax)
			}
			call = &CallExpr{Callee: &NameExpr{Name: parentName}}
		}
		parentTarget := constructorTarget{Class: parent, Classes: classes}
		resolved, selected, err := resolveClassInitializerCall(call, parentTarget, methods, context)
		if err != nil {
			return nil, methodDiagnosticf(class, &initializer, "parent %s constructor: %v", parentName, err)
		}
		arguments := make([]string, 0, len(resolved))
		for _, source := range resolved {
			argument, parseErr := parseStaticArgumentNode(source)
			if parseErr != nil {
				return nil, parseErr
			}
			argument, parseErr = lowerExceptionExprNode(argument, context)
			if parseErr != nil {
				return nil, parseErr
			}
			formatted, formatErr := expressionNodeSource(argument)
			if formatErr != nil {
				return nil, formatErr
			}
			arguments = append(arguments, formatted)
		}
		result = append(result, initializerParentCall{
			path:      []string{classParentFieldName(parentName)},
			helper:    constructorInitializerHelperName(*selected),
			arguments: arguments,
		})
	}
	return result, nil
}

func initializerHasSuperInitializerCall(initializer Method) bool {
	return initializerSuperCallCount(initializer) > 0
}

func initializerSuperCallCount(initializer Method) int {
	count := 0
	for index, token := range initializer.BodyTokens {
		if token.Text != "super" || index+1 >= len(initializer.BodyTokens) {
			continue
		}
		next := initializer.BodyTokens[index+1].Text
		if next == "(" {
			count++
			continue
		}
		if next == "[" {
			for scan := index + 2; scan+1 < len(initializer.BodyTokens); scan++ {
				if initializer.BodyTokens[scan].Text == "]" && initializer.BodyTokens[scan+1].Text == "(" {
					count++
					break
				}
				if initializer.BodyTokens[scan].Text == ";" || initializer.BodyTokens[scan].Text == "{" {
					break
				}
			}
		}
	}
	return count
}

func appendInheritedInitializerCalls(output *[]initializerParentCall, class *ClassDecl, path []string, classes map[string]*ClassDecl, context constructorContext, visiting map[*ClassDecl]bool) error {
	if class == nil || visiting[class] {
		return nil
	}
	visiting[class] = true
	defer delete(visiting, class)
	for _, parentName := range classParentNames(class) {
		parent := classes[parentName]
		if parent == nil {
			continue
		}
		parentPath := append(append([]string(nil), path...), parentName)
		methods := classInitializers(parent)
		if len(methods) == 0 {
			if err := appendInheritedInitializerCalls(output, parent, parentPath, classes, context, visiting); err != nil {
				return err
			}
			continue
		}
		call := &CallExpr{Callee: &NameExpr{Name: parentName}}
		parentTarget := constructorTarget{Class: parent, Classes: classes}
		resolved, selected, err := resolveClassInitializerCall(call, parentTarget, methods, context)
		if err != nil {
			return fmt.Errorf("parent %s constructor: %w", parentName, err)
		}
		arguments := make([]string, 0, len(resolved))
		for _, source := range resolved {
			argument, parseErr := parseStaticArgumentNode(source)
			if parseErr != nil {
				return parseErr
			}
			argument, parseErr = lowerExceptionExprNode(argument, context)
			if parseErr != nil {
				return parseErr
			}
			formatted, formatErr := expressionNodeSource(argument)
			if formatErr != nil {
				return formatErr
			}
			arguments = append(arguments, formatted)
		}
		*output = append(*output, initializerParentCall{
			path:      parentPath,
			helper:    constructorInitializerHelperName(*selected),
			arguments: arguments,
		})
	}
	return nil
}

func isSuperInitializerCall(call *CallExpr) bool {
	if call == nil {
		return false
	}
	switch callee := call.Callee.(type) {
	case *NameExpr:
		return callee.Name == "super"
	case *IndexExpr:
		base, ok := callee.Receiver.(*NameExpr)
		return ok && base.Name == "super"
	default:
		return false
	}
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func isDefaultObjectMethod(method Method) bool {
	return !method.IsStatic && methodParametersSource(method) == "" && methodResultSource(method) == "string" &&
		(method.Name == "String" || method.Name == "Dump")
}

func methodReceiverType(class *ClassDecl, method Method) string {
	classType := class.Name + typeParameterNames(class.TypeParamsAST)
	if method.Name == "Error" && !method.IsStatic && methodParametersSource(method) == "" && strings.TrimSpace(methodResultSource(method)) == "string" {
		return classType
	}
	return "*" + classType
}

func classInitializers(class *ClassDecl) []*Method {
	if class == nil {
		return nil
	}
	var result []*Method
	for index := range class.Methods {
		if class.Methods[index].Name == "init" && !class.Methods[index].IsStatic {
			result = append(result, &class.Methods[index])
		}
	}
	return result
}

func constructorInitializerHelperName(method Method) string {
	name := methodOutputName(method)
	return "GppInitialize" + strings.TrimPrefix(name, "__gppInit")
}

func initializerParameterNames(method Method) []string {
	parameters, err := parameterInfosForMethod(method)
	if err != nil {
		return nil
	}
	result := make([]string, 0, len(parameters))
	for index, parameter := range parameters {
		name := parameter.Name
		if name == "" {
			name = fmt.Sprintf("__gppInitArg%d", index)
		}
		if _, ok := parameter.TypeAST.(*VariadicType); ok {
			name += "..."
		}
		result = append(result, name)
	}
	return result
}

func initializerWrapperParameters(method Method, context constructorContext) (string, []string, error) {
	parameters, err := parameterInfosForMethod(method)
	if err != nil {
		return "", nil, err
	}
	parts := make([]string, 0, len(parameters))
	arguments := make([]string, 0, len(parameters))
	for index, parameter := range parameters {
		name := parameter.Name
		if name == "" {
			name = fmt.Sprintf("__gppInitArg%d", index)
		}
		typeName := transformPolymorphicType(parameter.typeText(), context)
		parts = append(parts, name+" "+typeName)
		argument := name
		if _, ok := parameter.TypeAST.(*VariadicType); ok {
			argument += "..."
		}
		arguments = append(arguments, argument)
	}
	return strings.Join(parts, ", "), arguments, nil
}

func typeParameterNames(parameters []TypeParameterNode) string {
	if len(parameters) == 0 {
		return ""
	}
	names := make([]string, 0, len(parameters))
	for _, parameter := range parameters {
		names = append(names, parameter.Name)
	}
	return "[" + strings.Join(names, ", ") + "]"
}

func defaultObjectMethodDecl(class *ClassDecl, method Method, context constructorContext) (*ast.FuncDecl, error) {
	pretty := method.Name == "Dump"
	fields, err := constructorFieldsVisibleToClass(class, classesForClass(context, class))
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	for _, field := range fields {
		counts[field.Name]++
	}
	parts := make([]ast.Expr, 0, 2+len(fields)*2)
	opening := class.Name + "{"
	closing := "}"
	if pretty {
		if len(fields) > 0 {
			opening = class.Name + "(\n"
			closing = ")"
		} else {
			opening = class.Name + "()"
			closing = ""
		}
	}
	parts = append(parts, &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(opening)})
	for _, field := range fields {
		name := field.Name
		if counts[name] > 1 && field.Owner != "" {
			name = field.Owner + "." + name
		}
		access := ast.Expr(ast.NewIdent("this"))
		for _, part := range field.Path {
			access = &ast.SelectorExpr{X: access, Sel: ast.NewIdent(classParentFieldName(part))}
		}
		access = &ast.SelectorExpr{X: access, Sel: ast.NewIdent(generatedMemberName(field.Name))}
		if pretty {
			parts = append(parts, &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote("    " + name + ": ")})
		} else {
			if len(parts) > 1 {
				parts = append(parts, &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(", ")})
			}
			parts = append(parts, &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(name + ": ")})
		}
		valueFormatterName := "__gppFormatValue"
		if pretty {
			valueFormatterName = "__gppFormatValuePretty"
		}
		valueFormatter := ast.Expr(ast.NewIdent(valueFormatterName))
		if context.IntrospectionRuntimeImport != "" {
			runtimeFormatterName := "FormatValue"
			if pretty {
				runtimeFormatterName = "FormatValuePretty"
			}
			valueFormatter = &ast.SelectorExpr{X: ast.NewIdent("gppRuntime"), Sel: ast.NewIdent(runtimeFormatterName)}
		}
		formattedValue := &ast.CallExpr{Fun: valueFormatter, Args: []ast.Expr{access}}
		parts = append(parts, formattedValue)
		if pretty {
			parts = append(parts, &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(",\n")})
		}
	}
	parts = append(parts, &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(closing)})
	formatted := parts[0]
	for _, part := range parts[1:] {
		formatted = &ast.BinaryExpr{X: formatted, Op: token.ADD, Y: part}
	}
	return &ast.FuncDecl{
		Recv: &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{ast.NewIdent("this")}, Type: ast.NewIdent(class.Name)}}},
		Name: ast.NewIdent(method.Name),
		Type: &ast.FuncType{Params: &ast.FieldList{}, Results: &ast.FieldList{List: []*ast.Field{{Type: ast.NewIdent("string")}}}},
		Body: &ast.BlockStmt{List: []ast.Stmt{&ast.ReturnStmt{Results: []ast.Expr{formatted}}}},
	}, nil
}

// genericInheritedParentForMethod identifies the direct generic parent whose
// instantiated method is exposed by an inherited wrapper.
func genericInheritedParentForMethod(class *ClassDecl, method Method, classes map[string]*ClassDecl) (string, bool) {
	if classDeclaresMethodResolved(class, method, classes) {
		return "", false
	}
	for parentIndex, parentName := range classParentNames(class) {
		parent := classes[parentName]
		if parent == nil {
			continue
		}
		parentMethods, err := inheritedMethodsForParent(parent, class.ParentAST[parentIndex], classes, map[*ClassDecl]bool{})
		if err != nil {
			continue
		}
		for _, parentMethod := range parentMethods {
			if methodIdentityKeyForClass(parentMethod, class, classes) == methodIdentityKeyForClass(method, class, classes) {
				return parentName, true
			}
		}
	}
	return "", false
}

func importedParentForMethod(class *ClassDecl, method Method, classes map[string]*ClassDecl) (string, bool) {
	if classDeclaresMethodResolved(class, method, classes) {
		return "", false
	}
	for _, parentName := range classParentNames(class) {
		if !strings.Contains(parentName, ".") {
			continue
		}
		parent := classes[parentName]
		if parent == nil {
			continue
		}
		parentMethods, err := interfaceMethods(parent, classes, map[*ClassDecl]bool{})
		if err != nil {
			continue
		}
		for _, parentMethod := range parentMethods {
			if methodIdentityKeyForClass(parentMethod, class, classes) == methodIdentityKeyForClass(method, class, classes) {
				return parentName, true
			}
		}
	}
	return "", false
}

func inheritedMethodsForParent(parent *ClassDecl, parentType TypeNode, classes map[string]*ClassDecl, visiting map[*ClassDecl]bool) ([]Method, error) {
	methods, err := interfaceMethods(parent, classes, visiting)
	if err != nil {
		return nil, err
	}
	substitutions := classTypeSubstitutions(parent, parentType)
	if len(substitutions) == 0 {
		return methods, nil
	}
	for index := range methods {
		methods[index] = substituteMethodTypes(methods[index], substitutions)
		if len(parent.TypeParamsAST) > 0 {
			methods[index].InheritedFromGeneric = true
		}
	}
	return methods, nil
}

func classTypeSubstitutions(class *ClassDecl, instance TypeNode) map[string]TypeNode {
	substitutions := map[string]TypeNode{}
	if class == nil {
		return substitutions
	}
	named, ok := instance.(*NamedType)
	if !ok || len(named.Arguments) != len(class.TypeParamsAST) {
		return substitutions
	}
	for index, parameter := range class.TypeParamsAST {
		substitutions[parameter.Name] = named.Arguments[index]
	}
	return substitutions
}

func substituteMethodTypes(method Method, substitutions map[string]TypeNode) Method {
	if len(substitutions) == 0 {
		return method
	}
	method.ParameterAST = append([]ParameterNode(nil), method.ParameterAST...)
	for index := range method.ParameterAST {
		method.ParameterAST[index].Type = substituteTypeParameters(method.ParameterAST[index].Type, substitutions)
	}
	method.ResultAST = substituteTypeParameters(method.ResultAST, substitutions)
	method.ResultFieldsAST = append([]ParameterNode(nil), method.ResultFieldsAST...)
	for index := range method.ResultFieldsAST {
		method.ResultFieldsAST[index].Type = substituteTypeParameters(method.ResultFieldsAST[index].Type, substitutions)
	}
	method.TypeParamsAST = append([]TypeParameterNode(nil), method.TypeParamsAST...)
	for index := range method.TypeParamsAST {
		method.TypeParamsAST[index].Constraint = substituteTypeParameters(method.TypeParamsAST[index].Constraint, substitutions)
	}
	return method
}

func parameterSignatureKeyFromSource(params string) string {
	parameters, err := parseParameterInfos(params)
	if err != nil {
		return strings.TrimSpace(params)
	}
	parts := make([]string, 0, len(parameters))
	for _, parameter := range parameters {
		parts = append(parts, strings.TrimSpace(parameter.typeText()))
	}
	return strings.Join(parts, ",")
}

func emitInheritedMethod(out *strings.Builder, class *ClassDecl, parentName string, method Method, context constructorContext) error {
	declaration, handled, err := inheritedMethodDecl(class, parentName, method, context)
	if err != nil {
		return err
	}
	if handled {
		if err := format.Node(out, token.NewFileSet(), declaration); err != nil {
			return err
		}
		out.WriteString("\n\n")
		return nil
	}
	return emitInheritedMethodSource(out, class, parentName, method, context)
}

func inheritedMethodDecl(class *ClassDecl, parentName string, method Method, context constructorContext) (*ast.FuncDecl, bool, error) {
	if class == nil || len(method.ParameterAST) == 0 && method.Owner == nil {
		return nil, false, nil
	}
	classes := classesForClass(context, class)
	typeParameters := append([]TypeParameterNode(nil), method.TypeParamsAST...)
	for index := range typeParameters {
		typeParameters[index].Constraint = qualifyInheritedTypeNode(typeParameters[index].Constraint, method, parentName, classes, context)
	}
	parameterNodes := append([]ParameterNode(nil), method.ParameterAST...)
	arguments := make([]ast.Expr, 0, len(parameterNodes))
	variadic := false
	for index := range parameterNodes {
		parameter := &parameterNodes[index]
		parameter.Type = qualifyInheritedTypeNode(parameter.Type, method, parentName, classes, context)
		if parameter.Name == "" {
			parameter.Name = fmt.Sprintf("arg%d", index)
		}
		arguments = append(arguments, ast.NewIdent(parameter.Name))
		if _, isVariadic := parameter.Type.(*VariadicType); isVariadic && index == len(parameterNodes)-1 {
			variadic = true
		}
	}
	resultType := qualifyInheritedTypeNode(methodResultTypeNode(method), method, parentName, classes, context)
	resultFields := append([]ParameterNode(nil), method.ResultFieldsAST...)
	for index := range resultFields {
		resultFields[index].Type = qualifyInheritedTypeNode(resultFields[index].Type, method, parentName, classes, context)
	}

	parameterFields, err := directParameterFields(parameterNodes, context)
	if err != nil {
		return nil, false, nil
	}
	resultFieldsAST, err := directResultFields(resultType, resultFields, context, true)
	if err != nil {
		return nil, false, nil
	}
	typeParameterFields, err := directTypeParameterFields(typeParameters)
	if err != nil {
		return nil, false, nil
	}

	receiverArguments := make([]ast.Expr, 0, len(class.TypeParamsAST))
	for _, parameter := range class.TypeParamsAST {
		receiverArguments = append(receiverArguments, ast.NewIdent(parameter.Name))
	}
	var receiverType ast.Expr = ast.NewIdent(class.Name)
	if len(receiverArguments) == 1 {
		receiverType = &ast.IndexExpr{X: receiverType, Index: receiverArguments[0]}
	} else if len(receiverArguments) > 1 {
		receiverType = &ast.IndexListExpr{X: receiverType, Indices: receiverArguments}
	}
	fieldName := classParentFieldName(parentName)
	parentReceiver := &ast.SelectorExpr{X: ast.NewIdent("this"), Sel: ast.NewIdent(fieldName)}
	parentMethod := ast.Expr(&ast.SelectorExpr{X: parentReceiver, Sel: ast.NewIdent(inheritedParentMethodName(method))})
	if len(typeParameters) == 1 {
		parentMethod = &ast.IndexExpr{X: parentMethod, Index: ast.NewIdent(typeParameters[0].Name)}
	} else if len(typeParameters) > 1 {
		indices := make([]ast.Expr, 0, len(typeParameters))
		for _, parameter := range typeParameters {
			indices = append(indices, ast.NewIdent(parameter.Name))
		}
		parentMethod = &ast.IndexListExpr{X: parentMethod, Indices: indices}
	}
	call := &ast.CallExpr{Fun: parentMethod, Args: arguments}
	if variadic {
		call.Ellipsis = token.Pos(1)
	}
	body := []ast.Stmt{
		&ast.IfStmt{
			Cond: &ast.BinaryExpr{X: &ast.SelectorExpr{X: ast.NewIdent("this"), Sel: ast.NewIdent("GppDynamicObject")}, Op: token.EQL, Y: ast.NewIdent("nil")},
			Body: &ast.BlockStmt{List: []ast.Stmt{&ast.AssignStmt{
				Lhs: []ast.Expr{&ast.SelectorExpr{X: ast.NewIdent("this"), Sel: ast.NewIdent("GppDynamicObject")}},
				Tok: token.ASSIGN,
				Rhs: []ast.Expr{ast.NewIdent("this")},
			}}},
		},
		&ast.AssignStmt{
			Lhs: []ast.Expr{&ast.SelectorExpr{X: parentReceiver, Sel: ast.NewIdent("GppDynamicObject")}},
			Tok: token.ASSIGN,
			Rhs: []ast.Expr{&ast.SelectorExpr{X: ast.NewIdent("this"), Sel: ast.NewIdent("GppDynamicObject")}},
		},
	}
	if resultFieldsAST != nil && len(resultFieldsAST.List) > 0 {
		body = append(body, &ast.ReturnStmt{Results: []ast.Expr{call}})
	} else {
		body = append(body, &ast.ExprStmt{X: call})
	}
	declaration := &ast.FuncDecl{
		Recv: &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{ast.NewIdent("this")}, Type: &ast.StarExpr{X: receiverType}}}},
		Name: ast.NewIdent(methodOutputName(method)),
		Type: &ast.FuncType{
			TypeParams: typeParameterFields,
			Params:     &ast.FieldList{List: parameterFields},
			Results:    resultFieldsAST,
		},
		Body: &ast.BlockStmt{List: body},
	}
	return declaration, true, nil
}

func qualifyInheritedTypeNode(typeNode TypeNode, method Method, parentName string, classes map[string]*ClassDecl, context constructorContext) TypeNode {
	if typeNode == nil {
		return nil
	}
	if method.Owner != nil {
		qualifiers := make([]string, 0)
		for qualifier, packageName := range context.ImportedPackageNames {
			if qualifier != "" && qualifier != "_" && packageName == method.Owner.Package {
				qualifiers = append(qualifiers, qualifier)
			}
		}
		sort.Strings(qualifiers)
		if len(qualifiers) > 0 {
			return qualifyImportedTypeNode(typeNode, qualifiers[0]+".", classes, context.ImportedPackageTypes)
		}
	}
	return qualifyImportedTypeNode(typeNode, parentName, classes, context.ImportedTypes)
}

func emitInheritedMethodSource(out *strings.Builder, class *ClassDecl, parentName string, method Method, context constructorContext) error {
	typeParameters := append([]TypeParameterNode(nil), method.TypeParamsAST...)
	for index := range typeParameters {
		if typeParameters[index].Constraint == nil {
			continue
		}
		constraint, err := typeNodeSource(typeParameters[index].Constraint)
		if err != nil {
			return err
		}
		constraint = qualifyInheritedMethodTypes(constraint, method, parentName, classesForClass(context, class), context)
		typeParameters[index].Constraint = parseTypeText(constraint)
	}
	typeParameterSource, err := goTypeParameterNodesSource(typeParameters)
	if err != nil {
		return err
	}
	parameters, err := parameterInfosForMethod(method)
	if err != nil {
		return err
	}
	parameterParts := make([]string, 0, len(parameters))
	arguments := make([]string, 0, len(parameters))
	for index, parameter := range parameters {
		name := parameter.Name
		if name == "" {
			name = fmt.Sprintf("arg%d", index)
		}
		parameterType := qualifyInheritedMethodTypes(parameter.typeText(), method, parentName, classesForClass(context, class), context)
		parameterParts = append(parameterParts, name+" "+transformPolymorphicType(parameterType, context))
		argument := name
		if strings.HasPrefix(parameter.typeText(), "...") {
			argument += "..."
		}
		arguments = append(arguments, argument)
	}

	methodName := methodOutputName(method)
	resultType := qualifyInheritedMethodTypes(methodResultSource(method), method, parentName, classesForClass(context, class), context)
	result := transformPolymorphicResultType(strings.TrimSpace(resultType), context)
	fieldName := classParentFieldName(parentName)
	fmt.Fprintf(out, "func (this *%s%s) %s%s(%s)", class.Name, typeParameterNames(class.TypeParamsAST), methodName, typeParameterSource, strings.Join(parameterParts, ", "))
	if result != "" {
		fmt.Fprintf(out, " %s", result)
	}
	out.WriteString(" {\n")
	out.WriteString("\tif this.GppDynamicObject == nil {\n")
	out.WriteString("\t\tthis.GppDynamicObject = this\n")
	out.WriteString("\t}\n")
	fmt.Fprintf(out, "\tthis.%s.GppDynamicObject = this.GppDynamicObject\n", fieldName)
	methodTypeArguments := ""
	if len(typeParameters) > 0 {
		names := make([]string, 0, len(typeParameters))
		for _, parameter := range typeParameters {
			names = append(names, parameter.Name)
		}
		methodTypeArguments = "[" + strings.Join(names, ", ") + "]"
	}
	call := fmt.Sprintf("this.%s.%s%s(%s)", fieldName, inheritedParentMethodName(method), methodTypeArguments, strings.Join(arguments, ", "))
	if result != "" {
		fmt.Fprintf(out, "\treturn %s\n", call)
	} else {
		fmt.Fprintf(out, "\t%s\n", call)
	}
	out.WriteString("}\n\n")
	return nil
}

func inheritedParentMethodName(method Method) string {
	if method.ParentGoName != "" {
		return method.ParentGoName
	}
	return methodOutputName(method)
}

func qualifyInheritedMethodTypes(typeName string, method Method, parentName string, classes map[string]*ClassDecl, context constructorContext) string {
	if method.Owner != nil {
		qualifiers := []string{}
		for qualifier, packageName := range context.ImportedPackageNames {
			if qualifier != "" && qualifier != "_" && packageName == method.Owner.Package {
				qualifiers = append(qualifiers, qualifier)
			}
		}
		sort.Strings(qualifiers)
		if len(qualifiers) > 0 {
			qualifier := qualifiers[0]
			for name := range context.ImportedPackageTypes[qualifier] {
				typeName = qualifyImportedTypeIdentifier(typeName, name, qualifier+"."+name)
			}
			return typeName
		}
	}
	return qualifyImportedTypeNames(typeName, parentName, classes, context.ImportedTypes)
}

func qualifyImportedTypeNames(typeName, parentName string, classes map[string]*ClassDecl, importedTypes map[string]map[string]bool) string {
	dot := strings.Index(parentName, ".")
	if dot <= 0 {
		return typeName
	}
	qualifier := parentName[:dot]
	for name := range classes {
		if name == "" {
			continue
		}
		typeName = qualifyImportedTypeIdentifier(typeName, name, qualifier+"."+name)
	}
	for name := range importedTypes[qualifier] {
		typeName = qualifyImportedTypeIdentifier(typeName, name, qualifier+"."+name)
	}
	return typeName
}

func qualifyImportedTypeNode(typeNode TypeNode, parentName string, classes map[string]*ClassDecl, importedTypes map[string]map[string]bool) TypeNode {
	if typeNode == nil {
		return nil
	}
	dot := strings.Index(parentName, ".")
	if dot <= 0 {
		return typeNode
	}
	qualifier := parentName[:dot]
	qualifyName := func(name *NamedType) *NamedType {
		if name == nil {
			return nil
		}
		parts := append([]string(nil), name.Parts...)
		if len(parts) == 1 {
			_, local := classes[parts[0]]
			_, imported := importedTypes[qualifier][parts[0]]
			if local || imported {
				parts = []string{qualifier, parts[0]}
			}
		}
		arguments := make([]TypeNode, len(name.Arguments))
		for index, argument := range name.Arguments {
			arguments[index] = qualifyImportedTypeNode(argument, parentName, classes, importedTypes)
		}
		return &NamedType{Parts: parts, Arguments: arguments, SpanValue: name.SpanValue}
	}
	qualifyList := func(values []TypeNode) []TypeNode {
		result := make([]TypeNode, len(values))
		for index, value := range values {
			result[index] = qualifyImportedTypeNode(value, parentName, classes, importedTypes)
		}
		return result
	}
	switch value := typeNode.(type) {
	case *NamedType:
		return qualifyName(value)
	case *PointerType:
		return &PointerType{Element: qualifyImportedTypeNode(value.Element, parentName, classes, importedTypes), SpanValue: value.SpanValue}
	case *SliceType:
		return &SliceType{Element: qualifyImportedTypeNode(value.Element, parentName, classes, importedTypes), SpanValue: value.SpanValue}
	case *ArrayType:
		return &ArrayType{Length: value.Length, Element: qualifyImportedTypeNode(value.Element, parentName, classes, importedTypes), Ellipsis: value.Ellipsis, SpanValue: value.SpanValue}
	case *MapType:
		return &MapType{Key: qualifyImportedTypeNode(value.Key, parentName, classes, importedTypes), Value: qualifyImportedTypeNode(value.Value, parentName, classes, importedTypes), SpanValue: value.SpanValue}
	case *ChannelType:
		return &ChannelType{Direction: value.Direction, Element: qualifyImportedTypeNode(value.Element, parentName, classes, importedTypes), SpanValue: value.SpanValue}
	case *VariadicType:
		return &VariadicType{Element: qualifyImportedTypeNode(value.Element, parentName, classes, importedTypes), SpanValue: value.SpanValue}
	case *FunctionType:
		parameters := append([]ParameterNode(nil), value.Parameters...)
		for index := range parameters {
			parameters[index].Type = qualifyImportedTypeNode(parameters[index].Type, parentName, classes, importedTypes)
		}
		return &FunctionType{Parameters: parameters, Results: qualifyList(value.Results), SpanValue: value.SpanValue}
	case *StructType:
		fields := append([]StructFieldNode(nil), value.Fields...)
		for index := range fields {
			fields[index].Type = qualifyImportedTypeNode(fields[index].Type, parentName, classes, importedTypes)
		}
		return &StructType{Fields: fields, GPPRecord: value.GPPRecord, SpanValue: value.SpanValue}
	case *InterfaceType:
		interfaceNode := &InterfaceType{Embeds: qualifyList(value.Embeds), Methods: append([]InterfaceMethodNode(nil), value.Methods...), SpanValue: value.SpanValue}
		for index := range interfaceNode.Methods {
			interfaceNode.Methods[index].Signature = qualifyImportedTypeNode(interfaceNode.Methods[index].Signature, parentName, classes, importedTypes)
		}
		return interfaceNode
	case *TupleType:
		return &TupleType{Elements: qualifyList(value.Elements), SpanValue: value.SpanValue}
	case *UnderlyingType:
		return &UnderlyingType{Element: qualifyImportedTypeNode(value.Element, parentName, classes, importedTypes), SpanValue: value.SpanValue}
	case *UnionType:
		return &UnionType{Terms: qualifyList(value.Terms), SpanValue: value.SpanValue}
	default:
		// TokenType is intentionally opaque. The source compatibility path
		// remains responsible for qualifying syntax not represented yet.
		return typeNode
	}
}

func qualifyImportedTypeIdentifier(source, name, replacement string) string {
	var out strings.Builder
	for index := 0; index < len(source); {
		if !isASCIIIdentStart(source[index]) {
			out.WriteByte(source[index])
			index++
			continue
		}
		end := index + 1
		for end < len(source) && isIdentPart(source[end]) {
			end++
		}
		word := source[index:end]
		if word == name && (index == 0 || source[index-1] != '.') {
			out.WriteString(replacement)
		} else {
			out.WriteString(word)
		}
		index = end
	}
	return out.String()
}

func isASCIIIdentStart(value byte) bool {
	return value == '_' || (value >= 'a' && value <= 'z') || (value >= 'A' && value <= 'Z')
}

func transformParameterList(params string, context constructorContext) (string, error) {
	parameters, err := parseParameterInfos(params)
	if err != nil {
		return "", err
	}
	parts := make([]string, 0, len(parameters))
	for _, parameter := range parameters {
		typeName := transformPolymorphicType(parameter.typeText(), context)
		if parameter.Name == "" {
			parts = append(parts, typeName)
		} else {
			parts = append(parts, parameter.Name+" "+typeName)
		}
	}
	return strings.Join(parts, ", "), nil
}

func interfaceMethods(class *ClassDecl, classes map[string]*ClassDecl, visiting map[*ClassDecl]bool) ([]Method, error) {
	methods, _, err := resolveInterfaceMethods(class, classes, visiting)
	return methods, err
}

func resolveInterfaceMethods(class *ClassDecl, classes map[string]*ClassDecl, visiting map[*ClassDecl]bool) ([]Method, map[string]Method, error) {
	if visiting[class] {
		return nil, nil, fmt.Errorf("inheritance cycle involving class %s", class.Name)
	}

	visiting[class] = true
	defer delete(visiting, class)

	methods := []Method{}
	direct := map[string]bool{}
	candidates := map[string]Method{}
	candidateOrder := []string{}
	ambiguous := map[string]Method{}
	for _, method := range class.Methods {
		if method.IsStatic || method.Name == "init" {
			continue
		}
		methods = append(methods, method)
		direct[methodIdentityKeyForClass(method, class, classes)] = true
	}

	for parentIndex, parentName := range classParentNames(class) {
		parent, ok := classes[parentName]
		if !ok {
			return nil, nil, fmt.Errorf(
				"class %s has unresolved parent %s",
				class.Name,
				parentName,
			)
		}

		if parentIndex >= len(class.ParentAST) {
			return nil, nil, fmt.Errorf("class %s has invalid parent type %s", class.Name, parentName)
		}
		parentMethods, parentAmbiguous, err := resolveInterfaceMethods(parent, classes, visiting)
		if err != nil {
			return nil, nil, err
		}
		substitutions := classTypeSubstitutions(parent, class.ParentAST[parentIndex])
		for index := range parentMethods {
			parentMethods[index] = substituteMethodTypes(parentMethods[index], substitutions)
		}
		for _, method := range parentAmbiguous {
			method = substituteMethodTypes(method, substitutions)
			key := methodIdentityKeyForClass(method, class, classes)
			if direct[key] {
				continue
			}
			ambiguous[key] = method
			delete(candidates, key)
		}
		for _, method := range parentMethods {
			// Lowercase methods are private to their declaring class. Keep them
			// in that class's own method set, but do not promote them into a
			// derived class where imported parents would require an inaccessible
			// Go method call.
			if !memberVisibleToSubclass(method.Name) {
				continue
			}
			key := methodIdentityKeyForClass(method, class, classes)
			if direct[key] {
				continue
			}
			if _, conflict := ambiguous[key]; conflict {
				continue
			}
			if _, seen := candidates[key]; seen {
				ambiguous[key] = method
				delete(candidates, key)
				continue
			}
			candidates[key] = method
			candidateOrder = append(candidateOrder, key)
		}
	}

	memberPackage := &PackageSymbols{Classes: classes, ImportedClasses: classes}
	ambiguousMembers, err := ambiguousMembers(nil, memberPackage, class, map[*ClassDecl]map[string][]string{}, map[*ClassDecl]bool{})
	if err != nil {
		return nil, nil, err
	}
	for _, key := range candidateOrder {
		candidate, ok := candidates[key]
		if !ok {
			continue
		}
		if findAmbiguousThisMemberTokens(methodBodyTokens(candidate), ambiguousMembers) != "" {
			continue
		}
		methods = append(methods, candidate)
	}
	methods = assignEffectiveMethodNames(class, methods, classes)
	return methods, ambiguous, nil
}

func assignEffectiveMethodNames(class *ClassDecl, methods []Method, classes map[string]*ClassDecl) []Method {
	byName := map[string][]int{}
	for index, method := range methods {
		byName[method.Name] = append(byName[method.Name], index)
	}
	for name, indices := range byName {
		if len(indices) < 2 {
			continue
		}
		arityCounts := map[int]int{}
		for _, index := range indices {
			if arity, err := parameterCount(methodParametersSource(methods[index])); err == nil {
				arityCounts[arity]++
			}
		}
		for _, index := range indices {
			method := &methods[index]
			if !classDeclaresMethodResolved(class, *method, classes) {
				method.ParentGoName = methodOutputName(*method)
			}
			parameters, err := parameterInfosForMethod(*method)
			if err != nil {
				continue
			}
			arity := len(parameters)
			if arityCounts[arity] > 1 {
				typeKey := methodParameterIdentityKeyForClass(*method, class, classes)
				method.GoName = overloadedMethodGoName(name, arity, typeKey, len(method.TypeParamsAST))
			} else {
				method.GoName = overloadedName(name, arity)
			}
		}
	}
	return methods
}

func methodNameArityKey(method Method) (string, error) {
	arity, err := parameterCount(methodParametersSource(method))
	if err != nil {
		return "", err
	}
	return method.Name + fmt.Sprintf("/%d", arity), nil
}

func methodOutputName(method Method) string {
	if method.Name == "init" {
		if method.GoName == "" {
			return "__gppInit"
		}
		return "__gppInit" + strings.TrimPrefix(method.GoName, "init")
	}
	name := method.Name
	if method.GoName != "" {
		name = method.GoName
	}
	if memberVisibility(method.Name) == memberProtected {
		// Queue messages use a protected _execute() hook. Experimental
		// workflows overload it with _execute(step), so keep the generated Go
		// selectors distinct when an overload comes from a parent class.
		if method.Name == "_execute" && method.GoName == "" {
			arity, err := parameterCount(methodParametersSource(method))
			if err == nil {
				name += fmt.Sprintf("__gpp_%d", arity)
			}
		}
		return generatedMemberName(name)
	}
	return name
}

func staticMethodGoName(class *ClassDecl, method Method) string {
	prefix := "__gpp_static_"
	if memberVisibility(method.Name) != memberPrivate {
		prefix = "GppStatic_"
	}
	return prefix + class.Name + "_" + methodOutputName(method)
}

func isExportedGPPName(name string) bool {
	return name != "" && name[0] >= 'A' && name[0] <= 'Z'
}

func methodSourceLine(method Method, class *ClassDecl) int {
	if line := method.Span().Line; line > 0 {
		return line
	}
	if class != nil {
		return class.SourceLine
	}
	return 0
}

func emitStaticMethod(out *strings.Builder, sourcePath string, class *ClassDecl, method Method, context constructorContext, interpolationName string) error {
	chunks, err := emitStaticMethodChunks(sourcePath, class, method, context, interpolationName)
	if err != nil {
		return err
	}
	rendered, err := renderGeneratedGoChunks(chunks)
	if err != nil {
		return err
	}
	out.WriteString(rendered)
	return nil
}

func emitStaticMethodChunks(sourcePath string, class *ClassDecl, method Method, context constructorContext, interpolationName string) ([]generatedGoChunk, error) {
	if direct, handled, err := directStaticMethodDecl(class, method, context); handled {
		if err != nil {
			return nil, err
		}
		methodContext := directStaticMethodContext(method, context)
		return []generatedGoChunk{generatedDeclarationChunk(direct, class.Owner, methodSourceLine(method, class), &methodContext)}, nil
	}
	var source strings.Builder
	if err := emitStaticMethodFallback(&source, sourcePath, class, method, context, interpolationName); err != nil {
		return nil, err
	}
	return []generatedGoChunk{generatedSourceChunk(source.String())}, nil
}

func emitStaticMethodFallback(out *strings.Builder, sourcePath string, class *ClassDecl, method Method, context constructorContext, interpolationName string) error {
	context.CurrentParameterTypes = parameterTypeMapFromNodes(method.ParameterAST)
	body, err := transformMethodInterpolation(method, interpolationName)
	if err != nil {
		return err
	}
	body, err = transformEnums(body, context)
	if err != nil {
		return err
	}
	body, err = transformImplicitErrorPromotion(body, context)
	if err != nil {
		return err
	}
	if transformed, handled, exceptionErr := transformExceptionMethodBodyAST(body, &method, context); handled {
		if exceptionErr != nil {
			return exceptionErr
		}
		body = transformed
	} else {
		body, err = transformExceptions(body, context)
		if err != nil {
			return err
		}
	}
	methodResult, body, err := transformRecordMethodResult(
		methodResultSource(method),
		body,
		context,
	)
	if err != nil {
		return err
	}
	parameters, err := transformParameterList(methodParametersSource(method), context)
	if err != nil {
		return err
	}

	emitSourceDirective(out, sourcePath, methodSourceLine(method, class))
	methodTypeParams, err := goTypeParameterNodesSource(method.TypeParamsAST)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "func %s%s(%s)", staticMethodGoName(class, method), methodTypeParams, parameters)
	result := strings.TrimSpace(methodResult)
	if !method.Generated {
		result = transformPolymorphicResultType(result, context)
	}
	if result != "" {
		fmt.Fprintf(out, " %s", result)
	}
	out.WriteString(" {\n")

	methodContext := context
	methodContext.CurrentClass = ""
	methodContext.CurrentMethod = method.Name
	methodContext.CurrentResultAST = methodResultTypeNode(method)
	methodContext.MethodSignatures = nil
	methodContext.CurrentParameterTypes = parameterTypeMapFromNodes(method.ParameterAST)
	body, err = transformLambdas(body, methodContext)
	if err != nil {
		return err
	}
	body, err = transformCallableCalls(body, methodContext)
	if err != nil {
		return err
	}
	body, err = transformImplicitErrorPromotion(body, methodContext)
	if err != nil {
		return err
	}
	constructorCallContext := context
	constructorCallContext.CurrentParameterTypes = methodContext.CurrentParameterTypes
	body, err = transformConstructors(body, constructorCallContext)
	if err != nil {
		return err
	}
	body, err = transformErrorCoalescing(body, context)
	if err != nil {
		return err
	}
	body, err = transformSafeAccess(body, methodContext)
	if err != nil {
		return err
	}
	body, err = transformPolymorphicDeclarations(body, methodContext)
	if err != nil {
		return err
	}
	body, err = transformEnums(body, methodContext)
	if err != nil {
		return err
	}
	body, err = transformIntrospection(body, methodContext)
	if err != nil {
		return err
	}
	body, err = transformExtensions(body, methodContext)
	if err != nil {
		return err
	}
	body, err = transformErrorCoalescing(body, methodContext)
	if err != nil {
		return err
	}
	body, err = transformOverloads(body, context.Overloads)
	if err != nil {
		return err
	}
	body, _ = wrapExceptionBoundaryBody(body, methodResult, methodContext)
	body = rewriteProtectedMemberSource(body, class, classesForClass(context, class), method)
	out.WriteString(body)
	out.WriteString("\n}\n\n")
	return nil
}

func contextForMethod(context constructorContext, class *ClassDecl, methodName string) constructorContext {
	methodContext := context
	methodContext.CurrentClass = class.Name
	methodContext.CurrentMethod = methodName
	methodContext.CurrentResultAST = nil
	methodContext.MethodSignatures = context.ClassMethodSignatures[class.Name]
	methodContext.Overloads.Methods = methodOverloadsForClass(class, classesForClass(context, class), map[*ClassDecl]bool{})
	methodContext.Overloads.MethodTypes = methodOverloadTypesForClass(class, classesForClass(context, class), map[*ClassDecl]bool{})
	methodContext.Overloads.CurrentClass = class.Name
	methodContext.Overloads.Classes = classesForClass(context, class)
	return methodContext
}

func classesForClass(context constructorContext, class *ClassDecl) map[string]*ClassDecl {
	classes := map[string]*ClassDecl{}
	if target, ok := context.Targets[class.Name]; ok {
		for name, value := range target.Classes {
			classes[name] = value
		}
	} else {
		classes[class.Name] = class
	}
	for name, target := range context.Targets {
		if target.Qualifier == "" {
			continue
		}
		classes[name] = target.Class
		for className, imported := range target.Classes {
			qualified := target.Qualifier + "." + className
			classes[qualified] = imported
			if _, exists := classes[className]; !exists {
				classes[className] = imported
			}
		}
	}
	return classes
}

func methodOverloadsForClass(class *ClassDecl, classes map[string]*ClassDecl, visiting map[*ClassDecl]bool) map[string]map[int]string {
	overloads := map[string]map[int]string{}
	methods, err := interfaceMethods(class, classes, map[*ClassDecl]bool{})
	if err != nil {
		return overloads
	}
	ambiguousArities := map[string]map[int]bool{}
	for _, method := range methods {
		if method.GoName == "" || method.IsStatic {
			continue
		}
		minimumArity, maximumArity, err := methodCallArityRange(method)
		if err != nil {
			continue
		}
		for arity := minimumArity; arity <= maximumArity; arity++ {
			if overloads[method.Name] == nil {
				overloads[method.Name] = map[int]string{}
				ambiguousArities[method.Name] = map[int]bool{}
			}
			if previous, exists := overloads[method.Name][arity]; exists && previous != methodOutputName(method) {
				delete(overloads[method.Name], arity)
				ambiguousArities[method.Name][arity] = true
				continue
			}
			if !ambiguousArities[method.Name][arity] {
				overloads[method.Name][arity] = methodOutputName(method)
			}
		}
	}
	return overloads
}

func methodOverloadTypesForClass(class *ClassDecl, classes map[string]*ClassDecl, visiting map[*ClassDecl]bool) map[string]map[string]string {
	if visiting[class] {
		return map[string]map[string]string{}
	}
	visiting[class] = true
	defer delete(visiting, class)

	overloads := map[string]map[string]string{}
	addMethod := func(method Method) {
		if method.GoName == "" || method.IsStatic {
			return
		}
		minimumArity, maximumArity, err := methodCallArityRange(method)
		if err != nil {
			return
		}
		parameters := method.ParameterAST
		if len(parameters) == 0 && maximumArity != 0 {
			parameters = parseParameterNodes(methodParametersSource(method))
		}
		for arity := minimumArity; arity <= maximumArity; arity++ {
			methodCopy := method
			methodCopy.ParameterAST = parameters
			typeKey := methodParameterPrefixIdentityKeyForClass(methodCopy, arity, class, classes)
			if overloads[method.Name] == nil {
				overloads[method.Name] = map[string]string{}
			}
			key := overloadMethodTypeKey(typeKey, len(method.TypeParamsAST))
			overloads[method.Name][key] = methodOutputName(method)
		}
	}
	methods, err := interfaceMethods(class, classes, map[*ClassDecl]bool{})
	if err == nil {
		for _, method := range methods {
			addMethod(method)
		}
	}
	return overloads
}

func methodCallArityRange(method Method) (int, int, error) {
	parameters := method.ParameterAST
	if parameters == nil {
		parameters = parseParameterNodes(methodParametersSource(method))
	}
	minimum := len(parameters)
	for _, parameter := range parameters {
		if parameter.HasDefault {
			minimum--
		}
	}
	return minimum, len(parameters), nil
}

func classFieldTypesForClass(class *ClassDecl, classes map[string]*ClassDecl, visiting map[*ClassDecl]bool) map[string]string {
	if class == nil || visiting[class] {
		return map[string]string{}
	}
	visiting[class] = true
	defer delete(visiting, class)

	fields := map[string]string{}
	for parentIndex, parentName := range classParentNames(class) {
		if parent, ok := classes[parentName]; ok {
			parentFields := classFieldTypesForClass(parent, classes, visiting)
			substitutions := map[string]TypeNode{}
			if parentIndex < len(class.ParentAST) {
				substitutions = classTypeSubstitutions(parent, class.ParentAST[parentIndex])
			}
			for name, typeName := range parentFields {
				if !classMemberVisibleToSubclass(parent, name) {
					continue
				}
				if len(substitutions) > 0 {
					typeName = substituteTypeSource(typeName, substitutions)
				}
				fields[name] = typeName
			}
		}
	}
	for _, field := range class.Fields {
		if typeName := strings.TrimSpace(fieldTypeSource(field)); typeName != "" {
			fields[field.Name] = typeName
		}
	}
	return fields
}

func transformPolymorphicDeclarations(src string, context constructorContext) (string, error) {
	if len(context.Targets) == 0 {
		return src, nil
	}
	if transformed, handled, err := transformPolymorphicDeclarationsAST(src, context); handled {
		return transformed, err
	}
	return src, nil
}

func callParameterTypes(call *ast.CallExpr, context constructorContext, valueTypes map[string]string) []string {
	var candidates []callableSignature
	switch function := call.Fun.(type) {
	case *ast.Ident:
		candidates = context.FunctionSignatures[function.Name]
	case *ast.SelectorExpr:
		if receiver, ok := function.X.(*ast.Ident); ok && receiver.Name == "this" && context.CurrentClass != "" {
			for _, signature := range context.ClassMethodSignatures[context.CurrentClass][function.Sel.Name] {
				candidates = append(candidates, signature)
			}
		} else if receiver, ok := function.X.(*ast.Ident); ok {
			for _, signature := range context.ClassMethodSignatures[valueTypes[receiver.Name]][function.Sel.Name] {
				candidates = append(candidates, signature)
			}
		}
	}
	for _, candidate := range candidates {
		if len(candidate.Parameters) != len(call.Args) {
			continue
		}
		matches := true
		for index, parameter := range candidate.Parameters {
			actual := expressionStaticType(call.Args[index], context, valueTypes)
			if actual != "" && actual != parameter.typeText() &&
				!shouldPointerCoerce(parameter.typeText(), call.Args[index], context) {
				matches = false
				break
			}
		}
		if matches {
			result := make([]string, len(candidate.Parameters))
			for index, parameter := range candidate.Parameters {
				result[index] = parameter.typeText()
			}
			return result
		}
	}
	return nil
}

func polymorphicValueTypes(root ast.Node, context constructorContext) map[string]string {
	result := map[string]string{}
	ast.Inspect(root, func(node ast.Node) bool {
		switch declaration := node.(type) {
		case *ast.FuncDecl:
			if declaration.Type.Params != nil {
				for _, field := range declaration.Type.Params.List {
					typeName, err := astTypeSignatureKeyWithFallback(field.Type)
					if err != nil {
						continue
					}
					for _, name := range field.Names {
						result[name.Name] = strings.Join(strings.Fields(typeName), " ")
					}
				}
			}
		case *ast.ValueSpec:
			typeName := safeASTTypeName(declaration.Type)
			if typeName == "" && len(declaration.Values) == 1 && len(declaration.Names) > 1 {
				if call, ok := declaration.Values[0].(*ast.CallExpr); ok {
					results := enumResultTypes(callResultType(call, context, result))
					if len(results) == len(declaration.Names) {
						for index, name := range declaration.Names {
							result[name.Name] = results[index]
						}
						break
					}
				}
			}
			for index, name := range declaration.Names {
				inferred := typeName
				if inferred == "" && index < len(declaration.Values) {
					inferred = expressionStaticType(declaration.Values[index], context, result)
					if len(declaration.Names) == 1 {
						parts := enumResultTypes(inferred)
						if len(parts) > 0 {
							inferred = parts[0]
						}
					}
				}
				if inferred != "" {
					result[name.Name] = inferred
				}
			}
		case *ast.RangeStmt:
			if value, ok := declaration.Value.(*ast.Ident); ok {
				if key, enum, exists := enumValuesReference(declaration.X, context); exists {
					result[value.Name] = enumReferencePrefix(key) + enumMetaTypeName(enum)
				}
			}
		case *ast.AssignStmt:
			if len(declaration.Rhs) == 1 && len(declaration.Lhs) > 1 {
				if call, ok := declaration.Rhs[0].(*ast.CallExpr); ok {
					results := enumResultTypes(callResultType(call, context, result))
					if len(results) == len(declaration.Lhs) {
						for index, left := range declaration.Lhs {
							if name, ok := left.(*ast.Ident); ok {
								result[name.Name] = results[index]
							}
						}
						break
					}
				}
			}
			for index, left := range declaration.Lhs {
				name, ok := left.(*ast.Ident)
				if !ok || index >= len(declaration.Rhs) {
					continue
				}
				if inferred := expressionStaticType(declaration.Rhs[index], context, result); inferred != "" {
					if len(declaration.Lhs) == 1 {
						parts := enumResultTypes(inferred)
						if len(parts) > 0 {
							inferred = parts[0]
						}
					}
					result[name.Name] = inferred
				}
			}
		}
		return true
	})
	for name, typeName := range context.CurrentParameterTypes {
		result[name] = typeName
	}
	return result
}

func expressionStaticType(expr ast.Expr, context constructorContext, valueTypes map[string]string) string {
	switch value := expr.(type) {
	case *ast.TypeAssertExpr:
		if typeName, err := astTypeSignatureKeyWithFallback(value.Type); err == nil {
			return strings.TrimSpace(typeName)
		}
	case *ast.UnaryExpr:
		if value.Op == token.AND {
			name := expressionStaticType(value.X, context, valueTypes)
			if name != "" && !strings.HasPrefix(name, "*") {
				return "*" + name
			}
			return name
		}
		if value.Op == token.ADD || value.Op == token.SUB || value.Op == token.XOR || value.Op == token.NOT {
			return expressionStaticType(value.X, context, valueTypes)
		}
	case *ast.ParenExpr:
		return expressionStaticType(value.X, context, valueTypes)
	case *ast.BinaryExpr:
		switch value.Op {
		case token.LAND, token.LOR, token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			return "bool"
		default:
			return expressionStaticType(value.X, context, valueTypes)
		}
	case *ast.CallExpr:
		if result := extensionCallResultType(value, context, valueTypes); result != "" {
			return result
		}
		if result := callResultType(value, context, valueTypes); result != "" {
			return result
		}
		if resultTypes, ok := nativePackageResultTypes(value, context); ok && len(resultTypes) > 0 {
			return resultTypes[0]
		}
		if resultTypes, ok := nativeMethodResultTypes(value, context, valueTypes); ok && len(resultTypes) > 0 {
			return resultTypes[0]
		}
		if native, ok := nativePackageFunction(value, context); ok && len(native.types) > 0 {
			return native.types[0]
		}
		if native, ok := nativeMethodFunction(value, context, valueTypes); ok && len(native.types) > 0 {
			return native.types[0]
		}
	case *ast.SelectorExpr:
		if key, enum, ok := enumReference(value.X, context); ok {
			if _, exists := enumMember(enum, value.Sel.Name); exists {
				return enumReferenceType(key, enum)
			}
		}
		baseType := strings.TrimPrefix(strings.TrimSpace(expressionStaticType(value.X, context, valueTypes)), "*")
		if target, ok := context.Targets[baseType]; ok {
			for _, field := range target.Class.Fields {
				if field.Name == value.Sel.Name {
					return fieldTypeSource(field)
				}
			}
			for _, signature := range context.ClassMethodSignatures[baseType][value.Sel.Name] {
				if signature.resultText() != "" {
					return signature.resultText()
				}
			}
		}
		if nativeType := nativeSelectorFieldType(value, context, valueTypes); nativeType != "" {
			return nativeType
		}
	case *ast.Ident:
		if valueTypes != nil && valueTypes[value.Name] != "" {
			return valueTypes[value.Name]
		}
	}
	return astExpressionTypeKeyWithEnv(expr, valueTypes)
}

func nativeSelectorFieldType(selector *ast.SelectorExpr, context constructorContext, valueTypes map[string]string) string {
	baseType := expressionStaticType(selector.X, context, valueTypes)
	named, _, ok := nativeNamedType(baseType, context)
	if !ok {
		return ""
	}
	structure, ok := named.Underlying().(*types.Struct)
	if !ok {
		return ""
	}
	for index := 0; index < structure.NumFields(); index++ {
		field := structure.Field(index)
		if field.Name() != selector.Sel.Name || !field.Exported() {
			continue
		}
		return types.TypeString(field.Type(), nativeTypeQualifier(context))
	}
	return ""
}

func expressionClassName(expr ast.Expr, context constructorContext, valueTypes map[string]string) string {
	typeName := expressionStaticType(expr, context, valueTypes)
	typeName = strings.TrimPrefix(strings.TrimSpace(typeName), "*")
	if _, ok := context.Targets[typeName]; ok {
		return typeName
	}
	for key, target := range context.Targets {
		if target.Class.Name == typeName {
			return key
		}
	}
	return ""
}

func callResultType(call *ast.CallExpr, context constructorContext, valueTypes map[string]string) string {
	var candidates []callableSignature
	switch function := call.Fun.(type) {
	case *ast.Ident:
		candidates = context.FunctionSignatures[function.Name]
	case *ast.SelectorExpr:
		if function.Sel.Name == "From" {
			if key, enum, exists := enumReference(function.X, context); exists {
				return "(" + enumReferenceType(key, enum) + ", error)"
			}
		}
		if receiver, ok := function.X.(*ast.Ident); ok {
			if _, isClass := context.Targets[receiver.Name]; isClass {
				candidates = context.StaticMethodSignatures[receiver.Name][function.Sel.Name]
			} else {
				className := context.CurrentClass
				if receiver.Name != "this" {
					className = strings.TrimPrefix(valueTypes[receiver.Name], "*")
				}
				candidates = context.ClassMethodSignatures[className][function.Sel.Name]
			}
		}
	}

	for _, candidate := range candidates {
		if len(call.Args) < requiredParameterCount(candidate) || len(call.Args) > len(candidate.Parameters) {
			continue
		}
		matches := true
		for index, argument := range call.Args {
			actual := expressionStaticType(argument, context, valueTypes)
			expected := strings.Join(strings.Fields(candidate.Parameters[index].typeText()), " ")
			if actual != "" && actual != expected && !isAssignableStaticType(actual, expected, context) {
				matches = false
				break
			}
		}
		if matches {
			if function, ok := call.Fun.(*ast.SelectorExpr); ok {
				if receiver, ok := function.X.(*ast.Ident); ok {
					if _, isClass := context.Targets[receiver.Name]; isClass {
						return candidate.resultText()
					}
				}
			}
			return transformPolymorphicResultType(candidate.resultText(), context)
		}
	}
	if native, ok := nativePackageFunction(call, context); ok && len(native.types) > 0 {
		return native.types[0]
	}
	if native, ok := nativeMethodFunction(call, context, valueTypes); ok && len(native.types) > 0 {
		return native.types[0]
	}
	return ""
}

func isAssignableStaticType(actual, expected string, context constructorContext) bool {
	actualName := strings.TrimPrefix(strings.TrimSpace(actual), "*")
	expectedTarget, expectedIsClass := context.Targets[strings.TrimPrefix(strings.TrimSpace(expected), "*")]
	actualTarget, actualIsClass := context.Targets[actualName]
	if !expectedIsClass || !actualIsClass {
		return false
	}
	return classInheritsTarget(actualTarget, expectedTarget, context)
}

// classInheritsTarget follows both local and imported parents. An application
// class can therefore satisfy an interface-like class imported from a bundled
// package (for example, Employee : orm.Model).
func classInheritsTarget(actual, expected constructorTarget, context constructorContext) bool {
	visited := map[*ClassDecl]bool{}
	var visit func(constructorTarget) bool
	visit = func(current constructorTarget) bool {
		if current.Class == nil || visited[current.Class] {
			return false
		}
		visited[current.Class] = true
		if current.Class == expected.Class {
			return true
		}

		for _, parentName := range classParentNames(current.Class) {
			parent := constructorTarget{Classes: current.Classes, Qualifier: current.Qualifier}
			if local, ok := current.Classes[parentName]; ok {
				parent.Class = local
			} else if imported, ok := context.Targets[parentName]; ok {
				parent = imported
			} else if current.Qualifier != "" {
				parent, _ = context.Targets[current.Qualifier+"."+parentName]
			}
			if parent.Class != nil && visit(parent) {
				return true
			}
		}
		return false
	}

	return visit(actual)
}

func shouldPointerCoerce(expectedType string, argument ast.Expr, context constructorContext) bool {
	base, ok := dispatchTargetForTypeName(expectedType, context)
	if !ok {
		return false
	}
	actualType := expressionStaticType(argument, context, nil)
	if strings.HasPrefix(strings.TrimSpace(actualType), "*") {
		return false
	}
	actualName := strings.TrimPrefix(strings.TrimSpace(actualType), "*")
	if actualName == "" {
		return false
	}
	actual, ok := context.Targets[actualName]
	if !ok || !sameConstructorPackage(base, actual) {
		return false
	}
	return actual.Class == base.Class || classInherits(actual.Class, base.Class, actual.Classes, map[*ClassDecl]bool{})
}

func dispatchTargetForType(expr ast.Expr, context constructorContext) (constructorTarget, bool) {
	name, ok := astTypeName(expr)
	if !ok {
		return constructorTarget{}, false
	}

	target, ok := context.Targets[name]
	if !ok || !classHasDerived(target.Class, target.Classes) {
		return constructorTarget{}, false
	}

	return target, true
}

func transformPolymorphicType(typeName string, context constructorContext) string {
	name := strings.TrimSpace(typeName)
	target, ok := context.Targets[name]
	if !ok || !classHasDerived(target.Class, target.Classes) {
		return typeName
	}
	return dispatchInterfaceType(target)
}

func transformPolymorphicResultType(typeName string, context constructorContext) string {
	name := strings.TrimSpace(typeName)
	if name == "" {
		return name
	}
	if transformed := transformPolymorphicType(name, context); transformed != name {
		return transformed
	}

	prefix := ""
	baseName := name
	if strings.HasPrefix(baseName, "*") {
		prefix = "*"
		baseName = strings.TrimSpace(strings.TrimPrefix(baseName, "*"))
	}
	target, ok := context.Targets[baseName]
	if !ok || prefix == "*" || !classParticipatesInDispatch(target.Class, target.Classes) {
		return name
	}
	return "*" + baseName
}

func classParticipatesInDispatch(class *ClassDecl, classes map[string]*ClassDecl) bool {
	return len(classParentNames(class)) > 0 || classHasDerived(class, classes)
}

func dispatchInterfaceType(target constructorTarget) string {
	if target.Qualifier == "" {
		return target.InterfaceName
	}
	return target.Qualifier + ".Gpp" + target.Class.Name
}

func sameConstructorPackage(base, derived constructorTarget) bool {
	return base.Qualifier == derived.Qualifier
}

func classHasDerived(base *ClassDecl, classes map[string]*ClassDecl) bool {
	for _, class := range classes {
		if class != base && classInherits(class, base, classes, map[*ClassDecl]bool{}) {
			return true
		}
	}
	return false
}

func transformOverloads(src string, overloads overloadContext) (string, error) {
	transformed, handled, err := transformOverloadsAST(src, overloads)
	if err != nil {
		return src, err
	}
	if handled {
		return transformed, nil
	}
	return src, nil
}

func overloadSourceHasTypedFunctionSignature(source string) bool {
	tokens, err := LexSource("overloads", source)
	if err != nil {
		return false
	}
	for index, token := range tokens {
		if token.Text != "func" || index+1 >= len(tokens) {
			continue
		}
		open := index + 1
		if tokens[open].Kind == TokenIdentifier {
			open++
		}
		if open >= len(tokens) || tokens[open].Text != "(" {
			continue
		}
		depth := 0
		close := -1
		for cursor := open; cursor < len(tokens); cursor++ {
			switch tokens[cursor].Text {
			case "(":
				depth++
			case ")":
				depth--
				if depth == 0 {
					close = cursor
				}
			}
			if close >= 0 {
				break
			}
		}
		if close <= open+1 {
			continue
		}
		for _, parameter := range splitExpressionTokens(tokens[open+1 : close]) {
			if len(parameter) >= 2 &&
				(parameter[0].Kind == TokenIdentifier || parameter[0].Kind == TokenKeyword) {
				return true
			}
		}
	}
	return false
}

func overloadSourceHasUnresolvedCall(source string, overloads overloadContext) bool {
	if overloads.CurrentClass != "" {
		methods := overloads.ClassMethods[overloads.CurrentClass]
		for name, candidates := range methods {
			if len(candidates) > 0 && strings.Contains(source, "."+name+"(") {
				return true
			}
		}
		return false
	}
	for name, candidates := range overloads.Functions {
		if len(candidates) > 0 && strings.Contains(source, name+"(") {
			return true
		}
	}
	for name, candidates := range overloads.FunctionTypes {
		if len(candidates) > 0 && strings.Contains(source, name+"(") {
			return true
		}
	}
	for name, candidates := range overloads.Methods {
		if len(candidates) > 0 && strings.Contains(source, "."+name+"(") {
			return true
		}
	}
	for name, candidates := range overloads.MethodTypes {
		if len(candidates) > 0 && strings.Contains(source, "."+name+"(") {
			return true
		}
	}
	return false
}

type overloadASTBody struct {
	block *BlockStmt
	types map[string]string
}

const overloadNativeFunctionReturnsPrefix = "\x00gpp-native-returns:"

func addNativeFunctionReturns(types map[string]string, overloads overloadContext) {
	for name, results := range overloads.NativeFunctionReturns {
		types[overloadNativeFunctionReturnsPrefix+name] = strings.Join(results, "\x00")
	}
}

func transformOverloadsAST(src string, overloads overloadContext) (string, bool, error) {
	tokens, err := LexSource("overloads", src)
	if err != nil {
		return src, false, nil
	}
	bodies := []overloadASTBody{}
	edits := []struct {
		start int
		end   int
		text  string
	}{}
	functions := parseTopLevelFunctions("overloads", "main", src, 0, src, "", 0)
	if len(functions) > 0 {
		for _, function := range functions {
			if function == nil || function.Method.BodyAST == nil {
				continue
			}
			types := cloneStringMap(overloads.LocalTypes)
			if types == nil {
				types = map[string]string{}
			}
			addNativeFunctionReturns(types, overloads)
			for _, parameter := range function.Method.ParameterAST {
				if parameter.Type == nil {
					continue
				}
				if typeName, typeErr := typeNodeSource(parameter.Type); typeErr == nil {
					types[parameter.Name] = strings.TrimSpace(typeName)
				}
			}
			bodies = append(bodies, overloadASTBody{block: function.Method.BodyAST, types: types})
			if renamed := overloadFunctionName(function, overloads); renamed != "" && renamed != function.Name {
				span := function.Method.NameSpan
				if span.End > span.Start && span.Start >= 0 && span.End <= len(src) {
					edits = append(edits, struct {
						start int
						end   int
						text  string
					}{start: span.Start, end: span.End, text: renamed})
				}
			}
		}
	} else if block, parseErr := ParseBodyAST(tokens); parseErr == nil && block != nil {
		types := cloneStringMap(overloads.LocalTypes)
		if types == nil {
			types = map[string]string{}
		}
		addNativeFunctionReturns(types, overloads)
		bodies = append(bodies, overloadASTBody{block: block, types: types})
	}
	if len(bodies) == 0 {
		return src, false, nil
	}
	for _, body := range bodies {
		collectOverloadStatementTypes(body.block, body.types)
		var resolutionErr error
		collectOverloadBodyCalls(body.block, body.types, func(call *CallExpr, callTypes map[string]string) {
			if resolutionErr != nil {
				return
			}
			name, ok, err := overloadCallName(call, callTypes, overloads)
			if err != nil {
				resolutionErr = err
				return
			}
			if !ok {
				return
			}
			span := overloadCallCalleeSpan(call)
			if span.End > span.Start && span.Start >= 0 && span.End <= len(src) {
				edits = append(edits, struct {
					start int
					end   int
					text  string
				}{start: span.Start, end: span.End, text: name})
			}
		})
		if resolutionErr != nil {
			return src, true, resolutionErr
		}
		tokenScopes := collectOverloadFunctionLiteralTypeScopes(tokens, body.block)
		collectOverloadTokenCalls(src, tokens, body.block, body.types, tokenScopes, overloads, &edits)
	}
	sort.SliceStable(edits, func(left, right int) bool { return edits[left].start > edits[right].start })
	for _, edit := range edits {
		src = src[:edit.start] + edit.text + src[edit.end:]
	}
	return src, true, nil
}

type overloadTokenTypeScope struct {
	start int
	end   int
	types map[string]string
}

// collectOverloadFunctionLiteralTypeScopes recovers receiver types from typed
// function literals whose expression AST is incomplete, while preserving
// their lexical scope during token-backed call resolution.
func collectOverloadFunctionLiteralTypeScopes(tokens []Token, block *BlockStmt) []overloadTokenTypeScope {
	if block == nil {
		return nil
	}
	start, end := block.Span().Start, block.Span().End
	scopes := []overloadTokenTypeScope{}
	for index := 0; index+1 < len(tokens); index++ {
		if tokens[index].Span.Start < start || tokens[index].Span.End > end || tokens[index].Text != "func" || tokens[index+1].Text != "(" {
			continue
		}
		close := matchingToken(tokens, index+1, "(", ")")
		if close < 0 {
			continue
		}
		parameters, err := parseParameterInfos(expressionTokensSource(tokens[index+2 : close]))
		if err != nil {
			continue
		}
		bodyOpen := -1
		for cursor := close + 1; cursor < len(tokens) && tokens[cursor].Span.Start < end; cursor++ {
			if tokens[cursor].Text == "{" {
				bodyOpen = cursor
				break
			}
			if tokens[cursor].Text == ";" || tokens[cursor].Text == "=>" {
				break
			}
		}
		if bodyOpen < 0 {
			continue
		}
		bodyClose := matchingToken(tokens, bodyOpen, "{", "}")
		if bodyClose < 0 {
			continue
		}
		literalTypes := map[string]string{}
		for _, parameter := range parameters {
			if parameter.Name == "" || parameter.TypeAST == nil {
				continue
			}
			if typeName, typeErr := typeNodeSource(parameter.TypeAST); typeErr == nil {
				literalTypes[parameter.Name] = strings.TrimSpace(typeName)
			}
		}
		scopes = append(scopes, overloadTokenTypeScope{
			start: tokens[bodyOpen].Span.Start,
			end:   tokens[bodyClose].Span.End,
			types: literalTypes,
		})
	}
	return scopes
}

func collectOverloadTokenCalls(source string, tokens []Token, block *BlockStmt, types map[string]string, scopes []overloadTokenTypeScope, overloads overloadContext, edits *[]struct {
	start int
	end   int
	text  string
}) {
	if block == nil || edits == nil {
		return
	}
	start, end := block.Span().Start, block.Span().End
	for index := 0; index+3 < len(tokens); index++ {
		if tokens[index].Span.Start < start || tokens[index].Span.End > end ||
			(tokens[index].Kind != TokenIdentifier && tokens[index].Kind != TokenKeyword) ||
			tokens[index+1].Text != "." ||
			(tokens[index+2].Kind != TokenIdentifier && tokens[index+2].Kind != TokenKeyword) ||
			tokens[index+3].Text != "(" {
			continue
		}
		close := matchingToken(tokens, index+3, "(", ")")
		if close < 0 {
			continue
		}
		arguments := []CallArg{}
		for _, part := range splitExpressionTokens(tokens[index+4 : close]) {
			expression, err := ParseExpressionTokens(part)
			if err != nil || expression == nil {
				arguments = nil
				break
			}
			arguments = append(arguments, CallArg{Value: expression})
		}
		call := &CallExpr{
			Callee: &SelectorExpr{
				Receiver:  &NameExpr{Name: tokens[index].Text, SpanValue: tokens[index].Span},
				Name:      tokens[index+2].Text,
				SpanValue: Span{Start: tokens[index].Span.Start, End: tokens[index+2].Span.End, Line: tokens[index].Span.Line, Column: tokens[index].Span.Column},
			},
			Arguments: arguments,
			SpanValue: Span{Start: tokens[index].Span.Start, End: tokens[close].Span.End, Line: tokens[index].Span.Line, Column: tokens[index].Span.Column},
		}
		callTypes := cloneStringMap(types)
		if callTypes == nil {
			callTypes = map[string]string{}
		}
		for _, scope := range scopes {
			if tokens[index].Span.Start >= scope.start && tokens[index].Span.Start < scope.end {
				for name, typeName := range scope.types {
					callTypes[name] = typeName
				}
			}
		}
		name, ok, _ := overloadCallName(call, callTypes, overloads)
		if !ok || name == "" || name == tokens[index+2].Text {
			continue
		}
		duplicate := false
		for _, edit := range *edits {
			if edit.start == tokens[index+2].Span.Start && edit.end == tokens[index+2].Span.End {
				duplicate = true
				break
			}
		}
		if duplicate {
			continue
		}
		*edits = append(*edits, struct {
			start int
			end   int
			text  string
		}{start: tokens[index+2].Span.Start, end: tokens[index+2].Span.End, text: name})
		_ = source
	}
}

func matchingToken(tokens []Token, open int, opening, closing string) int {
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
	return -1
}

func overloadFunctionName(function *FunctionDecl, overloads overloadContext) string {
	if function == nil {
		return ""
	}
	parameters, err := parameterInfosForMethod(function.Method)
	if err != nil {
		return ""
	}
	if renamed := overloads.FunctionTypes[function.Name][parameterSignatureKey(parameters)]; renamed != "" {
		return renamed
	}
	return overloads.Functions[function.Name][len(parameters)]
}

func collectOverloadStatementTypes(block *BlockStmt, types map[string]string) {
	if block == nil {
		return
	}
	for _, statement := range block.Statements {
		collectOverloadStatementType(statement, types)
	}
}

func collectOverloadStatementType(statement Stmt, types map[string]string) {
	if statement == nil {
		return
	}
	switch value := statement.(type) {
	case *TokenStmt:
		collectOverloadStatementTypes(value.Body, types)
		for _, child := range value.Children {
			collectOverloadStatementType(child, types)
		}
	case *DeclarationStmt:
		declared := ""
		if value.Type != nil {
			declared, _ = typeNodeSource(value.Type)
		}
		for index, name := range value.Names {
			inferred := strings.TrimSpace(declared)
			if inferred == "" && index < len(value.Values) {
				inferred = overloadExpressionResultTypeKey(value.Values[index], index, types)
			}
			if inferred != "" {
				types[name.Text] = inferred
			}
		}
	case *AssignmentStmt:
		for index, left := range value.Left {
			name, ok := left.(*NameExpr)
			if !ok || index >= len(value.Right) {
				continue
			}
			if inferred := overloadExpressionTypeKey(value.Right[index], types); inferred != "" {
				types[name.Name] = inferred
			}
		}
	case *IfStmt:
		collectOverloadStatementTypes(value.Body, types)
		collectOverloadStatementTypes(value.Else, types)
		if value.ElseIf != nil {
			collectOverloadStatementType(value.ElseIf, types)
		}
	case *ForStmt:
		collectOverloadStatementTypes(value.Body, types)
	case *SwitchStmt:
		collectOverloadStatementTypes(value.Body, types)
	case *CaseStmt:
		collectOverloadStatementTypes(value.Clause.Body, types)
	case *TryStmt:
		collectOverloadStatementTypes(value.Body, types)
		for _, clause := range value.Catches {
			collectOverloadStatementTypes(clause.Body, types)
		}
		collectOverloadStatementTypes(value.Finally, types)
	}
}

func collectOverloadBodyCalls(block *BlockStmt, types map[string]string, visit func(*CallExpr, map[string]string)) {
	if block == nil {
		return
	}
	for _, statement := range block.Statements {
		walkStmtExpressions(statement, func(expression ExprNode) {
			collectOverloadCalls(expression, types, visit)
		})
	}
}

func collectOverloadCalls(expression ExprNode, types map[string]string, visit func(*CallExpr, map[string]string)) {
	if expression == nil {
		return
	}
	switch value := expression.(type) {
	case *CallExpr:
		visit(value, types)
		collectOverloadCalls(value.Callee, types, visit)
		for _, argument := range value.Arguments {
			collectOverloadCalls(argument.Value, types, visit)
		}
	case *UnaryExpr:
		collectOverloadCalls(value.Operand, types, visit)
	case *BinaryExpr:
		collectOverloadCalls(value.Left, types, visit)
		collectOverloadCalls(value.Right, types, visit)
	case *AssignmentExpr:
		for _, expression := range value.Left {
			collectOverloadCalls(expression, types, visit)
		}
		for _, expression := range value.Right {
			collectOverloadCalls(expression, types, visit)
		}
	case *SelectorExpr:
		collectOverloadCalls(value.Receiver, types, visit)
	case *IndexExpr:
		collectOverloadCalls(value.Receiver, types, visit)
		collectOverloadCalls(value.Index, types, visit)
	case *IndexListExpr:
		collectOverloadCalls(value.Receiver, types, visit)
		for _, index := range value.Indices {
			collectOverloadCalls(index, types, visit)
		}
	case *ParenthesizedExpr:
		collectOverloadCalls(value.Inner, types, visit)
	case *CompositeLiteralExpr:
		for _, element := range value.Elements {
			collectOverloadCalls(element.Key, types, visit)
			collectOverloadCalls(element.Value, types, visit)
		}
	case *InterpolatedStringExpr:
		for _, segment := range value.Segments {
			collectOverloadCalls(segment.Expression, types, visit)
		}
	case *LambdaExpr:
		collectOverloadCalls(value.Body, types, visit)
		collectOverloadBodyCalls(value.BlockBody, types, visit)
	case *FunctionLiteralExpr:
		literalTypes := cloneStringMap(types)
		if literalTypes == nil {
			literalTypes = map[string]string{}
		}
		if value.Type != nil {
			for _, parameter := range value.Type.Parameters {
				if parameter.Name == "" || parameter.Type == nil {
					continue
				}
				if typeName, err := typeNodeSource(parameter.Type); err == nil {
					literalTypes[parameter.Name] = strings.TrimSpace(typeName)
				}
			}
		}
		collectOverloadStatementTypes(value.Body, literalTypes)
		collectOverloadBodyCalls(value.Body, literalTypes, visit)
	}
}

func overloadExpressionTypeKey(expression ExprNode, types map[string]string) string {
	switch value := expression.(type) {
	case *TokenExpr:
		text := strings.TrimSpace(expressionTokensSource(value.Tokens))
		if _, err := strconv.ParseInt(text, 0, 64); err == nil {
			return "int"
		}
		if _, err := strconv.ParseFloat(text, 64); err == nil {
			return "float64"
		}
		if len(value.Tokens) == 1 {
			token := value.Tokens[0]
			if token.Text != "" && token.Text[0] >= '0' && token.Text[0] <= '9' {
				if strings.ContainsAny(token.Text, ".eE") {
					return "float64"
				}
				return "int"
			}
			switch token.Kind {
			case TokenNumber:
				if strings.ContainsAny(token.Text, ".eE") {
					return "float64"
				}
				return "int"
			case TokenString, TokenRawString:
				return "string"
			case TokenRune:
				return "rune"
			}
		}
	case *LiteralExpr:
		switch value.Kind {
		case TokenString, TokenRawString:
			return "string"
		case TokenNumber:
			if strings.ContainsAny(value.Text, ".eE") {
				return "float64"
			}
			return "int"
		case TokenRune:
			return "rune"
		}
	case *NameExpr:
		if value.Name == "true" || value.Name == "false" {
			return "bool"
		}
		if value.Name == "nil" {
			return "nil"
		}
		if _, err := strconv.ParseInt(value.Name, 0, 64); err == nil {
			return "int"
		}
		if _, err := strconv.ParseFloat(value.Name, 64); err == nil {
			return "float64"
		}
		return types[value.Name]
	case *CallExpr:
		if _, ok := value.Callee.(*NameExpr); ok {
			return overloadExpressionResultTypeKey(value, 0, types)
		}
	case *UnaryExpr:
		if value.Operator == "&" {
			if name := overloadExpressionTypeKey(value.Operand, types); name != "" {
				return "*" + name
			}
		}
	case *CompositeLiteralExpr:
		name, _ := typeNodeSource(value.Type)
		return strings.TrimSpace(name)
	case *FunctionLiteralExpr:
		return overloadTypeSignatureKey(value.Type)
	case *LambdaExpr:
		if value.Body != nil {
			return "func"
		}
	case *ParenthesizedExpr:
		return overloadExpressionTypeKey(value.Inner, types)
	case *BinaryExpr:
		if value.Operator == "==" || value.Operator == "!=" || value.Operator == "<" || value.Operator == ">" || value.Operator == "<=" || value.Operator == ">=" {
			return "bool"
		}
		return overloadExpressionTypeKey(value.Left, types)
	}
	return ""
}

func overloadExpressionResultTypeKey(expression ExprNode, index int, types map[string]string) string {
	if call, ok := expression.(*CallExpr); ok {
		if name, ok := call.Callee.(*NameExpr); ok {
			if encoded := types[overloadNativeFunctionReturnsPrefix+name.Name]; encoded != "" {
				results := strings.Split(encoded, "\x00")
				if index >= 0 && index < len(results) {
					return strings.TrimSpace(results[index])
				}
			}
		}
		return ""
	}
	if index == 0 {
		return overloadExpressionTypeKey(expression, types)
	}
	return ""
}

func overloadTypeSignatureKey(typeNode TypeNode) string {
	function, ok := typeNode.(*FunctionType)
	if !ok || function == nil {
		name, _ := typeNodeSource(typeNode)
		return strings.TrimSpace(name)
	}
	parameters, err := parameterSignatureKeyFromNodes(function.Parameters)
	if err != nil {
		return ""
	}
	results := make([]string, 0, len(function.Results))
	for _, result := range function.Results {
		text, resultErr := typeNodeSource(result)
		if resultErr != nil {
			return ""
		}
		results = append(results, strings.TrimSpace(text))
	}
	if len(results) == 0 {
		return "func(" + parameters + ")"
	}
	if len(results) == 1 {
		return "func(" + parameters + ") " + results[0]
	}
	return "func(" + parameters + ") (" + strings.Join(results, ",") + ")"
}

func parameterSignatureKeyFromNodes(parameters []ParameterNode) (string, error) {
	parts := make([]string, len(parameters))
	for index, parameter := range parameters {
		text, err := typeNodeSource(parameter.Type)
		if err != nil {
			return "", err
		}
		parts[index] = strings.Join(strings.Fields(text), " ")
	}
	return strings.Join(parts, ","), nil
}

func overloadArgumentSignatureKey(call *CallExpr, types map[string]string) string {
	parts := make([]string, len(call.Arguments))
	for index, argument := range call.Arguments {
		parts[index] = overloadExpressionTypeKey(argument.Value, types)
	}
	return strings.Join(parts, ",")
}

func overloadMethodTypeKey(typeKey string, genericArity int) string {
	return fmt.Sprintf("%s\x00gpp-generic-%d", typeKey, genericArity)
}

func overloadGenericMethodSelector(expression ExprNode) (*SelectorExpr, int, bool) {
	switch callee := expression.(type) {
	case *SelectorExpr:
		return callee, 0, true
	case *IndexExpr:
		selector, ok := callee.Receiver.(*SelectorExpr)
		if !ok {
			return nil, 0, false
		}
		return selector, 1, true
	case *IndexListExpr:
		selector, ok := callee.Receiver.(*SelectorExpr)
		if !ok {
			return nil, 0, false
		}
		return selector, len(callee.Indices), true
	default:
		return nil, 0, false
	}
}

func overloadCallName(call *CallExpr, types map[string]string, overloads overloadContext) (string, bool, error) {
	if call == nil {
		return "", false, nil
	}
	arity := len(call.Arguments)
	typeKey := overloadArgumentSignatureKey(call, types)
	switch function := call.Callee.(type) {
	case *NameExpr:
		set := overloads.FunctionTypes[function.Name]
		name := set[typeKey]
		if name == "" {
			name = overloads.Functions[function.Name][arity]
		}
		if name == "" && len(set) > 0 {
			return "", false, fmt.Errorf("cannot resolve overloaded function %s with argument types %s", function.Name, typeKey)
		}
		return name, name != "", nil
	case *SelectorExpr:
		return overloadMethodCallName(function, call, 0, arity, typeKey, types, overloads)
	case *IndexExpr, *IndexListExpr:
		selector, genericArity, ok := overloadGenericMethodSelector(call.Callee)
		if !ok {
			return "", false, nil
		}
		return overloadMethodCallName(selector, call, genericArity, arity, typeKey, types, overloads)
	}
	return "", false, nil
}

func overloadMethodCallName(function *SelectorExpr, call *CallExpr, genericArity, arity int, typeKey string, types map[string]string, overloads overloadContext) (string, bool, error) {
	// Generated protected dispatch selectors already contain their Go-level
	// overload name and must not be lowered a second time as source methods.
	if strings.HasPrefix(function.Name, "GppProtected_") {
		return "", false, nil
	}
	methodSet := overloads.Methods
	methodTypes := overloads.MethodTypes
	identityClass := overloads.Classes[overloads.CurrentClass]
	if receiver, ok := function.Receiver.(*NameExpr); !ok || receiver.Name != "this" {
		typeName := overloadReceiverTypeKey(function.Receiver, types, overloads)
		if typeName == "" {
			return "", false, nil
		}
		typeName = strings.TrimPrefix(strings.TrimSpace(typeName), "*")
		methodSet = overloads.ClassMethods[typeName]
		methodTypes = overloads.ClassMethodTypes[typeName]
		identityClass = overloads.Classes[typeName]
		if methodSet == nil && methodTypes == nil {
			return "", false, nil
		}
	}
	if identityClass != nil && call != nil {
		typeKey = methodArgumentIdentityKeyForClass(call.Arguments, types, identityClass, overloads.Classes)
	}
	set := methodTypes[function.Name]
	name := ""
	if genericArity > 0 {
		name = set[overloadMethodTypeKey(typeKey, genericArity)]
		if name == "" {
			suffix := fmt.Sprintf("\x00gpp-generic-%d", genericArity)
			for candidate, candidateName := range set {
				if !strings.HasSuffix(candidate, suffix) {
					continue
				}
				candidateTypes := strings.TrimSuffix(candidate, suffix)
				candidateArity := 0
				if candidateTypes != "" {
					candidateArity = strings.Count(candidateTypes, ",") + 1
				}
				if candidateArity != arity {
					continue
				}
				if name != "" && name != candidateName {
					return "", false, fmt.Errorf("cannot resolve overloaded generic method %s with argument types %s", function.Name, typeKey)
				}
				name = candidateName
			}
		}
	} else {
		name = set[overloadMethodTypeKey(typeKey, 0)]
		if name == "" {
			prefix := typeKey + "\x00gpp-generic-"
			for candidate, candidateName := range set {
				if !strings.HasPrefix(candidate, prefix) {
					continue
				}
				if name != "" && name != candidateName {
					return "", false, fmt.Errorf("cannot resolve overloaded method %s without explicit type arguments", function.Name)
				}
				name = candidateName
			}
		}
		if name == "" {
			suffix := "\x00gpp-generic-0"
			for candidate, candidateName := range set {
				if !strings.HasSuffix(candidate, suffix) {
					continue
				}
				candidateTypes := strings.TrimSuffix(candidate, suffix)
				candidateArity := 0
				if candidateTypes != "" {
					candidateArity = strings.Count(candidateTypes, ",") + 1
				}
				if candidateArity != arity {
					continue
				}
				if name != "" && name != candidateName {
					name = ""
					break
				}
				name = candidateName
			}
		}
	}
	if name == "" {
		name = methodSet[function.Name][arity]
	}
	if name == "" && len(set) > 0 {
		return "", false, fmt.Errorf("cannot resolve overloaded method %s with argument types %s", function.Name, typeKey)
	}
	return name, name != "", nil
}

func overloadReceiverTypeKey(expression ExprNode, types map[string]string, overloads overloadContext) string {
	switch value := expression.(type) {
	case *NameExpr:
		if value.Name == "this" && overloads.CurrentClass != "" {
			return "*" + overloads.CurrentClass
		}
		return strings.TrimSpace(types[value.Name])
	case *SelectorExpr:
		receiverType := overloadReceiverTypeKey(value.Receiver, types, overloads)
		typeName := strings.TrimPrefix(strings.TrimSpace(receiverType), "*")
		if typeName == "" {
			return ""
		}
		return strings.TrimSpace(overloads.ClassFieldTypes[typeName][value.Name])
	case *CompositeLiteralExpr:
		name, _ := typeNodeSource(value.Type)
		if name != "" {
			return "*" + strings.TrimSpace(name)
		}
	case *CallExpr:
		if name, ok := value.Callee.(*NameExpr); ok {
			if overloads.ClassMethods[name.Name] != nil || overloads.ClassMethodTypes[name.Name] != nil {
				return "*" + name.Name
			}
		}
	case *ParenthesizedExpr:
		return overloadReceiverTypeKey(value.Inner, types, overloads)
	}
	return ""
}

func overloadCallCalleeSpan(call *CallExpr) Span {
	if call == nil || call.Callee == nil {
		return Span{}
	}
	if selector, ok := call.Callee.(*SelectorExpr); ok {
		span := selector.Span()
		nameStart := span.End - len(selector.Name)
		return Span{Start: nameStart, End: span.End, Line: span.Line, Column: span.Column}
	}
	return call.Callee.Span()
}

func constructorTypeName(expr ast.Expr) string {
	if unary, ok := expr.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		return constructorTypeName(unary.X)
	}
	returnName, _ := astTypeName(expr)
	return returnName
}

func astTypeName(expr ast.Expr) (string, bool) {
	switch value := expr.(type) {
	case *ast.Ident:
		return value.Name, true
	case *ast.SelectorExpr:
		prefix, ok := value.X.(*ast.Ident)
		if !ok {
			return "", false
		}
		return prefix.Name + "." + value.Sel.Name, true
	case *ast.CompositeLit:
		return astTypeName(value.Type)
	default:
		return "", false
	}
}

func classInherits(class, base *ClassDecl, classes map[string]*ClassDecl, visiting map[*ClassDecl]bool) bool {
	if visiting[class] {
		return false
	}
	visiting[class] = true
	defer delete(visiting, class)

	for _, parentName := range classParentNames(class) {
		parent, ok := classes[parentName]
		if !ok {
			continue
		}
		if parent == base || classInherits(parent, base, classes, visiting) {
			return true
		}
	}

	return false
}

// interpolationImport determines which fmt identifier interpolation should
// use. Existing Go imports are preserved as written; only a missing default
// fmt import is synthesized.
func interpolationImport(file *File) (string, bool, error) {
	if !fileHasInterpolation(file) {
		return "fmt", false, nil
	}
	if !fileHasInterpolationExpression(file) {
		// Escaped template braces still need the interpolation pass to turn
		// `{{{{`/`}}}}` into literal `{{`/`}}`, but they do not require fmt.
		return "fmt", false, nil
	}

	if imports, err := goImports(file); err == nil {
		for _, spec := range imports {
			path, unquoteErr := strconv.Unquote(spec.Path.Value)
			if unquoteErr != nil || path != "fmt" {
				continue
			}

			if spec.Name == nil {
				return "fmt", false, nil
			}

			switch spec.Name.Name {
			case ".":
				return "Sprintf", false, nil
			case "_":
				return "", false, fmt.Errorf(
					"string interpolation requires fmt to be imported with a usable name",
				)
			default:
				return spec.Name.Name, false, nil
			}
		}
	}

	return "fmt", true, nil
}

func fileHasInterpolation(file *File) bool {
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *MixedDecl:
			if tokensNeedInterpolationLowering(mixedDeclTokens(d)) {
				return true
			}
		case *FunctionDecl:
			if tokensNeedInterpolationLowering(methodBodyTokens(d.Method)) {
				return true
			}
		case *GoDecl:
			if tokensNeedInterpolationLowering(goDeclTokens(d)) {
				return true
			}
		case *ValueDecl:
			if tokensNeedInterpolationLowering(valueDeclTokens(d)) {
				return true
			}
		case *ClassDecl:
			for _, method := range d.Methods {
				if tokensNeedInterpolationLowering(methodBodyTokens(method)) {
					return true
				}
			}
		case *ExtendDecl:
			for _, method := range d.Methods {
				if tokensNeedInterpolationLowering(methodBodyTokens(method)) {
					return true
				}
			}
		}
	}

	return false
}

func fileHasInterpolationExpression(file *File) bool {
	for _, declaration := range file.Decls {
		var tokens []Token
		switch value := declaration.(type) {
		case *MixedDecl:
			tokens = mixedDeclTokens(value)
		case *FunctionDecl:
			tokens = methodBodyTokens(value.Method)
		case *GoDecl:
			tokens = goDeclTokens(value)
		case *ValueDecl:
			tokens = valueDeclTokens(value)
		case *ClassDecl:
			for _, method := range value.Methods {
				if tokensHaveInterpolation(methodBodyTokens(method)) {
					return true
				}
			}
			continue
		case *ExtendDecl:
			for _, method := range value.Methods {
				if tokensHaveInterpolation(methodBodyTokens(method)) {
					return true
				}
			}
			continue
		default:
			continue
		}
		if tokensHaveInterpolation(tokens) {
			return true
		}
	}
	return false
}

func tokensNeedInterpolationLowering(tokens []Token) bool {
	if tokensHaveInterpolation(tokens) {
		return true
	}
	for _, token := range tokens {
		if token.Kind != TokenString {
			continue
		}
		content := token.Text[1 : len(token.Text)-1]
		if strings.Contains(content, "{{{{") || strings.Contains(content, "}}}}") || strings.Contains(content, `\{{`) {
			return true
		}
	}
	return false
}

func tokensHaveInterpolation(tokens []Token) bool {
	for _, token := range tokens {
		if token.Kind != TokenString {
			continue
		}
		if len(token.Text) < 2 {
			continue
		}
		if interpolationLiteralHasExpression(token.Text[1 : len(token.Text)-1]) {
			return true
		}
	}
	return false
}

func sourceHasInterpolation(src string) bool {
	for i := 0; i < len(src); {
		if src[i] == '/' && i+1 < len(src) && src[i+1] == '/' {
			end := strings.IndexByte(src[i+2:], '\n')
			if end < 0 {
				return false
			}
			i += end + 2
			continue
		}
		if src[i] == '/' && i+1 < len(src) && src[i+1] == '*' {
			end := strings.Index(src[i+2:], "*/")
			if end < 0 {
				return false
			}
			i += end + 4
			continue
		}
		if src[i] == '"' || src[i] == '\'' {
			end, err := skipQuoted(src, i, src[i])
			if err != nil {
				return false
			}
			if interpolationLiteralHasExpression(src[i+1 : end]) {
				return true
			}
			i = end + 1
			continue
		}
		if src[i] == '`' {
			end := strings.IndexByte(src[i+1:], '`')
			if end < 0 {
				return false
			}
			i += end + 2
			continue
		}
		i++
	}
	return false
}

func interpolationLiteralHasExpression(content string) bool {
	for i := 0; i+1 < len(content); {
		if content[i] == '\\' && i+2 < len(content) && content[i+1] == '{' && content[i+2] == '{' {
			i += 3
			continue
		}
		if content[i] != '{' || content[i+1] != '{' {
			i++
			continue
		}
		if i+3 < len(content) && content[i:i+4] == "{{{{" {
			i += 4
			continue
		}
		return true
	}
	return false
}

func classesInFile(file *File) map[string]*ClassDecl {
	classes := map[string]*ClassDecl{}

	for _, decl := range file.Decls {
		if class, ok := decl.(*ClassDecl); ok {
			classes[class.Name] = class
		}
	}

	return classes
}

// transformConstructors lowers GPP class calls into Go struct literals.
// Positional arguments use the class field order; named arguments use the
// field names written by the caller.
func transformConstructors(src string, context constructorContext) (string, error) {
	if transformed, handled, err := transformConstructorsAST(src, context); handled {
		return transformed, err
	}
	return src, nil
}

type constructorCallNode struct {
	call   *CallExpr
	name   string
	target constructorTarget
	start  int
	end    int
}

func transformConstructorsAST(src string, context constructorContext) (string, bool, error) {
	tokens, err := LexSource("constructors", src)
	if err != nil {
		return src, false, nil
	}
	blocks := []*BlockStmt{}
	functions := parseTopLevelFunctions("constructors", "main", src, 0, src, "", 0)
	if len(functions) > 0 {
		for _, function := range functions {
			if function != nil && function.Method.BodyAST != nil {
				blocks = append(blocks, function.Method.BodyAST)
			}
		}
	} else if block, parseErr := ParseBodyAST(tokens); parseErr == nil && block != nil {
		blocks = append(blocks, block)
	}
	if len(blocks) == 0 {
		return src, false, nil
	}
	calls := []constructorCallNode{}
	for _, block := range blocks {
		collectConstructorBodyExpressions(block, func(expression ExprNode) {
			collectConstructorCalls(expression, context, &calls)
		})
	}
	if len(calls) == 0 {
		return src, false, nil
	}

	// Lower only outermost constructor calls. The structured expression
	// lowerer handles nested constructor expressions while this pass avoids
	// overlapping source edits.
	outermost := make([]constructorCallNode, 0, len(calls))
	for index, candidate := range calls {
		nested := false
		for otherIndex, other := range calls {
			if index == otherIndex {
				continue
			}
			if other.start <= candidate.start && other.end >= candidate.end &&
				(other.start < candidate.start || other.end > candidate.end) {
				nested = true
				break
			}
		}
		if !nested {
			outermost = append(outermost, candidate)
		}
	}
	if len(outermost) == 0 {
		return src, false, nil
	}

	type edit struct {
		start int
		end   int
		text  string
	}
	edits := make([]edit, 0, len(outermost))
	for _, candidate := range outermost {
		lowered, loweredHandled, lowerErr := constructorExprNode(candidate.call, context)
		if lowerErr != nil {
			return "", true, lowerErr
		}
		if !loweredHandled {
			return src, false, nil
		}
		literal, emitErr := goExprNode(lowered)
		if emitErr != nil {
			return src, false, nil
		}
		literalSource, formatErr := formatNode(literal)
		if formatErr != nil {
			return "", true, formatErr
		}
		// Go requires parentheses around pointer composite literals used as a
		// selector receiver, such as (&T{...}).Method().
		if constructorCallHasSelectorSuffix(src, candidate.end) {
			literalSource = "(" + literalSource + ")"
		}
		edits = append(edits, edit{start: candidate.start, end: candidate.end, text: literalSource})
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].start > edits[j].start })
	for _, edit := range edits {
		if edit.start < 0 || edit.end > len(src) || edit.start >= edit.end {
			return src, false, nil
		}
		src = src[:edit.start] + edit.text + src[edit.end:]
	}
	return src, true, nil
}

func constructorCallHasSelectorSuffix(src string, end int) bool {
	if end < 0 || end > len(src) {
		return false
	}
	return strings.HasPrefix(strings.TrimLeft(src[end:], " \t\r\n"), ".")
}

func collectConstructorBodyExpressions(block *BlockStmt, visit func(ExprNode)) {
	if block == nil {
		return
	}
	for _, statement := range block.Statements {
		collectConstructorStmtExpressions(statement, visit)
	}
}

func collectConstructorStmtExpressions(statement Stmt, visit func(ExprNode)) {
	walkStmtExpressions(statement, visit)
}

func collectConstructorStructuredHeader(statement Stmt, visit func(ExprNode)) {
	switch value := statement.(type) {
	case *IfStmt:
		visit(value.Condition)
	case *ForStmt:
		visit(value.Init)
		visit(value.Condition)
		visit(value.Post)
		visit(value.RangeExpr)
	case *SwitchStmt:
		visit(value.Tag)
	case *CaseStmt:
		for _, expression := range value.Clause.Expressions {
			visit(expression)
		}
	}
}

func collectConstructorCalls(expression ExprNode, context constructorContext, result *[]constructorCallNode) {
	if expression == nil {
		return
	}
	switch value := expression.(type) {
	case *CallExpr:
		if name, target, ok := constructorTargetForCallee(value.Callee, context); ok {
			span := value.Span()
			*result = append(*result, constructorCallNode{call: value, name: name, target: target, start: span.Start, end: span.End})
		} else if name, _, ok := namedStructConstructorForCallee(value.Callee, context); ok {
			span := value.Span()
			*result = append(*result, constructorCallNode{call: value, name: name, start: span.Start, end: span.End})
		}
		collectConstructorCalls(value.Callee, context, result)
		for _, argument := range value.Arguments {
			collectConstructorCalls(argument.Value, context, result)
		}
	case *UnaryExpr:
		collectConstructorCalls(value.Operand, context, result)
	case *BinaryExpr:
		collectConstructorCalls(value.Left, context, result)
		collectConstructorCalls(value.Right, context, result)
	case *AssignmentExpr:
		for _, expression := range value.Left {
			collectConstructorCalls(expression, context, result)
		}
		for _, expression := range value.Right {
			collectConstructorCalls(expression, context, result)
		}
	case *SelectorExpr:
		collectConstructorCalls(value.Receiver, context, result)
	case *IndexExpr:
		collectConstructorCalls(value.Receiver, context, result)
		collectConstructorCalls(value.Index, context, result)
	case *IndexListExpr:
		collectConstructorCalls(value.Receiver, context, result)
		for _, index := range value.Indices {
			collectConstructorCalls(index, context, result)
		}
	case *SliceExpr:
		collectConstructorCalls(value.Receiver, context, result)
		collectConstructorCalls(value.Low, context, result)
		collectConstructorCalls(value.High, context, result)
		collectConstructorCalls(value.Max, context, result)
	case *TypeAssertExpr:
		collectConstructorCalls(value.Expression, context, result)
	case *PostfixExpr:
		collectConstructorCalls(value.Expression, context, result)
	case *SpreadExpr:
		collectConstructorCalls(value.Expression, context, result)
	case *TypeExpr:
		// Type expressions do not contain constructor calls.
	case *SendExpr:
		collectConstructorCalls(value.Channel, context, result)
		collectConstructorCalls(value.Value, context, result)
	case *ParenthesizedExpr:
		collectConstructorCalls(value.Inner, context, result)
	case *CompositeLiteralExpr:
		for _, element := range value.Elements {
			collectConstructorCalls(element.Key, context, result)
			collectConstructorCalls(element.Value, context, result)
		}
	case *InterpolatedStringExpr:
		for _, segment := range value.Segments {
			collectConstructorCalls(segment.Expression, context, result)
		}
	case *LambdaExpr:
		collectConstructorCalls(value.Body, context, result)
		collectConstructorBodyExpressions(value.BlockBody, func(expression ExprNode) {
			collectConstructorCalls(expression, context, result)
		})
	case *FunctionLiteralExpr:
		collectConstructorBodyExpressions(value.Body, func(expression ExprNode) {
			collectConstructorCalls(expression, context, result)
		})
	case *TokenExpr:
		collectConstructorCallsFromTokens(value.Tokens, context, result)
	}
}

// collectConstructorCallsFromTokens handles a syntax-preserving expression
// fallback without converting it back into source text. This is needed for a
// small class of mixed Go/GPP statements whose header contains more than one
// expression; the token stream still gives us exact call boundaries.
func collectConstructorCallsFromTokens(tokens []Token, context constructorContext, result *[]constructorCallNode) {
	clean := significantSyntaxTokens(tokens)
	for index := 0; index < len(clean); index++ {
		if clean[index].Kind != TokenIdentifier && clean[index].Kind != TokenKeyword {
			continue
		}
		nameEnd := index + 1
		for nameEnd+1 < len(clean) && clean[nameEnd].Text == "." &&
			(clean[nameEnd+1].Kind == TokenIdentifier || clean[nameEnd+1].Kind == TokenKeyword) {
			nameEnd += 2
		}
		name := clean[index].Text
		if nameEnd > index+1 {
			parts := []string{name}
			for part := index + 2; part < nameEnd; part += 2 {
				parts = append(parts, clean[part].Text)
			}
			name = strings.Join(parts, ".")
		}
		if _, exists := context.Targets[name]; !exists || nameEnd >= len(clean) || clean[nameEnd].Text != "(" {
			continue
		}
		close := matchingTokenParen(clean, nameEnd)
		if close < 0 {
			continue
		}
		expression, err := ParseExpressionTokens(clean[index : close+1])
		call, ok := expression.(*CallExpr)
		if err != nil || !ok {
			continue
		}
		collectConstructorCalls(call, context, result)
		index = close
	}
}

func matchingTokenParen(tokens []Token, open int) int {
	depth := 0
	for index := open; index < len(tokens); index++ {
		switch tokens[index].Text {
		case "(":
			depth++
		case ")":
			depth--
			if depth == 0 {
				return index
			}
		}
	}
	return -1
}

func constructorTargetForCallee(callee ExprNode, context constructorContext) (string, constructorTarget, bool) {
	base := callee
	var typeArguments []string
	switch value := callee.(type) {
	case *IndexExpr:
		base = value.Receiver
		argument, ok := genericTypeArgumentSource(value.Index)
		if !ok {
			return "", constructorTarget{}, false
		}
		typeArguments = []string{argument}
	case *IndexListExpr:
		base = value.Receiver
		for _, index := range value.Indices {
			argument, ok := genericTypeArgumentSource(index)
			if !ok {
				return "", constructorTarget{}, false
			}
			typeArguments = append(typeArguments, argument)
		}
	}
	name, ok := directSelectorPath(base)
	if !ok {
		return "", constructorTarget{}, false
	}
	name = strings.TrimSpace(name)
	target, ok := context.Targets[name]
	if ok && len(typeArguments) != 0 {
		name += "[" + strings.Join(typeArguments, ", ") + "]"
	}
	return name, target, ok
}

func namedStructConstructorForCallee(callee ExprNode, context constructorContext) (string, []constructorField, bool) {
	name, ok := directSelectorPath(callee)
	if !ok {
		return "", nil, false
	}
	name = strings.TrimSpace(name)
	fields, ok := context.StructConstructors[name]
	return name, fields, ok
}

func genericTypeArgumentSource(expression ExprNode) (string, bool) {
	switch value := expression.(type) {
	case *TypeExpr:
		if value.Type != nil {
			text, err := typeNodeSource(value.Type)
			return text, err == nil && text != ""
		}
	case *NameExpr:
		return value.Name, value.Name != ""
	case *SelectorExpr:
		text, ok := directSelectorPath(value)
		return text, ok
	}
	return "", false
}

type constructorField struct {
	Name        string
	Type        string
	Path        []string
	Owner       string
	File        *File
	Annotations []AnnotationUse
}

func constructorFields(class *ClassDecl, classes map[string]*ClassDecl, prefix []string, visiting map[*ClassDecl]bool) ([]constructorField, error) {
	return constructorFieldsWithSubstitution(class, classes, prefix, visiting, nil)
}

func constructorFieldsWithSubstitution(class *ClassDecl, classes map[string]*ClassDecl, prefix []string, visiting map[*ClassDecl]bool, substitutions map[string]TypeNode) ([]constructorField, error) {
	if visiting[class] {
		return nil, fmt.Errorf("inheritance cycle involving class %s", class.Name)
	}

	visiting[class] = true
	defer delete(visiting, class)

	fields := []constructorField{}
	for parentIndex, parentName := range classParentNames(class) {
		parent, ok := classes[parentName]
		if !ok {
			return nil, fmt.Errorf(
				"class %s has unresolved parent %s",
				class.Name,
				parentName,
			)
		}

		parentType := TypeNode(nil)
		if parentIndex < len(class.ParentAST) {
			parentType = substituteTypeParameters(class.ParentAST[parentIndex], substitutions)
		}
		parentFields, err := constructorFieldsWithSubstitution(
			parent,
			classes,
			append(prefix, classParentFieldName(parentName)),
			visiting,
			classTypeSubstitutions(parent, parentType),
		)
		if err != nil {
			return nil, err
		}
		fields = append(fields, parentFields...)
	}

	for _, field := range class.Fields {
		fieldType := field.TypeAST
		if fieldType != nil {
			fieldType = substituteTypeParameters(fieldType, substitutions)
		}
		fieldTypeText, err := typeNodeSource(fieldType)
		if err != nil || fieldTypeText == "" {
			fieldTypeText = fieldTypeSource(field)
		}
		fields = append(fields, constructorField{
			Name:        field.Name,
			Type:        fieldTypeText,
			Path:        append([]string(nil), prefix...),
			Owner:       class.Name,
			File:        field.Owner,
			Annotations: field.Annotations,
		})
	}

	return fields, nil
}

func constructorFieldsVisibleToClass(class *ClassDecl, classes map[string]*ClassDecl) ([]constructorField, error) {
	fields, err := constructorFields(class, classes, nil, map[*ClassDecl]bool{})
	if err != nil {
		return nil, err
	}
	visible := fields[:0]
	for _, field := range fields {
		if len(field.Path) > 0 && !memberVisibleToSubclass(field.Name) {
			continue
		}
		visible = append(visible, field)
	}
	return visible, nil
}

func constructorFieldsVisibleToCaller(fields []constructorField, callerClass string) []constructorField {
	visible := fields[:0]
	for _, field := range fields {
		if memberVisibility(field.Name) == memberPrivate && field.Owner != callerClass {
			continue
		}
		visible = append(visible, field)
	}
	return visible
}

func classParentFieldName(parentName string) string {
	if dot := strings.LastIndex(parentName, "."); dot >= 0 {
		return parentName[dot+1:]
	}
	return parentName
}

func expressionTypeName(expression ExprNode) (string, bool) {
	switch value := expression.(type) {
	case *NameExpr:
		return value.Name, true
	case *SelectorExpr:
		prefix, ok := expressionTypeName(value.Receiver)
		if !ok {
			return "", false
		}
		return prefix + "." + value.Name, true
	case *CompositeLiteralExpr:
		typeName, err := typeNodeSource(value.Type)
		return typeName, err == nil && typeName != ""
	case *IndexListExpr:
		return expressionTypeName(value.Receiver)
	case *UnaryExpr:
		if value.Operator == "&" {
			return expressionTypeName(value.Operand)
		}
	case *TypeAssertExpr:
		if !value.TypeSwitch && value.Type != nil {
			if typeName, err := typeNodeSource(value.Type); err == nil {
				return typeName, true
			}
		}
	case *PostfixExpr:
		return expressionTypeName(value.Expression)
	case *SpreadExpr:
		return expressionTypeName(value.Expression)
	case *TypeExpr:
		if value.Type != nil {
			if typeName, err := typeNodeSource(value.Type); err == nil {
				return typeName, true
			}
		}
	case *SendExpr:
		return expressionTypeName(value.Value)
	case *FunctionLiteralExpr:
		if value.Type != nil {
			if typeName, err := typeNodeSource(value.Type); err == nil {
				return typeName, true
			}
		}
	}
	return "", false
}

func dispatchTargetForTypeName(typeName string, context constructorContext) (constructorTarget, bool) {
	name := strings.TrimSpace(typeName)
	if target, ok := context.Targets[name]; ok && classHasDerived(target.Class, target.Classes) {
		return target, true
	}
	return constructorTarget{}, false
}

func resolveConstructorField(fields []constructorField, name string) (constructorField, error) {
	parts := strings.Split(name, ".")
	if len(parts) == 0 {
		return constructorField{}, fmt.Errorf("invalid named argument %q", name)
	}

	for _, part := range parts {
		if !isIdentifier(part) {
			return constructorField{}, fmt.Errorf("invalid named argument %q", name)
		}
	}

	matches := []constructorField{}
	for _, field := range fields {
		fieldParts := append(append([]string(nil), field.Path...), field.Name)
		if strings.Join(fieldParts, ".") == name {
			matches = append(matches, field)
		}
	}

	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) > 1 {
		return constructorField{}, fmt.Errorf(
			"ambiguous named argument %s; qualify it with its parent class",
			name,
		)
	}

	// A direct child field shadows promoted parent fields, matching Go's
	// selector behavior. Otherwise an unqualified inherited name is allowed
	// only when exactly one field has that name.
	if len(parts) == 1 {
		direct := []constructorField{}
		for _, field := range fields {
			if field.Name == name && len(field.Path) == 0 {
				direct = append(direct, field)
			}
		}
		if len(direct) == 1 {
			return direct[0], nil
		}

		unqualified := []constructorField{}
		for _, field := range fields {
			if field.Name == name {
				unqualified = append(unqualified, field)
			}
		}
		if len(unqualified) == 1 {
			return unqualified[0], nil
		}
		if len(unqualified) > 1 {
			return constructorField{}, fmt.Errorf(
				"ambiguous named argument %s; qualify it with its parent class",
				name,
			)
		}
	}

	return constructorField{}, fmt.Errorf("unknown field %s", name)
}

func descriptorName(qualifier, className string) string {
	if qualifier == "" {
		return "Gpp" + className + "Class"
	}
	return qualifier + ".Gpp" + className + "Class"
}

func qualifyTypeName(name, qualifier string) string {
	if qualifier == "" {
		return name
	}
	return qualifier + "." + name
}

func splitTopLevel(src string, separator byte) ([]string, error) {
	parts := []string{}
	start := 0
	parenDepth := 0
	braceDepth := 0
	bracketDepth := 0

	for i := 0; i < len(src); i++ {
		switch src[i] {
		case '"', '\'':
			end, err := skipQuoted(src, i, src[i])
			if err != nil {
				return nil, err
			}
			i = end

		case '`':
			end := strings.IndexByte(src[i+1:], '`')
			if end < 0 {
				return nil, fmt.Errorf("unterminated raw string")
			}
			i += end + 1

		case '(':
			parenDepth++
		case ')':
			parenDepth--
		case '{':
			braceDepth++
		case '}':
			braceDepth--
		case '[':
			bracketDepth++
		case ']':
			bracketDepth--
		case '/':
			if i+1 < len(src) && src[i+1] == '/' {
				end := strings.IndexByte(src[i+2:], '\n')
				if end < 0 {
					return nil, fmt.Errorf("comment after argument")
				}
				i += end + 2
			} else if i+1 < len(src) && src[i+1] == '*' {
				end := strings.Index(src[i+2:], "*/")
				if end < 0 {
					return nil, fmt.Errorf("unterminated comment")
				}
				i += end + 3
			}
		}

		if src[i] == separator &&
			parenDepth == 0 && braceDepth == 0 && bracketDepth == 0 {
			parts = append(parts, src[start:i])
			start = i + 1
		}
	}

	parts = append(parts, src[start:])
	return parts, nil
}

func topLevelColon(src string) int {
	parenDepth := 0
	braceDepth := 0
	bracketDepth := 0

	for i := 0; i < len(src); i++ {
		switch src[i] {
		case '"', '\'':
			end, err := skipQuoted(src, i, src[i])
			if err != nil {
				return -1
			}
			i = end
		case '`':
			end := strings.IndexByte(src[i+1:], '`')
			if end < 0 {
				return -1
			}
			i += end + 1
		case '(':
			parenDepth++
		case ')':
			parenDepth--
		case '{':
			braceDepth++
		case '}':
			braceDepth--
		case '[':
			bracketDepth++
		case ']':
			bracketDepth--
		case ':':
			if parenDepth == 0 && braceDepth == 0 && bracketDepth == 0 {
				return i
			}
		}
	}

	return -1
}

func isIdentifier(value string) bool {
	name, n := readIdent(value)
	return value != "" && n == len(value) && name == value
}

func isIdentPart(value byte) bool {
	return value >= 'A' && value <= 'Z' ||
		value >= 'a' && value <= 'z' ||
		value >= '0' && value <= '9' ||
		value == '_'
}

func transformInterpolation(src string) string {
	return transformInterpolationWithName(src, "fmt")
}

func transformInterpolationWithName(src, fmtName string) string {
	transformed, _ := transformInterpolationWithNameChecked(src, fmtName)
	return transformed
}

func transformInterpolationWithNameChecked(src, fmtName string) (string, error) {
	tokens, err := LexSource("interpolation", src)
	if err != nil {
		return src, err
	}
	fmtCall := fmtName + ".Sprintf"
	if fmtName == "Sprintf" {
		fmtCall = fmtName
	}
	type replacement struct {
		start int
		end   int
		text  string
	}
	replacements := []replacement{}
	for _, token := range tokens {
		if token.Kind != TokenString && token.Kind != TokenRawString {
			continue
		}
		expression, parseErr := parseInterpolatedString(token)
		if parseErr != nil {
			return src, parseErr
		}
		if expression == nil {
			continue
		}
		interpolated, ok := expression.(*InterpolatedStringExpr)
		if !ok {
			return src, fmt.Errorf("internal error: interpolation did not produce an interpolated string AST")
		}
		lowered, renderErr := renderInterpolatedStringExpr(interpolated, fmtCall)
		if renderErr != nil {
			return src, renderErr
		}
		replacements = append(replacements, replacement{start: token.Span.Start, end: token.Span.End, text: lowered})
	}
	for index := len(replacements) - 1; index >= 0; index-- {
		change := replacements[index]
		if change.start < 0 || change.end > len(src) || change.start > change.end {
			return src, fmt.Errorf("invalid interpolation source span [%d,%d)", change.start, change.end)
		}
		src = src[:change.start] + change.text + src[change.end:]
	}
	return src, nil
}

// transformMethodInterpolation lowers interpolation from the parsed body AST.
// Structured methods must not silently fall back to scanning executable source.
func transformMethodInterpolation(method Method, fmtName string) (string, error) {
	source := methodBodySource(method)
	if method.BodyAST == nil {
		return source, fmt.Errorf("method %s has no structured body AST for interpolation lowering", method.Name)
	}
	if method.Owner == nil {
		body, err := goBlockNode(method.BodyAST, "")
		if err != nil {
			return source, fmt.Errorf("method %s cannot be emitted from its structured body AST: %w", method.Name, err)
		}
		var output bytes.Buffer
		if err := format.Node(&output, token.NewFileSet(), body); err != nil {
			return source, err
		}
		rendered := strings.TrimSpace(output.String())
		if len(rendered) >= 2 && strings.HasPrefix(rendered, "{") && strings.HasSuffix(rendered, "}") {
			return strings.TrimSpace(rendered[1 : len(rendered)-1]), nil
		}
		return rendered, nil
	}
	transformed, handled, err := transformInterpolationAST(source, method.BodyAST, method.BodySpan.Start, fmtName)
	if err != nil {
		return source, err
	}
	if !handled {
		// The token-level interpolation parser is still AST-based; it is only
		// needed when a surrounding TokenStmt could not expose the literal as a
		// typed body expression.
		return transformInterpolationWithNameChecked(source, fmtName)
	}
	return transformed, nil
}

func transformInterpolationInFunctionSource(source string, function *FunctionDecl, fmtName string) (string, error) {
	if function == nil {
		return source, nil
	}
	method := function.Method
	if method.BodyAST == nil || function.Owner == nil {
		return source, fmt.Errorf("function %s has no structured body AST for interpolation lowering", function.Name)
	}
	body := methodBodySource(method)
	transformed, handled, err := transformInterpolationAST(body, method.BodyAST, method.BodySpan.Start, fmtName)
	if err != nil {
		return source, err
	}
	if !handled {
		return transformInterpolationWithNameChecked(body, fmtName)
	}
	if transformed == body {
		transformed, err = transformEscapedInterpolationChecked(transformed)
		if err != nil {
			return source, err
		}
		if transformed == body {
			return source, nil
		}
	} else {
		transformed, err = transformEscapedInterpolationChecked(transformed)
		if err != nil {
			return source, err
		}
	}
	start := method.BodySpan.Start - function.SourceSpan.Start
	end := method.BodySpan.End - function.SourceSpan.Start
	if start < 0 || end > len(source) || start >= end {
		return source, fmt.Errorf("invalid function body source span [%d,%d)", start, end)
	}
	return source[:start] + transformed + source[end:], nil
}

// transformEscapedInterpolationChecked handles escaped template braces that
// contain no GPP expression. A body may already have had ordinary
// interpolations lowered by the AST pass; this narrow follow-up is safe because
// it only rewrites tokens that still contain doubled braces.
func transformEscapedInterpolationChecked(src string) (string, error) {
	tokens, err := LexSource("escaped interpolation", src)
	if err != nil {
		return src, err
	}
	type replacement struct {
		start int
		end   int
		text  string
	}
	replacements := []replacement{}
	for _, token := range tokens {
		if token.Kind != TokenString || len(token.Text) < 2 {
			continue
		}
		content := token.Text[1 : len(token.Text)-1]
		if !strings.Contains(content, "{{{{") && !strings.Contains(content, "}}}}") && !strings.Contains(content, `\{{`) {
			continue
		}
		expression, parseErr := parseInterpolatedString(token)
		if parseErr != nil {
			return src, parseErr
		}
		interpolated, ok := expression.(*InterpolatedStringExpr)
		if !ok {
			continue
		}
		containsExpression := false
		for _, segment := range interpolated.Segments {
			if segment.Expression != nil {
				containsExpression = true
				break
			}
		}
		if containsExpression {
			continue
		}
		text, renderErr := renderInterpolatedStringExpr(interpolated, "fmt.Sprintf")
		if renderErr != nil {
			return src, renderErr
		}
		replacements = append(replacements, replacement{start: token.Span.Start, end: token.Span.End, text: text})
	}
	for index := len(replacements) - 1; index >= 0; index-- {
		change := replacements[index]
		if change.start < 0 || change.end > len(src) || change.start > change.end {
			return src, fmt.Errorf("invalid escaped interpolation source span [%d,%d)", change.start, change.end)
		}
		src = src[:change.start] + change.text + src[change.end:]
	}
	return src, nil
}

func transformInterpolationAST(source string, block *BlockStmt, sourceBase int, fmtName string) (string, bool, error) {
	if block == nil {
		return source, false, nil
	}
	expressions := []*InterpolatedStringExpr{}
	collectInterpolationBlockExpressions(block, &expressions)
	if len(expressions) == 0 {
		if tokens, lexErr := LexSource("interpolation", source); lexErr == nil && tokensHaveInterpolation(tokens) {
			// Preserve the handled=false signal so the token-level interpolation
			// parser can produce the precise literal diagnostic or lower a valid
			// literal retained inside a TokenStmt. Plain composite literals such
			// as `[]T{{...}}` are not interpolation syntax.
			return source, false, nil
		}
		return source, true, nil
	}
	type replacement struct {
		start int
		end   int
		text  string
	}
	replacements := make([]replacement, 0, len(expressions))
	fmtCall := fmtName + ".Sprintf"
	if fmtName == "Sprintf" {
		fmtCall = fmtName
	}
	for _, expression := range expressions {
		if expression == nil {
			continue
		}
		span := expression.Span()
		start := span.Start - sourceBase
		end := span.End - sourceBase
		if start < 0 || end > len(source) || start >= end {
			return source, true, fmt.Errorf("invalid interpolation source span [%d,%d)", start, end)
		}
		text, err := renderInterpolatedStringExpr(expression, fmtCall)
		if err != nil {
			return source, true, err
		}
		replacements = append(replacements, replacement{start: start, end: end, text: text})
	}
	for index := len(replacements) - 1; index >= 0; index-- {
		change := replacements[index]
		source = source[:change.start] + change.text + source[change.end:]
	}
	return source, true, nil
}

func collectInterpolationBlockExpressions(block *BlockStmt, result *[]*InterpolatedStringExpr) {
	if block == nil {
		return
	}
	for _, statement := range block.Statements {
		collectInterpolationStmtExpressions(statement, result)
	}
}

func collectInterpolationStmtExpressions(statement Stmt, result *[]*InterpolatedStringExpr) {
	walkStmtExpressions(statement, func(expression ExprNode) {
		collectInterpolatedExprs(expression, result)
	})
}

func collectInterpolationStructuredHeader(statement Stmt, result *[]*InterpolatedStringExpr) {
	if statement == nil {
		return
	}
	switch value := statement.(type) {
	case *IfStmt:
		collectInterpolatedExprs(value.Init, result)
		collectInterpolatedExprs(value.Condition, result)
	case *ForStmt:
		collectInterpolatedExprs(value.Init, result)
		collectInterpolatedExprs(value.Condition, result)
		collectInterpolatedExprs(value.Post, result)
		collectInterpolatedExprs(value.RangeExpr, result)
	case *SwitchStmt:
		collectInterpolatedExprs(value.Init, result)
		collectInterpolatedExprs(value.Tag, result)
	case *CaseStmt:
		for _, expression := range value.Clause.Expressions {
			collectInterpolatedExprs(expression, result)
		}
	}
}

func collectInterpolatedExprs(expression ExprNode, result *[]*InterpolatedStringExpr) {
	if expression == nil {
		return
	}
	switch value := expression.(type) {
	case *InterpolatedStringExpr:
		*result = append(*result, value)
		for _, segment := range value.Segments {
			collectInterpolatedExprs(segment.Expression, result)
		}
	case *UnaryExpr:
		collectInterpolatedExprs(value.Operand, result)
	case *BinaryExpr:
		collectInterpolatedExprs(value.Left, result)
		collectInterpolatedExprs(value.Right, result)
	case *AssignmentExpr:
		for _, expression := range value.Left {
			collectInterpolatedExprs(expression, result)
		}
		for _, expression := range value.Right {
			collectInterpolatedExprs(expression, result)
		}
	case *SelectorExpr:
		collectInterpolatedExprs(value.Receiver, result)
	case *IndexExpr:
		collectInterpolatedExprs(value.Receiver, result)
		collectInterpolatedExprs(value.Index, result)
	case *IndexListExpr:
		collectInterpolatedExprs(value.Receiver, result)
		for _, index := range value.Indices {
			collectInterpolatedExprs(index, result)
		}
	case *SliceExpr:
		collectInterpolatedExprs(value.Receiver, result)
		collectInterpolatedExprs(value.Low, result)
		collectInterpolatedExprs(value.High, result)
		collectInterpolatedExprs(value.Max, result)
	case *TypeAssertExpr:
		collectInterpolatedExprs(value.Expression, result)
	case *PostfixExpr:
		collectInterpolatedExprs(value.Expression, result)
	case *SpreadExpr:
		collectInterpolatedExprs(value.Expression, result)
	case *TypeExpr:
		// Type expressions do not contain interpolation.
	case *SendExpr:
		collectInterpolatedExprs(value.Channel, result)
		collectInterpolatedExprs(value.Value, result)
	case *CallExpr:
		collectInterpolatedExprs(value.Callee, result)
		for _, argument := range value.Arguments {
			collectInterpolatedExprs(argument.Value, result)
		}
	case *ParenthesizedExpr:
		collectInterpolatedExprs(value.Inner, result)
	case *CompositeLiteralExpr:
		for _, element := range value.Elements {
			collectInterpolatedExprs(element.Key, result)
			collectInterpolatedExprs(element.Value, result)
		}
	case *LambdaExpr:
		collectInterpolatedExprs(value.Body, result)
		collectInterpolationBlockExpressions(value.BlockBody, result)
	case *FunctionLiteralExpr:
		collectInterpolationBlockExpressions(value.Body, result)
	}
}

func renderInterpolatedStringExpr(expression *InterpolatedStringExpr, fmtCall string) (string, error) {
	if expression == nil {
		return "", fmt.Errorf("nil interpolated string expression")
	}
	var format strings.Builder
	expressions := []string{}
	for _, segment := range expression.Segments {
		if segment.Expression == nil {
			text := segment.Text
			if !expression.Raw {
				decoded, err := strconv.Unquote(`"` + text + `"`)
				if err != nil {
					return "", fmt.Errorf("invalid interpolated string literal: %w", err)
				}
				text = decoded
			}
			format.WriteString(strings.ReplaceAll(text, "%", "%%"))
			continue
		}
		formatSpec := segment.Format
		if formatSpec == "" {
			formatSpec = "%v"
		}
		if err := validateInterpolationFormat(formatSpec); err != nil {
			return "", err
		}
		format.WriteString(formatSpec)
		expressions = append(expressions, expressionTokensSource(segment.ExpressionTokens))
	}
	if len(expressions) == 0 {
		if expression.Raw {
			return "`" + format.String() + "`", nil
		}
		return strconv.Quote(format.String()), nil
	}
	var result strings.Builder
	fmt.Fprintf(&result, "%s(%q", fmtCall, format.String())
	for _, value := range expressions {
		if strings.TrimSpace(value) == "" {
			return "", fmt.Errorf("empty interpolation expression")
		}
		fmt.Fprintf(&result, ", %s", value)
	}
	result.WriteByte(')')
	return result.String(), nil
}

func expressionTokensSource(tokens []Token) string {
	var result strings.Builder
	var previous *Token
	for index := range tokens {
		token := tokens[index]
		if token.Kind == TokenComment || token.Kind == TokenNewline || token.Kind == TokenEOF {
			continue
		}
		if previous != nil && expressionTokensNeedSpace(*previous, token) {
			result.WriteByte(' ')
		}
		result.WriteString(token.Text)
		copyToken := token
		previous = &copyToken
	}
	return result.String()
}

// tokenExpressionSource preserves statement-like separators inside a
// token-preserving expression fallback. Compact expression printing is
// sufficient for ordinary expressions, but multiline anonymous struct types
// use newlines as field separators; dropping them joins fields into invalid
// Go. Newlines inside calls and indexes remain ordinary whitespace.
func tokenExpressionSource(tokens []Token) string {
	var result strings.Builder
	var previous *Token
	braceDepth, parenDepth, bracketDepth := 0, 0, 0
	for index := range tokens {
		token := tokens[index]
		if token.Kind == TokenEOF {
			continue
		}
		if token.Kind == TokenNewline {
			if braceDepth > 0 && parenDepth == 0 && bracketDepth == 0 && previous != nil && previous.Text != "{" && previous.Text != ";" && previous.Text != "," {
				result.WriteByte(';')
			} else {
				result.WriteByte(' ')
			}
			previous = nil
			continue
		}
		if token.Kind == TokenComment {
			if previous != nil {
				result.WriteByte(' ')
			}
			result.WriteString(token.Text)
			previous = nil
			continue
		}
		if previous != nil && expressionTokensNeedSpace(*previous, token) {
			result.WriteByte(' ')
		}
		result.WriteString(token.Text)
		switch token.Text {
		case "{":
			braceDepth++
		case "}":
			if braceDepth > 0 {
				braceDepth--
			}
		case "(":
			parenDepth++
		case ")":
			if parenDepth > 0 {
				parenDepth--
			}
		case "[":
			bracketDepth++
		case "]":
			if bracketDepth > 0 {
				bracketDepth--
			}
		}
		copyToken := token
		previous = &copyToken
	}
	return strings.TrimSpace(result.String())
}

func expressionTokensNeedSpace(previous, current Token) bool {
	word := func(token Token) bool {
		return token.Kind == TokenIdentifier || token.Kind == TokenKeyword || token.Kind == TokenNumber
	}
	if word(previous) && word(current) {
		return true
	}
	if previous.Kind != TokenOperator && current.Kind != TokenOperator {
		return false
	}
	// Keep two adjacent operators from being fused into a different token
	// when the original expression contained whitespace, for example `x - -1`
	// becoming `x--1`.
	fused := previous.Text + current.Text
	if fused == "//" || fused == "/*" {
		return true
	}
	for _, operator := range gppOperators {
		if fused == operator {
			return true
		}
	}
	return false
}

func findInterpolationEnd(src string, start int) (int, error) {
	parenDepth, braceDepth, bracketDepth := 0, 0, 0
	for i := start; i < len(src); i++ {
		if src[i] == '"' || src[i] == '\'' {
			end, err := skipQuoted(src, i, src[i])
			if err != nil {
				return 0, err
			}
			i = end
			continue
		}
		if src[i] == '`' {
			end := strings.IndexByte(src[i+1:], '`')
			if end < 0 {
				return 0, fmt.Errorf("unterminated raw string in interpolation")
			}
			i += end + 1
			continue
		}
		if src[i] == '/' && i+1 < len(src) && src[i+1] == '/' {
			end := strings.IndexByte(src[i+2:], '\n')
			if end < 0 {
				return 0, fmt.Errorf("unterminated interpolation")
			}
			i += end + 2
			continue
		}
		if src[i] == '/' && i+1 < len(src) && src[i+1] == '*' {
			end := strings.Index(src[i+2:], "*/")
			if end < 0 {
				return 0, fmt.Errorf("unterminated block comment in interpolation")
			}
			i += end + 3
			continue
		}
		if parenDepth == 0 && braceDepth == 0 && bracketDepth == 0 && src[i] == '}' && i+1 < len(src) && src[i+1] == '}' {
			return i, nil
		}
		switch src[i] {
		case '(':
			parenDepth++
		case ')':
			parenDepth--
		case '{':
			braceDepth++
		case '}':
			braceDepth--
		case '[':
			bracketDepth++
		case ']':
			bracketDepth--
		}
	}
	return 0, fmt.Errorf("unterminated interpolation")
}

func interpolationFormatSeparator(body string) int {
	parenDepth, braceDepth, bracketDepth := 0, 0, 0
	separator := -1
	lastTopLevelColon := -1
	for i := 0; i < len(body); i++ {
		if body[i] == '"' || body[i] == '\'' {
			end, err := skipQuoted(body, i, body[i])
			if err != nil {
				return -1
			}
			i = end
			continue
		}
		if body[i] == '`' {
			end := strings.IndexByte(body[i+1:], '`')
			if end < 0 {
				return -1
			}
			i += end + 1
			continue
		}
		switch body[i] {
		case '(':
			parenDepth++
		case ')':
			parenDepth--
		case '{':
			braceDepth++
		case '}':
			braceDepth--
		case '[':
			bracketDepth++
		case ']':
			bracketDepth--
		case ':':
			if parenDepth == 0 && braceDepth == 0 && bracketDepth == 0 {
				lastTopLevelColon = i
				if strings.HasPrefix(strings.TrimSpace(body[i+1:]), "%") {
					separator = i
				}
			}
		}
	}
	if separator < 0 {
		return lastTopLevelColon
	}
	return separator
}

func validateInterpolationFormat(formatSpec string) error {
	if !strings.HasPrefix(formatSpec, "%") {
		return fmt.Errorf("invalid interpolation format: expected Go fmt format beginning with %%")
	}
	for _, character := range formatSpec[1:] {
		if (character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z') {
			return nil
		}
	}
	return fmt.Errorf("invalid interpolation format: missing fmt verb")
}
