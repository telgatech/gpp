# `gpp/csv`

`gpp/csv` reads CSV records into GPP classes and anonymous structs. It wraps Go's
`encoding/csv` reader with typed conversion and streaming iteration.

## Read rows as they arrive

```go
class Person {
    Name string
    Age int
}

func PrintPeople(file *os.File) {
    people := csv.Parse[Person](file)
    people.Each(person => println(person.Name, person.Age))
}
```

`Each` processes one row at a time. Use `All` to collect rows or `EachError`
when the callback may stop parsing with an error. See the API reference for
conversion rules and reader options.

## Use custom row shapes

Anonymous structs work when their fields follow the CSV column order or when
headers name those fields:

```go
rows := csv.Parse[struct(name: string, age: int)](file)
rows.Each(row => println(row.name, row.age))
```

Use the `csv.Name` field annotation when a column name should differ from the
GPP field name:

```go
class Account {
    ID string @{csv.Name("account_id")}
    Email string
}

accounts := csv.Parse[Account](file)
```

Class constructors can also provide row values. `Parse` documents how it maps
headers, constructor parameters, and reader options.

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/csv`. This section lists exported declarations and their source signatures.

### Classes

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Parser</code></p>
<div class="api-declaration-description">
<p>Parser reads a CSV stream and converts its records into typed rows. It processes
rows as they arrive unless All is called to collect them.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func init(reader *stdcsv.Reader, headers bool)</code></p>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Each(handler func(T)) error</code></p>
<div class="api-signature-description">
<p>Each decodes one row at a time and calls handler. It stops on the first
CSV, conversion, or constructor error, so memory use stays constant.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func EachError(handler func(T) error) error</code></p>
<div class="api-signature-description">
<p>EachError streams rows to a handler that can stop parsing by returning an error.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func All() ([]T, error)</code></p>
<div class="api-signature-description">
<p>All reads the remaining rows into memory. Use Each for large files.</p>
</div>
</div>
</div>
</div>

### Functions

<div class="api-signature-entry">
<p class="api-signature"><code>func Parse[T any](<br>&nbsp;&nbsp;    source io.Reader, headers bool = true, delimiter rune = ',',<br>&nbsp;&nbsp;    comment rune = 0, trimLeadingSpace bool = false,<br>&nbsp;&nbsp;    lazyQuotes bool = false, fieldsPerRecord int = 0<br>&nbsp;&nbsp;) (*Parser[T], error)</code></p>
<div class="api-signature-description">
<p>Parse creates a CSV parser. Headers default to true and are matched to field
or constructor parameter names case-insensitively after spaces, hyphens, and
underscores are removed. Without headers, values map by declaration order.
Extra columns are ignored; duplicate headers and invalid values return errors
with row context. Supported fields include strings, booleans, numeric values,
pointers to supported fields, and encoding.TextUnmarshaler values. Options
follow encoding/csv.Reader: delimiter defaults to comma, comment to zero,
trimLeadingSpace and lazyQuotes to false, and fieldsPerRecord to zero.</p>
</div>
</div>

### Annotations

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Name(name string) on field</code></p>
<div class="api-signature-description">
<p>Name maps a CSV column to a field when its normalized name differs.</p>
</div>
</div>

<!-- generated-library-api:end -->
