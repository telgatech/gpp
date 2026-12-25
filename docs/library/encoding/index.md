# `gpp/encoding`

`gpp/encoding` provides generic helpers for JSON, YAML, and GOB, including for anonymous structs and other values without a named class. A class marked `encoding.Serializable` also gets instance encoders such as `user.ToJSON()` and typed class decoders such as `User.FromJSON(data)`.

## Why one package?

Applications commonly exchange JSON and YAML with people and services, and may use GOB for compact Go-to-Go communication. A consistent generic API avoids repeating encoder setup while leaving the format choice explicit at each call site.

## Side by side: serialize a value

The `Serializable` annotation generates an instance encoder and a typed class decoder. Unhandled errors propagate automatically, so the successful path stays compact. Select the Go tab to compare with the standard library:

::: code-group

```go [GPP]
class User @{encoding.Serializable} {
	ID int `json:"id"`
	Name string `json:"name"`
}

func RoundTrip(user User) User {
	data := user.ToJSON()
	return User.FromJSON(data)
}
```

```go [Go]
data, err := json.Marshal(user)
if err != nil { return err }
var decoded User
if err := json.Unmarshal(data, &decoded); err != nil { return err }
```

:::

Choose a format based on the boundary: JSON for broad interoperability, YAML for human-edited configuration, and GOB for Go-oriented binary exchange. Each format has a separate guide: [JSON](/library/encoding/json), [YAML](/library/encoding/yaml), and [GOB](/library/encoding/gob).

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/encoding`. This section lists exported declarations and their source signatures.

### Functions

#### `DecodeGOB`


```gpp
func DecodeGOB(data []byte, target any) error
```
Defined in [gob.gpp:17](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/encoding/gob.gpp#L17).

#### `FromGOB`


```gpp
func FromGOB[T any](data []byte) (T, error)
```
Defined in [gob.gpp:21](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/encoding/gob.gpp#L21).

#### `FromJSON`


```gpp
func FromJSON[T any](data []byte) (T, error)
```
Defined in [json.gpp:9](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/encoding/json.gpp#L9).

#### `FromYAML`


```gpp
func FromYAML[T any](data []byte) (T, error)
```
Defined in [yaml.gpp:9](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/encoding/yaml.gpp#L9).

#### `ToGOB`


```gpp
func ToGOB(value any) ([]byte, error)
```
Defined in [gob.gpp:8](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/encoding/gob.gpp#L8).

#### `ToJSON`


```gpp
func ToJSON(value any) ([]byte, error)
```
Defined in [json.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/encoding/json.gpp#L5).

#### `ToYAML`


```gpp
func ToYAML(value any) ([]byte, error)
```
Defined in [yaml.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/encoding/yaml.gpp#L5).

### Annotations

#### `Ignore`


```gpp
annotation Ignore() on field
```
Defined in [annotations.gpp:3](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/encoding/annotations.gpp#L3).

#### `Name`


```gpp
annotation Name(name string) on field
```
Defined in [annotations.gpp:3](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/encoding/annotations.gpp#L3).

#### `OmitEmpty`


```gpp
annotation OmitEmpty() on field
```
Defined in [annotations.gpp:3](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/encoding/annotations.gpp#L3).

#### `Serializable`


```gpp
annotation Serializable() on class
```
Defined in [annotations.gpp:3](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/encoding/annotations.gpp#L3).

<!-- generated-library-api:end -->
## Further reading

- [Serialization specification](/reference/specifications/serialization)
- [GOB specification](/reference/specifications/serialization.gob)
