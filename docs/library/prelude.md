# Prelude

The prelude is GPP's implicit standard library: its common helpers are available without an import. It adds useful operations to familiar Go values through extension methods, keeping call sites readable while leaving the underlying slices, strings, maps, errors, and readers as ordinary Go values.

Many helpers retain their Go error results. At a GPP call site, an uncaptured
error propagates automatically; capture it explicitly only when the code needs
to inspect it or recover locally.

## Why it exists

Small everyday operations often become repeated loops or helper functions. A prelude gives common transformations a consistent home without introducing wrapper collection types or changing Go's data model. The methods are still explicit calls, so their behavior is visible where they are used.

## Side by side: filtering a collection

GPP builds on Go's familiar foundation with thoughtful constructs that make
common, recurring code simpler. Here, a filtering loop becomes a concise
`Filter` call:

::: code-group
```go [Go]
var adults []Person
for _, person := range people {
	if person.Age >= 18 {
		adults = append(adults, person)
	}
}
```

```go [GPP]
adults := people.Filter(person => person.Age >= 18)
```
:::

The lambda keeps the predicate next to the operation. The input and output are still `[]Person`; `Filter` simply packages the common loop.

## Collection examples

```go
activeNames := people.Filter(person => person.Active).Map(person => person.Name)
hasAdults := people.Any(person => person.Age >= 18)
allNamed := people.All(person => person.Name != "")
first, found := people.Find(person => person.Active)
recent := events.Take(10)
older := events.Drop(10)
total := scores.Reduce(0, (sum, score) => sum + score)
runningTotals := scores.Scan(0, (sum, score) => sum + score)
passed, failed := scores.Partition(score => score >= 50)
```

When a transformation needs a few steps, use a block lambda:

```go
labels := people.Map(person => {
	name := person.Name.TrimSpace()
	return name.ToUpper()
})
```

The parameter type is inferred from the collection element type, so these lambdas do not need explicit parameter types.

## String and scalar conversions

String parsing helpers return `(value, error)` and use Go's `strconv` rules.
The API reference lists the available conversions and formatting methods:

```go
count := "42".ToInt() ?? 0
ratio := input.ToFloat64() ?? 1
enabled := input.ToBool() ?? false
```

## Inferred map literals

Use `map(...)` for a regular string-keyed Go map. GPP infers a shared value
type when possible and uses `any` for mixed values:

```gpp
prices := map(coffee: 2.5, tea: 1.75) // map[string]float64
form := map(name: "Ada", level: 3)    // map[string]any
```

The API reference below contains the prelude extension signatures and their
behavior descriptions from `compiler/prelude.gpp`.

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `Prelude (implicit)`. This section lists exported declarations and their source signatures.

### Classes

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Pair[A, B]</code></p>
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
<td><code>First</code></td>
<td><code>A</code></td>
<td></td>
</tr>
<tr>
<td><code>Second</code></td>
<td><code>B</code></td>
<td></td>
</tr>
</tbody>
</table>
</div>
</div>

### Extensions

<div class="api-declaration-card api-extension-card">
<div class="api-declaration-header">
<p class="api-signature"><code>extend []string</code></p>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Join(separator string) string</code></p>
<div class="api-signature-description">
<p>Join concatenates strings with separator between adjacent values.</p>
</div>
</div>

</div>
</div>

