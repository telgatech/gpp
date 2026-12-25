# `gpp/sql`

`gpp/sql` adds typed `Get[T]` and `Select[T]` methods to Go's `*sql.DB` and
`*sql.Tx`. It keeps full SQL queries while returning scalars, inline structs,
and structs with static GPP types.

For GPP model mapping and CRUD helpers, see the [ORM guide](/library/orm).

Import `gpp/sql` to enable its database extension methods:

```gpp
import (
    "database/sql"
    gppsql "gpp/sql"
    "log"
    "os"
)
```

Keep this as a named import: GPP uses the package import to resolve the
extension methods, so a blank import (`_`) does not make `db.Get[T]` available.

SQL logging is opt-in. Wrap a database or transaction with `WithLogger` and
use the returned value for operations you want logged:

```gpp
logger := log.New(os.Stdout, "", log.LstdFlags)
loggedDB := gppsql.WithLogger(db, logger)
count := gppsql.Get[int64](loggedDB, "SELECT COUNT(*) FROM employees")
```

The wrapper logs each SQL statement and its bound argument values before
execution. Calls made directly on the original `db` or `tx` are not logged, and
a nil logger produces no SQL log output.

Then describe each query result at the call site:

```gpp
count := db.Get[int64]("SELECT COUNT(*) FROM employees")

events := db.Select[struct(employee_id: int64, event: string)](
    "SELECT employee_id, event FROM employee_events WHERE employee_id = $1",
    employeeID,
)
```

`Get[T]` returns one value and `Select[T]` returns a slice. Use a pointer type
argument such as `db.Get[*User](...)` when you want pointer results.
`Select[T]` accepts one result type and returns `[]T`; tuple types such as
`[int64, string]` are not supported as row shapes. Use an anonymous struct
when a query selects multiple columns.

For struct results, SQL column labels match field names without regard
to case, underscores, or hyphens. For example, `created_at`, `CreatedAt`, and
`created-at` match `CreatedAt`. Extra columns are discarded, and unmatched
fields keep their zero values. Use explicit SQL aliases if labels are
ambiguous or multiple fields normalize to the same name. If two columns map to
the same field, the query returns an error.

The destination-based `Get` and `Select` overloads are deprecated. Use a type
argument to make a full-SQL result shape explicit.

The [typed SQL feature guide](/guide/sql) covers struct mapping and pointer
results. See the [SQL package specification](/reference/specifications/std.sql)
for the full API contract.

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/sql`. This section lists exported declarations and their source signatures.

### Types

#### `Executor`


```gpp
type Executor interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}
```
Defined in [sql.gpp:12](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L12).

#### `LoggedExecutor`

LoggedExecutor forwards database operations and logs SQL statements and bound arguments when Logger is set.


```gpp
type LoggedExecutor struct {
	Executor
	Logger *log.Logger
}
```

**Fields**

| Name | Type | Description |
| --- | --- | --- |
| `Executor` | `Executor` |  |
| `Logger` | `*log.Logger` |  |

Defined in [sql.gpp:19](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L19).

### Functions

#### `Get`

Get runs a typed query through any SQL executor, including a LoggedExecutor.


```gpp
func Get[T any](executor Executor, query string, args ...any) (T, error)
```
Defined in [sql.gpp:58](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L58).

#### `Select`

Select runs a typed query through any SQL executor, including a LoggedExecutor.


```gpp
func Select[T any](executor Executor, query string, args ...any) ([]T, error)
```
Defined in [sql.gpp:67](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L67).

#### `WithLogger`

WithLogger wraps a database or transaction so gpp/sql operations log their SQL statements.


```gpp
func WithLogger(executor Executor, logger *log.Logger) *LoggedExecutor
```
Defined in [sql.gpp:45](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L45).

### Extensions

#### `*sql.DB.Get[T any](query string, args ...any) (T, error)`


```gpp
extension func *sql.DB.Get[T any](query string, args ...any) (T, error)
```
Defined in [sql.gpp:303](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L303).

#### `*sql.DB.Get(target any, query string, args ...any) error`


```gpp
extension func *sql.DB.Get(target any, query string, args ...any) error
```
Defined in [sql.gpp:303](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L303).

#### `*sql.Tx.Get[T any](query string, args ...any) (T, error)`


```gpp
extension func *sql.Tx.Get[T any](query string, args ...any) (T, error)
```
Defined in [sql.gpp:303](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L303).

#### `*sql.Tx.Get(target any, query string, args ...any) error`


```gpp
extension func *sql.Tx.Get(target any, query string, args ...any) error
```
Defined in [sql.gpp:303](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L303).

#### `*sql.DB.Select[T any](query string, args ...any) ([]T, error)`


```gpp
extension func *sql.DB.Select[T any](query string, args ...any) ([]T, error)
```
Defined in [sql.gpp:303](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L303).

#### `*sql.DB.Select(target any, query string, args ...any) error`


```gpp
extension func *sql.DB.Select(target any, query string, args ...any) error
```
Defined in [sql.gpp:303](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L303).

#### `*sql.Tx.Select[T any](query string, args ...any) ([]T, error)`


```gpp
extension func *sql.Tx.Select[T any](query string, args ...any) ([]T, error)
```
Defined in [sql.gpp:303](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L303).

#### `*sql.Tx.Select(target any, query string, args ...any) error`


```gpp
extension func *sql.Tx.Select(target any, query string, args ...any) error
```
Defined in [sql.gpp:303](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L303).

### Methods on Go types

#### `func Exec(query string, args ...any) (sql.Result, error)`


```gpp
func Exec(query string, args ...any) (sql.Result, error)
```
Defined in [sql.gpp:13](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L13).

#### `func Query(query string, args ...any) (*sql.Rows, error)`


```gpp
func Query(query string, args ...any) (*sql.Rows, error)
```
Defined in [sql.gpp:14](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L14).

#### `func QueryRow(query string, args ...any) *sql.Row`


```gpp
func QueryRow(query string, args ...any) *sql.Row
```
Defined in [sql.gpp:15](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L15).

#### `func (*LoggedExecutor) Exec(query string, args ...any) (sql.Result, error)`


```gpp
func (*LoggedExecutor) Exec(query string, args ...any) (sql.Result, error)
```
Defined in [sql.gpp:30](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L30).

#### `func (*LoggedExecutor) Query(query string, args ...any) (*sql.Rows, error)`


```gpp
func (*LoggedExecutor) Query(query string, args ...any) (*sql.Rows, error)
```
Defined in [sql.gpp:35](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L35).

#### `func (*LoggedExecutor) QueryRow(query string, args ...any) *sql.Row`


```gpp
func (*LoggedExecutor) QueryRow(query string, args ...any) *sql.Row
```
Defined in [sql.gpp:40](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/sql/sql.gpp#L40).

<!-- generated-library-api:end -->
