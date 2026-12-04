# Embedded assets

source-level file and directory embedding with rooted `fs.FS` and `[]byte` values using standard Go filesystem APIs. The page also includes its companion resource files: `embed_assets/index.html`, `embed_schema.sql`.

Run it from the repository root:

```bash
gpp run examples/embed.gpp
```

## `embed.gpp`

```go
import (
	"fmt"
	"io/fs"
)

embed (
	StaticFiles "examples/embed_assets/"
	Schema "examples/embed_schema.sql"
)

func main() {
	try {
		index := fs.ReadFile(StaticFiles, "index.html")
		fmt.Println(string(index))
		fmt.Println(string(Schema))
	} catch err {
		fmt.Println("embed example:", err)
	}
}
```

## `embed_assets/index.html`

```html
<!doctype html>
<title>GPP embedded assets</title>
```

## `embed_schema.sql`

```sql
CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT);
```
