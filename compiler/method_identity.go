package compiler

import (
	"fmt"
	"strings"
)

// methodSignatureKey remains for source-compatible compiler tests. Internal
// resolution uses methodIdentityKeyForClass so package aliases and generic
// method arity are included consistently.
func methodSignatureKey(method Method) string {
	var key string
	if method.Owner != nil {
		parts := make([]string, 0, len(method.ParameterAST))
		for _, parameter := range method.ParameterAST {
			parts = append(parts, strings.Join(strings.Fields(typeNodeSignatureKey(parameter.Type)), " "))
		}
		key = method.Name + "/" + strings.Join(parts, ",")
	} else {
		key = method.Name + "/" + parameterSignatureKeyFromSource(methodParametersSource(method))
	}
	return methodIdentityKeyWithGenericArity(key, method)
}

// methodIdentityKeyForClass compares method declarations by resolved package
// type identity, parameter types, and method generic arity. This makes an
// imported spelling such as orm.SQLExecutor match SQLExecutor in gpp/orm.
func methodIdentityKeyForClass(method Method, class *ClassDecl, classes map[string]*ClassDecl) string {
	return methodIdentityKeyWithGenericArity(
		method.Name+"/"+methodParameterIdentityKeyForClass(method, class, classes),
		method,
	)
}

func classDeclaresMethodResolved(class *ClassDecl, method Method, classes map[string]*ClassDecl) bool {
	key := methodIdentityKeyForClass(method, class, classes)
	for _, declared := range class.Methods {
		if methodIdentityKeyForClass(declared, class, classes) == key {
			return true
		}
	}
	return false
}

func methodParameterIdentityKeyForClass(method Method, class *ClassDecl, classes map[string]*ClassDecl) string {
	return methodParameterPrefixIdentityKeyForClass(method, len(method.ParameterAST), class, classes)
}

func methodParameterPrefixIdentityKeyForClass(method Method, count int, class *ClassDecl, classes map[string]*ClassDecl) string {
	parameters := make([]string, 0, len(method.ParameterAST))
	if count > len(method.ParameterAST) {
		count = len(method.ParameterAST)
	}
	for _, parameter := range method.ParameterAST[:count] {
		parameters = append(parameters, resolvedMethodIdentityTypeKey(parameter.Type, method, class, classes))
	}
	return strings.Join(parameters, ",")
}

func methodArgumentIdentityKeyForClass(arguments []CallArg, types map[string]string, class *ClassDecl, classes map[string]*ClassDecl) string {
	keys := make([]string, len(arguments))
	method := Method{}
	if class != nil {
		method.Owner = class.Owner
	}
	for index, argument := range arguments {
		typeName := overloadExpressionTypeKey(argument.Value, types)
		if typeName == "" || typeName == "nil" {
			keys[index] = typeName
			continue
		}
		keys[index] = resolvedMethodIdentityTypeKey(parseTypeText(typeName), method, class, classes)
	}
	return strings.Join(keys, ",")
}

func methodIdentityKeyWithGenericArity(key string, method Method) string {
	if len(method.TypeParamsAST) > 0 {
		return key + fmt.Sprintf("\x00generic_%d", len(method.TypeParamsAST))
	}
	return key
}

