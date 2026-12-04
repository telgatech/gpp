# Scheduled jobs

related annotated jobs grouped on a `cron.Cron` instance, explicit startup, context-aware callbacks, and graceful shutdown.

Run it from the repository root:

```bash
gpp run examples/cron.gpp
```

## `cron.gpp`

```go
package main

import (
	"context"
	"fmt"
	cron "gpp/cron"
	"time"
)

// Package-level jobs use one shared scheduler controlled by cron.Start/Stop.
func RefreshSharedCache(ctx context.Context) error @{cron.Every(time.Second)} {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	fmt.Println("package job RefreshSharedCache: refreshing shared cache")
	return nil
}

// A cron.Cron subclass groups jobs on its own instance scheduler. Each
// Maintenance value gets independent state and must be started separately.
class Maintenance : cron.Cron {
	Runs int

	func Heartbeat(ctx context.Context) error @{cron.Every(time.Second)} {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		this.Runs++
		fmt.Println("Maintenance job Heartbeat: run", this.Runs)
		return nil
	}

	func Weekday(ctx context.Context) error @{cron.Cron("*/15 9-17 * * 1-5")} {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		fmt.Println("weekday maintenance")
		return nil
	}
}

func main() {
	// Starts package-level annotated functions, including imported packages.
	cron.Start()

	// Starts only this Maintenance instance's annotated methods.
	maintenance := Maintenance()
	maintenance.Start()
	time.Sleep(2200 * time.Millisecond)
	// Stop each scheduler independently during shutdown.
	cron.Stop()
	maintenance.Stop()
}
```
