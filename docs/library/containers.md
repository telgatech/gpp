# Containers

`gpp/container` provides generic, statically typed data structures for common
collection patterns. Import it explicitly:

```gpp
import (
	"fmt"
	"gpp/container"
)
```

Each structure stores its element type directly. For example,
`container.Queue[string]` accepts strings and returns strings; retrieving an
element does not require a type assertion.

Elements can also be class instances, named structs, or anonymous structs. The
runnable example demonstrates all three. `Set` requires a comparable element
type, and `OrderedMap` requires comparable keys; other containers accept any
element type.

## Choose a container

| Type | Use it for | Order |
| --- | --- | --- |
| `Set[T comparable]` | Unique values and membership checks | `Values()` order is unspecified |
| `OrderedMap[K, V]` | Key/value lookup with predictable traversal | Insertion order |
| `Stack[T]` | Last-in, first-out work | Most recently pushed item comes out first |
| `Queue[T]` | First-in, first-out work | Earliest enqueued item comes out first |
| `Deque[T]` | Adding or removing at either end | Preserves front-to-back order |
| `List[T]` | Stable endpoint operations with linked storage | Front-to-back order |
| `Ring[T]` | Cyclic traversal and round-robin work | Wraps from either end |
| `PriorityQueue[T]` | Repeatedly selecting the next item by priority | Comparator decides which item comes out first |

The zero values of `Set`, `OrderedMap`, `Stack`, `Queue`, `Deque`, `List`, and
`Ring` are ready to use. A `PriorityQueue` needs an ordering function, so pass
one when constructing it with `NewPriorityQueue[T](comparator)`.

## Set

`Set[T comparable]` uses Go's built-in map storage. `Add` and `Remove` report
whether they changed the set. `Add` accepts any number of values and returns
true if at least one new value was added. Duplicate values are ignored.
`Clear` empties the set, and the set can be reused afterward:

```gpp
var seen container.Set[string]
seen.Add("request-42", "request-43", "request-42")
seen.Add("request-44", "request-45")

if seen.Add("request-46") {
    println("first time seen")
}

if seen.Contains("request-42") {
    println("already recorded")
}

values := seen.Values()
seen.Clear()
```

`Values` returns a new slice. Its ordering is unspecified.

The full API is `New[U comparable](values ...U)`, `Add(values ...T)`,
`Remove(value)`, `Contains(value)`, `Len()`, `IsEmpty()`, `Clear()`,
`Values()`, `Union(other)`, `Intersect(other)`, and `Minus(other)`.

Set operations return new sets and leave both inputs unchanged:

```gpp
var allowed container.Set[string]
allowed.Add("read")
allowed.Add("write")

var requested container.Set[string]
requested.Add("write")
requested.Add("admin")

all := allowed.Union(requested)        // read, write, admin
shared := allowed.Intersect(requested) // write
missing := requested.Minus(allowed)    // admin
```

## Ordered map

`OrderedMap[K, V]` provides map lookup while keeping keys in insertion order.
Updating an existing key keeps its position; deleting and adding it again
moves it to the end. The zero value is ready to use:

```gpp
var settings container.OrderedMap[string, int]
settings.Set("retries", 3)
settings.Set("timeout", 10)
settings.Set("retries", 5)

value, found := settings.Get("retries") // 5, true
fmt.Println(settings.Keys())            // [retries timeout]

entries := settings.Entries()

for _, entry := range entries {
    fmt.Printf("%s=%d ", entry.Key, entry.Value)
}
```

`Get` returns `(zero, false)` for a missing key. `Keys` and `Values` return
new slices in insertion order. `Entries` returns a snapshot slice of
`OrderedMapEntry` values with public `Key` and `Value` fields. Iterate over the
snapshot with GPP's `for range` syntax.

The full API is `Set(key, value)`, `Get(key)`, `Contains(key)`, `Delete(key)`,
`Len()`, `IsEmpty()`, `Clear()`, `Keys()`, `Values()`, and `Entries()`. There is
no constructor; the zero value is ready to use.

## Stack and queue

Use a stack for depth-first work and a queue for first-in, first-out work.
Push or enqueue values in insertion order. Empty pops and peeks return the zero
value and `false`:

```gpp
var tasks container.Queue[string]
tasks.Enqueue("compile")
tasks.Enqueue("package")

next, ok := tasks.Dequeue() // "compile", true

var undo container.Stack[string]
undo.Push("edit file")
action, ok := undo.Pop() // "edit file", true
```

