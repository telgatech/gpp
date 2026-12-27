# `gpp/exp/workflow`

`gpp/exp/workflow` provides durable state machines on top of the experimental
work queue. `workflow.Message` extends `queue.Message` and implements workflow
execution on each queue attempt. The queue handles generic message execution
outcomes and does not inspect workflow state. It stores the current state and
fields in an append-only file and starts processing automatically.

## Define a state machine

Declare states and transitions as data. `_execute(state)` performs one state's
work and returns an event name; the transition table uses that event to select
the next state. This keeps branching rules outside the action code.

```gpp
import (
    "fmt"
    "time"
    queue "gpp/exp/queue"
    workflow "gpp/exp/workflow"
)

class GenerateReport : workflow.Message {
    ReportID string
    Recipient string

    func _states() []workflow.State {
        return workflow.State[
            (Name: "generate-report"),
            (Name: "notify"),
            (Name: "done", Terminal: true),
        ]
    }

    func _transitions() []workflow.Transition {
        return workflow.Transition[
            (From: "generate-report", On: "generated", To: "notify"),
            (From: "notify", On: "sent", To: "done"),
        ]
    }

    func _execute(state string) (string, error) {
        switch state {
        case "generate-report":
            fmt.Println("generated report", this.ReportID)
            return "generated", nil
        case "notify":
            fmt.Println("notified", this.Recipient, "about report", this.ReportID)
            return "sent", nil
        default:
            return "", fmt.Errorf("unknown state %q", state)
        }
    }
}

func main() {
    q := queue.New()
    q.Push(GenerateReport(ReportID: "weekly-summary", Recipient: "ada@example.com"))
    q.Drain(5 * time.Second)
}
```

The queue runs `generate-report`, checkpoints the new state, then runs
`notify`. When that step returns `sent`, the message reaches `done` and the
queue acknowledges it. The report ID, recipient, and current state are
serialized with the message, so unfinished work can resume after a restart.

## Branches and waits

State definitions, transitions, waits, and per-state retry overrides are
explained beside their declarations in the API reference. Use `PushID` to get
the ID required by `Signal`; the worker continues processing other messages
while a workflow waits.

Workflow state and event names, plus serialized fields, must remain compatible
while queued messages may still need to resume. Delivery is at least once, so
make external side effects safe to repeat. The queue is single-process; see the
[queue guide](./exp-queue) for retry, dead-letter, and shutdown behavior.

Run the [workflow example](https://github.com/telgatech/gpp/blob/main/build/examples/workflow.gpp)
with `seed` to see its sample orders. The [queue specification](/reference/specifications/std.exp.queue)
describes durable log recovery.

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/exp/workflow`. This section lists exported declarations and their source signatures.

### Classes

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Message : queue.Message</code></p>
<div class="api-declaration-description">
<p>Message adds durable state-machine execution to a serializable queue message.
Each successful transition is checkpointed before the next state runs; work
may execute again after a crash before a checkpoint is synced.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>CurrentState</code></td>
<td><code>string</code></td>
<td></td>
</tr>
</tbody>
</table>
</div>
</div>

### Types

<div class="api-declaration-card api-struct-card">
<div class="api-declaration-header">
<p class="api-signature"><code>struct State</code></p>
<div class="api-declaration-description">
<p>State declares one state in a state machine. The first state is the initial
state; terminal states acknowledge the message when their action succeeds.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>Name</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Terminal</code></td>
<td><code>bool</code></td>
<td></td>
</tr>
<tr>
<td><code>Retries</code></td>
<td><code>int</code></td>
<td></td>
</tr>
<tr>
<td><code>HasRetries</code></td>
<td><code>bool</code></td>
<td></td>
</tr>
</tbody>
</table>
</div>
</div>

<div class="api-declaration-card api-struct-card">
<div class="api-declaration-header">
<p class="api-signature"><code>struct Transition</code></p>
<div class="api-declaration-description">
<p>Transition routes a state and its completed event to another state. Each
From and On pair must be unique.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>From</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>On</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>To</code></td>
<td><code>string</code></td>
<td></td>
</tr>
</tbody>
</table>
</div>
</div>

<div class="api-declaration-card api-struct-card">
<div class="api-declaration-header">
<p class="api-signature"><code>struct Wait</code></p>
<div class="api-declaration-description">
<p>Wait pauses a state until its signal arrives or its positive timeout expires.
On timeout, TimeoutEvent is dispatched through the ordinary transition table.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Fields</strong></p>
<table tabindex="0">
<thead>
<tr>
<th>Name</th>
<th>Type</th>
<th>Description</th>
</tr>
</thead>
<tbody>
<tr>
<td><code>State</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Signal</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Timeout</code></td>
<td><code>time.Duration</code></td>
<td></td>
</tr>
<tr>
<td><code>TimeoutEvent</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>HasTimeout</code></td>
<td><code>bool</code></td>
<td></td>
</tr>
</tbody>
</table>
</div>
</div>

<!-- generated-library-api:end -->
