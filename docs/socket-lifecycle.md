# Socket lifecycle

## Two sockets per session

```mermaid
flowchart LR
    C["Client"] <-->|"client socket"| LB["cute-lb"] <-->|"backend socket"| B["Backend"]
```

- cute-lb is a proxy: the client and the backend never talk directly.
- The client socket opens first, the backend socket only once a backend is picked.
- The backend sees cute-lb's address, not the client's.

## Client socket

```mermaid
stateDiagram-v2
    [*] --> Backlog: kernel finishes the TCP handshake
    Backlog --> Accepted: Accept(), 5s starts
    Accepted --> Dialing: backend picked
    Accepted --> Queued: live list empty
    Dialing --> Dialing: first dial fails, pick again
    Dialing --> Queued: second dial fails
    Queued --> Dialing: round done, live list not empty
    Queued --> Closed: 5s are up
    Accepted --> Closed: queue full
    Dialing --> Closed: queue full
    Dialing --> Piping: dial works
    Piping --> HalfClosed: one side is done sending
    HalfClosed --> Closed: the other side is done too
    Piping --> Closed: error, or idle for 5 minutes
    HalfClosed --> Closed: error, or idle for 5 minutes
    Closed --> [*]
```

- The client is already connected once the kernel finishes the handshake, before cute-lb sees it.
- The same client socket is kept through every retry and the queue.
- Bytes sent while waiting stay in the kernel's buffer and are forwarded once piping starts.
- The 5s limit ends when piping starts, a session lasts as long as bytes keep moving.
- A client that leaves while waiting isn't noticed until piping starts or its 5s are up.

## Backend socket

```mermaid
stateDiagram-v2
    [*] --> Dialing: net.Dialer, 1s max
    Dialing --> Failed: refused or too slow
    Dialing --> Piping: connected
    Failed --> [*]: client goes back to HOT
    Piping --> Closed: both sides are done, an error, or idle for 5 minutes
    Closed --> [*]
```

- A dial stops at 1s or at the client's deadline, whichever comes first.
- Every session gets a new backend socket, there is no pooling.
- A failed dial costs the client nothing but time, since no bytes were forwarded yet.

## Piping

```mermaid
sequenceDiagram
    participant C as Client
    participant P1 as pipe: client to backend
    participant P2 as pipe: backend to client
    participant B as Backend
    C->>P1: read up to 4096 bytes
    P1->>B: write
    B->>P2: read up to 4096 bytes
    P2->>C: write
    C->>P1: EOF, done sending
    P1->>B: CloseWrite
    B->>P2: last bytes, then EOF
    P2->>C: last bytes, then CloseWrite
    Note over P1,P2: both pipes are done, sessionHandler closes both sockets
```

- One goroutine per direction, so a slow reply never blocks a request.
- When one side is done sending, only its lane closes, see [flow control](flow-control.md).
- On an error, the pipe closes both sockets, and that is what stops the other one.
- `sessionHandler` closes both sockets once both pipes are done, closing twice does no harm.
- After the first forwarded byte there are no retries, because the backend may have acted on it.

## Health check sockets

- Pings use the separate `healthPort` and never touch client sockets.
- A ping is an HTTP GET with a 500ms limit.

## Known gaps

- When a session is cut short, the other side sees a normal end instead of an error.
- There is no clean shutdown, stopping cute-lb cuts every session.