Both types expose `Len`, `IsEmpty`, and `Clear`.

`Stack` also provides `New[U any](values ...U)`, `Push(value)`, `Pop()`, and
`Peek()`. `Queue` provides `New[U any](values ...U)`, `Enqueue(value)`,
`Dequeue()`, and `Peek()`.

## Deque

A deque supports operations at both ends. Push and pop operations are
amortized O(1):

```gpp
var recent container.Deque[string]
recent.PushBack("current")
recent.PushBack("older")

newest, hasNewest := recent.PopFront()
oldest, hasOldest := recent.PopBack()
```

`Front` and `Back` inspect either endpoint without removing it. An empty deque
returns `(zero, false)` from `PopFront`, `PopBack`, `Front`, and `Back`.
It also provides `New[U any](values ...U)`, `Len()`, `IsEmpty()`, and `Clear()`.

## List

`List[T]` is a typed doubly linked list. Endpoint insertions and removals are
O(1). It does not expose node handles, which keeps its internal links private:

```gpp
var history container.List[string]
history.PushBack("created")
history.PushBack("validated")
history.PushFront("received")

steps := history.Values() // ["received", "created", "validated"]
last, ok := history.PopBack()
```

`Values` returns a new front-to-back slice. `Front`, `Back`, `PopFront`, and
`PopBack` return `(zero, false)` when the list is empty.
The full API also includes `New[U any](values ...U)`, `PushFront(value)`,
`PushBack(value)`, `Len()`, `IsEmpty()`, and `Clear()`.

## Ring

`Ring[T]` stores a circular doubly linked sequence. It is useful when work
should cycle through a set of values, such as a round-robin schedule. The zero
value is ready to use. The first inserted value becomes current:

```gpp
var schedule container.Ring[string]
schedule.PushBack("compile")
schedule.PushBack("test")
schedule.PushBack("package")

current, hasCurrent := schedule.Current() // "compile", true
next, hasNext := schedule.Next()          // "test", true
previous, hasPrevious := schedule.Prev()  // "compile", true
schedule.Move(-1)                          // wraps to "package"
```

`Next` and `Prev` move the current position and wrap around the ring. `Move`
accepts positive or negative steps. `RemoveCurrent` removes the current value
and makes its successor current. `Values` returns the sequence from its first
value to its last, independent of the current position.
The full API also includes `New[U any](values ...U)`, `PushFront(value)`,
`PushBack(value)`, `Len()`, `IsEmpty()`, and `Clear()`.

## Priority queue

Provide a comparator that returns `true` when its first argument has higher
priority. A less-than comparator creates a min-first queue; a greater-than
comparator creates a max-first queue:

```gpp
queue := container.NewPriorityQueue[int](func(left, right int) bool {
    return left < right
})
queue.Push(8)
queue.Push(3)
queue.Push(5)

next, ok := queue.Pop() // 3, true
```

The comparator must define a consistent strict ordering and must not be nil.
Passing nil panics during construction. Empty `Peek` and `Pop` return
`(zero, false)`.
`NewPriorityQueue` accepts optional initial values after the comparator. The
queue also provides `Push(value)`, `Len()`, `IsEmpty()`, and `Clear()`.

## Shared behavior

All containers are single-goroutine by default; protect shared access with
ordinary Go synchronization. `Clear` removes stored elements. Container
operations do not return errors for empty reads or removals. Values are copied
using normal Go assignment semantics, so containers do not deep-copy pointers,
slices, maps, or other referenced values inside an element.

