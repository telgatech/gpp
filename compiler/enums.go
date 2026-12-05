package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"path"
	"sort"
	"strconv"
	"strings"
)

var enumBackingTypes = map[string]bool{
	"string": true,
	"int":    true,
	"int8":   true,
	"int16":  true,
	"int32":  true,
	"int64":  true,
	"uint":   true,
	"uint8":  true,
	"uint16": true,
	"uint32": true,
	"uint64": true,
}

func parseEnums(src string, start int) ([]*EnumDecl, int, error) {
	pos := skipSpace(src, start+len("enum"))
	enum, end, err := parseEnumDeclaration(src, pos)
	if err != nil {
		return nil, 0, err
	}
	return []*EnumDecl{enum}, end, nil
}

func parseEnumDeclaration(src string, start int) (*EnumDecl, int, error) {
	name, length := readIdent(src[start:])
	if length == 0 {
		return nil, 0, fmt.Errorf("enum requires a name")
	}
	pos := skipSpace(src, start+length)
	backingType, typeLength := readIdent(src[pos:])
	if typeLength == 0 || !enumBackingTypes[backingType] {
		return nil, 0, fmt.Errorf("enum %s requires a supported scalar backing type", name)
	}
	pos = skipSpace(src, pos+typeLength)
	if pos >= len(src) || src[pos] != '{' {
		return nil, 0, fmt.Errorf("enum %s requires {", name)
	}
	close, err := findMatchingBrace(src, pos)
	if err != nil {
		return nil, 0, err
	}
	enum := &EnumDecl{Name: name, BackingTypeAST: parseTypeText(backingType)}
	if err := parseEnumMembers(enum, src[pos+1:close], src, pos+1); err != nil {
		return nil, 0, err
	}
	return enum, close + 1, nil
}

func parseEnumMembers(enum *EnumDecl, body, source string, sourceOffset int) error {
	backingType := enumBackingType(enum)
	seenNames := map[string]bool{}
	seenValues := map[string]string{}
	integerNext := int64(0)
	unsignedNext := uint64(0)
	var pendingDoc []string
	for pos := 0; pos < len(body); {
		lineStart := pos
		end := lineEnd(body, pos)
		rawLine := body[lineStart:end]
		trimmed := strings.TrimSpace(rawLine)
		pos = end
		if trimmed == "" {
			pendingDoc = nil
			continue
		}
		if strings.HasPrefix(trimmed, "//") {
			comment := strings.TrimSpace(strings.TrimPrefix(trimmed, "//"))
			pendingDoc = append(pendingDoc, comment)
			continue
		}
		line := strings.TrimSpace(enumLineWithoutComment(rawLine))
		if line == "" {
			continue
		}
		name, length := readIdent(line)
		if length == 0 {
			return fmt.Errorf("enum %s has invalid member declaration %q", enum.Name, line)
		}
		if seenNames[name] {
			return fmt.Errorf("enum %s declares member %s more than once", enum.Name, name)
		}
		seenNames[name] = true
		rest := strings.TrimSpace(line[length:])
		valueSource := ""
		if rest == "" {
			switch backingType {
			case "string":
				valueSource = strconv.Quote(name)
			case "int", "int8", "int16", "int32", "int64":
				valueSource = strconv.FormatInt(integerNext, 10)
				integerNext++
			case "uint", "uint8", "uint16", "uint32", "uint64":
				valueSource = strconv.FormatUint(unsignedNext, 10)
				unsignedNext++
			}
		} else {
			if !strings.HasPrefix(rest, "=") {
				return fmt.Errorf("enum member %s has invalid value syntax", name)
			}
			valueSource = strings.TrimSpace(strings.TrimPrefix(rest, "="))
			if valueSource == "" {
				return fmt.Errorf("enum member %s requires a value after =", name)
			}
		}
		canonical, nextInt, nextUint, err := normalizeEnumValue(backingType, valueSource)
		if err != nil {
			return fmt.Errorf("enum member %s: %w", name, err)
		}
		if previous, exists := seenValues[canonical]; exists {
			return fmt.Errorf("duplicate enum value %s for members %s and %s", canonical, previous, name)
		}
		seenValues[canonical] = name
		if backingType == "string" {
			// String members do not have a sequence to reset or advance.
		} else if strings.HasPrefix(backingType, "u") || backingType == "uint" {
			unsignedNext = nextUint
		} else {
			integerNext = nextInt
		}
		valueTokens, tokenErr := LexSource("enum value", canonical)
		if tokenErr != nil {
			return fmt.Errorf("enum member %s: %w", name, tokenErr)
		}
		valueAST, parseErr := ParseExpressionTokens(valueTokens)
		if parseErr != nil || valueAST == nil {
			if parseErr == nil {
				parseErr = fmt.Errorf("value is not a valid expression")
			}
			return fmt.Errorf("enum member %s: %w", name, parseErr)
		}
		nameStart := strings.Index(rawLine, name)
		nameSpan := Span{}
		if nameStart >= 0 {
			nameSpan = sourceSpan(source, sourceOffset+lineStart+nameStart, sourceOffset+lineStart+nameStart+len(name))
		}
		enum.Members = append(enum.Members, EnumMember{Name: name, NameSpan: nameSpan, ValueAST: valueAST, ValueTokens: valueTokens, Doc: strings.Join(pendingDoc, "\n")})
		pendingDoc = nil
	}
	if len(enum.Members) == 0 {
		return fmt.Errorf("enum %s cannot be empty", enum.Name)
	}
	return nil
}

func enumBackingType(enum *EnumDecl) string {
	if enum == nil || enum.BackingTypeAST == nil {
		return ""
	}
	typeName, err := typeNodeSource(enum.BackingTypeAST)
	if err != nil {
		return ""
	}
	return typeName
}

func enumMemberValueSource(member EnumMember) string {
	if member.ValueAST != nil {
		if source, err := expressionNodeSource(member.ValueAST); err == nil {
			return source
		}
	}
	return expressionTokensSource(member.ValueTokens)
}