<div class="api-declaration-card api-extension-card">
<div class="api-declaration-header">
<p class="api-signature"><code>extend []T</code></p>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func All(fn func(T) bool) bool</code></p>
<div class="api-signature-description">
<p>Returns true only when every element matches. An empty slice returns true because there is no counterexample.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Any() bool</code></p>
<div class="api-signature-description">
<p>Any reports whether the slice contains at least one element.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Any(fn func(T) bool) bool</code></p>
<div class="api-signature-description">
<p>Any reports whether at least one element matches the predicate.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Append(values ...T) []T</code></p>
<div class="api-signature-description">
<p>Returns the slice with values appended at the end. Reassign the result because append may allocate a new backing array.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func DeleteBy(predicate func(T) bool) []T</code></p>
<div class="api-signature-description">
<p>Returns a new slice without values that match the predicate, preserving the order of the remaining values. Reassign the result to keep the deletion:</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Drop(n int) []T</code></p>
<div class="api-signature-description">
<p>Returns a copy of the elements after the first n. A non-positive n copies the whole slice; a value at least as large as the length gives an empty slice.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func DropWhile(predicate func(T) bool) []T</code></p>
<div class="api-signature-description">
<p>Returns a copy of the suffix after the longest matching prefix.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Each(fn func(T) error) error</code></p>
<div class="api-signature-description">
<p>Each calls the handler in slice order and stops at the first returned error.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Each(fn func(T))</code></p>
<div class="api-signature-description">
<p>Each visits every element in slice order.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Filter(fn func(T) bool) []T</code></p>
<div class="api-signature-description">
<p>Returns a new slice containing matching values in their original order. The source slice is unchanged.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Find(fn func(T) bool) (T, bool)</code></p>
<div class="api-signature-description">
<p>Returns the first matching value and true; if none matches, returns the element type's zero value and false.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func First() T</code></p>
<div class="api-signature-description">
<p>Returns the first element, or the zero value of the element type when the slice is empty. Use a length check when an empty slice must be distinguished from one whose first value is zero.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func FlatMap[R](fn func(T) []R) []R</code></p>
<div class="api-signature-description">
<p>FlatMap maps each element to a slice and concatenates the results in source order.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func GroupBy[K comparable](key func(T) K) [][]T</code></p>
<div class="api-signature-description">
<p>GroupBy starts a new group whenever the key changes and preserves source order within each group.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func IsEmpty() bool</code></p>
<div class="api-signature-description">
<p>Reports whether the slice has no elements.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Last() T</code></p>
<div class="api-signature-description">
<p>Returns the last element, or the zero value of the element type when the slice is empty.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Map[R](fn func(T) R) []R</code></p>
<div class="api-signature-description">
<p>Map transforms each element in source order into a new slice.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func NotEmpty() bool</code></p>
<div class="api-signature-description">
<p>Reports whether the slice contains at least one element; it is the inverse of IsEmpty().</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Partition(predicate func(T) bool) ([]T, []T)</code></p>
<div class="api-signature-description">
<p>Returns the matching elements and the non-matching elements, in that order.
Both results preserve source order and are new slices.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Pop() (T, []T, bool)</code></p>
<div class="api-signature-description">
<p>Removes and returns the last element, the shortened slice, and whether an element was present. Reassign the returned slice; the removed slot is cleared.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Prepend(values ...T) []T</code></p>
<div class="api-signature-description">
<p>Returns a new slice with values placed before the existing elements. Reassign the result to keep the new slice.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Reduce[A](initial A, fn func(A, T) A) A</code></p>
<div class="api-signature-description">
<p>Reduce combines elements from left to right, starting with initial.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Reverse()</code></p>
<div class="api-signature-description">
<p>Reverses the slice <strong>in place</strong>. It does not allocate or return a new slice.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Ordered](key func(T) K)</code></p>
<div class="api-signature-description">
<p>ReverseBy sorts the slice in descending order of each element's key.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Sample(n int = 1) []T</code></p>
<div class="api-signature-description">
<p>Returns up to n randomly selected elements without replacement, in random order. It returns a new slice and does not modify the source. When n exceeds the slice length, it returns every element; when n is non-positive or the source is empty, it returns an empty slice.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Scan[A](initial A, fn func(A, T) A) []A</code></p>
<div class="api-signature-description">
<p>Scan returns each cumulative result after combining the next element with the prior value.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Shuffle()</code></p>
<div class="api-signature-description">
<p>Shuffles the slice in place using Go's package-level pseudorandom generator.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Sort(less func(T, T) bool)</code></p>
<div class="api-signature-description">
<p>Sorts the slice <strong>in place</strong> using the supplied “comes before” comparison. Use this overload for custom types or sort orders.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Ordered](key func(T) K)</code></p>
<div class="api-signature-description">
<p>SortBy sorts the slice in ascending order of each element's key.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Take(n int) []T</code></p>
<div class="api-signature-description">
<p>Returns a copy of the first n elements. A non-positive n gives an empty slice; a value larger than the length gives a copy of the whole slice.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func TakeWhile(predicate func(T) bool) []T</code></p>
<div class="api-signature-description">
<p>Returns a copy of the longest prefix whose elements match the predicate.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Zip[U](other []U) []Pair[T, U]</code></p>
<div class="api-signature-description">
<p>Zip pairs elements by index and stops when either slice ends.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func ZipWith[U, R](other []U, fn func(T, U) R) []R</code></p>
<div class="api-signature-description">
<p>ZipWith combines elements by index and stops when either slice ends.</p>
</div>
</div>

