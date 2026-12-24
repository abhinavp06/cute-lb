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
    Piping --> Closed: either side ends
    Closed --> [*]
```

- The client is already connected once the kernel finishes the handshake, before cute-lb sees it.
- The same client socket is kept through every retry and the queue.
- Bytes sent while waiting stay in the kernel's buffer and are forwarded once piping starts.
- The 5s limit ends when piping starts, a session can last as long as it likes.
- A client that leaves while waiting isn't noticed until piping starts or its 5s are up.

## Backend socket

```mermaid
stateDiagram-v2
    [*] --> Dialing: net.Dialer, 1s max
    Dialing --> Failed: refused or too slow
    Dialing --> Piping: connected
    Failed --> [*]: client goes back to HOT
    Piping --> Closed: either side ends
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
    B--xP2: backend closes
    P2->>C: close
    P2->>B: close
    Note over P1: its next read or write fails, so it ends too
```

- One goroutine per direction, so a slow reply never blocks a request.
- Each pipe closes both sockets when it ends, and that is what stops the other one.
- Both sockets are closed twice, the second close does nothing.
- After the first forwarded byte there are no retries, because the backend may have acted on it.

## Health check sockets

- Pings use the separate `healthPort` and never touch client sockets.
- A ping is an HTTP GET with a 500ms limit.

## Known gaps

- When one side finishes sending, both directions close, so a reply still on its way is lost.
- There is no idle timeout, a silent session stays open.
- There is no clean shutdown, stopping cute-lb cuts every session.