func enumLineWithoutComment(line string) string {
	for index := 0; index+1 < len(line); index++ {
		if line[index] != '/' || line[index+1] != '/' {
			continue
		}
		quoted := false
		escaped := false
		for cursor := 0; cursor < index; cursor++ {
			switch line[cursor] {
			case '\\':
				escaped = !escaped
			case '"':
				if !escaped {
					quoted = !quoted
				}
				escaped = false
			default:
				escaped = false
			}
		}
		if !quoted {
			return line[:index]
		}
	}
	return line
}

func normalizeEnumValue(backingType, source string) (string, int64, uint64, error) {
	source = strings.TrimSpace(source)
	if backingType == "string" {
		value, err := strconv.Unquote(source)
		if err != nil {
			return "", 0, 0, fmt.Errorf("value %q is not a string literal; expected string", source)
		}
		return strconv.Quote(value), 0, 0, nil
	}
	negative := strings.HasPrefix(source, "-")
	literalSource := source
	if negative {
		literalSource = strings.TrimSpace(strings.TrimPrefix(source, "-"))
	}
	literal := constant.MakeFromLiteral(literalSource, token.INT, 0)
	if literal.Kind() != constant.Int {
		return "", 0, 0, fmt.Errorf("value %q is not an integer; expected %s", source, backingType)
	}
	if negative {
		literal = constant.UnaryOp(token.SUB, literal, 0)
	}
	if strings.HasPrefix(backingType, "u") || backingType == "uint" {
		if constant.Sign(literal) < 0 {
			return "", 0, 0, fmt.Errorf("value %q is negative; expected %s", source, backingType)
		}
		value, ok := constant.Uint64Val(literal)
		if !ok || value > enumUnsignedLimit(backingType) {
			return "", 0, 0, fmt.Errorf("value %q overflows %s", source, backingType)
		}
		return strconv.FormatUint(value, 10), 0, value + 1, nil
	}
	value, ok := constant.Int64Val(literal)
	if !ok || value < enumSignedMin(backingType) || value > enumSignedMax(backingType) {
		return "", 0, 0, fmt.Errorf("value %q overflows %s", source, backingType)
	}
	return strconv.FormatInt(value, 10), value + 1, 0, nil
}

func enumSignedMin(backingType string) int64 {
	bits := enumBitSize(backingType)
	if bits == 64 {
		return -1 << 63
	}
	return -1 << (bits - 1)
}

func enumSignedMax(backingType string) int64 {
	bits := enumBitSize(backingType)
	if bits == 64 {
		return 1<<63 - 1
	}
	return 1<<(bits-1) - 1
}

func enumUnsignedLimit(backingType string) uint64 {
	bits := enumBitSize(backingType)
	if bits == 64 {
		return ^uint64(0)
	}
	return 1<<bits - 1
}

func enumBitSize(backingType string) uint {
	switch backingType {
	case "int8", "uint8":
		return 8
	case "int16", "uint16":
		return 16
	case "int32", "uint32":
		return 32
	default:
		return 64
	}
}

func configureEnumSignatures(context *constructorContext) {
	if context.FunctionSignatures == nil {
		context.FunctionSignatures = map[string][]callableSignature{}
	}
	for name, enum := range context.Enums {
		if strings.Contains(name, ".") {
			continue
		}
		backingType := enum.BackingTypeAST
		if backingType == nil {
			// Synthetic enums created by older callers may not carry the
			// structured backing type yet; preserve that compatibility path.
			backingType = parseTypeText(enumBackingType(enum))
		}
		context.FunctionSignatures[enumFromName(enum)] = []callableSignature{{
			Name:       enumFromName(enum),
			Parameters: []parameterInfo{{Name: "value", TypeAST: backingType}},
			ResultAST: &TupleType{Elements: []TypeNode{
				&NamedType{Parts: []string{enum.Name}},
				&NamedType{Parts: []string{"error"}},
			}},
		}}
	}
}

func configureImportedEnums(context *constructorContext, file *File, model *SemanticModel, modulePath string) {
	imports, err := goImports(file)
	if err != nil {
		return
	}
	for _, spec := range imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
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
		alias := path.Base(importPath)
		if spec.Name != nil {
			alias = spec.Name.Name
		}
		if alias == "_" {
			continue
		}
		for name, enum := range pkg.Enums {
			key := alias + "." + name
			if alias == "." {
				key = name
			}
			context.Enums[key] = enum
			for _, member := range enum.Members {
				memberKey := alias + "." + member.Name
				if alias == "." {
					memberKey = member.Name
				}
				if _, exists := context.Enums[memberKey]; !exists {
					context.Enums[memberKey] = enum
				}
			}
		}
	}
}

func enumFromName(enum *EnumDecl) string {
	return "GppEnum_" + enum.Name + "From"
}

func enumMemberName(enum *EnumDecl, member EnumMember) string {
	return "GppEnum_" + enum.Name + "_" + member.Name
}

func enumMemberMetaName(enum *EnumDecl, member EnumMember) string {
	return enumMemberName(enum, member) + "Meta"
}

func enumValuesName(enum *EnumDecl) string {
	return "GppEnum_" + enum.Name + "Values"
}

func enumMetaTypeName(enum *EnumDecl) string {
	return "GppEnumValue_" + enum.Name
}

func enumResultTypes(result string) []string {
	result = strings.TrimSpace(result)
	if !strings.HasPrefix(result, "(") || !strings.HasSuffix(result, ")") {
		if result == "" {
			return nil
		}
		return []string{result}
	}
	parts := strings.Split(strings.TrimSpace(result[1:len(result)-1]), ",")
	for index := range parts {
		parts[index] = strings.TrimSpace(parts[index])
	}
	return parts
}

