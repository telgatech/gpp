---
description: Practical, runnable recipes for building real applications with GPP.
---

# Cookbook

Build common application features with GPP. Each recipe points to a complete
example you can run, plus the guide for the APIs and language features it uses.
Start with the application recipes, then explore focused language patterns.

## Build an app

### Start an HTTP app

Create a server with a landing page, routes, templates, and a configurable
listener. **Shows:** `http.Server`, route annotations, templates, lifecycle
hooks. **Try:** [HTTP example](/examples/http-gpp) · [HTTP guide](/guide/standard-library/http)

### Build a CRUD JSON API

Build a small todo service with browser pages and JSON endpoints backed by
SQLite. **Shows:** bound route parameters, SQL, ORM models, validation,
exceptions, OpenAPI. **Try:** [Todo app](/examples/todo-app-gpp) · [SQL](/features/sql) · [ORM](/features/orm)

### Add accounts to an app

Add signup, verification, sign-in, password recovery, sessions, and optional
two-factor authentication. **Experimental.** **Shows:** the Accounts mountable,
email notifications, server integration. **Try:** [Accounts example](/examples/accounts-gpp) · [Accounts guide](/guide/standard-library/exp-http)

### Add app settings to the account page

Extend Accounts with protected application routes that appear automatically on
the profile page. **Shows:** subclassing, `http.Auth`, `http.Title`, and
`http.Description`. **Try:** [Accounts example](/examples/accounts-gpp) · [Accounts guide](/guide/standard-library/exp-http#accounts)

### Add a Markdown blog

Mount a content directory as a blog with posts, archives, search, and a sitemap.
**Shows:** reusable HTTP mountables and template customization. **Try:** [Blog guide](/guide/standard-library/http#markdown-blog) · [Blog example source](https://github.com/telgatech/gpp/tree/main/examples/blog)

### Use Go and GPP together

Call Go functions from GPP, then import generated GPP packages into Go code.
**Shows:** gradual adoption and Go-compatible error handling. **Try:** [GPP calling Go](/examples/interop-go-from-gpp) · [Go importing GPP](/examples/interop-go-imports-gpp) · [Interop guide](/features/interop)

## Add background work

### Send email notifications

Override the `_notify` hook on an `Accounts` subclass to deliver, render,
enqueue, or handle notification messages with your application. See the
[Accounts guide](/guide/standard-library/exp-http) for the email, action, and data arguments passed to the hook.

### Process durable background jobs

Queue messages and let each message execute itself, with priorities, retries,
draining, and dead entries. **Experimental.** **Shows:** message classes and
the work queue. **Try:** [Queue example](/examples/queue-gpp) · [Queue guide](/guide/standard-library/exp-queue)

### Build a multi-step order workflow

Represent fulfillment as durable states and transitions that can resume after a
restart. **Shows:** state machines, enums, branching, and queue-backed
checkpoints. **Experimental.** **Try:** [Workflow example](/examples/workflow-gpp) · [Workflow guide](/guide/standard-library/exp-workflow)

### Run scheduled cleanup or reports

Schedule recurring work and shut it down gracefully with the application.
**Shows:** cron annotations, context-aware jobs, and class-based schedulers.
**Try:** [Cron example](/examples/cron-gpp) · [Cron guide](/guide/standard-library/cron)

### Cache expensive results

Keep typed values for a limited time and load them on a cache miss.
**Experimental.** **Shows:** generics, TTL, capacity bounds, and error propagation. **Try:**
[Cache example](/examples/cache-gpp) · [Cache guide](/guide/standard-library/exp-cache)

## Language patterns

### Model a domain with classes

Keep behavior with state, control construction, and reuse parent behavior.
**Shows:** `init`, `super`, inheritance, and `_afterInit`. **Try:**
[Classes example](/examples/classes-gpp) · [Classes guide](/features/classes)

### Represent a process with enums

Use named states and make switches cover every case. **Shows:** enum values,
conversion, and exhaustive switches. **Try:** [Enums example](/examples/enums-gpp) · [Enums guide](/features/enums)

### Transform collections

Build and process typed slices without hand-written index loops. **Shows:**
typed and nested slices, inherited class elements, lambdas, and operations such
as `Map`, `Filter`, `Sort`, and `Zip`. **Try:** [Slices example](/examples/slices-gpp) · [Language guide](/guide/language#typed-slices-and-arrays)

### Handle errors where you can recover

Let errors propagate through the success path, then handle them near the right
recovery decision. **Shows:** automatic error promotion, typed and multi-catch,
and `finally`. **Try:** [Exceptions example](/examples/exceptions-gpp) · [Exceptions guide](/features/exceptions)

### Provide fallbacks for failed operations

Supply defaults only when a call returns an error, including calls with multiple
results. **Shows:** lazy `??` and multi-result fallback. **Try:**
[Fallback example](/examples/multi-error-fallback-gpp) · [Fallback guide](/features/error-fallback)

### Work safely with optional data

Read nullable class values safely and initialize defaults only when needed.
**Shows:** `?.` and `||=`. **Try:** [Safe access example](/examples/safe-access-gpp) · [Operators example](/examples/operators-gpp) · [Safe access guide](/features/safe-access)

### Match text with regular expressions

Validate and extract structured text in a switch. **Shows:** compiled string
patterns, regex cases, and named captures through `match`. **Try:**
[Regex example](/examples/regexp-gpp) · [Regex guide](/features/regular-expressions)

### Write reusable generic code

Define containers and helpers that keep their types through calls. **Shows:**
generic classes, constraints, methods, and contextual lambda typing. **Try:**
[Generics example](/examples/generics-gpp) · [Generics guide](/features/classes#generics)

### Add metadata to models and routes

Describe types and handlers where they are declared, then use that metadata for
serialization and generated API documentation. **Shows:** annotations,
introspection, serialization, OpenAPI. **Try:** [Annotations example](/examples/annotations-gpp) · [Serialization example](/examples/serialization-gpp) · [API docs guide](/features/api-documentation)
