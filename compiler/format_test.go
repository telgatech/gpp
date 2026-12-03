package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormatSourcePreservesCommentsAndOpaqueLiterals(t *testing.T) {
	source := "// don't \"fix\"   spacing in my prose\n" +
		"func main(){\n" +
		"value := \"literal { not a block }\"\n" +
		"raw := `raw {\n" +
		"  intentionally indented }`\n" +
		"if true{\n" +
		"// Must remain inside the block.\n" +
		"return\n" +
		"}\n" +
		"}\n"

	formatted := FormatSource(source)
	expected := "// don't \"fix\"   spacing in my prose\n" +
		"func main() {\n" +
		"\tvalue := \"literal { not a block }\"\n" +
		"\traw := `raw {\n" +
		"  intentionally indented }`\n" +
		"\tif true {\n" +
		"\t\t// Must remain inside the block.\n" +
		"\t\treturn\n" +
		"\t}\n" +
		"}\n"
	if formatted != expected {
		t.Fatalf("unexpected formatted source:\n%s", formatted)
	}
	if again := FormatSource(formatted); again != formatted {
		t.Fatalf("formatter is not idempotent:\nfirst:\n%s\nsecond:\n%s", formatted, again)
	}
	for _, comment := range []string{"don't \"fix\"   spacing in my prose", "Must remain inside the block."} {
		if strings.Count(formatted, comment) != 1 {
			t.Fatalf("comment %q was not preserved exactly", comment)
		}
	}
}

func TestFormatSourcePreservesUnderscoreVisibilityNames(t *testing.T) {
	source := "class Base {\n_state string\nfunc _reset(){ this._state = \"\" }\n}\nclass Child : Base {}\n"
	formatted := FormatSource(source)
	for _, member := range []string{"_state string", "func _reset()", "this._state"} {
		if !strings.Contains(formatted, member) {
			t.Errorf("formatter changed underscore-prefixed member %q:\n%s", member, formatted)
		}
	}
	if again := FormatSource(formatted); again != formatted {
		t.Fatalf("formatter is not idempotent for underscore-prefixed members:\nfirst:\n%s\nsecond:\n%s", formatted, again)
	}
}

func TestFormatSourceFileRejectsInvalidSource(t *testing.T) {
	if _, err := FormatSourceFile("broken.gpp", []byte("class {\n")); err == nil {
		t.Fatal("expected invalid GPP source to be rejected")
	}
}

func TestFormatSourceNormalizesLineEndings(t *testing.T) {
	formatted := FormatSource("func main() {\r\n\treturn\r\n}\r\n\r\n")
	if formatted != "func main() {\n\treturn\n}\n" {
		t.Fatalf("unexpected normalized source: %q", formatted)
	}
}

func TestFormatSourcePreservesTemplateBodyWhitespace(t *testing.T) {
	source := "template Page() {\n" +
		"  <div>\n" +
		"    {{.Name}}\n" +
		"  </div>\n" +
		"}\n" +
		"func main(){\n}\n"
	formatted := FormatSource(source)
	expected := "template Page() {\n" +
		"  <div>\n" +
		"    {{.Name}}\n" +
		"  </div>\n" +
		"}\n" +
		"func main() {\n}\n"
	if formatted != expected {
		t.Fatalf("template body was rewritten:\n%s", formatted)
	}
}

func TestFormatSourceFormatsCodeAfterRawStringAndAnnotationSpacing(t *testing.T) {
	source := "class API {\n" +
		"func load() {\n" +
		"if _, err := views.Parse(`\n" +
		"  <p>keep this indentation</p>\n" +
		"`); err != nil {\n" +
		"panic(err)\n" +
		"}\n" +
		"}\n" +
		"func Health() error @{ http.GET(\"/health\")  } {\n" +
		"return nil\n" +
		"}\n" +
		"}\n"
	formatted := FormatSource(source)
	if !strings.Contains(formatted, "@{http.GET(\"/health\")}") {
		t.Fatalf("inline annotation spacing was not normalized:\n%s", formatted)
	}
	if !strings.Contains(formatted, "\n\t\t\tpanic(err)\n") {
		t.Fatalf("code after the raw string was not indented with its block:\n%s", formatted)
	}
	if !strings.Contains(formatted, "\n\t\t`); err != nil {\n") {
		t.Fatalf("raw string closing line was not aligned with surrounding code:\n%s", formatted)
	}
	if !strings.Contains(formatted, "  <p>keep this indentation</p>") {
		t.Fatalf("raw string content whitespace changed:\n%s", formatted)
	}
	if again := FormatSource(formatted); again != formatted {
		t.Fatalf("formatter is not idempotent at a raw string boundary:\nfirst:\n%s\nsecond:\n%s", formatted, again)
	}
}

