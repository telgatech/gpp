# Go imports

ordinary grouped Go imports and aliases.

Run it from the repository root:

```bash
gpp run examples/imports.gpp
```

## `imports.gpp`

```go
import (
	json "encoding/json"
	"fmt"
)

func main() {
	payload, _ := json.Marshal(map[string]int{"answer": 42})
	fmt.Println(string(payload))
}
```
