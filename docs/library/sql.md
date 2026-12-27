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

The API reference covers result scanning, field-name matching, and the
recommended type-argument overloads. For model mapping and CRUD helpers, see
the [ORM guide](/library/orm).

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/sql`. This section lists exported declarations and their source signatures.

### Types

<div class="api-declaration-card">
<div class="api-declaration-header">
<p class="api-signature"><code>type Executor interface</code></p>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Exec(query string, args ...any) (sql.Result, error)</code></p>
<div class="api-signature-description">
<p>Exec executes a statement that does not return rows.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Query(query string, args ...any) (*sql.Rows, error)</code></p>
<div class="api-signature-description">
<p>Query runs a query that returns rows.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func QueryRow(query string, args ...any) *sql.Row</code></p>
<div class="api-signature-description">
<p>QueryRow runs a query expected to return at most one row.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-struct-card">
<div class="api-declaration-header">
<p class="api-signature"><code>struct LoggedExecutor</code></p>
<div class="api-declaration-description">
<p>LoggedExecutor forwards database operations and logs SQL statements and bound arguments when Logger is set.</p>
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
<td><code>Executor</code></td>
<td><code>Executor</code></td>
<td></td>
</tr>
<tr>
<td><code>Logger</code></td>
<td><code>*log.Logger</code></td>
<td></td>
</tr>
</tbody>
</table>
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Exec(query string, args ...any) (sql.Result, error)</code></p>
<div class="api-signature-description">
<p>Exec logs and forwards a statement that does not return rows.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Query(query string, args ...any) (*sql.Rows, error)</code></p>
<div class="api-signature-description">
<p>Query logs and forwards a query that returns rows.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func QueryRow(query string, args ...any) *sql.Row</code></p>
<div class="api-signature-description">
<p>QueryRow logs and forwards a query expected to return at most one row.</p>
</div>
</div>
</div>
</div>

### Functions

<div class="api-signature-entry">
<p class="api-signature"><code>func Get[T any](executor Executor, query string, args ...any) (T, error)</code></p>
<div class="api-signature-description">
<p>Get runs a full SQL query and scans its first row into T through any SQL executor.
Struct columns match field names after case, underscore, and hyphen normalization;
extra columns are ignored, unmatched fields stay zero, and duplicate matches fail.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Select[T any](executor Executor, query string, args ...any) ([]T, error)</code></p>
<div class="api-signature-description">
<p>Select runs a full SQL query and scans its rows into []T through any SQL executor.
Struct columns match field names after case, underscore, and hyphen normalization;
extra columns are ignored, unmatched fields stay zero, and duplicate matches fail.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func WithLogger(executor Executor, logger *log.Logger) *LoggedExecutor</code></p>
<div class="api-signature-description">
<p>WithLogger wraps a database or transaction so gpp/sql operations log their SQL and bound arguments.</p>
</div>
</div>

### Extensions

<div class="api-declaration-card api-extension-card">
<div class="api-declaration-header">
<p class="api-signature"><code>extend *sql.DB, *sql.Tx</code></p>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Get(target any, query string, args ...any) error</code></p>
<div class="api-signature-description">
<p>Get decodes into a caller-provided destination. Prefer Get[T]; this overload is deprecated.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Get[T any](query string, args ...any) (T, error)</code></p>
<div class="api-signature-description">
<p>Get runs a full SQL query and scans its first row into T.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Select(target any, query string, args ...any) error</code></p>
<div class="api-signature-description">
<p>Select decodes into a caller-provided destination. Prefer Select[T]; this overload is deprecated.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Select[T any](query string, args ...any) ([]T, error)</code></p>
<div class="api-signature-description">
<p>Select runs a full SQL query and scans its rows into []T.</p>
</div>
</div>

</div>
</div>

<!-- generated-library-api:end -->
