# Goroutines and channels

## The map

```mermaid
flowchart TB
    ACC["acceptClients"] ==>|"clients"| HOT{{"HOT loop"}}
    HOT -.->|"starts"| SES["sessionHandler"]
    SES ==>|"retries"| HOT
    SES -.->|"starts"| P1["pipe: client to backend"]
    SES -.->|"starts"| P2["pipe: backend to client"]
    HOT ==>|"liveSnapshots"| CHILL["CHILL loop"]
    HOT ==>|"waiting"| CHILL
    CHILL ==>|"advice"| HOT
    CHILL ==>|"roundDone"| HOT
```

- Thick arrows are channels, dotted arrows start a goroutine.
- Three goroutines always run: HOT, `acceptClients` and CHILL.
- Each client adds one goroutine while dialing, and two more while piping.

## Goroutines

### HOT loop (`hot.Serve`)

- **Why it exists:** one owner for the live list and the queue.
- **What it achieves:** one message at a time, so nothing collides and no lock is needed.
- **Lives:** as long as the program, on the main goroutine.

### `acceptClients`

- **Why it exists:** `Accept()` blocks until a client shows up, and HOT must not block.
- **What it achieves:** HOT keeps listening to everyone else between clients.
- **Lives:** as long as the program.

### CHILL loop (`chill.Spawn`)

- **Why it exists:** reading files and pinging backends is slow.
- **What it achieves:** checks happen without holding up HOT.
- **Lives:** as long as the program.

### `sessionHandler`

- **Why it exists:** a dial can take up to 1s, and HOT must not wait for it.
- **What it achieves:** many clients can dial at the same time, and each session has an owner that cleans up.
- **Lives:** until the dial fails, or until both pipes are done.

### `pipe`, two per session

- **Why it exists:** reading blocks, and both directions must flow at the same time.
- **What it achieves:** requests and replies don't wait for each other.
- **Lives:** until its side is done sending, or the session breaks or goes idle.

## Channels

### `clients`: `acceptClients` to HOT

- **Carries:** a connection and its 5s deadline.
- **Why it exists:** hands a new client to the goroutine that owns the live list.

### `retries`: `sessionHandler` to HOT

- **Carries:** a client whose dial failed, and how many times it has failed.
- **Why it exists:** only HOT may pick a backend, so the client has to go back.

### `advice`: CHILL to HOT

- **Carries:** one backend and `add` or `remove`.
- **Why it exists:** CHILL knows what should change, but only HOT may change it.

### `roundDone`: CHILL to HOT

- **Carries:** nothing, it is only a signal.
- **Why it exists:** tells HOT it is worth letting the queue try again.

### `liveSnapshots`: HOT to CHILL

- **Carries:** a copy of the live list.
- **Why it exists:** CHILL can compare without touching HOT's own list.

### `waiting`: HOT to CHILL

- **Carries:** nothing, it is only a signal.
- **Why it exists:** wakes CHILL early when clients are stuck in the queue.

## Who creates what

```mermaid
flowchart LR
    M["main"] --> LS["liveSnapshots"]
    M --> W["waiting"]
    CS["chill.Spawn"] --> A["advice"]
    CS --> RD["roundDone"]
    HS["hot.Serve"] --> C["clients"]
    HS --> R["retries"]
```

- `main` passes the shared channels around, so HOT and CHILL never import each other.
- `clients` and `retries` stay inside `hot`, nobody else needs them.

## Patterns

### Unbuffered channels

- The sender waits until the receiver is ready, so a message is never lost or left behind.
- If HOT is busy, `acceptClients` waits, and new clients wait in the kernel's backlog.

### Nil channels

```mermaid
flowchart LR
    Q{"queue empty?"} -->|"yes"| OFF["tick and nudge are nil<br/>their cases never fire"]
    Q -->|"no"| ON["tick and nudge are real<br/>their cases can fire"]
```

- A `select` case on a nil channel is skipped, so it works as an off switch.
- HOT never wakes up for an empty queue, and never nudges CHILL for no reason.

### Timers in `select`

- CHILL waits on a 30s timer and `waiting` together, a plain sleep couldn't hear the nudge.
- HOT's 100ms ticker is just one more channel in its `select`.

### Waiting for a group

- `sessionHandler` starts both pipes with a `sync.WaitGroup` and waits until both are done.
- Neither pipe knows if it is the last one, so `sessionHandler` closes the sockets.

### Timer per session

- `time.AfterFunc` closes the session if nobody restarts it in time.
- Its function only gets a goroutine when the timer runs out, so a waiting timer costs no goroutine.

### No deadlocks

```mermaid
flowchart LR
    O["any goroutine sends to HOT"] --> S["HOT is back at its select soon"] --> D["message taken, both move on"]
```

- HOT only sends inside its `select`, so it is never stuck on a single receiver.
- HOT never sends on a channel that only HOT receives from, it calls a function instead.
- To release the queue, HOT calls `assign()` directly and never uses `retries`.
