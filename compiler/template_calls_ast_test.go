package compiler

import (
	"strings"
	"testing"
)

func TestTransformScopedTemplateCallsLeavesTypedNamespaceAlone(t *testing.T) {
	context := constructorContext{
		Templates:        map[string]*TemplateDecl{"Page": {Name: "Page"}},
		AvailableImports: map[string]string{"tpl": "gpp/tpl"},
	}
	source := "return TypedTemplates.Page(value)"
	transformed, handled, err := transformScopedTemplateCallsAST(source, context)
	if err != nil {
		t.Fatal(err)
	}
	if !handled || transformed != source {
		t.Fatalf("typed template namespace should remain unchanged: handled=%v source=%q", handled, transformed)
	}
}

func TestTransformScopedTemplateCallsScopesDynamicExecute(t *testing.T) {
	context := constructorContext{
		ModulePath:       "generated",
		Package:          "main",
		Templates:        map[string]*TemplateDecl{"Card": {Name: "Card"}},
		AvailableImports: map[string]string{"tpl": "gpp/tpl"},
	}
	source := `func main() {
    tpl.Execute(&output, "<b>{{Card .}}</b>", "body")
}`
	transformed, handled, err := transformScopedTemplateCallsAST(source, context)
	if err != nil {
		t.Fatal(err)
	}
	if !handled || !strings.Contains(transformed, `tpl.ExecuteIn("generated", &output`) {
		t.Fatalf("dynamic template execution did not receive its package scope: handled=%v source=%q", handled, transformed)
	}
}