func TestFormatSourceFormatsNestedExceptionHandlers(t *testing.T) {
	source := `import (
"errors"
"fmt"
)
func main(){
try{
if true{
work()
}
} catch ValidationError,  PermissionError e{
fmt.Println(e)
} catch e{
fmt.Println(errors.Unwrap(e))
} finally{
fmt.Println("finished")
}
}
`
	want := `import (
	"errors"
	"fmt"
)
func main() {
	try {
		if true {
			work()
		}
	} catch ValidationError, PermissionError e {
		fmt.Println(e)
	} catch e {
		fmt.Println(errors.Unwrap(e))
	} finally {
		fmt.Println("finished")
	}
}
`
	got := FormatSource(source)
	if got != want {
		t.Fatalf("exception blocks or grouped imports were not formatted:\n%s", got)
	}
	if again := FormatSource(got); again != got {
		t.Fatalf("exception formatting is not idempotent:\nfirst:\n%s\nsecond:\n%s", got, again)
	}
}

func TestFormatSourceIndentsMultilineCallsAndNestedClosers(t *testing.T) {
	source := `func main(){
result:=call(
first,
second(
third,
),
)
use(result)
if ready{
run()
}else if waiting{
wait()
}
}
`
	want := `func main() {
	result := call(
		first,
		second(
			third,
		),
	)
	use(result)
	if ready {
		run()
	} else if waiting {
		wait()
	}
}
`
	got := FormatSource(source)
	if got != want {
		t.Fatalf("multiline nesting was not formatted:\n%s", got)
	}
}