// emitEnumDecls lowers an enum directly to Go declarations. Enum members have
// already been parsed into expression nodes, so generation does not rebuild
// their declarations as source text.
func emitEnumDecls(enum *EnumDecl, errorAlias, jsonAlias, driverAlias string) ([]ast.Decl, error) {
	if enum == nil || enum.BackingTypeAST == nil {
		return nil, fmt.Errorf("enum is missing its backing type")
	}
	backing, err := goTypeExpr(enum.BackingTypeAST)
	if err != nil {
		return nil, err
	}
	memberValues := make([]ast.Expr, len(enum.Members))
	for index, member := range enum.Members {
		if member.ValueAST == nil {
			return nil, fmt.Errorf("enum %s member %s is missing its value AST", enum.Name, member.Name)
		}
		memberValues[index], err = goExprNode(member.ValueAST)
		if err != nil {
			return nil, fmt.Errorf("enum %s member %s: %w", enum.Name, member.Name, err)
		}
	}

	enumType := enumIdent(enum.Name)
	metaType := enumIdent(enumMetaTypeName(enum))
	decls := []ast.Decl{
		&ast.GenDecl{Tok: token.TYPE, Specs: []ast.Spec{&ast.TypeSpec{Name: enumType, Type: backing}}},
	}
	constSpecs := make([]ast.Spec, 0, len(enum.Members))
	for index, member := range enum.Members {
		constSpecs = append(constSpecs, &ast.ValueSpec{
			Names:  []*ast.Ident{enumIdent(enumMemberName(enum, member))},
			Type:   enumIdent(enum.Name),
			Values: []ast.Expr{memberValues[index]},
		})
	}
	metaStruct := &ast.StructType{Fields: &ast.FieldList{List: []*ast.Field{
		{Names: []*ast.Ident{enumIdent("Name")}, Type: enumIdent("string")},
		{Names: []*ast.Ident{enumIdent("Value")}, Type: backing},
	}}}
	decls = append(decls,
		&ast.GenDecl{Tok: token.CONST, Lparen: token.Pos(1), Specs: constSpecs, Rparen: token.Pos(1)},
		&ast.GenDecl{Tok: token.TYPE, Specs: []ast.Spec{&ast.TypeSpec{Name: metaType, Type: metaStruct}}},
	)

	metaSpecs := make([]ast.Spec, 0, len(enum.Members))
	metaValues := make([]ast.Expr, 0, len(enum.Members))
	for index, member := range enum.Members {
		metaName := enumIdent(enumMemberMetaName(enum, member))
		metaSpecs = append(metaSpecs, &ast.ValueSpec{
			Names: []*ast.Ident{metaName},
			Values: []ast.Expr{&ast.CompositeLit{
				Type: metaType,
				Elts: []ast.Expr{
					&ast.KeyValueExpr{Key: enumIdent("Name"), Value: enumString(member.Name)},
					&ast.KeyValueExpr{Key: enumIdent("Value"), Value: memberValues[index]},
				},
			}},
		})
		metaValues = append(metaValues, enumIdent(enumMemberMetaName(enum, member)))
	}
	decls = append(decls,
		&ast.GenDecl{Tok: token.VAR, Specs: metaSpecs},
		&ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{&ast.ValueSpec{
			Names: []*ast.Ident{enumIdent(enumValuesName(enum))},
			Values: []ast.Expr{&ast.CompositeLit{
				Type: &ast.ArrayType{Elt: metaType},
				Elts: metaValues,
			}},
		}}},
	)

	fromCases := make([]ast.Stmt, 0, len(enum.Members)+1)
	nameCases := make([]ast.Stmt, 0, len(enum.Members)+1)
	for index, member := range enum.Members {
		fromCases = append(fromCases, &ast.CaseClause{
			List: []ast.Expr{memberValues[index]},
			Body: []ast.Stmt{enumReturn(enumIdent(enumMemberName(enum, member)), enumIdent("nil"))},
		})
		nameCases = append(nameCases, &ast.CaseClause{
			List: []ast.Expr{enumIdent(enumMemberName(enum, member))},
			Body: []ast.Stmt{enumReturn(enumString(member.Name))},
		})
	}
	fromCases = append(fromCases, &ast.CaseClause{Body: []ast.Stmt{
		&ast.DeclStmt{Decl: &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{enumIdent("zero")}, Type: enumIdent(enum.Name)}}}},
		enumReturn(enumIdent("zero"), enumError(errorAlias, "invalid "+enum.Name+" value")),
	}})
	nameCases = append(nameCases, &ast.CaseClause{Body: []ast.Stmt{enumReturn(enumString(""))}})
	decls = append(decls,
		enumFunction(enumFromName(enum), nil,
			[]*ast.Field{{Names: []*ast.Ident{enumIdent("value")}, Type: backing}},
			[]*ast.Field{{Type: enumType}, {Type: enumIdent("error")}},
			[]ast.Stmt{&ast.SwitchStmt{Tag: enumIdent("value"), Body: &ast.BlockStmt{List: fromCases}}}),
		enumFunction("GppEnum_"+enum.Name+"Name", nil,
			[]*ast.Field{{Names: []*ast.Ident{enumIdent("value")}, Type: enumType}},
			[]*ast.Field{{Type: enumIdent("string")}},
			[]ast.Stmt{&ast.SwitchStmt{Tag: enumIdent("value"), Body: &ast.BlockStmt{List: nameCases}}}),
		enumFunction("GppEnum_"+enum.Name+"Value", nil,
			[]*ast.Field{{Names: []*ast.Ident{enumIdent("value")}, Type: enumType}},
			[]*ast.Field{{Type: backing}},
			[]ast.Stmt{enumReturn(enumCall(backing, enumIdent("value")))}),
	)

	marshalBody := append(enumValidation(enum, backing), enumReturn(enumCall(enumSelector(enumIdent(jsonAlias), "Marshal"), enumCall(backing, enumIdent("value")))))
	decls = append(decls,
		enumFunction("MarshalJSON", enumValueReceiver(enum.Name), nil,
			[]*ast.Field{{Type: &ast.ArrayType{Elt: enumIdent("byte")}}, {Type: enumIdent("error")}},
			marshalBody),
		enumFunction("UnmarshalJSON", enumPointerReceiver(enum.Name),
			[]*ast.Field{{Names: []*ast.Ident{enumIdent("data")}, Type: &ast.ArrayType{Elt: enumIdent("byte")}}},
			[]*ast.Field{{Type: enumIdent("error")}}, enumUnmarshalBody(enum, backing, jsonAlias)),
		enumFunction("GobEncode", enumValueReceiver(enum.Name), nil,
			[]*ast.Field{{Type: &ast.ArrayType{Elt: enumIdent("byte")}}, {Type: enumIdent("error")}},
			[]ast.Stmt{enumReturn(enumCall(enumSelector(enumIdent("value"), "MarshalJSON")))}),
		enumFunction("GobDecode", enumPointerReceiver(enum.Name),
			[]*ast.Field{{Names: []*ast.Ident{enumIdent("data")}, Type: &ast.ArrayType{Elt: enumIdent("byte")}}},
			[]*ast.Field{{Type: enumIdent("error")}},
			[]ast.Stmt{enumReturn(enumCall(enumSelector(enumIdent("value"), "UnmarshalJSON"), enumIdent("data")))}),
	)

	decls = append(decls,
		enumFunction("Value", enumValueReceiver(enum.Name), nil,
			[]*ast.Field{{Type: enumSelector(enumIdent(driverAlias), "Value")}, {Type: enumIdent("error")}},
			enumSQLValueBody(enum, backing, errorAlias)),
		enumFunction("Scan", enumPointerReceiver(enum.Name),
			[]*ast.Field{{Names: []*ast.Ident{enumIdent("src")}, Type: enumIdent("any")}},
			[]*ast.Field{{Type: enumIdent("error")}}, enumScanBody(enum, backing, errorAlias)),
	)
	return decls, nil
}

