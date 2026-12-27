# `gpp/exp/queue`

`gpp/exp/queue` is an experimental, single-process work queue with local disk
durability. It stores messages in `./app.queue` by default and executes them in
the background. A message is a serializable subclass of `queue.Message` with
an `_execute() error` hook:

```gpp
import (
    "fmt"
    "time"
    queue "gpp/exp/queue"
)

class EmailMessage : queue.Message {
    Recipient string
    Subject string

    func _execute() error {
        fmt.Println("sending", this.Subject, "to", this.Recipient)
        return nil
    }
}

q := queue.New()
q.Push(EmailMessage(Priority: 1, Recipient: "dev@example.com", Subject: "Build complete"))
q.Drain(30 * time.Second)
```

The API reference documents execution controls, retry and dead-letter handling,
shutdown behavior, and durability guarantees. See the [workflow guide](./exp-workflow)
for checkpointed state machines and the [queue specification](/reference/specifications/std.exp.queue)
for the log format and recovery contract.

<!-- generated-library-api:start -->

## API reference

Generated from the bundled source for `gpp/exp/queue`. This section lists exported declarations and their source signatures.

### Classes

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class DeadLetter</code></p>
<div class="api-declaration-description">
<p>DeadLetter describes a message whose execution exhausted its retry attempts.</p>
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
<td><code>ID</code></td>
<td><code>uint64</code></td>
<td></td>
</tr>
<tr>
<td><code>Priority</code></td>
<td><code>int</code></td>
<td></td>
</tr>
<tr>
<td><code>Retries</code></td>
<td><code>int</code></td>
<td></td>
</tr>
<tr>
<td><code>LastError</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>Message</code></td>
<td><code>GppMessage</code></td>
<td></td>
</tr>
</tbody>
</table>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Execution</code></p>
<div class="api-declaration-description">
<p>Execution carries scheduling requests for the current message attempt.
Message subclasses can request continuation, waiting, or a retry override.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Signal() string</code></p>
<div class="api-signature-description">
<p>Signal returns the event that resumed this message, or an empty string for an ordinary attempt.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Continue()</code></p>
<div class="api-signature-description">
<p>Continue checkpoints the updated message and schedules another execution attempt.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func WaitFor(signal string, timeout time.Duration, timeoutEvent string)</code></p>
<div class="api-signature-description">
<p>WaitFor pauses this message until signal arrives or timeout elapses and emits timeoutEvent.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func RetryLimit(retries int)</code></p>
<div class="api-signature-description">
<p>RetryLimit overrides the queue retry limit for this message execution.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Outcome() ExecutionOutcome</code></p>
<div class="api-signature-description">
<p>Outcome returns the scheduling requests made during this execution.</p>
</div>
</div>
<p><strong>Static methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>static func Execution.Create(signal string) *Execution</code></p>
<div class="api-signature-description">
<p>Create initializes execution controls for a message attempt and its wake signal.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Message</code></p>
<div class="api-declaration-description">
<p>Message is the serializable base class for durable queue messages. Concrete
subclasses provide the protected _execute hook and serialization for their own fields.</p>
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
<td><code>Priority</code></td>
<td><code>int</code></td>
<td></td>
</tr>
</tbody>
</table>
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func ExecutionContext() *Execution</code></p>
<div class="api-signature-description">
<p>ExecutionContext is available while _execute is running. Specialized
message types can use it to request continuation, waiting, or retries.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func QueuePriority() int</code></p>
<div class="api-signature-description">
<p>QueuePriority returns the message priority; larger values run first.</p>
</div>
</div>
</div>
</div>

<div class="api-declaration-card api-class-card">
<div class="api-declaration-header">
<p class="api-signature"><code>class Queue</code></p>
<div class="api-declaration-description">
<p>Queue stores GPP messages in a local append-only GOB log and executes them in
the background. Delivery is at least once; use one open queue instance per file
in one process, and make message effects safe to repeat after a crash.</p>
</div>
</div>
<div class="api-declaration-members">
<p><strong>Methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>func Push(message GppMessage) error</code></p>
<div class="api-signature-description">
<p>Push durably stores and schedules a message. The message must extend Message
and provide generated serialization for its fields.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func PushID(message GppMessage) (uint64, error)</code></p>
<div class="api-signature-description">
<p>PushID durably stores and schedules a message, returning its ID for later Signal calls.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Signal(id uint64, eventName string) error</code></p>
<div class="api-signature-description">
<p>Signal resumes a waiting message when id and eventName match its registered wait.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Dead() []*DeadLetter</code></p>
<div class="api-signature-description">
<p>Dead returns a snapshot of dead-letter messages without removing them.
Each entry includes the restored concrete message, retry count, and last error.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Remove(item *DeadLetter) error</code></p>
<div class="api-signature-description">
<p>Remove deletes one dead-letter entry. It does not remove active work.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Purge() error</code></p>
<div class="api-signature-description">
<p>Purge removes all dead-letter entries from the durable queue log.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Drain(timeout time.Duration) error</code></p>
<div class="api-signature-description">
<p>Drain stops accepting messages and waits up to timeout for work to finish.
On timeout it stops after the active execution and preserves pending messages;
worker cleanup may finish after Drain returns.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>func Stop() error</code></p>
<div class="api-signature-description">
<p>Stop stops after the current message execution and preserves pending messages.</p>
</div>
</div>
<p><strong>Static methods</strong></p>
<div class="api-signature-entry">
<p class="api-signature"><code>static func Queue.Create(file string) (*Queue, error)</code></p>
<div class="api-signature-description">
<p>Create opens file with the default retry limit of three additional attempts.</p>
</div>
</div>
<div class="api-signature-entry">
<p class="api-signature"><code>static func Queue.CreateWithRetries(file string, retries int) (*Queue, error)</code></p>
<div class="api-signature-description">
<p>CreateWithRetries opens file and sets the number of additional attempts after the first.</p>
</div>
</div>
</div>
</div>

### Types

<div class="api-declaration-card api-struct-card">
<div class="api-declaration-header">
<p class="api-signature"><code>struct ExecutionOutcome</code></p>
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
<td><code>Continue</code></td>
<td><code>bool</code></td>
<td></td>
</tr>
<tr>
<td><code>WaitFor</code></td>
<td><code>string</code></td>
<td></td>
</tr>
<tr>
<td><code>WakeAt</code></td>
<td><code>int64</code></td>
<td></td>
</tr>
<tr>
<td><code>TimeoutEvent</code></td>
<td><code>string</code></td>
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

### Functions

<div class="api-signature-entry">
<p class="api-signature"><code>func New(file string = "app.queue", retries int = 3) (*Queue, error)</code></p>
<div class="api-signature-description">
<p>New opens app.queue, or the supplied file, with retries additional attempts after the first.
The default retry limit is three.</p>
</div>
</div>

<!-- generated-library-api:end -->
