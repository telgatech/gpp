# Generic containers

typed `Set`, `Stack`, `Queue`, `Deque`, `List`, and comparator-based `PriorityQueue` from the bundled `gpp/container` package.

Run it from the repository root:

```bash
gpp run examples/containers.gpp
```

## `containers.gpp`

```go
// Run with: gpp run examples/containers.gpp
import (
	"fmt"
	ctr "gpp/container"
)

func main() {
	var tags ctr.Set[string]
	tags.Add("go", "typed", "go")
	fmt.Println("set has go:", tags.Contains("go"), "size:", tags.Len())
	var requested ctr.Set[string]
	requested.Add("typed", "queue")
	union := tags.Union(requested)
	shared := tags.Intersect(requested)
	onlyTags := tags.Minus(requested)
	fmt.Println("set operation sizes:", union.Len(), shared.Len(), onlyTags.Len())
	tags.Clear()
	fmt.Println("set after clear:", tags.IsEmpty())

	var undo ctr.Stack[string]
	undo.Push("edit config")
	undo.Push("add route")
	lastAction, hasAction := undo.Pop()
	fmt.Println("stack:", lastAction, hasAction)

	var jobs ctr.Queue[string]
	jobs.Enqueue("compile")
	jobs.Enqueue("package")
	firstJob, hasJob := jobs.Dequeue()
	fmt.Println("queue:", firstJob, hasJob)

	var recent ctr.Deque[string]
	recent.PushBack("newest")
	recent.PushBack("oldest")
	newest, hasNewest := recent.PopFront()
	oldest, hasOldest := recent.PopBack()
	fmt.Println("deque:", newest, hasNewest, oldest, hasOldest)

	var history ctr.List[string]
	history.PushBack("created")
	history.PushBack("validated")
	history.PushFront("received")
	fmt.Println("list:", history.Values())

	priorities := ctr.NewPriorityQueue[int](func(left, right int) bool {
		return left < right
	})
	priorities.Push(8)
	priorities.Push(3)
	priorities.Push(5)
	firstPriority, hasPriority := priorities.Pop()
	fmt.Println("priority queue:", firstPriority, hasPriority)

	var settings ctr.OrderedMap[string, int]
	settings.Set("retries", 3)
	settings.Set("timeout", 10)
	settings.Set("retries", 5)
	settings.Delete("timeout")
	settings.Set("timeout", 20)
	fmt.Println("ordered map:", settings.Keys(), settings.Values())

	var schedule ctr.Ring[string]
	schedule.PushBack("compile")
	schedule.PushBack("test")
	schedule.PushBack("package")
	current, hasCurrent := schedule.Current()
	next, hasNext := schedule.Next()
	wrapped, hasWrapped := schedule.Move(1)
	removed, hasRemoved := schedule.RemoveCurrent()
	fmt.Println("ring:", schedule.Values(), current, hasCurrent, next, hasNext, wrapped, hasWrapped, removed, hasRemoved)
}
```
