# `gpp/csv`

`gpp/csv` reads CSV records into GPP classes and anonymous structs. It wraps Go's `encoding/csv` reader with typed conversion and a streaming API, so rows can be processed as they arrive.

## Read rows as they arrive

`csv.Parse[T]` returns a parser for the row type `T`. By default, the first record is a header row. `Each` handles one decoded row at a time, keeping memory use constant for large files:

::: code-group

```go [GPP]
import (
    "os"
    csv "gpp/csv"
)

class Person {
    Name string
    Age int
}

func PrintPeople(file *os.File) {
    people := csv.Parse[Person](file)
    people.Each(person => println(person.Name, person.Age))
}
```

```go [Go]
reader := csv.NewReader(file)
header, err := reader.Read()
if err != nil { return err }
for {
    record, err := reader.Read()
    if err == io.EOF { break }
    if err != nil { return err }
    person, err := decodePerson(header, record)
    if err != nil { return err }
    fmt.Println(person.Name, person.Age)
}
```

:::

Header names match GPP field or constructor parameter names without regard to case, spaces, hyphens, and underscores. For example, `First Name`, `first_name`, and `first-name` all match `FirstName`. Extra columns with no matching field are ignored. Duplicate headers and invalid values return errors with row context.

## Use anonymous structs or collect rows

Anonymous structs work when their fields follow the CSV column order, or when headers name those fields:

```go
rows := csv.Parse[struct(name: string, age: int)](file)
rows.Each(row => println(row.name, row.age))
```

`All` reads the remaining rows into a slice when the input is small enough to keep in memory. `EachError` is like `Each`, but its handler can return an error to stop parsing early:

```go
import "fmt"

people := csv.Parse[Person](file)

people.EachError(person => {
    if person.Age < 0 { return fmt.Errorf("invalid age for %s", person.Name) }
    return nil
})
```

## Match custom headers

Use the `csv.Name` field annotation when a column name should differ from the GPP field name:

```go
class Account {
    ID string @{csv.Name("account_id")}
    Email string
}

accounts := csv.Parse[Account](file)
```

Class `init` constructors can also provide the row values. With headers enabled, constructor parameters are matched by name; without headers, values are passed in parameter order. When a class has a matching constructor, it is called for each row.

## Configure the reader

`Parse` accepts options corresponding to Go's CSV reader:

```go
rows := csv.Parse[Person](
    source: file,
    headers: true,
    delimiter: ';',
    comment: '#',
    trimLeadingSpace: true,
    lazyQuotes: false,
    fieldsPerRecord: 0,
)
```

`headers` defaults to `true`; set it to `false` to map by field or constructor parameter order. `delimiter` defaults to a comma. `comment` defaults to `0` (no comment rune), `trimLeadingSpace` and `lazyQuotes` default to `false`, and `fieldsPerRecord` defaults to `0`, which lets the reader determine the record width from its first row. These options follow Go's [`encoding/csv.Reader`](https://pkg.go.dev/encoding/csv#Reader) behavior.

Supported fields include strings, booleans, signed and unsigned integers, floating-point numbers, pointers to supported fields, and values that implement `encoding.TextUnmarshaler`. Empty input maps to an empty string for string fields, zero for other value fields, and `nil` for pointer fields.

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/csv`. This section lists exported declarations and their source signatures.

### Classes

#### `Parser`

Parser reads a CSV stream and converts its records into typed rows.


```gpp
class Parser
```

**Methods**

- `func init(reader *stdcsv.Reader, headers bool)`
- `func Each(handler func(T)) error` — Each decodes one row at a time and calls handler. It stops on the first
CSV, conversion, or constructor error, so memory use stays constant.
- `func EachError(handler func(T) error) error` — EachError streams rows to a handler that can stop parsing by returning an error.
- `func All() ([]T, error)` — All reads the remaining rows into memory. Use Each for large files.

Defined in [csv.gpp:25](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/csv/csv.gpp#L25).

### Functions

#### `Parse`

Parse creates a streaming CSV parser. By default, the first record contains
column headers and comma separates fields. Set headers to false to map fields
by their declaration or constructor parameter order.


```gpp
func Parse[T any](source io.Reader, headers bool = true, delimiter rune = ',', comment rune = 0, trimLeadingSpace bool = false, lazyQuotes bool = false, fieldsPerRecord int = 0) (*Parser[T], error)
```
Defined in [csv.gpp:107](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/csv/csv.gpp#L107).

### Annotations

#### `Name`


```gpp
annotation Name(name string) on field
```
Defined in [csv.gpp:13](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/csv/csv.gpp#L13).

<!-- generated-library-api:end -->
