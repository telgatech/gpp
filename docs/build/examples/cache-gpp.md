# Typed cache

an experimental typed cache with GOB serialization, TTLs, and load-on-miss behavior.

Run it from the repository root:

```bash
gpp run examples/cache.gpp
```

## `cache.gpp`

```go
import (
	"fmt"
	"gpp/encoding"
	cache "gpp/exp/cache"
	"time"
)

class Report @{encoding.Serializable} {
	Name string
	Total int
}

func main() {
	try {
		reports := cache.Cache()
		report := reports.GetOrSet[*Report]("report:weekly", 5*time.Minute, func() (*Report, error) {
				fmt.Println("building report")
				return Report(Name: "weekly", Total: 42), nil
		})
		fmt.Println(report.Name, report.Total)
	} catch err {
		fmt.Println("cache example:", err)
	}
}
```