</div>
</div>

<div class="api-declaration-card api-extension-card">
<div class="api-declaration-header">
<p class="api-signature"><code>extend []T where T cmp.Ordered</code></p>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Max() (T, bool)</code></p>
<div class="api-signature-description">
<p>Returns the largest element and true. For an empty slice, returns the zero value and false.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Min() (T, bool)</code></p>
<div class="api-signature-description">
<p>Returns the smallest element and true. For an empty slice, returns the zero value and false.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Sort()</code></p>
<div class="api-signature-description">
<p>Sorts the slice in ascending order <strong>in place</strong>.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func SortDesc()</code></p>
<div class="api-signature-description">
<p>Sorts the slice in descending order <strong>in place</strong>.</p>
</div>
</div>

</div>
</div>

<div class="api-declaration-card api-extension-card">
<div class="api-declaration-header">
<p class="api-signature"><code>extend []T where T comparable</code></p>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Contains(value T) bool</code></p>
<div class="api-signature-description">
<p>Returns true if an equal value appears in the slice.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Index(value T) int</code></p>
<div class="api-signature-description">
<p>Returns the index of the first equal value, or -1 if it is absent.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Unique() []T</code></p>
<div class="api-signature-description">
<p>Returns a new slice containing the first occurrence of each value, preserving their original order.</p>
</div>
</div>

</div>
</div>

<div class="api-declaration-card api-extension-card">
<div class="api-declaration-header">
<p class="api-signature"><code>extend bool</code></p>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func String() string</code></p>
<div class="api-signature-description">
<p>String formats the boolean as true or false.</p>
</div>
</div>

</div>
</div>

<div class="api-declaration-card api-extension-card">
<div class="api-declaration-header">
<p class="api-signature"><code>extend error</code></p>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func As[T any]() T</code></p>
<div class="api-signature-description">
<p>As searches the error chain for a value assignable to T, returning T's zero value when none is found.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Is(target error) bool</code></p>
<div class="api-signature-description">
<p>Reports whether the error chain contains target, using Go's errors.Is behavior.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Unwrap() error</code></p>
<div class="api-signature-description">
<p>Returns the error wrapped directly by this error, or nil when there is no direct wrapped error. Use Is to search an entire chain.</p>
</div>
</div>

</div>
</div>

<div class="api-declaration-card api-extension-card">
<div class="api-declaration-header">
<p class="api-signature"><code>extend float32, float64</code></p>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func String() string</code></p>
<div class="api-signature-description">
<p>String uses Go's shortest round-trippable base-10 float format.</p>
</div>
</div>

</div>
</div>

<div class="api-declaration-card api-extension-card">
<div class="api-declaration-header">
<p class="api-signature"><code>extend int, int16, int32, int64, int8, uint, uint16, uint32, uint64, uint8, uintptr</code></p>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func String() string</code></p>
<div class="api-signature-description">
<p>String formats the integer in base 10.</p>
</div>
</div>

</div>
</div>

<div class="api-declaration-card api-extension-card">
<div class="api-declaration-header">
<p class="api-signature"><code>extend io.Reader</code></p>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func ReadAll() ([]byte, error)</code></p>
<div class="api-signature-description">
<p>Reads an io.Reader completely and returns its bytes and any read error. It follows io.ReadAll behavior.</p>
</div>
</div>

</div>
</div>

