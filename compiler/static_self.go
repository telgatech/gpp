package compiler

import (
	"fmt"
	"sort"
	"strings"
)

type staticSelfSpecialization struct {
	Class   *ClassDecl
	Method  Method
	Emitted bool
}

// bindStaticSelfTypes makes self an implicit generic type parameter on static
// methods that use it. Calls through a subclass bind that parameter to the
// class used at the call site.
func bindStaticSelfTypes(program *Program) error {
	for _, file := range program.Files {
		for _, declaration := range file.Decls {
			class, ok := declaration.(*ClassDecl)
			if !ok {
				continue
			}
			for index := range class.Methods {
				method := &class.Methods[index]
				if !method.IsStatic {
					continue
				}
				usesSelf, err := methodSignatureUsesType(method, "self")
				if err != nil {
					return classDiagnostic(class, err)
				}
				if !usesSelf {
					for _, token := range method.BodyTokens {
						if token.Kind == TokenIdentifier && token.Text == "self" {
							usesSelf = true
							break
						}
					}
				}
				if !usesSelf {
					continue
				}
				method.ContextualSelf = true
				if hasTypeParameter(method.TypeParamsAST, "self") {
					continue
				}
				method.TypeParamsAST = append(method.TypeParamsAST, TypeParameterNode{
					Name:       "self",
					Constraint: &NamedType{Parts: []string{"any"}},
				})
			}
		}
	}
	return nil
}

func methodSignatureUsesType(method *Method, name string) (bool, error) {
	if method == nil {
		return false, nil
	}
	types := make([]TypeNode, 0, len(method.ParameterAST)+1)
	for _, parameter := range method.ParameterAST {
		types = append(types, parameter.Type)
	}
	types = append(types, methodResultTypeNode(*method))
	for _, typeNode := range types {
		if typeNode == nil {
			continue
		}
		source, err := typeNodeSource(typeNode)
		if err != nil {
			return false, err
		}
		tokens, err := LexSource("static self type", source)
		if err != nil {
			return false, err
		}
		for index, token := range tokens {
			if token.Kind != TokenIdentifier || token.Text != name {
				continue
			}
			if index > 0 && tokens[index-1].Text == "." {
				continue
			}
			return true, nil
		}
	}
	return false, nil
}

func hasTypeParameter(parameters []TypeParameterNode, name string) bool {
	for _, parameter := range parameters {
		if parameter.Name == name {
			return true
		}
	}
	return false
}

func methodHasSelfConstructor(method Method) bool {
	found := false
	collectCallableBodyExpressions(method.BodyAST, func(expression ExprNode) {
		call, ok := expression.(*CallExpr)
		if !ok {
			return
		}
		callee, ok := call.Callee.(*NameExpr)
		found = found || ok && callee.Name == "self"
	})
	return found
}

func staticSelfTypeIdentifier(concreteType string) string {
	return strings.Map(func(value rune) rune {
		if value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z' || value >= '0' && value <= '9' {
			return value
		}
		return '_'
	}, concreteType)
}

func specializeStaticSelfMethod(class *ClassDecl, method Method, concreteType string) (Method, error) {
	specialized := method
	specialized.ContextualSelf = false
	specialized.SpecializedStaticSelf = true
	specialized.GoName = "Self_" + methodOutputName(method) + "_" + staticSelfTypeIdentifier(concreteType)

	parameters := make([]TypeParameterNode, 0, len(method.TypeParamsAST))
	for _, parameter := range method.TypeParamsAST {
		if parameter.Name == "self" {
			continue
		}
		if parameter.Constraint != nil {
			parameter.Constraint = substituteSelfTypeNode(parameter.Constraint, concreteType)
		}
		parameters = append(parameters, parameter)
	}
	specialized.TypeParamsAST = parameters

	for index := range specialized.ParameterAST {
		if specialized.ParameterAST[index].Type != nil {
			specialized.ParameterAST[index].Type = substituteSelfTypeNode(specialized.ParameterAST[index].Type, concreteType)
		}
	}
	specialized.ResultAST = substituteSelfTypeNode(specialized.ResultAST, concreteType)
	for index := range specialized.ResultFieldsAST {
		if specialized.ResultFieldsAST[index].Type != nil {
			specialized.ResultFieldsAST[index].Type = substituteSelfTypeNode(specialized.ResultFieldsAST[index].Type, concreteType)
		}
	}

	if class == nil || method.Owner == nil || method.BodySpan.Start < 0 || method.BodySpan.End > len(method.Owner.Source) {
		return Method{}, fmt.Errorf("cannot specialize static self constructor without its source body")
	}
	bodySource := method.Owner.Source[method.BodySpan.Start:method.BodySpan.End]
	bodySource = replaceIdentifierInSource(bodySource, "self", concreteType)
	tokens, err := LexSource("static self constructor", bodySource)
	if err != nil {
		return Method{}, err
	}
	body, err := ParseBodyAST(tokens)
	if err != nil {
		return Method{}, err
	}
	specialized.Owner = nil
	specialized.BodyTokens = tokens
	specialized.BodyAST = body
	return specialized, nil
}

func substituteSelfTypeNode(node TypeNode, concreteType string) TypeNode {
	if node == nil {
		return nil
	}
	source, err := typeNodeSource(node)
	if err != nil {
		return node
	}
	return parseTypeText(replaceIdentifierInSource(source, "self", concreteType))
}

func replaceIdentifierInSource(source, identifier, replacement string) string {
	tokens, err := LexSource("identifier substitution", source)
	if err != nil {
		return source
	}
	type edit struct{ start, end int }
	var edits []edit
	for _, item := range tokens {
		if item.Kind == TokenIdentifier && item.Text == identifier {
			edits = append(edits, edit{start: item.Span.Start, end: item.Span.End})
		}
	}
	if len(edits) == 0 {
		return source
	}
	var result strings.Builder
	cursor := 0
	for _, item := range edits {
		if item.start < cursor || item.end > len(source) {
			continue
		}
		result.WriteString(source[cursor:item.start])
		result.WriteString(replacement)
		cursor = item.end
	}
	result.WriteString(source[cursor:])
	return result.String()
}

func emitStaticSelfSpecializations(context constructorContext, interpolationName string) (string, error) {
	chunks, err := emitStaticSelfSpecializationChunks(context, interpolationName)
	if err != nil {
		return "", err
	}
	return renderGeneratedGoChunks(chunks)
}

func emitStaticSelfSpecializationChunks(context constructorContext, interpolationName string) ([]generatedGoChunk, error) {
	if context.StaticSelfSpecializations == nil || *context.StaticSelfSpecializations == nil {
		return nil, nil
	}
	var output []generatedGoChunk
	emitted := map[string]bool{}
	for {
		keys := make([]string, 0, len(*context.StaticSelfSpecializations))
		for key, specialization := range *context.StaticSelfSpecializations {
			if !emitted[key] && !specialization.Emitted {
				keys = append(keys, key)
			}
		}
		if len(keys) == 0 {
			break
		}
		sort.Strings(keys)
		for _, key := range keys {
			specialization := (*context.StaticSelfSpecializations)[key]
			emitted[key] = true
			specialization.Emitted = true
			(*context.StaticSelfSpecializations)[key] = specialization
			if specialization.Class == nil || specialization.Class.Owner == nil {
				return nil, fmt.Errorf("static self constructor specialization %s has no class source", key)
			}
			chunks, err := emitStaticMethodChunks(sourceDirectivePath(specialization.Class.Owner), specialization.Class, specialization.Method, context, interpolationName)
			if err != nil {
				return nil, err
			}
			output = append(output, chunks...)
		}
	}
	return output, nil
}
