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

<div class="api-signature-entry">
<p class="api-signature"><code>func DecodeGOB(data []byte, target any) error</code></p>
<div class="api-signature-description">
<p>DecodeGOB decodes data into the value pointed to by target and returns decoder errors.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func FromGOB[T any](data []byte) (T, error)</code></p>
<div class="api-signature-description">
<p>FromGOB decodes data into a value of type T and returns decoder errors.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func FromJSON[T any](data []byte) (T, error)</code></p>
<div class="api-signature-description">
<p>FromJSON decodes JSON data into a value of type T and returns unmarshal errors.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func FromYAML[T any](data []byte) (T, error)</code></p>
<div class="api-signature-description">
<p>FromYAML decodes YAML data into a value of type T and returns unmarshal errors.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func ToGOB(value any) ([]byte, error)</code></p>
<div class="api-signature-description">
<p>ToGOB encodes value into an in-memory GOB byte slice and returns encoder errors.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func ToJSON(value any) ([]byte, error)</code></p>
<div class="api-signature-description">
<p>ToJSON encodes value as JSON bytes and returns marshal errors.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func ToYAML(value any) ([]byte, error)</code></p>
<div class="api-signature-description">
<p>ToYAML encodes value as YAML bytes and returns marshal errors.</p>
</div>
</div>

### Annotations

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Ignore() on field</code></p>
<div class="api-signature-description">
<p>Ignore excludes a field from serialization.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Name(name string) on field</code></p>
<div class="api-signature-description">
<p>Name overrides the serialized key for a field.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation OmitEmpty() on field</code></p>
<div class="api-signature-description">
<p>OmitEmpty excludes a field when its value is empty.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Serializable() on class</code></p>
<div class="api-signature-description">
<p>Serializable generates JSON, YAML, and GOB instance encoders and typed class decoders.</p>
</div>
</div>

<!-- generated-library-api:end -->
## Further reading

- [Serialization specification](/reference/specifications/serialization)
- [GOB specification](/reference/specifications/serialization.gob)