<div class="api-declaration-card api-extension-card">
<div class="api-declaration-header">
<p class="api-signature"><code>extend io.Writer</code></p>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func WriteString(value string) (int, error)</code></p>
<div class="api-signature-description">
<p>WriteString writes value and returns the byte count and any write error.</p>
</div>
</div>

</div>
</div>

<div class="api-declaration-card api-extension-card">
<div class="api-declaration-header">
<p class="api-signature"><code>extend map[K]V</code></p>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Clone() map[K]V</code></p>
<div class="api-signature-description">
<p>Returns a new map with the same keys and values. It is a shallow copy: referenced values are not cloned.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Delete(key K) bool</code></p>
<div class="api-signature-description">
<p>Removes key from the map and reports whether it existed. It returns false
when the key was already absent.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Each(fn func(K, V) error) error</code></p>
<div class="api-signature-description">
<p>Each visits pairs in unspecified order and stops at the first callback error.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Each(fn func(K, V))</code></p>
<div class="api-signature-description">
<p>Each visits every map key/value pair in unspecified order.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Get(key K, fallback V) V</code></p>
<div class="api-signature-description">
<p>With one key argument, returns the value and whether the key exists, like Go's
two-result map lookup. With a fallback argument, returns the value or the
fallback when the key is absent.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Get(key K) (V, bool)</code></p>
<div class="api-signature-description">
<p>With one key argument, returns the value and whether the key exists, like Go's
two-result map lookup. With a fallback argument, returns the value or the
fallback when the key is absent.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Has(key K) bool</code></p>
<div class="api-signature-description">
<p>Reports whether the key exists, including when its associated value is the value type's zero value.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func IsEmpty() bool</code></p>
<div class="api-signature-description">
<p>Reports whether the map has no entries.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Keys() []K</code></p>
<div class="api-signature-description">
<p>Returns a slice containing the map's keys. Map iteration order is unspecified, so the returned key order is unspecified too.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func NotEmpty() bool</code></p>
<div class="api-signature-description">
<p>Reports whether the map contains at least one entry.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Values() []V</code></p>
<div class="api-signature-description">
<p>Returns a slice containing the map's values, in unspecified order.</p>
</div>
</div>

</div>
</div>

