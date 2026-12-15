# cute-lb

A simple Layer 4 (TCP) load balancer written in Go.

## Architecture

```mermaid
flowchart LR
    C1[Client] --> L
    C2[Client] --> L
    subgraph LB[cute-lb]
        L[Listener<br/>main.go] --> P[Pool<br/>pool.go]
        P -->|which index?| R[Router<br/>router.go]
        R --> A[Algorithms<br/>algorithms.go]
        L --> S[Session handler<br/>proxy.go]
    end
    Y[(backends.yaml)] -.loaded at startup.-> P
    E[(.env / env vars)] -.strategy, port.-> R
    S <--> B1[backend_1 :8081]
    S <--> B2[backend_2 :8082]
    S <--> B3[backend_3 :8083]
```

## Request flow

```mermaid
sequenceDiagram
    participant C as Client
    participant L as Listener
    participant P as Pool
    participant R as Router
    participant S as Session
    participant B as Backend
    C->>L: TCP connect
    L->>P: Acquire()
    P->>R: GetRoutingIndex()
    R-->>P: index
    P-->>L: host:port
    L->>S: go SessionHandler()
    S->>B: dial
    C-->>B: bytes piped both ways
```

## Components

- **`main.go`**: loads config, starts the router and pool, accepts connections
- **`pool.go`**: reads `backends.yaml` into `Registry`, `Acquire()` returns a backend address
- **`router.go`**: validates the strategy, `GetRoutingIndex()` dispatches to an algorithm
- **`algorithms.go`**: routing algorithms (random, round robin)
- **`proxy.go`**: dials the backend and pipes bytes in both directions

## Configuration

| Variable | Values | Description |
|---|---|---|
| `CUTE_LB_PORT` | e.g. `8080` | Port the load balancer listens on |
| `CUTE_LB_ROUTING_ALGORITHM` | `RANDOM`, `ROUND_ROBIN` | Routing strategy (required) |

Variables can be set in `.env` (optional) or the environment. Backends go in `backends.yaml`:

```yaml
services:
  - name: backend_1
    host: "127.0.0.1"
    port: 8081
```

## Running

```sh
go run .
# or
docker build -t cute-lb .
docker run -p 8080:8080 cute-lb
```

In Docker, `127.0.0.1` means the container itself. Point `backends.yaml` at `host.docker.internal` or at service names.

## Roadmap

- [x] Load backends from `backends.yaml`
- [x] Routing strategies: random, round robin
- [ ] Runtime backend state + safe concurrency
- [ ] Connection lifecycle (release on session end)
- [ ] Health monitoring (active + passive)
- [ ] Membership control (reload, drain on deregister)
- [ ] Later: flow control, admission queue