func enumIdent(name string) *ast.Ident { return ast.NewIdent(name) }

func enumString(value string) ast.Expr {
	return &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(value)}
}

func enumSelector(expression ast.Expr, name string) *ast.SelectorExpr {
	return &ast.SelectorExpr{X: expression, Sel: enumIdent(name)}
}

func enumCall(function ast.Expr, arguments ...ast.Expr) *ast.CallExpr {
	return &ast.CallExpr{Fun: function, Args: arguments}
}

func enumReturn(values ...ast.Expr) *ast.ReturnStmt { return &ast.ReturnStmt{Results: values} }

func enumFunction(name string, receiver *ast.Field, parameters, results []*ast.Field, body []ast.Stmt) *ast.FuncDecl {
	function := &ast.FuncDecl{
		Name: enumIdent(name),
		Type: &ast.FuncType{
			Params:  &ast.FieldList{List: parameters},
			Results: &ast.FieldList{List: results},
		},
		Body: &ast.BlockStmt{List: body},
	}
	if receiver != nil {
		function.Recv = &ast.FieldList{List: []*ast.Field{receiver}}
	}
	return function
}

func enumValueReceiver(typeName string) *ast.Field {
	return &ast.Field{Names: []*ast.Ident{enumIdent("value")}, Type: enumIdent(typeName)}
}

func enumPointerReceiver(typeName string) *ast.Field {
	return &ast.Field{Names: []*ast.Ident{enumIdent("value")}, Type: &ast.StarExpr{X: enumIdent(typeName)}}
}

func enumError(alias, message string) ast.Expr {
	return enumCall(enumSelector(enumIdent(alias), "New"), enumString(message))
}

func enumValidation(enum *EnumDecl, backing ast.Expr) []ast.Stmt {
	return []ast.Stmt{&ast.IfStmt{
		Init: &ast.AssignStmt{
			Lhs: []ast.Expr{enumIdent("_"), enumIdent("err")},
			Tok: token.DEFINE,
			Rhs: []ast.Expr{enumCall(enumIdent(enumFromName(enum)), enumCall(backing, enumIdent("value")))},
		},
		Cond: &ast.BinaryExpr{X: enumIdent("err"), Op: token.NEQ, Y: enumIdent("nil")},
		Body: &ast.BlockStmt{List: []ast.Stmt{enumReturn(enumIdent("nil"), enumIdent("err"))}},
	}}
}

func enumUnmarshalBody(enum *EnumDecl, backing ast.Expr, jsonAlias string) []ast.Stmt {
	return []ast.Stmt{
		&ast.DeclStmt{Decl: &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{enumIdent("raw")}, Type: backing}}}},
		&ast.IfStmt{
			Init: &ast.AssignStmt{
				Lhs: []ast.Expr{enumIdent("err")}, Tok: token.DEFINE,
				Rhs: []ast.Expr{enumCall(enumSelector(enumIdent(jsonAlias), "Unmarshal"), enumIdent("data"), &ast.UnaryExpr{Op: token.AND, X: enumIdent("raw")})},
			},
			Cond: &ast.BinaryExpr{X: enumIdent("err"), Op: token.NEQ, Y: enumIdent("nil")},
			Body: &ast.BlockStmt{List: []ast.Stmt{enumReturn(enumIdent("err"))}},
		},
		&ast.AssignStmt{Lhs: []ast.Expr{enumIdent("converted"), enumIdent("err")}, Tok: token.DEFINE, Rhs: []ast.Expr{enumCall(enumIdent(enumFromName(enum)), enumIdent("raw"))}},
		&ast.IfStmt{Cond: &ast.BinaryExpr{X: enumIdent("err"), Op: token.NEQ, Y: enumIdent("nil")}, Body: &ast.BlockStmt{List: []ast.Stmt{enumReturn(enumIdent("err"))}}},
		&ast.AssignStmt{Lhs: []ast.Expr{&ast.StarExpr{X: enumIdent("value")}}, Tok: token.ASSIGN, Rhs: []ast.Expr{enumIdent("converted")}},
		enumReturn(enumIdent("nil")),
	}
}

