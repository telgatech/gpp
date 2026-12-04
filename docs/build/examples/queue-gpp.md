# Durable work queue

durable messages with priorities and bounded draining; retries and dead-letter handling are checked in `tests/queue.gpp`.

Run it from the repository root:

```bash
gpp run examples/queue.gpp
```

## `queue.gpp`

```go
import (
	"fmt"
	queue "gpp/exp/queue"
	"time"
)

class EmailMessage : queue.Message {
	Recipient string
	Subject string

	func _execute() error {
		fmt.Println("sending", this.Subject, "to", this.Recipient)
		return nil
	}
}

class BuildReportMessage : queue.Message {
	Build string

	func _execute() error {
		fmt.Println("publishing build report", this.Build)
		return nil
	}
}

func main() {
	q := queue.New()
	q.Push(BuildReportMessage(Priority: 10, Build: "v2.4.0"))
	q.Push(EmailMessage(Priority: 1, Recipient: "dev@example.com", Subject: "Build complete"))
	q.Drain(30 * time.Second)
}
```
