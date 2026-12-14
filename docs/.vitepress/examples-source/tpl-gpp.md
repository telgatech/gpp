# Typed templates

typed template declarations, standard `html/template` actions, typed `TypedTemplates.Name` rendering, dynamic `tpl.Execute`, path metadata, ad-hoc source execution, and registered template functions. The page also includes its companion resource files: `tpl_external.gpp.tpl`.

Run it from the repository root:

```bash
gpp run examples/tpl.gpp
```

## `tpl.gpp`

```go
import (
	"bytes"
	"fmt"
	"gpp/tpl"
	"strings"
)

class Author {
	Name string
}

class Post {
	ID int
	Title string
	Author *Author
	Tags []string
}

template PostCard(post *Post) @{tpl.Path("/posts/{id}")} {
    <article data-id="{{param "id"}}">
        <h1>{{.Title}}</h1>
        <p>By {{.Author.Name}}</p>
        {{if .Tags}}
        <ul>{{range .Tags}}<li>{{.}}</li>{{end}}</ul>
        {{end}}
    </article>
}

template Layout() {
    <!doctype html>
    <html>
    <head><title>GPP templates</title></head>
    <body>
        <header><a href="/">GPP templates</a></header>
        <main>{{body}}</main>
    </body>
    </html>
}

template Page(post *Post): Layout {
    <h1>{{.Title}}</h1>
    {{PostCard .}}
}

func main() {
	post := Post(
		ID: 42,
		Title: "Embedded templates",
		Author: Author(Name: "Ada"),
		Tags: []string{"GPP", "templates"},
	)

	var output bytes.Buffer
	TypedTemplates.PostCard(&output, post)
	fmt.Print(output.String())

	output.Reset()
	tpl.Execute(&output, "/posts/42", post)
	fmt.Print(output.String())

	tpl.Funcs.Add("upper", strings.ToUpper)
	output.Reset()
	TypedTemplates.Page(&output, post)
	fmt.Print(output.String())

	output.Reset()
	tpl.Execute(&output, "<strong>{{{{upper .}}}}</strong>", "ad-hoc template")
	fmt.Print(output.String())
}
```

## `tpl_external.gpp.tpl`

```go
template ExternalPost(post Post) {
    <aside>
        <h2>{{.Title}}</h2>
    </aside>
}
```
