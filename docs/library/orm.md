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

Model naming, primary-key defaults, query conditions, sorting, and cursor paging
are described beside the corresponding annotations and methods in the API
reference. For complete SQL queries, prefer `db.Get[T]` and `db.Select[T]` from
[`gpp/sql`](/library/sql) when columns match Go field names. The ORM package's
`Get[T]` and `Select[T]` apply `orm.Column` and `orm.Ignore` metadata while
scanning full SQL query results into models.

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

For multi-step changes, a transaction can be used anywhere a database handle
is accepted:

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

Override protected hook methods for model-specific persistence behavior. The
ORM calls them through `Insert`, `Update`, and `Destroy`.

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

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Model</code></p>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Destroy(exec SQLExecutor) error</code></p>
<div class="api-signature-description">
<p>Destroy deletes this model by primary key and runs its delete hooks.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Insert(exec SQLExecutor) error</code></p>
<div class="api-signature-description">
<p>Insert validates and creates this model, running its create hooks.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Update(exec SQLExecutor) error</code></p>
<div class="api-signature-description">
<p>Update validates and updates this model, running its update hooks.</p>
</div>
</div>
<p><strong>Static methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>static func Model.Get(exec SQLExecutor, where string, args ...any) (*self, error)</code></p>
<div class="api-signature-description">
<p>Get loads models matching a SQL condition fragment and its bound arguments.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>static func Model.Select(exec SQLExecutor, where string, args ...any) ([]*self, error)</code></p>
<div class="api-signature-description">
<p>Select loads all models matching a SQL condition fragment and its bound arguments.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>static func Model.All(exec SQLExecutor, sortBy string = "") ([]*self, error)</code></p>
<div class="api-signature-description">
<p>All loads every model, ordered by the primary key or the selected persisted field.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>static func Model.Page(exec SQLExecutor, limit int = 50, afterID any = nil) ([]*self, error)</code></p>
<div class="api-signature-description">
<p>Page loads up to limit models after the primary-key cursor. The default limit is 50.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>static func Model.Find(exec SQLExecutor, id any) (*self, error)</code></p>
<div class="api-signature-description">
<p>Find loads one model by primary key.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>static func Model.First(exec SQLExecutor, sortBy string = "") (*self, error)</code></p>
<div class="api-signature-description">
<p>First loads the first model in ascending primary-key order or the selected field order.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>static func Model.Last(exec SQLExecutor, sortBy string = "") (*self, error)</code></p>
<div class="api-signature-description">
<p>Last loads the last model in descending primary-key order or the selected field order.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>static func Model.Truncate(exec SQLExecutor) error</code></p>
<div class="api-signature-description">
<p>Truncate deletes every row from the model table without running per-instance hooks.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class ValidationError</code></p>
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
<td><code>Errors</code></td>
<td><code>map[string][]string</code></td>
<td>Errors maps each invalid field name to its validation messages.</td>
</tr>
</tbody>
</table>
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Add(field string, message string)</code></p>
<div class="api-signature-description">
<p>Add appends a validation message for field.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func IsEmpty() bool</code></p>
<div class="api-signature-description">
<p>IsEmpty reports whether any validation messages have been added.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Error() string</code></p>
<div class="api-signature-description">
<p>Error formats the field validation messages as an error string.</p>
</div>
</div>
</div>
</div>

### Types

<div class="api-signature-entry">
<p class="api-signature"><code>type SQLExecutor interface {<br>&nbsp;&nbsp;	sql.Executor<br>&nbsp;&nbsp;}</code></p>
</div>

### Functions

<div class="api-signature-entry">
<p class="api-signature"><code>func AllModel[T any](exec SQLExecutor, sortBy string) ([]*T, error)</code></p>
<div class="api-signature-description">
<p>AllModel loads every model in ascending primary-key order or selected field order.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func FindModel[T any](exec SQLExecutor, id any) (*T, error)</code></p>
<div class="api-signature-description">
<p>FindModel loads one model by its inferred or annotated primary key.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func FirstModel[T any](exec SQLExecutor, sortBy string) (*T, error)</code></p>
<div class="api-signature-description">
<p>FirstModel loads the first model in ascending primary-key order or selected field order.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Get[T any](exec SQLExecutor, query string, args ...any) (*T, error)</code></p>
<div class="api-signature-description">
<p>Get runs a full SQL query and scans its first row into an ORM model using the
model's orm.Column and orm.Ignore metadata. For ordinary typed SQL scanning,
use db.Get from gpp/sql.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func LastModel[T any](exec SQLExecutor, sortBy string) (*T, error)</code></p>
<div class="api-signature-description">
<p>LastModel loads the last model in descending primary-key order or selected field order.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func PageModel[T any](exec SQLExecutor, limit int, afterID any) ([]*T, error)</code></p>
<div class="api-signature-description">
<p>PageModel loads models after the primary-key cursor, ordered by primary key.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Select[T any](exec SQLExecutor, query string, args ...any) ([]*T, error)</code></p>
<div class="api-signature-description">
<p>Select runs a full SQL query and scans its rows into ORM models using the
model's orm.Column and orm.Ignore metadata. For ordinary typed SQL scanning,
use db.Select from gpp/sql.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func TruncateModel[T any](exec SQLExecutor) error</code></p>
<div class="api-signature-description">
<p>TruncateModel deletes every row from the model table without per-instance hooks.</p>
</div>
</div>

### Annotations

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Column(name string) on field</code></p>
<div class="api-signature-description">
<p>Column overrides a field's default snake_case column name.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Ignore() on field</code></p>
<div class="api-signature-description">
<p>Ignore excludes a field from persistence.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation PK() on field</code></p>
<div class="api-signature-description">
<p>PK marks a primary key. Fields named Id or ID are primary keys by default.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Table(name string) on class</code></p>
<div class="api-signature-description">
<p>Table overrides the model's default snake_case class name; schema-qualified names are allowed.</p>
</div>
</div>

<!-- generated-library-api:end -->
## Further reading

- [ORM specification](/reference/specifications/std.orm)
- [ORM feature guide](/guide/orm)
- [Runnable example](https://github.com/telgatech/gpp/blob/main/build/examples/orm.gpp)