<div class="api-declaration-card api-extension-card">
<div class="api-declaration-header">
<p class="api-signature"><code>extend string</code></p>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Blank() bool</code></p>
<div class="api-signature-description">
<p>Blank reports whether the string is empty or consists only of whitespace.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func CompileRegex() (*regexp.Regexp, error)</code></p>
<div class="api-signature-description">
<p>Compiles the string as a regular expression and returns (*regexp.Regexp, error). Invalid patterns are reported through the error result.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Contains(substr string) bool</code></p>
<div class="api-signature-description">
<p>Reports whether substr occurs anywhere in the string.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func ContainsAny(characters string) bool</code></p>
<div class="api-signature-description">
<p>Report whether the string contains any rune from characters, or the exact
specified rune.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func ContainsFunc(predicate func(rune) bool) bool</code></p>
<div class="api-signature-description">
<p>Reports whether any rune satisfies the predicate.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func ContainsRune(character rune) bool</code></p>
<div class="api-signature-description">
<p>Report whether the string contains any rune from characters, or the exact
specified rune.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Count(substr string) int</code></p>
<div class="api-signature-description">
<p>Counts non-overlapping occurrences of substr. An empty substr has one match at each UTF-8 boundary.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Cut(separator string) (string, string, bool)</code></p>
<div class="api-signature-description">
<p>Split around the first or last separator. The boolean reports whether the
separator was found; if absent, the original string is returned as the first
result and the second result is empty.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func CutLast(separator string) (string, string, bool)</code></p>
<div class="api-signature-description">
<p>Split around the first or last separator. The boolean reports whether the
separator was found; if absent, the original string is returned as the first
result and the second result is empty.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func CutPrefix(prefix string) (string, bool)</code></p>
<div class="api-signature-description">
<p>Remove a matching prefix or suffix and report whether it matched.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func CutSuffix(suffix string) (string, bool)</code></p>
<div class="api-signature-description">
<p>Remove a matching prefix or suffix and report whether it matched.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Empty() bool</code></p>
<div class="api-signature-description">
<p>Reports whether the string has zero bytes. Whitespace is not considered empty.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func EqualFold(other string) bool</code></p>
<div class="api-signature-description">
<p>Reports whether two strings are equal under Unicode case folding.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Fields() []string</code></p>
<div class="api-signature-description">
<p>Splits on runs of Unicode whitespace and omits leading, trailing, and repeated whitespace.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func HasPrefix(prefix string) bool</code></p>
<div class="api-signature-description">
<p>Reports whether the string begins with prefix.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func HasSuffix(suffix string) bool</code></p>
<div class="api-signature-description">
<p>Reports whether the string ends with suffix.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Index(substr string) int</code></p>
<div class="api-signature-description">
<p>Returns the byte index of the first occurrence of substr, or -1 when absent.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func IndexAny(characters string) int</code></p>
<div class="api-signature-description">
<p>Find the first or last byte/rune or rune from a character set. The IndexFunc
and LastIndexFunc forms accept a func(rune) bool predicate. All index
methods return a byte offset or -1 when no match is found.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func IndexByte(character byte) int</code></p>
<div class="api-signature-description">
<p>Find the first or last byte/rune or rune from a character set. The IndexFunc
and LastIndexFunc forms accept a func(rune) bool predicate. All index
methods return a byte offset or -1 when no match is found.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func IndexFunc(predicate func(rune) bool) int</code></p>
<div class="api-signature-description">
<p>Find the first or last byte/rune or rune from a character set. The IndexFunc
and LastIndexFunc forms accept a func(rune) bool predicate. All index
methods return a byte offset or -1 when no match is found.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func IndexRune(character rune) int</code></p>
<div class="api-signature-description">
<p>Find the first or last byte/rune or rune from a character set. The IndexFunc
and LastIndexFunc forms accept a func(rune) bool predicate. All index
methods return a byte offset or -1 when no match is found.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func IsBlank() bool</code></p>
<div class="api-signature-description">
<p>Reports whether the string is empty or consists only of whitespace.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func LastIndex(substr string) int</code></p>
<div class="api-signature-description">
<p>Returns the byte index of the last occurrence of substr, or -1 when absent.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func LastIndexAny(characters string) int</code></p>
<div class="api-signature-description">
<p>Find the first or last byte/rune or rune from a character set. The IndexFunc
and LastIndexFunc forms accept a func(rune) bool predicate. All index
methods return a byte offset or -1 when no match is found.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func LastIndexByte(character byte) int</code></p>
<div class="api-signature-description">
<p>Find the first or last byte/rune or rune from a character set. The IndexFunc
and LastIndexFunc forms accept a func(rune) bool predicate. All index
methods return a byte offset or -1 when no match is found.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func LastIndexFunc(predicate func(rune) bool) int</code></p>
<div class="api-signature-description">
<p>LastIndexFunc returns the byte offset of the last rune matching predicate, or -1.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Lines() []string</code></p>
<div class="api-signature-description">
<p>Splits on line endings, treating \r\n, \r, and \n as separators. A trailing line ending produces a final empty element.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Map(mapping func(rune) rune) string</code></p>
<div class="api-signature-description">
<p>Returns a copy with each rune replaced by the mapping result. Return -1 from
the mapping to remove a rune.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Repeat(count int) string</code></p>
<div class="api-signature-description">
<p>Returns the string repeated count times. Its behavior, including invalid counts, follows Go's strings.Repeat.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Replace(old string, new string, n int) string</code></p>
<div class="api-signature-description">
<p>Returns a copy with up to n non-overlapping occurrences replaced. A negative n replaces every occurrence; zero makes no changes.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func ReplaceAll(old string, new string) string</code></p>
<div class="api-signature-description">
<p>Returns a copy with every non-overlapping occurrence of old replaced by new.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Reverse() string</code></p>
<div class="api-signature-description">
<p>Returns a new string with its Unicode code points in reverse order. It does not
modify the original string. Combining marks are reversed as separate code
points, so this is not grapheme-cluster reversal. Invalid UTF-8 bytes are
converted to the Unicode replacement rune during reversal.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Split(sep string) []string</code></p>
<div class="api-signature-description">
<p>Splits the string around each occurrence of sep. An empty separator splits between UTF-8 sequences.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func SplitAfter(separator string) []string</code></p>
<div class="api-signature-description">
<p>Split while retaining each separator at the end of the corresponding piece.
SplitAfterN also limits the number of returned pieces.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func SplitAfterN(separator string, count int) []string</code></p>
<div class="api-signature-description">
<p>Split while retaining each separator at the end of the corresponding piece.
SplitAfterN also limits the number of returned pieces.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func SplitN(separator string, count int) []string</code></p>
<div class="api-signature-description">
<p>Splits like Split, but limits the result to at most count elements, with
the final element containing any unsplit remainder.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func ToBool() (bool, error)</code></p>
<div class="api-signature-description">
<p>ToBool parses the string using strconv.ParseBool syntax.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func ToFloat32() (float32, error)</code></p>
<div class="api-signature-description">
<p>ToFloat32 parses the string as a 32-bit floating-point value.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func ToFloat64() (float64, error)</code></p>
<div class="api-signature-description">
<p>ToFloat64 parses the string as a 64-bit floating-point value.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func ToInt() (int, error)</code></p>
<div class="api-signature-description">
<p>ToInt parses the string as a decimal int and returns strconv errors.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func ToInt64() (int64, error)</code></p>
<div class="api-signature-description">
<p>ToInt64 parses the string as a base-10 signed 64-bit integer.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func ToLower() string</code></p>
<div class="api-signature-description">
<p>Returns the string converted to lowercase according to Go's Unicode-aware string functions.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func ToTitle() string</code></p>
<div class="api-signature-description">
<p>Converts each rune to title case using Go's Unicode-aware string operation.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func ToUint64() (uint64, error)</code></p>
<div class="api-signature-description">
<p>ToUint64 parses the string as a base-10 unsigned 64-bit integer.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func ToUpper() string</code></p>
<div class="api-signature-description">
<p>Returns the string converted to uppercase.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func ToValidUTF8(replacement string) string</code></p>
<div class="api-signature-description">
<p>Replaces each run of invalid UTF-8 bytes with replacement.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Trim(cutset string) string</code></p>
<div class="api-signature-description">
<p>Removes all leading and trailing Unicode code points contained in cutset.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func TrimFunc(predicate func(rune) bool) string</code></p>
<div class="api-signature-description">
<p>Trim runes from both ends, the left end, or the right end while the supplied
func(rune) bool predicate returns true.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func TrimLeft(cutset string) string</code></p>
<div class="api-signature-description">
<p>Removes leading code points from cutset, leaving the right side unchanged.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func TrimLeftFunc(predicate func(rune) bool) string</code></p>
<div class="api-signature-description">
<p>Trim runes from both ends, the left end, or the right end while the supplied
func(rune) bool predicate returns true.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func TrimPrefix(prefix string) string</code></p>
<div class="api-signature-description">
<p>Remove the given prefix or suffix once when it matches; otherwise return the
string unchanged.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func TrimRight(cutset string) string</code></p>
<div class="api-signature-description">
<p>Removes trailing code points from cutset, leaving the left side unchanged.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func TrimRightFunc(predicate func(rune) bool) string</code></p>
<div class="api-signature-description">
<p>Trim runes from both ends, the left end, or the right end while the supplied
func(rune) bool predicate returns true.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func TrimSpace() string</code></p>
<div class="api-signature-description">
<p>Removes leading and trailing whitespace.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func TrimSuffix(suffix string) string</code></p>
<div class="api-signature-description">
<p>Remove the given prefix or suffix once when it matches; otherwise return the
string unchanged.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Words() []string</code></p>
<div class="api-signature-description">
<p>Splits on Unicode whitespace, like Fields(). It is provided as a word-oriented name for the same operation.</p>
</div>
</div>

</div>
</div>

<!-- generated-library-api:end -->
## Further reading

- [Prelude specification](/reference/specifications/prelude)
- [Extension methods specification](/reference/specifications/std.extensions)
- [Regex extensions specification](/reference/specifications/std.extensions.regex)