func resolvedMethodIdentityTypeKey(typeNode TypeNode, method Method, class *ClassDecl, classes map[string]*ClassDecl) string {
	switch value := typeNode.(type) {
	case nil:
		return ""
	case *NamedType:
		name := strings.Join(value.Parts, ".")
		if len(value.Parts) == 1 {
			switch name {
			case "byte":
				name = "uint8"
			case "rune":
				name = "int32"
			}
			if !builtinMethodTypeName(name) && !methodTypeParameterName(name, method, class, classes) && method.Owner != nil && method.Owner.Package != "" {
				name = method.Owner.Package + "." + name
			}
		} else if len(value.Parts) > 1 {
			importPath := importPathForAlias(method.Owner, value.Parts[0])
			if importPath == "" && class != nil {
				importPath = importPathForAlias(class.Owner, value.Parts[0])
			}
			if importPath != "" {
				name = methodTypePackageName(importPath, classes) + "." + strings.Join(value.Parts[1:], ".")
			}
		}
		if len(value.Arguments) == 0 {
			return name
		}
		arguments := make([]string, 0, len(value.Arguments))
		for _, argument := range value.Arguments {
			arguments = append(arguments, resolvedMethodIdentityTypeKey(argument, method, class, classes))
		}
		return name + "[" + strings.Join(arguments, ", ") + "]"
	case *PointerType:
		return "*" + resolvedMethodIdentityTypeKey(value.Element, method, class, classes)
	case *SliceType:
		return "[]" + resolvedMethodIdentityTypeKey(value.Element, method, class, classes)
	case *ArrayType:
		length := ""
		if value.Ellipsis {
			length = "..."
		} else if value.Length != nil {
			length, _ = expressionNodeSource(value.Length)
		}
		return "[" + length + "]" + resolvedMethodIdentityTypeKey(value.Element, method, class, classes)
	case *MapType:
		return "map[" + resolvedMethodIdentityTypeKey(value.Key, method, class, classes) + "]" + resolvedMethodIdentityTypeKey(value.Value, method, class, classes)
	case *ChannelType:
		element := resolvedMethodIdentityTypeKey(value.Element, method, class, classes)
		switch value.Direction {
		case "receive":
			return "<-chan " + element
		case "send":
			return "chan<- " + element
		default:
			return "chan " + element
		}
	case *VariadicType:
		return "..." + resolvedMethodIdentityTypeKey(value.Element, method, class, classes)
	case *FunctionType:
		parameters := make([]string, 0, len(value.Parameters))
		for _, parameter := range value.Parameters {
			parameters = append(parameters, resolvedMethodIdentityTypeKey(parameter.Type, method, class, classes))
		}
		results := make([]string, 0, len(value.Results))
		for _, result := range value.Results {
			results = append(results, resolvedMethodIdentityTypeKey(result, method, class, classes))
		}
		result := ""
		if len(results) == 1 {
			result = " " + results[0]
		} else if len(results) > 1 {
			result = " (" + strings.Join(results, ", ") + ")"
		}
		return "func(" + strings.Join(parameters, ", ") + ")" + result
	default:
		return typeNodeSignatureKey(typeNode)
	}
}

func builtinMethodTypeName(name string) bool {
	switch name {
	case "any", "bool", "byte", "comparable", "complex64", "complex128", "error", "float32", "float64", "int", "int8", "int16", "int32", "int64", "rune", "string", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr":
		return true
	default:
		return false
	}
}

func methodTypeParameterName(name string, method Method, class *ClassDecl, classes map[string]*ClassDecl) bool {
	for _, parameter := range method.TypeParamsAST {
		if parameter.Name == name {
			return true
		}
	}
	if class != nil {
		for _, parameter := range class.TypeParamsAST {
			if parameter.Name == name {
				return true
			}
		}
	}
	if method.SpanValue == (Span{}) {
		return false
	}
	for _, candidate := range classes {
		if candidate == nil || candidate.Owner != method.Owner {
			continue
		}
		declaresMethod := false
		for _, declared := range candidate.Methods {
			if declared.Name == method.Name && declared.SpanValue == method.SpanValue {
				declaresMethod = true
				break
			}
		}
		if !declaresMethod {
			continue
		}
		for _, parameter := range candidate.TypeParamsAST {
			if parameter.Name == name {
				return true
			}
		}
	}
	return false
}

func methodTypePackageName(importPath string, classes map[string]*ClassDecl) string {
	if logical, ok := officialLogicalPackage(importPath); ok {
		return logical
	}
	for _, class := range classes {
		if class == nil || class.Owner == nil || class.Owner.Package == "" {
			continue
		}
		packagePath := strings.ReplaceAll(class.Owner.Package, ".", "/")
		if importPath == packagePath || strings.HasSuffix(importPath, "/"+packagePath) {
			return class.Owner.Package
		}
	}
	return importPath
}
