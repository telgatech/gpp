# `gpp/std`

`gpp/std` provides annotations shared by GPP packages.

## `Deprecated`

Use `std.Deprecated` to mark a declaration as deprecated in editor metadata:

```gpp
import std "gpp/std"

func OldAPI() @{std.Deprecated("Use NewAPI instead")} {
    // Compatibility implementation.
}
```

The annotation can be used on any declaration that supports annotations. The
language server marks deprecated symbols in completion, hover, and symbol
views. The compiler does not currently emit warnings for deprecated uses.

## `Hook`

Use `std.Hook` for a method that a framework dispatches as a lifecycle
callback, by reflection, or through an internal interface, instead of
application code calling it as part of the normal API:

```gpp
import std "gpp/std"

class Model {
    func _beforeSave() error @{std.Hook} {
        return nil
    }
}
```

The language server omits annotated methods from completion suggestions,
including inherited member suggestions. The leading underscore makes this hook
protected, so the declaring class and subclasses can override it while ordinary
callers cannot invoke it. `std.Hook` marks it for framework dispatch and hides
it from completions; it does not change access by itself. Annotations belong to
the declaration, so annotate an override as well when it should also be hidden
from completions.

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/std`. This section lists exported declarations and their source signatures.

### Annotations

#### `Deprecated`


```gpp
annotation Deprecated(message string)
```
Defined in [annotations.gpp:3](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/std/annotations.gpp#L3).

#### `Hook`

Hook marks a method intended for framework dispatch rather than direct use.
The leading underscore controls protected access; Hook hides it from completion lists.


```gpp
annotation Hook() on method
```
Defined in [annotations.gpp:5](https://github.com/telgatech/gpp/blob/main/compiler/stdlib/gpp/std/annotations.gpp#L5).

<!-- generated-library-api:end -->