func TestFormatSourceIsIdempotentAcrossGPPSources(t *testing.T) {
	for _, root := range []string{filepath.Join("..", "compiler"), filepath.Join("..", "examples")} {
		err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				if path != root && strings.HasPrefix(entry.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".gpp") && !strings.HasSuffix(path, ".gpp.tpl") {
				return nil
			}
			source, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			formatted, err := FormatSourceFile(path, source)
			if err != nil {
				return err
			}
			formattedAgain, err := FormatSourceFile(path, formatted)
			if err != nil {
				return err
			}
			if string(formattedAgain) != string(formatted) {
				t.Errorf("formatter is not idempotent for %s", path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestFormatSourceAlignsSwitchAndSelectClauses(t *testing.T) {
	source := `func main(){
switch value{
case 1:
first()
case 2, 3:
second()
default:
fallback()
}
select{
case value := <-values:
receive(value)
default:
wait()
}
}
`
	want := `func main() {
	switch value {
	case 1:
		first()
	case 2, 3:
		second()
	default:
		fallback()
	}
	select {
	case value := <-values:
		receive(value)
	default:
		wait()
	}
}
`
	got := FormatSource(source)
	if got != want {
		t.Fatalf("switch/select clauses were not formatted:\n%s", got)
	}
}

func TestFormatSourceSpacesGoTypeBlockBraces(t *testing.T) {
	source := `type Person struct{
Name string
}
type Speaker interface{
Speak() string
}
`
	want := `type Person struct {
	Name string
}
type Speaker interface {
	Speak() string
}
`
	if got := FormatSource(source); got != want {
		t.Fatalf("Go type block braces were not formatted:\n%s", got)
	}
}

func TestFormatSourceKeepsPointerClassFieldTypesTogether(t *testing.T) {
	source := `class Worker {
q *queue.Queue
}
`
	want := `class Worker {
	q *queue.Queue
}
`
	if got := FormatSource(source); got != want {
		t.Fatalf("pointer class field type was formatted incorrectly:\n%s", got)
	}
	formatted, err := FormatSourceFile("pointer_field.gpp", []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	if string(formatted) != want {
		t.Fatalf("pointer class field type was formatted incorrectly from parsed source:\n%s", formatted)
	}
}

func TestFormatSourceKeepsPointerVarTypesTogether(t *testing.T) {
	source := `class Worker {}
var(
q *queue.Queue
)
`
	want := `class Worker {}
var(
	q *queue.Queue
)
`
	if got := FormatSource(source); got != want {
		t.Fatalf("pointer var type was formatted incorrectly:\n%s", got)
	}
	formatted, err := FormatSourceFile("pointer_var.gpp", []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	if string(formatted) != want {
		t.Fatalf("pointer var type was formatted incorrectly from parsed source:\n%s", formatted)
	}
}

func TestFormatSourceKeepsPointerVarTypesTogetherInsideFunction(t *testing.T) {
	source := `class Worker {}
func main(){
var(
q *queue.Queue
)
}
`
	want := `class Worker {}
func main() {
	var(
		q *queue.Queue
	)
}
`
	if got := FormatSource(source); got != want {
		t.Fatalf("pointer var type inside function was formatted incorrectly:\n%s", got)
	}
}

func TestFormatSourceSpacesCommasAndInlineFunctionBlocks(t *testing.T) {
	source := `func some() (int,int,int) {return 0,0,0}
func quux() struct {return struct(works: true, a:1, b:2)}
`
	want := `func some() (int, int, int) { return 0, 0, 0 }
func quux() struct { return struct(works: true, a: 1, b: 2) }
`
	if got := FormatSource(source); got != want {
		t.Fatalf("comma and inline block spacing was not normalized:\n%s", got)
	}
}

func TestFormatSourceSpacesLogicalOrAssignment(t *testing.T) {
	source := `func main(){
foo||=Foo()
}`
	want := `func main() {
	foo ||= Foo()
}
`
	if got := FormatSource(source); got != want {
		t.Fatalf("logical OR assignment was not formatted correctly:\n%s", got)
	}
}

func TestFormatSourceFormatsInferredMapLiterals(t *testing.T) {
	source := `func main(){
values:=map(coffee:2.5, tea:1.75)
headers:=map("X-Request-ID":"req-42")
}`
	want := `func main() {
	values := map(coffee: 2.5, tea: 1.75)
	headers := map("X-Request-ID": "req-42")
}
`
	if got := FormatSource(source); got != want {
		t.Fatalf("inferred map literals were formatted incorrectly:\n%s", got)
	}
}

func TestFormatSourceCollapsesExcessSpacingAroundExpressions(t *testing.T) {
	source := `func Summary() string {

return             "{{this.Named.Name}} is a {{this.Role}}"

}
`
	want := `func Summary() string {
	return "{{this.Named.Name}} is a {{this.Role}}"
}
`
	if got := FormatSource(source); got != want {
		t.Fatalf("expression spacing was not normalized:\n%s", got)
	}
}

func TestFormatSourceRemovesSpaceBeforeClosingParentheses(t *testing.T) {
	source := `func main(){
people.Each(person => fmt.Printf("  %d %s\n", person.Id, person.Name) )
outer(inner() )
println("keep this ) ")
}`
	want := `func main() {
	people.Each(person => fmt.Printf("  %d %s\n", person.Id, person.Name))
	outer(inner())
	println("keep this ) ")
}
`
	if got := FormatSource(source); got != want {
		t.Fatalf("space before a closing parenthesis was not removed safely:\n%s", got)
	}
}

func TestFormatSourceTrimsBlockEdgeBlankLinesAndPreservesOpaqueWhitespace(t *testing.T) {
	source := "func main(){\n\nraw := `first\n  \n  \nlast`\ncall()\n\n}\n" +
		"template Page() {\n<div>\n  \n\n\n</div>\n}\n"
	want := "func main() {\n\traw := `first\n  \n  \nlast`\n\tcall()\n}\n" +
		"template Page() {\n<div>\n  \n\n\n</div>\n}\n"
	if got := FormatSource(source); got != want {
		t.Fatalf("block edge blank lines or opaque whitespace were mishandled:\n%s", got)
	}
}

func TestFormatSourceCollapsesRepeatedBlankLinesLikeGoFmt(t *testing.T) {
	source := "func main() {\n\tfirst()\n\n\n\n\tsecond()\n\n}\n\n\nfunc next() {}\n"
	want := "func main() {\n\tfirst()\n\n\tsecond()\n}\n\nfunc next() {}\n"
	if got := FormatSource(source); got != want {
		t.Fatalf("repeated blank lines were not collapsed:\n%s", got)
	}
}

func TestFormatSourceKeepsSliceExpressionColonsTight(t *testing.T) {
	source := "func main(){\npart:=arr[1 : 4]\nprefix:=arr[: 4]\nsuffix:=arr[1 : ]\nwhole:=arr[ : ]\nfull:=arr[1 : 4 : 5]\nfullPrefix:=arr[ : 4 : 5]\nentry:=map[string]int{\"one\":1}\nuser:=User[(Name:\"Ada\")]\n}\n"
	formatted := FormatSource(source)
	for _, expression := range []string{"arr[1:4]", "arr[:4]", "arr[1:]", "arr[:]", "arr[1:4:5]", "arr[:4:5]"} {
		if !strings.Contains(formatted, expression) {
			t.Errorf("slice expression was not formatted as %q:\n%s", expression, formatted)
		}
	}
	for _, colonSpacing := range []string{`"one": 1`, `Name: "Ada"`} {
		if !strings.Contains(formatted, colonSpacing) {
			t.Errorf("non-slice colon spacing changed (expected %q):\n%s", colonSpacing, formatted)
		}
	}
	if again := FormatSource(formatted); again != formatted {
		t.Fatalf("formatter is not idempotent:\nfirst:\n%s\nsecond:\n%s", formatted, again)
	}
}
