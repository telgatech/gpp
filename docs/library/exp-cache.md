# `gpp/exp/cache`

`gpp/exp/cache` provides typed GOB caching with TTL expiration. The default
backend is an in-process `MemoryStore`; implement `Store` to supply another
backend. The package is experimental and its API may change.

## Cache a typed value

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

## Handle a cache miss

`Get[T]` returns `cache.ErrNotFound` for a missing or expired key. Capture both
return values when the caller needs to choose a fallback:

```gpp
import "errors"

func loadReport(reports *cache.Cache) (*Report, error) {
    report, err := reports.Get[*Report]("report:weekly")
    if errors.Is(err, cache.ErrNotFound) {
        return Report(Name: "weekly", Total: 42), nil
    }
    return report, err
}
```

Import Go's `errors` package for `errors.Is`. Method error behavior, TTL rules,
eviction, and backend requirements are documented with the API below.

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/exp/cache`. This section lists exported declarations and their source signatures.

### Classes

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Cache</code></p>
<div class="api-declaration-description">
<p>Cache provides typed GOB values over a byte-oriented Store. Values must be GOB-encodable;
GPP classes with private fields should use encoding.Serializable.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func init(maxMemory int = 1073741824, maxEntries int = 0)</code></p>
<div class="api-signature-description">
<p>init creates a MemoryStore with the given byte budget and optional entry-count limit.
The budget includes key bytes and encoded values; nonpositive maxEntries disables the count limit.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func init(store Store) error</code></p>
<div class="api-signature-description">
<p>init uses a dedicated Store backend. Clear removes every entry from that store.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Set[T any](key string, value T) error</code></p>
<div class="api-signature-description">
<p>Set GOB-encodes value and stores it without expiration.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func SetWithTTL[T any](key string, value T, ttl time.Duration) error</code></p>
<div class="api-signature-description">
<p>SetWithTTL GOB-encodes value and stores it until ttl expires. Zero ttl means no expiration; negative ttl is invalid.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Get[T any](key string) (T, error)</code></p>
<div class="api-signature-description">
<p>Get decodes a key's GOB value as T. Missing and expired keys return ErrNotFound.
In GPP, handle the error with try/catch or capture both return values.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func GetOrSet[T any](key string, ttl time.Duration, load func() (T, error)) (T, error)</code></p>
<div class="api-signature-description">
<p>GetOrSet loads and caches a value only when key is missing or expired. Loader errors are not cached;
concurrent misses may call load more than once. In GPP, handle errors with try/catch or capture both results.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Delete(pattern string) error</code></p>
<div class="api-signature-description">
<p>Delete removes every key matching a regular expression pattern.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Clear() error</code></p>
<div class="api-signature-description">
<p>Clear removes every entry from this cache's Store. Use a dedicated Store backend.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class MemoryStore</code></p>
<div class="api-declaration-description">
<p>MemoryStore is a concurrency-safe, in-process byte store with TTL pruning and least-recently-used eviction.
It defaults to a 1 GiB byte budget and no entry-count limit.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func init(maxMemory int = 1073741824, maxEntries int = 0)</code></p>
<div class="api-signature-description">
<p>init sets the byte budget and optional entry limit. Nonpositive maxEntries disables the count limit.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Get(key string) ([]byte, bool, error)</code></p>
<div class="api-signature-description">
<p>Get returns a copy of a live value and updates its LRU recency. Missing or expired keys return found=false.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Set(key string, value []byte, ttl time.Duration) error</code></p>
<div class="api-signature-description">
<p>Set copies value, applies ttl, and evicts least-recently-used entries to stay within the configured limits.
Reads update recency. Oversized entries return ErrEntryTooLarge; negative TTLs are invalid.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Delete(pattern string) error</code></p>
<div class="api-signature-description">
<p>Delete removes every key matching a regular expression pattern.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Clear() error</code></p>
<div class="api-signature-description">
<p>Clear removes every entry and stops expiration pruning.</p>
</div>
</div>
</div>
</div>

### Types

<div class="api-declaration-card">
<div class="api-declaration-header">
<p class="api-signature"><code>type Store interface</code></p>
<div class="api-declaration-description">
<p>Store is the byte-oriented interface implemented by cache backends.
Delete removes every key matching a regular expression. A zero TTL means
no expiration; negative TTLs are invalid.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Clear() error</code></p>
<div class="api-signature-description">
<p>Clear removes every entry from the store.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Delete(pattern string) error</code></p>
<div class="api-signature-description">
<p>Delete removes all keys matching the regular expression pattern.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Get(key string) ([]byte, bool, error)</code></p>
<div class="api-signature-description">
<p>Get returns the bytes stored for key and whether the key exists.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Set(key string, value []byte, ttl time.Duration) error</code></p>
<div class="api-signature-description">
<p>Set stores value until ttl expires; zero ttl means no expiration.</p>
</div>
</div>
</div>
</div>

### Values

<div class="api-signature-entry">
<p class="api-signature"><code>const DefaultMaxMemory int = 1073741824</code></p>
<div class="api-signature-description">
<p>DefaultMaxMemory is the default retained-payload budget for the in-process store.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>var ErrEntryTooLarge = errors.New("cache: entry exceeds maxMemory")</code></p>
<div class="api-signature-description">
<p>ErrEntryTooLarge is returned when one key and encoded value exceed the store's memory budget.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>var ErrNotFound = errors.New("cache: key not found")</code></p>
<div class="api-signature-description">
<p>ErrNotFound is returned when a cache key is missing or expired.</p>
</div>
</div>

<!-- generated-library-api:end -->