func enumSQLValueBody(enum *EnumDecl, backing ast.Expr, errorAlias string) []ast.Stmt {
	body := enumValidation(enum, backing)
	backingName := enumBackingType(enum)
	if backingName == "string" {
		return append(body, enumReturn(enumCall(backing, enumIdent("value")), enumIdent("nil")))
	}
	if strings.HasPrefix(backingName, "u") || backingName == "uint" {
		body = append(body,
			&ast.AssignStmt{Lhs: []ast.Expr{enumIdent("raw")}, Tok: token.DEFINE, Rhs: []ast.Expr{enumCall(backing, enumIdent("value"))}},
			&ast.IfStmt{
				Cond: &ast.BinaryExpr{
					X:  enumCall(enumIdent("uint64"), enumIdent("raw")),
					Op: token.GTR,
					Y: enumCall(enumIdent("uint64"), &ast.BinaryExpr{
						X:  &ast.BinaryExpr{X: &ast.BasicLit{Kind: token.INT, Value: "1"}, Op: token.SHL, Y: &ast.BasicLit{Kind: token.INT, Value: "63"}},
						Op: token.SUB, Y: &ast.BasicLit{Kind: token.INT, Value: "1"},
					}),
				},
				Body: &ast.BlockStmt{List: []ast.Stmt{enumReturn(enumIdent("nil"), enumError(errorAlias, "enum "+enum.Name+" value exceeds SQL integer range"))}},
			},
			enumReturn(enumCall(enumIdent("int64"), enumIdent("raw")), enumIdent("nil")),
		)
		return body
	}
	return append(body, enumReturn(enumCall(enumIdent("int64"), enumCall(backing, enumIdent("value"))), enumIdent("nil")))
}

func enumScanBody(enum *EnumDecl, backing ast.Expr, errorAlias string) []ast.Stmt {
	backingName := enumBackingType(enum)
	body := make([]ast.Stmt, 0, 8)
	var rawType ast.Expr = backing
	if backingName == "string" {
		rawType = enumIdent("string")
	}
	body = append(body, &ast.DeclStmt{Decl: &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{enumIdent("raw")}, Type: rawType}}}})
	typeSwitch := &ast.TypeSwitchStmt{
		Assign: &ast.AssignStmt{Lhs: []ast.Expr{enumIdent("typed")}, Tok: token.DEFINE, Rhs: []ast.Expr{&ast.TypeAssertExpr{X: enumIdent("src")}}},
		Body:   &ast.BlockStmt{},
	}
	if backingName == "string" {
		typeSwitch.Body.List = []ast.Stmt{
			&ast.CaseClause{List: []ast.Expr{enumIdent("string")}, Body: []ast.Stmt{&ast.AssignStmt{Lhs: []ast.Expr{enumIdent("raw")}, Tok: token.ASSIGN, Rhs: []ast.Expr{enumIdent("typed")}}}},
			&ast.CaseClause{List: []ast.Expr{&ast.ArrayType{Elt: enumIdent("byte")}}, Body: []ast.Stmt{&ast.AssignStmt{Lhs: []ast.Expr{enumIdent("raw")}, Tok: token.ASSIGN, Rhs: []ast.Expr{enumCall(enumIdent("string"), enumIdent("typed"))}}}},
			&ast.CaseClause{Body: []ast.Stmt{enumReturn(enumError(errorAlias, "cannot scan "+enum.Name+" from SQL value"))}},
		}
	} else if strings.HasPrefix(backingName, "u") || backingName == "uint" {
		typeSwitch.Body.List = []ast.Stmt{
			&ast.CaseClause{List: []ast.Expr{enumIdent("int64")}, Body: []ast.Stmt{
				&ast.IfStmt{Cond: &ast.BinaryExpr{X: enumIdent("typed"), Op: token.LSS, Y: &ast.BasicLit{Kind: token.INT, Value: "0"}}, Body: &ast.BlockStmt{List: []ast.Stmt{enumReturn(enumError(errorAlias, "cannot scan negative value into "+enum.Name))}}},
				&ast.AssignStmt{Lhs: []ast.Expr{enumIdent("raw")}, Tok: token.ASSIGN, Rhs: []ast.Expr{enumCall(backing, enumIdent("typed"))}},
			}},
			&ast.CaseClause{Body: []ast.Stmt{enumReturn(enumError(errorAlias, "cannot scan "+enum.Name+" from SQL value"))}},
		}
	} else {
		typeSwitch.Body.List = []ast.Stmt{
			&ast.CaseClause{List: []ast.Expr{enumIdent("int64")}, Body: []ast.Stmt{&ast.AssignStmt{Lhs: []ast.Expr{enumIdent("raw")}, Tok: token.ASSIGN, Rhs: []ast.Expr{enumCall(backing, enumIdent("typed"))}}}},
			&ast.CaseClause{Body: []ast.Stmt{enumReturn(enumError(errorAlias, "cannot scan "+enum.Name+" from SQL value"))}},
		}
	}
	body = append(body, typeSwitch,
		&ast.AssignStmt{Lhs: []ast.Expr{enumIdent("converted"), enumIdent("err")}, Tok: token.DEFINE, Rhs: []ast.Expr{enumCall(enumIdent(enumFromName(enum)), enumIdent("raw"))}},
		&ast.IfStmt{Cond: &ast.BinaryExpr{X: enumIdent("err"), Op: token.NEQ, Y: enumIdent("nil")}, Body: &ast.BlockStmt{List: []ast.Stmt{enumReturn(enumIdent("err"))}}},
		&ast.AssignStmt{Lhs: []ast.Expr{&ast.StarExpr{X: enumIdent("value")}}, Tok: token.ASSIGN, Rhs: []ast.Expr{enumIdent("converted")}},
		enumReturn(enumIdent("nil")),
	)
	return body
}

func enumErrorImport(file *File) (string, bool) {
	return enumImportAlias(file, "errors", "gppEnumErrors")
}

func enumJSONImport(file *File) (string, bool) {
	return enumImportAlias(file, "encoding/json", "gppEnumJSON")
}

func enumDriverImport(file *File) (string, bool) {
	return enumImportAlias(file, "database/sql/driver", "gppEnumDriver")
}

func enumImportAlias(file *File, importPath, preferred string) (string, bool) {
	imports, err := goImports(file)
	if err != nil {
		return preferred, true
	}
	existing := map[string]bool{}
	for _, spec := range imports {
		currentPath, unquoteErr := strconv.Unquote(spec.Path.Value)
		if unquoteErr != nil {
			continue
		}
		alias := path.Base(currentPath)
		if spec.Name != nil {
			alias = spec.Name.Name
		}
		existing[alias] = true
		if currentPath == importPath && alias != "_" && alias != "." {
			return alias, false
		}
	}
	alias := preferred
	for index := 2; existing[alias]; index++ {
		alias = fmt.Sprintf("%s%d", preferred, index)
	}
	return alias, true
}

