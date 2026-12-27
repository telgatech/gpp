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

## Examples

The zero values of the regular containers are ready to use. Use `Set` for
membership, `OrderedMap` when traversal order matters, and `Queue` for
first-in, first-out work:

```gpp
var seen container.Set[string]
seen.Add("request-42", "request-43")

var settings container.OrderedMap[string, int]
settings.Set("retries", 3)
settings.Set("timeout", 10)
keys := settings.Keys() // [retries timeout]

var tasks container.Queue[string]
tasks.Enqueue("compile")
tasks.Enqueue("package")
next, ok := tasks.Dequeue() // "compile", true
```

Pass a comparator to `NewPriorityQueue`; the comparator decides which element
comes out first:

```gpp
queue := container.NewPriorityQueue[int](func(left, right int) bool {
    return left < right
})
queue.Push(8)
queue.Push(3)
next, ok := queue.Pop() // 3, true
```

Containers do not synchronize concurrent access. Values use normal Go
assignment semantics, so referenced values inside an element are not deep-copied.

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/container`. This section lists exported declarations and their source signatures.

### Classes

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Deque</code></p>
<div class="api-declaration-description">
<p>Deque is a double-ended queue backed by a growable circular slice.
Its zero value is ready to use.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func PushFront(value T)</code></p>
<div class="api-signature-description">
<p>PushFront adds value to the front of the deque.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func PushBack(value T)</code></p>
<div class="api-signature-description">
<p>PushBack adds value to the back of the deque.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func PopFront() (T, bool)</code></p>
<div class="api-signature-description">
<p>PopFront removes and returns the front value, or the zero value and false when empty.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func PopBack() (T, bool)</code></p>
<div class="api-signature-description">
<p>PopBack removes and returns the back value, or the zero value and false when empty.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Front() (T, bool)</code></p>
<div class="api-signature-description">
<p>Front returns the front value without removing it, or the zero value and false when empty.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Back() (T, bool)</code></p>
<div class="api-signature-description">
<p>Back returns the back value without removing it, or the zero value and false when empty.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Len() int</code></p>
<div class="api-signature-description">
<p>Len returns the number of values in the deque.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func IsEmpty() bool</code></p>
<div class="api-signature-description">
<p>IsEmpty reports whether the deque contains no values.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Clear()</code></p>
<div class="api-signature-description">
<p>Clear removes every value from the deque.</p>
</div>
</div>
<p><strong>Static methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>static func Deque.New[U any](values ...U) Deque[U]</code></p>
<div class="api-signature-description">
<p>New creates a deque containing values from front to back.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class List</code></p>
<div class="api-declaration-description">
<p>List is a doubly linked list with typed nodes. Its zero value is ready to use.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func PushFront(value T)</code></p>
<div class="api-signature-description">
<p>PushFront inserts value before the current first element.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func PushBack(value T)</code></p>
<div class="api-signature-description">
<p>PushBack inserts value after the current last element.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func PopFront() (T, bool)</code></p>
<div class="api-signature-description">
<p>PopFront removes and returns the first value, or the zero value and false when empty.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func PopBack() (T, bool)</code></p>
<div class="api-signature-description">
<p>PopBack removes and returns the last value, or the zero value and false when empty.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Front() (T, bool)</code></p>
<div class="api-signature-description">
<p>Front returns the first value without removing it, or the zero value and false when empty.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Back() (T, bool)</code></p>
<div class="api-signature-description">
<p>Back returns the last value without removing it, or the zero value and false when empty.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Len() int</code></p>
<div class="api-signature-description">
<p>Len returns the number of values in the list.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func IsEmpty() bool</code></p>
<div class="api-signature-description">
<p>IsEmpty reports whether the list contains no values.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Clear()</code></p>
<div class="api-signature-description">
<p>Clear removes every value from the list.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Values() []T</code></p>
<div class="api-signature-description">
<p>Values returns a snapshot of values from front to back.</p>
</div>
</div>
<p><strong>Static methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>static func List.New[U any](values ...U) List[U]</code></p>
<div class="api-signature-description">
<p>New creates a list containing values from front to back.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class OrderedMap</code></p>
<div class="api-declaration-description">
<p>OrderedMap maps keys to values while preserving insertion order. Its zero value is ready to use.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Set(key K, value V)</code></p>
<div class="api-signature-description">
<p>Set inserts or replaces a value. Replacing a key keeps its insertion position.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Get(key K) (V, bool)</code></p>
<div class="api-signature-description">
<p>Get returns the value and true when key exists, or the zero value and false otherwise.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Contains(key K) bool</code></p>
<div class="api-signature-description">
<p>Contains reports whether key exists.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Delete(key K) bool</code></p>
<div class="api-signature-description">
<p>Delete removes key and reports whether it existed.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Len() int</code></p>
<div class="api-signature-description">
<p>Len returns the number of key/value pairs.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func IsEmpty() bool</code></p>
<div class="api-signature-description">
<p>IsEmpty reports whether the map has no entries.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Clear()</code></p>
<div class="api-signature-description">
<p>Clear removes every entry.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Keys() []K</code></p>
<div class="api-signature-description">
<p>Keys returns a snapshot of keys in insertion order.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Values() []V</code></p>
<div class="api-signature-description">
<p>Values returns a snapshot of values in key insertion order.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Entries() []OrderedMapEntry[K, V]</code></p>
<div class="api-signature-description">
<p>Entries returns a snapshot of key/value pairs in insertion order.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class OrderedMapEntry</code></p>
<div class="api-declaration-description">
<p>OrderedMapEntry is one key/value pair returned by OrderedMap.Entries.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>Key</code></td>
<td><code>K</code></td>
<td></td>
</tr>
<tr>
<td><code>Value</code></td>
<td><code>V</code></td>
<td></td>
</tr>
</tbody>
</table>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class PriorityQueue</code></p>
<div class="api-declaration-description">
<p>PriorityQueue is a typed binary heap ordered by its less function.
Construct it with <code>PriorityQueue[T](less)</code>; its zero value is not usable.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Push(value T)</code></p>
<div class="api-signature-description">
<p>Push inserts value according to the queue's less comparator.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Pop() (T, bool)</code></p>
<div class="api-signature-description">
<p>Pop removes and returns the highest-priority value, or the zero value and false when empty.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Peek() (T, bool)</code></p>
<div class="api-signature-description">
<p>Peek returns the highest-priority value without removing it, or the zero value and false when empty.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Len() int</code></p>
<div class="api-signature-description">
<p>Len returns the number of queued values.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func IsEmpty() bool</code></p>
<div class="api-signature-description">
<p>IsEmpty reports whether the queue contains no values.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Clear()</code></p>
<div class="api-signature-description">
<p>Clear removes every queued value.</p>
</div>
</div>
<p><strong>Static methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>static func PriorityQueue.New[U any](less func(U, U) bool, values ...U) *PriorityQueue[U]</code></p>
<div class="api-signature-description">
<p>New creates a priority queue ordered by less and inserts any initial values.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Queue</code></p>
<div class="api-declaration-description">
<p>Queue is a first-in, first-out container implemented using Deque.
Its zero value is ready to use.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Enqueue(value T)</code></p>
<div class="api-signature-description">
<p>Enqueue adds value to the back of the queue.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Dequeue() (T, bool)</code></p>
<div class="api-signature-description">
<p>Dequeue removes and returns the front value, or the zero value and false when empty.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Peek() (T, bool)</code></p>
<div class="api-signature-description">
<p>Peek returns the front value without removing it, or the zero value and false when empty.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Len() int</code></p>
<div class="api-signature-description">
<p>Len returns the number of values in the queue.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func IsEmpty() bool</code></p>
<div class="api-signature-description">
<p>IsEmpty reports whether the queue contains no values.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Clear()</code></p>
<div class="api-signature-description">
<p>Clear removes every value from the queue.</p>
</div>
</div>
<p><strong>Static methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>static func Queue.New[U any](values ...U) Queue[U]</code></p>
<div class="api-signature-description">
<p>New creates a queue containing values in dequeue order.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Ring</code></p>
<div class="api-declaration-description">
<p>Ring stores values in a circular doubly linked sequence. Its zero value is ready to use.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func PushFront(value T)</code></p>
<div class="api-signature-description">
<p>PushFront inserts value before the current first element.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func PushBack(value T)</code></p>
<div class="api-signature-description">
<p>PushBack inserts value after the current last element.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Current() (T, bool)</code></p>
<div class="api-signature-description">
<p>Current returns the current value, or the zero value and false when empty.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Next() (T, bool)</code></p>
<div class="api-signature-description">
<p>Next advances the current position and returns its value, wrapping at the end.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Prev() (T, bool)</code></p>
<div class="api-signature-description">
<p>Prev moves the current position backward and returns its value, wrapping at the beginning.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Move(steps int) (T, bool)</code></p>
<div class="api-signature-description">
<p>Move advances by steps, wrapping in either direction, and returns the new current value.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func RemoveCurrent() (T, bool)</code></p>
<div class="api-signature-description">
<p>RemoveCurrent removes the current value and selects its successor, or clears the current position when empty.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Len() int</code></p>
<div class="api-signature-description">
<p>Len returns the number of values in the ring.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func IsEmpty() bool</code></p>
<div class="api-signature-description">
<p>IsEmpty reports whether the ring contains no values.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Clear()</code></p>
<div class="api-signature-description">
<p>Clear removes every value and resets the current position.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Values() []T</code></p>
<div class="api-signature-description">
<p>Values returns a snapshot from the first value to the last, independent of the current position.</p>
</div>
</div>
<p><strong>Static methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>static func Ring.New[U any](values ...U) Ring[U]</code></p>
<div class="api-signature-description">
<p>New creates a ring containing values from first to last; the first value becomes current.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Set</code></p>
<div class="api-declaration-description">
<p>Set is a map-backed set whose zero value is ready to use.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Add(values ...T) bool</code></p>
<div class="api-signature-description">
<p>Add inserts values and reports whether at least one new value was added.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Remove(value T) bool</code></p>
<div class="api-signature-description">
<p>Remove deletes value and reports whether it was present.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Contains(value T) bool</code></p>
<div class="api-signature-description">
<p>Contains reports whether value is in the set.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Len() int</code></p>
<div class="api-signature-description">
<p>Len returns the number of values in the set.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func IsEmpty() bool</code></p>
<div class="api-signature-description">
<p>IsEmpty reports whether the set contains no values.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Clear()</code></p>
<div class="api-signature-description">
<p>Clear removes every value from the set.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Values() []T</code></p>
<div class="api-signature-description">
<p>Values returns the set values in unspecified order.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Union(other Set[T]) Set[T]</code></p>
<div class="api-signature-description">
<p>Union returns a new set containing values from either set.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Intersect(other Set[T]) Set[T]</code></p>
<div class="api-signature-description">
<p>Intersect returns a new set containing values present in both sets.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Minus(other Set[T]) Set[T]</code></p>
<div class="api-signature-description">
<p>Minus returns a new set containing values in this set but not in other.</p>
</div>
</div>
<p><strong>Static methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>static func Set.New[U comparable](values ...U) Set[U]</code></p>
<div class="api-signature-description">
<p>New creates a set populated with values.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Stack</code></p>
<div class="api-declaration-description">
<p>Stack is a last-in, first-out container. Its zero value is ready to use.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Push(value T)</code></p>
<div class="api-signature-description">
<p>Push adds value to the top of the stack.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Pop() (T, bool)</code></p>
<div class="api-signature-description">
<p>Pop removes and returns the top value, or the zero value and false when empty.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Peek() (T, bool)</code></p>
<div class="api-signature-description">
<p>Peek returns the top value without removing it, or the zero value and false when empty.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Len() int</code></p>
<div class="api-signature-description">
<p>Len returns the number of values in the stack.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func IsEmpty() bool</code></p>
<div class="api-signature-description">
<p>IsEmpty reports whether the stack contains no values.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Clear()</code></p>
<div class="api-signature-description">
<p>Clear removes every value from the stack.</p>
</div>
</div>
<p><strong>Static methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>static func Stack.New[U any](values ...U) Stack[U]</code></p>
<div class="api-signature-description">
<p>New creates a stack with values in the order they will be popped.</p>
</div>
</div>
</div>
</div>

### Functions

<div class="api-signature-entry">
<p class="api-signature"><code>func NewPriorityQueue[T](less func(T, T) bool, values ...T) *PriorityQueue[T]</code></p>
<div class="api-signature-description">
<p>NewPriorityQueue creates a queue ordered by less and inserts any initial values.
less must be non-nil and define a consistent strict ordering.</p>
</div>
</div>

<!-- generated-library-api:end -->
