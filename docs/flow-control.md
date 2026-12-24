# Flow control

## The promise

- cute-lb doesn't hang up while bytes are moving, and doesn't keep a session where nothing moves.

## Two lanes

```mermaid
flowchart LR
    C["Client"] -->|"pipe: request lane"| B["Backend"]
    B -->|"pipe: reply lane"| C
```

- A TCP connection has two one-way lanes, and each can end on its own.
- One pipe looks after each lane.

## When one side is slower

```mermaid
flowchart LR
    S["slow client"] --> F["buffers fill up"] --> W["pipe waits in Write"] --> R["pipe stops reading"] --> P["TCP tells the backend to pause"]
```

- `pipe` never reads more until its last write is done.
- cute-lb itself holds at most 4 KB per lane, the rest waits in the kernel's buffers.
- When the client catches up, everything flows again by itself.

## When one side is done sending

```mermaid
sequenceDiagram
    participant C as Client
    participant P1 as pipe: request lane
    participant P2 as pipe: reply lane
    participant B as Backend
    C->>P1: EOF: "I'm done sending"
    P1->>B: CloseWrite: pass it on
    Note over P1: ends
    B->>P2: the reply
    P2->>C: the reply
    B->>P2: EOF
    P2->>C: CloseWrite
    Note over P2: ends
    Note over C,B: both lanes are done, sessionHandler closes both sockets
```

- `EOF` only ends its own lane, so a reply on its way still arrives.
- It works the same if the backend is done first.

## When nothing moves

```mermaid
flowchart LR
    T["idle timer<br/>5 minutes"] -->|"bytes move"| T
    T -->|"time is up"| X["close both sockets"] --> E["both pipes end"]
```

- Each session has one timer, and both pipes restart it after every read and write.
- One rule covers a silent session, a stuck client, and a client that left while its backend stays silent.
- The limit is set with `CUTE_LB_IDLE_TIMEOUT_MS`, and is 5 minutes by default.

## When something breaks

- The pipe that sees the error closes both sockets, which also ends the other pipe.
- Only the first error is logged, `net.ErrClosed` just means we closed the socket ourselves.

## Why it works this way

- **Let TCP do the work:** it already slows down a fast sender, so cute-lb needs no buffer of its own.
- **One timer, one rule:** stuck and silent look the same, no bytes move.
- **Never lose a reply:** a client that is done sending is not done listening.

## Known gaps

- A client that reads slower than about 5 KB/s can be cut off, because the kernel's buffer hides its progress.
- When a session is cut short, the other side sees a normal end instead of an error.
- Quiet but healthy sessions, like an idle database connection, are closed after 5 minutes too.
