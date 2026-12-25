# `gpp/orm`

`gpp/orm` is a lightweight helper layer over Go's `database/sql`. A model is a class that extends `orm.Model`; annotations identify its table and persisted columns. The package uses GPP class and field metadata to generate straightforward CRUD operations while leaving the connection, transactions, and SQL driver in your hands.

## Why use it

Writing the same column lists, scan destinations, and insert argument lists for every model creates maintenance work. The ORM derives those details from the model declaration. It does not replace SQL with a new query language: you keep ordinary SQL where you need it, and can pass either `*sql.DB` or `*sql.Tx` to the same operations.

## Side by side: insert and load a model

The GPP version declares the mapping once on a class and uses ORM methods for insert and load. Select the Go tab to compare the equivalent manual SQL:

::: code-group

```gpp [GPP]
class Employee : orm.Model {
	ID int
	Name string
	Email string
	DisplayLabel string @{orm.Ignore}
}

employee := Employee(ID: 42, Name: "Ada", Email: "ada@example.com")
employee.Insert(db)
employee = Employee.Find(db, employee.ID)
```

```go [Go]
_, err := db.Exec(
	"INSERT INTO employee (name, email) VALUES ($1, $2)",
	employee.Name, employee.Email,
)
if err != nil { return err }

row := db.QueryRow("SELECT id, name, email FROM employee WHERE id = $1", id)
err = row.Scan(&employee.ID, &employee.Name, &employee.Email)
```

:::

Fields map to snake_case columns by default, and the class name supplies the
snake_case table name (`Employee` becomes `employee`). Use
`orm.Column("...")` or `orm.Table("...")` to override either name. Mark
fields that are not database columns with `orm.Ignore`. A persisted field
named `Id` or `ID` is the primary key by default. Use `orm.PK` for a differently
named key; an explicit marker takes precedence over the name convention.

Schema-qualified table names are supported in `orm.Table`, for example
`@{orm.Table("sales.employees")}`. A derived table name has no schema prefix.

For ORM model types, `Employee.Get` and `Employee.Select` generate the
`SELECT` from the model mapping. Their first argument is a SQL condition
fragment, such as `"id = $1"`, followed by its parameter values. `Find` looks
up a model by its inferred or explicitly marked primary key. `All`, `First`, and `Last` sort by the
primary key by default; `All` and `First` use ascending order, while `Last` uses
descending order. They accept an optional persisted field or column name to
sort by. `Find` requires a primary key; a custom sort field lets the other
three work without one. `Employee.Get` and `Employee.Select` take condition
fragments, not complete `SELECT` statements. For a complete query that should
populate ORM models, the package exposes `orm.Get[T]` and
`orm.Select[T]`. For scalar or ordinary struct results, use the separate
[`gpp/sql` package](/library/sql).

`Page` returns the first 50 rows in primary-key order. Pass the last row's
primary-key value on subsequent calls to continue paging. Paging is sequential
and requires a primary key.