func hasEnumDeclarations(file *File) bool {
	for _, decl := range file.Decls {
		if _, ok := decl.(*EnumDecl); ok {
			return true
		}
	}
	return false
}

func enumReference(expr ast.Expr, context constructorContext) (string, *EnumDecl, bool) {
	switch value := expr.(type) {
	case *ast.Ident:
		enum, ok := context.Enums[value.Name]
		return value.Name, enum, ok
	case *ast.SelectorExpr:
		qualifier, ok := value.X.(*ast.Ident)
		if !ok {
			return "", nil, false
		}
		key := qualifier.Name + "." + value.Sel.Name
		enum, exists := context.Enums[key]
		return key, enum, exists
	default:
		return "", nil, false
	}
}

func enumReferencePrefix(key string) string {
	if dot := strings.IndexByte(key, '.'); dot >= 0 {
		return key[:dot] + "."
	}
	return ""
}

func enumReferenceType(key string, enum *EnumDecl) string {
	return enumReferencePrefix(key) + enum.Name
}

func enumValuesReference(expr ast.Expr, context constructorContext) (string, *EnumDecl, bool) {
	selector, ok := expr.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "Values" {
		return "", nil, false
	}
	return enumReference(selector.X, context)
}

func enumMemberMetadataSelector(name string) bool {
	return enumNameSelector(name) || enumValueSelector(name)
}

func enumNameSelector(name string) bool {
	return name == "Name"
}

func enumValueSelector(name string) bool {
	return name == "Value"
}

func enumValuesSelector(name string) bool {
	return name == "Values"
}

func enumGeneratedMember(key string, enum *EnumDecl, name string) string {
	return enumReferencePrefix(key) + "GppEnum_" + enum.Name + "_" + name
}

func enumGeneratedMeta(key string, enum *EnumDecl, name string) string {
	return enumGeneratedMember(key, enum, name) + "Meta"
}

func enumMember(enum *EnumDecl, name string) (EnumMember, bool) {
	for _, member := range enum.Members {
		if member.Name == name {
			return member, true
		}
	}
	return EnumMember{}, false
}

func enumForValue(expr ast.Expr, context constructorContext, valueTypes map[string]string) (string, *EnumDecl, bool) {
	typeName := strings.TrimPrefix(strings.TrimSpace(expressionStaticType(expr, context, valueTypes)), "*")
	if enum, ok := context.Enums[typeName]; ok {
		return typeName, enum, true
	}
	return "", nil, false
}

func enumForMetadataValue(expr ast.Expr, context constructorContext, valueTypes map[string]string) (string, *EnumDecl, bool) {
	typeName := strings.TrimSpace(expressionStaticType(expr, context, valueTypes))
	for key, enum := range context.Enums {
		if typeName == enumReferencePrefix(key)+enumMetaTypeName(enum) {
			return key, enum, true
		}
	}
	return "", nil, false
}

func transformEnums(src string, context constructorContext) (string, error) {
	if transformed, handled, err := transformEnumsAST(src, context); handled {
		return transformed, err
	}
	return src, nil
}

type enumEdit struct {
	start int
	end   int
	text  string
}

