package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"
)

type gobSerializationField struct {
	Name      string
	Type      ast.Expr
	ValueExpr ast.Expr
}

func emitGeneratedGobSupport(class *ClassDecl, context constructorContext) ([]ast.Decl, error) {
	if !hasGeneratedSerializationMethod(class, "ToGOB", false) {
		return nil, nil
	}
	fields, err := gobSerializationFields(class, context)
	if err != nil {
		return nil, err
	}
	qualifier := serializationQualifierForClass(class)
	if qualifier == "" {
		qualifier = "encoding"
	} else if qualifier == "." {
		qualifier = ""
	}
	structFields := make([]*ast.Field, 0, len(fields))
	structValues := make([]ast.Expr, 0, len(fields))
	for _, field := range fields {
		structFields = append(structFields, &ast.Field{Names: []*ast.Ident{ast.NewIdent(field.Name)}, Type: field.Type})
		structValues = append(structValues, &ast.KeyValueExpr{Key: ast.NewIdent(field.Name), Value: field.ValueExpr})
	}
	structType := &ast.StructType{Fields: &ast.FieldList{List: structFields}}
	encode := &ast.FuncDecl{
		Recv: &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{ast.NewIdent("this")}, Type: ast.NewIdent(class.Name)}}},
		Name: ast.NewIdent("GobEncode"),
		Type: &ast.FuncType{
			Params:  &ast.FieldList{},
			Results: &ast.FieldList{List: []*ast.Field{{Type: &ast.ArrayType{Elt: ast.NewIdent("byte")}}, {Type: ast.NewIdent("error")}}},
		},
		Body: &ast.BlockStmt{List: []ast.Stmt{&ast.ReturnStmt{Results: []ast.Expr{gobCall(qualifier, "ToGOB", &ast.CompositeLit{
			Type: structType,
			Elts: structValues,
		})}}}},
	}
	decodeStatements := []ast.Stmt{
		&ast.DeclStmt{Decl: &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("value")}, Type: structType}}}},
		&ast.IfStmt{
			Init: &ast.AssignStmt{Lhs: []ast.Expr{ast.NewIdent("err")}, Tok: token.DEFINE, Rhs: []ast.Expr{gobCall(qualifier, "DecodeGOB", ast.NewIdent("data"), &ast.UnaryExpr{Op: token.AND, X: ast.NewIdent("value")})}},
			Cond: &ast.BinaryExpr{X: ast.NewIdent("err"), Op: token.NEQ, Y: ast.NewIdent("nil")},
			Body: &ast.BlockStmt{List: []ast.Stmt{&ast.ReturnStmt{Results: []ast.Expr{ast.NewIdent("err")}}}},
		},
	}
	for _, field := range fields {
		decodeStatements = append(decodeStatements, &ast.AssignStmt{
			Lhs: []ast.Expr{field.ValueExpr}, Tok: token.ASSIGN,
			Rhs: []ast.Expr{&ast.SelectorExpr{X: ast.NewIdent("value"), Sel: ast.NewIdent(field.Name)}},
		})
	}
	decodeStatements = append(decodeStatements, &ast.ReturnStmt{Results: []ast.Expr{ast.NewIdent("nil")}})
	decode := &ast.FuncDecl{
		Recv: &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{ast.NewIdent("this")}, Type: &ast.StarExpr{X: ast.NewIdent(class.Name)}}}},
		Name: ast.NewIdent("GobDecode"),
		Type: &ast.FuncType{
			Params:  &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{ast.NewIdent("data")}, Type: &ast.ArrayType{Elt: ast.NewIdent("byte")}}}},
			Results: &ast.FieldList{List: []*ast.Field{{Type: ast.NewIdent("error")}}},
		},
		Body: &ast.BlockStmt{List: decodeStatements},
	}
	return []ast.Decl{encode, decode}, nil
}

func gobCall(qualifier, name string, arguments ...ast.Expr) *ast.CallExpr {
	var function ast.Expr = ast.NewIdent(name)
	if qualifier != "" {
		function = &ast.SelectorExpr{X: ast.NewIdent(qualifier), Sel: ast.NewIdent(name)}
	}
	return &ast.CallExpr{Fun: function, Args: arguments}
}

func gobPathExpression(path []string) ast.Expr {
	if len(path) == 0 {
		return ast.NewIdent("this")
	}
	var expression ast.Expr = ast.NewIdent(path[0])
	for _, part := range path[1:] {
		expression = &ast.SelectorExpr{X: expression, Sel: ast.NewIdent(part)}
	}
	return expression
}

func hasGeneratedSerializationMethod(class *ClassDecl, name string, static bool) bool {
	for _, method := range class.Methods {
		if method.Generated && method.Name == name && method.IsStatic == static {
			return true
		}
	}
	return false
}

func serializationQualifierForClass(class *ClassDecl) string {
	if class.SerializationQualifier != "" {
		return class.SerializationQualifier
	}
	for _, use := range class.Annotations {
		if use.Declaration == nil || annotationFullName(use.Declaration) != serializationPackage+".Serializable" {
			continue
		}
		if dot := strings.LastIndex(use.Name, "."); dot >= 0 {
			return use.Name[:dot]
		}
		return "."
	}
	return "encoding"
}

func gobSerializationFields(class *ClassDecl, context constructorContext) ([]gobSerializationField, error) {
	fields, err := constructorFields(class, classesForClass(context, class), nil, map[*ClassDecl]bool{})
	if err != nil {
		return nil, err
	}
	result := []gobSerializationField{}
	used := map[string]bool{}
	for _, field := range fields {
		if !isExportedGPPName(field.Name) || hasSerializationIgnore(field.Annotations) {
			continue
		}
		name := gobFieldName(field)
		for used[name] {
			name += "_"
		}
		used[name] = true
		path := append(append([]string{"this"}, field.Path...), generatedMemberName(field.Name))
		typeNode := parseTypeText(transformPolymorphicType(field.Type, context))
		if typeNode == nil {
			return nil, fmt.Errorf("cannot construct Gob field type %q", field.Type)
		}
		fieldType, err := goTypeExpr(typeNode)
		if err != nil {
			return nil, err
		}
		result = append(result, gobSerializationField{
			Name:      name,
			Type:      fieldType,
			ValueExpr: gobPathExpression(path),
		})
	}
	return result, nil
}

func gobFieldName(field constructorField) string {
	parts := append(append([]string(nil), field.Path...), field.Name)
	name := strings.Join(parts, "_")
	var result strings.Builder
	for _, character := range name {
		if (character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z') || (character >= '0' && character <= '9') || character == '_' {
			result.WriteRune(character)
		} else {
			result.WriteByte('_')
		}
	}
	return result.String()
}

func hasSerializationIgnore(uses []AnnotationUse) bool {
	for _, use := range uses {
		if serializationAnnotationKind(use) == "Ignore" {
			return true
		}
	}
	return false
}
