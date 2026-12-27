# `gpp/cron`

`gpp/cron` schedules top-level functions or methods annotated with `Cron` or
`Every`. Top-level jobs use the package scheduler. For related jobs that share
dependencies and state, derive a class from `cron.Cron`; each instance owns an
independent scheduler and binds its annotated methods to that instance.

## Why use it

Go already provides timers and tickers, and external cron packages provide
calendar expressions. The application still has to keep the callback registry,
start the scheduler, handle cancellation, and decide what happens when a job
fails or runs long. `gpp/cron` puts the schedule beside the function and defines
those runtime behaviors while keeping startup under your control.

## Side by side: schedule a recurring job

With ordinary Go, an interval loop is usually started manually and must handle
its own cancellation and errors:

::: code-group
```go [Go]
import (
	"context"
	"log"
	"time"
)

func Refresh(ctx context.Context) error {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := refreshCache(ctx); err != nil {
				log.Printf("refresh failed: %v", err)
			}
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go Refresh(ctx)
	serveRequests()
}
```

```go [GPP]
import (
	cron "gpp/cron"
)

func Refresh(ctx context.Context) error @{cron.Every(5 * time.Minute)} {
	return refreshCache(ctx)
}

func main() {
	cron.Start()
	serveRequests()
}
```
:::

## Calendar schedules

Use a five-field expression for calendar schedules:

```go
import (
	"context"
	cron "gpp/cron"
)

func PruneExpired(ctx context.Context) error @{cron.Cron("0 2 * * *")} {
	return deleteExpiredRecords(ctx)
}

func SendWeeklyDigest(ctx context.Context) error @{cron.Cron("30 8 * * 1")} {
	return sendDigest(ctx)
}
```

For interval schedules, use `cron.Every` with a Go `time.Duration`. This keeps
the interval typed and avoids encoding it in a string:

```go
import (
	"context"
	"time"
	cron "gpp/cron"
)

func RefreshIndex(ctx context.Context) error @{cron.Every(45 * time.Second)} {
	return rebuildSearchIndex(ctx)
}
```

## Group jobs on a class

Derive a class from `cron.Cron` when its scheduled jobs share services or state.
`Start` walks the instance's runtime method metadata, finds `Cron` and `Every`
annotations, and binds their generated typed invokers to that instance. Each
scheduler keeps its own job registrations:

```gpp
import (
    "context"
    "fmt"
    "time"
    cron "gpp/cron"
)

class Maintenance : cron.Cron {
    Runs int

    func Heartbeat(ctx context.Context) error @{cron.Every(time.Second)} {
        this.Runs++
        fmt.Println("scheduled run", this.Runs)
        return nil
    }

    func Weekday(ctx context.Context) error @{cron.Cron("*/15 9-17 * * 1-5")} {
        fmt.Println("weekday maintenance")
        return nil
    }
}

maintenance := Maintenance()
maintenance.Start()
// during shutdown:
maintenance.Stop()
```

Use the package-level scheduler for top-level functions and derive from
`cron.Cron` when jobs need instance state. The API reference documents handler
requirements and instance lifecycle behavior.

## Start and stop the scheduler

Call `Start` after configuration and dependencies are ready. Its validation
and error behavior are documented in the API reference:

```gpp
func main() {
    try {
        cron.Start()
        app := App()
        app.Listen()
    } catch err {
        if errors.Is(err, cron.ErrInvalidSchedule) {
            fmt.Println("cron configuration is invalid")
        } else {
            fmt.Println("application:", err)
        }
    }
}
```

Use the job context to make shutdown responsive:

```go
import (
	"context"
	"time"
	cron "gpp/cron"
)

func main() {
	cron.Start()
	app := App()
	app.Listen()
	cron.Stop()
}
```

## Planned: add and remove jobs at runtime

Annotations are a good fit for schedules fixed in source. A future dynamic API
will also let code add a lambda that captures application services, then
remove that registration by its handle:

```go
job := cron.Add("0 2 * * *", func(ctx context.Context) error {
	return cleanupExpiredSessions(ctx)
})

cron.Remove(job)
```

`Add` is planned to accept five-field cron expressions and `@every` durations.
Jobs added before `Start` will start with the scheduler; jobs added after
`Start` will begin scheduling immediately. `Remove` will stop future runs and
cancel an in-progress run's context, then return without waiting for the handler
to exit. Unhandled trailing errors from `Add` and `Remove` become exceptions in
GPP. `Stop()` uses a background context; use `StopWithContext(ctx)` when
shutdown needs a deadline.

::: warning Dynamic job registration is planned

The package supports annotated top-level functions, annotated methods on
`cron.Cron` subclasses, and package or instance `Start`/`Stop` lifecycles.
`cron.Add` and `cron.Remove` are specified but are not implemented yet.

:::

## Specification

- [Cron standard-library specification](/reference/specifications/std.cron)

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/cron`. This section lists exported declarations and their source signatures.

### Classes

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Cron</code></p>
<div class="api-declaration-description">
<p>Cron owns an independent scheduler for one application or related group of
annotated methods. Start discovers this instance's Cron and Every methods.
Each job runs independently per process and never overlaps itself.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Start() error</code></p>
<div class="api-signature-description">
<p>Start discovers this instance's annotated methods and starts its jobs.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Stop() error</code></p>
<div class="api-signature-description">
<p>Stop cancels this scheduler's jobs and waits using a background context.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func StopWithContext(ctx context.Context) error</code></p>
<div class="api-signature-description">
<p>StopWithContext cancels this scheduler's jobs and waits up to ctx's deadline.</p>
</div>
</div>
</div>
</div>

### Types

<div class="api-signature-entry">
<p class="api-signature"><code>type JobFunc func(context.Context) error</code></p>
</div>

### Functions

<div class="api-signature-entry">
<p class="api-signature"><code>func Start() error</code></p>
<div class="api-signature-description">
<p>Start validates all registered schedules and handler signatures before starting
jobs in the background. It returns immediately; invalid schedules wrap
ErrInvalidSchedule. A job never overlaps itself, missed overlapping runs are
skipped, returned errors and panics are logged, and jobs are not retried.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func Stop() error</code></p>
<div class="api-signature-description">
<p>Stop cancels scheduled work and waits for running jobs to return or ctx to
expire. A later Start call may start the registered jobs again.
Stop cancels scheduled jobs and waits using a background context.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>func StopWithContext(ctx context.Context) error</code></p>
<div class="api-signature-description">
<p>StopWithContext cancels scheduled work and waits until jobs return or ctx expires.</p>
</div>
</div>

### Annotations

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Cron(expression string) on function, method</code></p>
<div class="api-signature-description">
<p>Cron schedules a non-generic func(context.Context) error handler with a
five-field minute, hour, day, month, weekday expression. Schedules use local
time; missed runs are skipped rather than replayed.</p>
</div>
</div>

<div class="api-signature-entry">
<p class="api-signature"><code>annotation Every(interval time.Duration) on function, method</code></p>
<div class="api-signature-description">
<p>Every schedules a non-generic func(context.Context) error handler at a typed
time.Duration interval.</p>
</div>
</div>

### Values

<div class="api-signature-entry">
<p class="api-signature"><code>var ErrInvalidSchedule = errors.New("invalid cron schedule")</code></p>
</div>

<!-- generated-library-api:end -->