func transformEnumsAST(src string, context constructorContext) (string, bool, error) {
	tokens, err := LexSource("enums", src)
	if err != nil {
		return src, false, nil
	}
	blocks := []*BlockStmt{}
	functions := parseTopLevelFunctions("enums", "main", src, 0, src, "", 0)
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
	valueTypes := enumValueTypesAST(blocks, context)
	edits := []enumEdit{}
	for _, block := range blocks {
		collectEnumBodyExpressions(block, func(expression ExprNode) {
			collectEnumEdits(expression, context, valueTypes, src, &edits)
		})
	}
	if len(edits) == 0 {
		return src, false, nil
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

func collectEnumBodyExpressions(block *BlockStmt, visit func(ExprNode)) {
	if block == nil {
		return
	}
	for _, statement := range block.Statements {
		collectEnumStmtExpressions(statement, visit)
	}
}

func collectEnumStmtExpressions(statement Stmt, visit func(ExprNode)) {
	walkStmtExpressions(statement, visit)
}

func collectEnumStructuredHeader(statement Stmt, visit func(ExprNode)) {
	switch value := statement.(type) {
	case *IfStmt:
		visit(value.Init)
		visit(value.Condition)
	case *ForStmt:
		visit(value.Init)
		visit(value.Condition)
		visit(value.Post)
		visit(value.RangeExpr)
	case *SwitchStmt:
		visit(value.Init)
		visit(value.Tag)
	case *CaseStmt:
		for _, expression := range value.Clause.Expressions {
			visit(expression)
		}
	}
}

func collectEnumEdits(expression ExprNode, context constructorContext, valueTypes map[string]string, src string, edits *[]enumEdit) {
	selector, ok := expression.(*SelectorExpr)
	if ok {
		if text, found := enumSelectorLowering(selector, context, valueTypes, src); found {
			span := selector.Span()
			*edits = append(*edits, enumEdit{start: span.Start, end: span.End, text: text})
			return
		}
		collectEnumEdits(selector.Receiver, context, valueTypes, src, edits)
		return
	}
	switch value := expression.(type) {
	case *UnaryExpr:
		collectEnumEdits(value.Operand, context, valueTypes, src, edits)
	case *BinaryExpr:
		collectEnumEdits(value.Left, context, valueTypes, src, edits)
		collectEnumEdits(value.Right, context, valueTypes, src, edits)
	case *AssignmentExpr:
		for _, expression := range value.Left {
			collectEnumEdits(expression, context, valueTypes, src, edits)
		}
		for _, expression := range value.Right {
			collectEnumEdits(expression, context, valueTypes, src, edits)
		}
	case *IndexExpr:
		collectEnumEdits(value.Receiver, context, valueTypes, src, edits)
		collectEnumEdits(value.Index, context, valueTypes, src, edits)
	case *IndexListExpr:
		collectEnumEdits(value.Receiver, context, valueTypes, src, edits)
		for _, index := range value.Indices {
			collectEnumEdits(index, context, valueTypes, src, edits)
		}
	case *SliceExpr:
		collectEnumEdits(value.Receiver, context, valueTypes, src, edits)
		collectEnumEdits(value.Low, context, valueTypes, src, edits)
		collectEnumEdits(value.High, context, valueTypes, src, edits)
		collectEnumEdits(value.Max, context, valueTypes, src, edits)
	case *TypeAssertExpr:
		collectEnumEdits(value.Expression, context, valueTypes, src, edits)
	case *PostfixExpr:
		collectEnumEdits(value.Expression, context, valueTypes, src, edits)
	case *SpreadExpr:
		collectEnumEdits(value.Expression, context, valueTypes, src, edits)
	case *TypeExpr:
		// Type expressions do not contain enum value selectors.
	case *SendExpr:
		collectEnumEdits(value.Channel, context, valueTypes, src, edits)
		collectEnumEdits(value.Value, context, valueTypes, src, edits)
	case *CallExpr:
		collectEnumEdits(value.Callee, context, valueTypes, src, edits)
		for _, argument := range value.Arguments {
			collectEnumEdits(argument.Value, context, valueTypes, src, edits)
		}
	case *ParenthesizedExpr:
		collectEnumEdits(value.Inner, context, valueTypes, src, edits)
	case *CompositeLiteralExpr:
		for _, element := range value.Elements {
			collectEnumEdits(element.Key, context, valueTypes, src, edits)
			collectEnumEdits(element.Value, context, valueTypes, src, edits)
		}
	case *InterpolatedStringExpr:
		for _, segment := range value.Segments {
			collectEnumEdits(segment.Expression, context, valueTypes, src, edits)
		}
	case *LambdaExpr:
		collectEnumEdits(value.Body, context, valueTypes, src, edits)
		collectEnumBodyExpressions(value.BlockBody, func(expression ExprNode) {
			collectEnumEdits(expression, context, valueTypes, src, edits)
		})
	case *FunctionLiteralExpr:
		collectEnumBodyExpressions(value.Body, func(expression ExprNode) {
			collectEnumEdits(expression, context, valueTypes, src, edits)
		})
	}
}

func enumValueTypesAST(blocks []*BlockStmt, context constructorContext) map[string]string {
	result := map[string]string{}
	var visitBlock func(*BlockStmt)
	var visitStatement func(Stmt)
	visitBlock = func(block *BlockStmt) {
		if block == nil {
			return
		}
		for _, statement := range block.Statements {
			visitStatement(statement)
		}
	}
	visitStatement = func(statement Stmt) {
		switch value := statement.(type) {
		case *TokenStmt:
			visitBlock(value.Body)
			for _, child := range value.Children {
				visitStatement(child)
			}
		case *DeclarationStmt:
			declared := ""
			if value.Type != nil {
				declared, _ = typeNodeSource(value.Type)
			}
			for index, name := range value.Names {
				inferred := declared
				if inferred == "" && index < len(value.Values) {
					inferred = enumExpressionTypeNode(value.Values[index], context, result)
				}
				if inferred != "" {
					result[name.Text] = inferred
				}
			}
		case *AssignmentStmt:
			for index, left := range value.Left {
				name, ok := left.(*NameExpr)
				if !ok || index >= len(value.Right) {
					continue
				}
				if inferred := enumExpressionTypeNode(value.Right[index], context, result); inferred != "" {
					result[name.Name] = inferred
				}
			}
		case *IfStmt:
			visitBlock(value.Body)
			visitBlock(value.Else)
			if value.ElseIf != nil {
				visitStatement(value.ElseIf)
			}
		case *ForStmt:
			if len(value.RangeKey) > 0 && value.RangeExpr != nil {
				if elementType := enumRangeElementTypeNode(value.RangeExpr, context, result); elementType != "" {
					// A two-variable range binds the second name to the
					// collection element. A one-variable range follows Go's
					// index-only semantics and must not be typed as the element.
					if len(value.RangeKey) > 1 {
						if name, ok := value.RangeKey[1].(*NameExpr); ok && name.Name != "_" {
							result[name.Name] = elementType
						}
					}
				}
			}
			visitBlock(value.Body)
		case *SwitchStmt:
			visitBlock(value.Body)
		case *CaseStmt:
			visitBlock(value.Clause.Body)
		case *TryStmt:
			visitBlock(value.Body)
			for _, clause := range value.Catches {
				visitBlock(clause.Body)
			}
			visitBlock(value.Finally)
		case *BlockStmt:
			visitBlock(value)
		}
	}
	for _, block := range blocks {
		visitBlock(block)
	}
	return result
}

func singleSyntaxIdentifier(tokens []Token) string {
	clean := significantSyntaxTokens(tokens)
	if len(clean) == 1 && (clean[0].Kind == TokenIdentifier || clean[0].Kind == TokenKeyword) {
		return clean[0].Text
	}
	return ""
}

func enumRangeElementTypeNode(expression ExprNode, context constructorContext, valueTypes map[string]string) string {
	if selector, ok := expression.(*SelectorExpr); ok && enumValuesSelector(selector.Name) {
		if key, enum, found := enumReferenceExpr(selector.Receiver, context); found {
			return enumReferencePrefix(key) + enumMetaTypeName(enum)
		}
	}
	return ""
}

func enumExpressionTypeNode(expression ExprNode, context constructorContext, valueTypes map[string]string) string {
	if expression == nil {
		return ""
	}
	switch value := expression.(type) {
	case *SelectorExpr:
		if key, enum, ok := enumReferenceNode(value.Receiver, context); ok {
			if value.Name == "From" {
				return enumReferenceType(key, enum)
			}
			if enumValuesSelector(value.Name) {
				return "[]" + enumReferencePrefix(key) + enumMetaTypeName(enum)
			}
			if _, exists := enumMember(enum, value.Name); exists {
				return enumReferenceType(key, enum)
			}
		}
	case *ParenthesizedExpr:
		return enumExpressionTypeNode(value.Inner, context, valueTypes)
	case *CallExpr:
		if selector, ok := value.Callee.(*SelectorExpr); ok {
			if key, enum, found := enumReferenceNode(selector.Receiver, context); found && selector.Name == "From" {
				return enumReferenceType(key, enum)
			}
		}
	}
	return staticExpressionTypeNode(expression, context, valueTypes)
}

func enumSelectorLowering(selector *SelectorExpr, context constructorContext, valueTypes map[string]string, src string) (string, bool) {
	if selector == nil {
		return "", false
	}
	if memberSelector, ok := selector.Receiver.(*SelectorExpr); ok {
		if key, enum, found := enumReferenceNode(memberSelector.Receiver, context); found {
			if member, exists := enumMember(enum, memberSelector.Name); exists && enumMemberMetadataSelector(selector.Name) {
				field := "Name"
				if enumValueSelector(selector.Name) {
					field = "Value"
				}
				return enumGeneratedMeta(key, enum, member.Name) + "." + field, true
			}
		}
	}
	if key, enum, found := enumReferenceNode(selector.Receiver, context); found {
		switch selector.Name {
		case "From":
			return enumReferencePrefix(key) + enumFromName(enum), true
		case "Values":
			return enumReferencePrefix(key) + enumValuesName(enum), true
		default:
			if member, exists := enumMember(enum, selector.Name); exists {
				return enumGeneratedMember(key, enum, member.Name), true
			}
		}
	}
	if name, ok := selector.Receiver.(*NameExpr); ok {
		typeName := strings.TrimSpace(valueTypes[name.Name])
		for key, enum := range context.Enums {
			if typeName == enumReferencePrefix(key)+enumMetaTypeName(enum) {
				field := "Name"
				if enumValueSelector(selector.Name) {
					field = "Value"
				}
				if enumMemberMetadataSelector(selector.Name) {
					return name.Name + "." + field, true
				}
			}
		}
		if typeName := strings.TrimPrefix(typeName, "*"); typeName != "" {
			if enum, exists := context.Enums[typeName]; exists {
				if enumMemberMetadataSelector(selector.Name) {
					helper := enumReferencePrefix(typeName) + "GppEnum_" + enum.Name
					if enumNameSelector(selector.Name) {
						helper += "Name"
					} else {
						helper += "Value"
					}
					return helper + "(" + name.Name + ")", true
				}
			}
		}
	}
	_ = src
	return "", false
}

func enumReferenceNode(expression ExprNode, context constructorContext) (string, *EnumDecl, bool) {
	source, err := expressionNodeSource(expression)
	if err != nil {
		return "", nil, false
	}
	key := strings.TrimSpace(source)
	enum, ok := context.Enums[key]
	return key, enum, ok
}

// enumReferenceExpr is the node-only counterpart to enumReferenceNode. Enum
// lowering must not stringify a selector just to look it up: direct function
// emission should be able to lower enum expressions from the owned AST.
func enumReferenceExpr(expression ExprNode, context constructorContext) (string, *EnumDecl, bool) {
	key, ok := directSelectorPath(expression)
	if !ok || context.Enums == nil {
		return "", nil, false
	}
	enum, exists := context.Enums[key]
	return key, enum, exists
}

// lowerEnumSelectorNode lowers GPP enum selectors into the generated Go
// identifiers and helpers. The source-edit enum pass remains available for
// compatibility fragments, but ordinary enum expressions no longer need a
// source round-trip before Go AST emission.
func lowerEnumSelectorNode(selector *SelectorExpr, context constructorContext) (ExprNode, bool, error) {
	if selector == nil || context.Enums == nil {
		return nil, false, nil
	}
	valueTypes := context.CurrentParameterTypes
	if memberSelector, ok := selector.Receiver.(*SelectorExpr); ok {
		if key, enum, found := enumReferenceExpr(memberSelector.Receiver, context); found {
			if member, exists := enumMember(enum, memberSelector.Name); exists && enumMemberMetadataSelector(selector.Name) {
				field := "Name"
				if enumValueSelector(selector.Name) {
					field = "Value"
				}
				return qualifiedNameExpr(enumGeneratedMeta(key, enum, member.Name) + "." + field), true, nil
			}
		}
	}
	if key, enum, found := enumReferenceExpr(selector.Receiver, context); found {
		switch selector.Name {
		case "From":
			return qualifiedNameExpr(enumReferencePrefix(key) + enumFromName(enum)), true, nil
		case "Values":
			return qualifiedNameExpr(enumReferencePrefix(key) + enumValuesName(enum)), true, nil
		default:
			if member, exists := enumMember(enum, selector.Name); exists {
				return qualifiedNameExpr(enumGeneratedMember(key, enum, member.Name)), true, nil
			}
		}
	}
	if name, ok := selector.Receiver.(*NameExpr); ok {
		typeName := strings.TrimSpace(valueTypes[name.Name])
		for key, enum := range context.Enums {
			if typeName == enumReferencePrefix(key)+enumMetaTypeName(enum) {
				if enumMemberMetadataSelector(selector.Name) {
					field := "Name"
					if enumValueSelector(selector.Name) {
						field = "Value"
					}
					return &SelectorExpr{Receiver: name, Name: field, SpanValue: selector.Span()}, true, nil
				}
			}
		}
		if typeName = strings.TrimPrefix(typeName, "*"); typeName != "" {
			if enum, exists := context.Enums[typeName]; exists && enumMemberMetadataSelector(selector.Name) {
				helper := enumReferencePrefix(typeName) + "GppEnum_" + enum.Name
				if enumNameSelector(selector.Name) {
					helper += "Name"
				} else {
					helper += "Value"
				}
				return &CallExpr{
					Callee:    qualifiedNameExpr(helper),
					Arguments: []CallArg{{Value: name}},
					SpanValue: selector.Span(),
				}, true, nil
			}
		}
	}
	return nil, false, nil
}
