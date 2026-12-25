# `gpp/exp/cache`

`gpp/exp/cache` provides typed values with TTL expiration. `cache.Cache()` uses a
concurrency-safe in-process store with a 1 GiB payload budget; values are
encoded with GOB when written and decoded to the type requested by `Get[T]`.
The store evicts least-recently-used entries when it reaches its memory or
optional entry-count limit, and prunes expired entries automatically.

```gpp
import (
    "fmt"
    "time"
    "gpp/encoding"
    cache "gpp/exp/cache"
)

class Report @{encoding.Serializable} {
    Name string
    Total int
}

reports := cache.Cache()
report := reports.GetOrSet[*Report]("report:weekly", 5*time.Minute, func() (*Report, error) {
    fmt.Println("building report")
    return Report(Name: "weekly", Total: 42), nil
})
fmt.Println(report.Name, report.Total)

bounded := cache.Cache(maxMemory: 256*1024*1024, maxEntries: 10000)
```

`Get[T](key)` and `GetOrSet[T](key, ttl, load)` have Go signatures that return
`(value, error)`. In GPP, assigning either call to one value raises a non-nil
error as an exception; use `try`/`catch` to handle it locally, or assign both
results to handle the error explicitly. A missing or expired key returns
`cache.ErrNotFound`. `GetOrSet` calls `load` only when the key is missing, then
caches its successful result for the given TTL. Loader errors are not cached.
Concurrent misses may call the loader more than once.

`Set(key, value)` stores a value without expiration. `SetWithTTL(key, value,
ttl)` sets an expiration; zero means no expiration. `Delete(pattern)` removes
every key matching the regular expression, and `Clear()` removes every entry
from the store.

`cache.Cache()` defaults to a 1 GiB memory budget and no entry-count limit. Pass
`maxMemory` in bytes and/or `maxEntries` to set limits. The memory budget
counts key bytes plus encoded value bytes; it is a hard cap on retained cache
payload, excluding map/list bookkeeping and Go runtime allocation overhead. A
single entry larger than the budget returns `cache.ErrEntryTooLarge`. A zero
memory limit accepts no non-empty entry; a nonpositive entry limit disables
the count limit. When adding an entry would cross a limit, least-recently-used
entries are evicted first. Reads update recency.

Expired entries are pruned automatically at their nearest expiration and
before writes. `Get` also checks expiration. The in-process store is not
durable.

Values must be GOB-encodable. GPP classes that need generated serialization,
including classes with private fields, should use `@encoding.Serializable`.
External backends can implement `cache.Store` and be supplied to
`cache.Cache(store: backend)`. A store should be dedicated to this cache because
`Clear()` removes all of its entries; its `Delete` method receives a regular
expression pattern.

The package is experimental; its API may change.

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/exp/cache`. This section lists exported declarations and their source signatures.

### Classes

#### `Cache`

Cache provides typed GOB values over a byte-oriented Store.


```gpp
class Cache
```

**Methods**

- `func init(maxMemory int = 1073741824, maxEntries int = 0)`
- `func init(store Store) error`
- `func Set[T any](key string, value T) error`
- `func SetWithTTL[T any](key string, value T, ttl time.Duration) error`
- `func Get[T any](key string) (T, error)`
- `func GetOrSet[T any](key string, ttl time.Duration, load func() (T, error)) (T, error)`
- `func Delete(pattern string) error`
- `func Clear() error`

Defined in [cache.gpp:31](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/exp/cache/cache.gpp#L31).

#### `MemoryStore`

MemoryStore is a concurrency-safe, in-process byte store with bounded LRU eviction.


```gpp
class MemoryStore
```

**Methods**

- `func init(maxMemory int = 1073741824, maxEntries int = 0)`
- `func Get(key string) ([]byte, bool, error)`
- `func Set(key string, value []byte, ttl time.Duration) error`
- `func Delete(pattern string) error`
- `func Clear() error`

Defined in [cache.gpp:138](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/exp/cache/cache.gpp#L138).

### Types

#### `Store`

Store is the byte-oriented interface implemented by cache backends.
Delete removes every key matching a regular expression. A zero TTL means
no expiration; negative TTLs are invalid.


```gpp
type Store interface {
	Get(key string) ([]byte, bool, error)
	Set(key string, value []byte, ttl time.Duration) error
	Delete(pattern string) error
	Clear() error
}
```
Defined in [cache.gpp:24](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/exp/cache/cache.gpp#L24).

### Values

#### `DefaultMaxMemory`

DefaultMaxMemory is the default retained-payload budget for the in-process store.


```gpp
const DefaultMaxMemory int = 1073741824
```
Defined in [cache.gpp:19](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/exp/cache/cache.gpp#L19).

#### `ErrEntryTooLarge`


```gpp
var ErrEntryTooLarge = errors.New("cache: entry exceeds maxMemory")
```
Defined in [cache.gpp:16](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/exp/cache/cache.gpp#L16).

#### `ErrNotFound`

ErrNotFound is returned when a cache key is missing or expired.


```gpp
var ErrNotFound = errors.New("cache: key not found")
```
Defined in [cache.gpp:15](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/exp/cache/cache.gpp#L15).

### Methods on Go types

#### `func Clear() error`


```gpp
func Clear() error
```
Defined in [cache.gpp:28](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/exp/cache/cache.gpp#L28).

#### `func Delete(pattern string) error`


```gpp
func Delete(pattern string) error
```
Defined in [cache.gpp:27](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/exp/cache/cache.gpp#L27).

#### `func Get(key string) ([]byte, bool, error)`


```gpp
func Get(key string) ([]byte, bool, error)
```
Defined in [cache.gpp:25](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/exp/cache/cache.gpp#L25).

#### `func Set(key string, value []byte, ttl time.Duration) error`


```gpp
func Set(key string, value []byte, ttl time.Duration) error
```
Defined in [cache.gpp:26](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/exp/cache/cache.gpp#L26).

<!-- generated-library-api:end -->
