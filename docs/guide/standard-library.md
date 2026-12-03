# Standard library

GPP ships with a small set of packages that build on Go's runtime and ecosystem. The implicit prelude supplies common collection, string, map, error, and I/O helpers; explicit packages cover scheduled jobs, HTTP services, SQL persistence, encoding, templates, and tests.

> **Evolution notice:** These packages are still evolving rapidly. APIs, behavior, and examples may change as GPP develops, so expect updates and check the latest documentation before relying on them.

Each entry now has its own guide with an introduction, the problem it addresses, a Go comparison, and examples you can adapt. Start with the package that matches the work at hand:

| Entry | What it helps with |
| --- | --- |
| [Prelude](/guide/standard-library/prelude) | Everyday operations available without an import |
| [CSV](/guide/standard-library/csv) | Stream CSV records into typed classes and anonymous structs |
| [Containers](/guide/standard-library/containers) | Typed sets, stacks, queues, deques, lists, and priority queues |
| [Cron](/guide/standard-library/cron) | Schedule annotated functions with explicit startup and shutdown |
| [SQL](/guide/standard-library/sql) | Query `database/sql` into typed values, structs, and models |
| [ORM](/guide/standard-library/orm) | Map annotated GPP models onto `database/sql` |
| [Standard annotations](/guide/standard-library/std) | Share common annotations such as `Deprecated` across packages |
| [HTTP](/guide/standard-library/http) | Build servers, routes, and WebSocket handlers from classes and annotations |
| [Experimental packages](/guide/standard-library/exp) | Experimental HTTP client, mountable Accounts service, and durable work queue |
| [Encoding](/guide/standard-library/encoding/) | Encode and decode JSON, YAML, and GOB |
| [Templates](/guide/standard-library/templates) | Render typed GPP templates and HTTP pages |
| [Testing](/guide/standard-library/testing) | Organize tests as suites, methods, and annotations |

These packages are conveniences around familiar Go capabilities. They are designed to work alongside the standard library and existing Go packages, not to hide them.
