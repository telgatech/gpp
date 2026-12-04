# Error fallback with multiple results

chained error fallback for functions returning multiple values.

Run it from the repository root:

```bash
gpp run examples/multi_error_fallback.gpp
```

## `multi_error_fallback.gpp`

```go
import "fmt"

func Dimensions() (int, int, error) {
	return 0, 0, fmt.Errorf("dimensions unavailable")
}

func CachedDimensions() (int, int, error) {
	return 640, 480, nil
}

func main() {
	defaultX, defaultY := Dimensions() ?? 0, 1
	x, y := Dimensions() ?? CachedDimensions() ?? 0, 1
	fmt.Println("fallback:", defaultX, defaultY, "cached:", x, y)
}
```