The runnable example in [Examples](/examples/containers-gpp)
shows each type in use.

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/container`. This section lists exported declarations and their source signatures.

### Classes

#### `Deque`

Deque is a double-ended queue backed by a growable circular slice.
Its zero value is ready to use.


```gpp
class Deque
```

**Methods**

- `func PushFront(value T)`
- `func PushBack(value T)`
- `func PopFront() (T, bool)`
- `func PopBack() (T, bool)`
- `func Front() (T, bool)`
- `func Back() (T, bool)`
- `func Len() int`
- `func IsEmpty() bool`
- `func Clear()`


**Static methods**

- `static func Deque.New[U any](values ...U) Deque[U]`

Defined in [container.gpp:282](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/container/container.gpp#L282).

#### `List`

List is a doubly linked list with typed nodes. Its zero value is ready to use.


```gpp
class List
```

**Methods**

- `func PushFront(value T)`
- `func PushBack(value T)`
- `func PopFront() (T, bool)`
- `func PopBack() (T, bool)`
- `func Front() (T, bool)`
- `func Back() (T, bool)`
- `func Len() int`
- `func IsEmpty() bool`
- `func Clear()`
- `func Values() []T`


**Static methods**

- `static func List.New[U any](values ...U) List[U]`

Defined in [container.gpp:441](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/container/container.gpp#L441).

#### `OrderedMap`

OrderedMap maps keys to values while preserving insertion order. Its zero value is ready to use.


```gpp
class OrderedMap
```

**Methods**

- `func Set(key K, value V)`
- `func Get(key K) (V, bool)`
- `func Contains(key K) bool`
- `func Delete(key K) bool`
- `func Len() int`
- `func IsEmpty() bool`
- `func Clear()`
- `func Keys() []K`
- `func Values() []V`
- `func Entries() []OrderedMapEntry[K, V]`

Defined in [container.gpp:109](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/container/container.gpp#L109).

#### `OrderedMapEntry`

OrderedMapEntry is one key/value pair returned by OrderedMap.Entries.


```gpp
class OrderedMapEntry
```

**Fields**

| Name | Type | Description |
| --- | --- | --- |
| `Key` | `K` |  |
| `Value` | `V` |  |

Defined in [container.gpp:103](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/container/container.gpp#L103).

#### `PriorityQueue`

PriorityQueue is a typed binary heap ordered by its less function.
Construct it with PriorityQueue[T](less); its zero value is not usable.


```gpp
class PriorityQueue
```

**Methods**

- `func Push(value T)`
- `func Pop() (T, bool)`
- `func Peek() (T, bool)`
- `func Len() int`
- `func IsEmpty() bool`
- `func Clear()`


**Static methods**

- `static func PriorityQueue.New[U any](less func(U, U) bool, values ...U) *PriorityQueue[U]`

Defined in [container.gpp:752](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/container/container.gpp#L752).

#### `Queue`

Queue is a first-in, first-out container implemented using Deque.
Its zero value is ready to use.


```gpp
class Queue
```

**Methods**

- `func Enqueue(value T)`
- `func Dequeue() (T, bool)`
- `func Peek() (T, bool)`
- `func Len() int`
- `func IsEmpty() bool`
- `func Clear()`


**Static methods**

- `static func Queue.New[U any](values ...U) Queue[U]`

Defined in [container.gpp:396](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/container/container.gpp#L396).

#### `Ring`

Ring stores values in a circular doubly linked sequence. Its zero value is ready to use.


```gpp
class Ring
```

**Methods**

- `func PushFront(value T)`
- `func PushBack(value T)`
- `func Current() (T, bool)`
- `func Next() (T, bool)`
- `func Prev() (T, bool)`
- `func Move(steps int) (T, bool)`
- `func RemoveCurrent() (T, bool)`
- `func Len() int`
- `func IsEmpty() bool`
- `func Clear()`
- `func Values() []T`


**Static methods**

- `static func Ring.New[U any](values ...U) Ring[U]`

Defined in [container.gpp:591](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/container/container.gpp#L591).

#### `Set`

Set is a map-backed set whose zero value is ready to use.


```gpp
class Set
```

**Methods**

- `func Add(values ...T) bool`
- `func Remove(value T) bool`
- `func Contains(value T) bool`
- `func Len() int`
- `func IsEmpty() bool`
- `func Clear()`
- `func Values() []T`
- `func Union(other Set[T]) Set[T]` — Union returns a new set containing values from either set.
- `func Intersect(other Set[T]) Set[T]` — Intersect returns a new set containing values present in both sets.
- `func Minus(other Set[T]) Set[T]` — Minus returns a new set containing values in this set but not in other.


**Static methods**

- `static func Set.New[U comparable](values ...U) Set[U]`

Defined in [container.gpp:3](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/container/container.gpp#L3).

#### `Stack`

Stack is a last-in, first-out container. Its zero value is ready to use.


```gpp
class Stack
```

**Methods**

- `func Push(value T)`
- `func Pop() (T, bool)`
- `func Peek() (T, bool)`
- `func Len() int`
- `func IsEmpty() bool`
- `func Clear()`


**Static methods**

- `static func Stack.New[U any](values ...U) Stack[U]`

Defined in [container.gpp:231](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/container/container.gpp#L231).

### Functions

#### `NewPriorityQueue`


```gpp
func NewPriorityQueue[T](less func(T, T) bool, values ...T) *PriorityQueue[T]
```
Defined in [container.gpp:846](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/container/container.gpp#L846).

<!-- generated-library-api:end -->