Cursor paging avoids large `OFFSET` values, which can require the database to
compute and skip many rows. See PostgreSQL's [`LIMIT` and `OFFSET`
documentation](https://www.postgresql.org/docs/current/queries-limit.html).

The GPP calls omit the trailing `error` result. A database failure propagates through GPP's exception behavior; add a `try`/`catch` at a boundary when you need to recover or add context, and otherwise let it reach a higher-level handler.

## More examples

```gpp
func ActiveEmployees(db *sql.DB) []*Employee {
	return Employee.Select(db, "id > $1 ORDER BY name", 0)
}

func SaveEmployee(db *sql.DB, employee *Employee) {
	employee.Update(db)
}

func RemoveEmployee(db *sql.DB, employee *Employee) {
	employee.Destroy(db)
}
```

`Destroy` deletes one model by primary key and runs its delete hooks.
`Employee.Truncate(db)` removes every row from the model's table without
per-instance hooks. It uses `DELETE FROM` for database portability and does not
reset auto-increment sequences.

Models persist themselves with `employee.Insert(db)` and
`employee.Update(db)`.

These methods require an ORM model. For a plain struct, use `db.Exec` with
explicit SQL and values.

For ORM model types, the query condition is passed as a SQL fragment and
values remain parameterized. For multi-step changes, a transaction can be
used anywhere a database handle is accepted:

```go
func SaveChanges(db *sql.DB, employee *Employee, account *Account) {
	tx := db.Begin()
	defer tx.Rollback()
	employee.Update(tx)
	account.Update(tx)
	tx.Commit()
}
```

## Model lifecycle hooks

`orm.Model` provides protected hook methods for model-specific persistence
behavior. Override them in a model class; the ORM calls them automatically
through `Insert`, `Update`, and `Destroy`. Application code calls those
persistence methods rather than invoking hooks directly.

```gpp
class Todo : orm.Model {
    Title string

    func _validate(exec orm.SQLExecutor) error {
        validation := orm.ValidationError()
        if this.Title.IsBlank() {
            validation.Add("title", "is required")
        }
        if !validation.IsEmpty() {
            return validation
        }
        return nil
    }

    func _beforeCreate(exec orm.SQLExecutor) error {
        this.Title = this.Title.TrimSpace()
        return nil
    }
}
```

`_validate` runs before inserts and updates. `_beforeCreate` and `_afterCreate`
run before and after insertion; `_beforeUpdate` and `_afterUpdate` run around
updates; `_beforeDelete` and `_afterDelete` run around deletion. An error from a
hook stops the operation and is propagated to the caller.

`orm.ValidationError` carries a list of messages for each field in its
`Errors` map. Repeated calls to `Add(field, message)` append messages, so one
field can report more than one failure in a validation pass.

Hooks receive the active `SQLExecutor`, which can be either a database
connection or a transaction. A hook can use it for related writes on that same
connection or transaction.

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/orm`. This section lists exported declarations and their source signatures.

### Classes

#### `Model`


```gpp
class Model
```

**Methods**

- `func Destroy(exec SQLExecutor) error`
- `func Insert(exec SQLExecutor) error`
- `func Update(exec SQLExecutor) error`


**Static methods**

- `static func Model.Get(exec SQLExecutor, where string, args ...any) (*self, error)`
- `static func Model.Select(exec SQLExecutor, where string, args ...any) ([]*self, error)`
- `static func Model.All(exec SQLExecutor, sortBy string = "") ([]*self, error)`
- `static func Model.Page(exec SQLExecutor, limit int = 50, afterID any = nil) ([]*self, error)`
- `static func Model.Find(exec SQLExecutor, id any) (*self, error)`
- `static func Model.First(exec SQLExecutor, sortBy string = "") (*self, error)`
- `static func Model.Last(exec SQLExecutor, sortBy string = "") (*self, error)`
- `static func Model.Truncate(exec SQLExecutor) error`

Defined in [model.gpp:28](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/orm/model.gpp#L28).

#### `ValidationError`


```gpp
class ValidationError
```

**Fields**

| Name | Type | Description |
| --- | --- | --- |
| `Errors` | `map[string][]string` | Errors maps each invalid field name to its validation messages. |


**Methods**

- `func Add(field string, message string)`
- `func IsEmpty() bool`
- `func Error() string`

Defined in [model.gpp:8](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/orm/model.gpp#L8).

### Types

#### `SQLExecutor`


```gpp
type SQLExecutor interface {
	sql.Executor
}
```
Defined in [executor.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/orm/executor.gpp#L5).

### Functions

#### `AllModel`


```gpp
func AllModel[T any](exec SQLExecutor, sortBy string) ([]*T, error)
```
Defined in [sql.gpp:532](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/orm/sql.gpp#L532).

#### `FindModel`


```gpp
func FindModel[T any](exec SQLExecutor, id any) (*T, error)
```
Defined in [sql.gpp:486](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/orm/sql.gpp#L486).

#### `FirstModel`


```gpp
func FirstModel[T any](exec SQLExecutor, sortBy string) (*T, error)
```
Defined in [sql.gpp:588](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/orm/sql.gpp#L588).

#### `Get`


```gpp
func Get[T any](exec SQLExecutor, query string, args ...any) (*T, error)
```
Defined in [sql.gpp:304](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/orm/sql.gpp#L304).

#### `LastModel`


```gpp
func LastModel[T any](exec SQLExecutor, sortBy string) (*T, error)
```
Defined in [sql.gpp:592](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/orm/sql.gpp#L592).

#### `PageModel`


```gpp
func PageModel[T any](exec SQLExecutor, limit int, afterID any) ([]*T, error)
```
Defined in [sql.gpp:545](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/orm/sql.gpp#L545).

#### `Select`


```gpp
func Select[T any](exec SQLExecutor, query string, args ...any) ([]*T, error)
```
Defined in [sql.gpp:312](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/orm/sql.gpp#L312).

#### `TruncateModel`


```gpp
func TruncateModel[T any](exec SQLExecutor) error
```
Defined in [sql.gpp:596](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/orm/sql.gpp#L596).

### Annotations

#### `Column`


```gpp
annotation Column(name string) on field
```
Defined in [annotations.gpp:3](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/orm/annotations.gpp#L3).

#### `Ignore`


```gpp
annotation Ignore() on field
```
Defined in [annotations.gpp:3](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/orm/annotations.gpp#L3).

#### `PK`


```gpp
annotation PK() on field
```
Defined in [annotations.gpp:3](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/orm/annotations.gpp#L3).

#### `Table`


```gpp
annotation Table(name string) on class
```
Defined in [annotations.gpp:3](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/orm/annotations.gpp#L3).

<!-- generated-library-api:end -->
## Further reading

- [ORM specification](/reference/specifications/std.orm)
- [ORM feature guide](/guide/orm)
- [Runnable example](https://github.com/telgatech/gpp/blob/main/build/examples/orm.gpp)
