# cute-lb

A simple Layer 4 (TCP) load balancer written in Go.

## Philosophy: HOT and CHILL

cute-lb is built around two flows:

- **HOT** is the star. It does one roll call before the show (reads `backends.yaml`, pings every backend, fills its list), then opens the port and serves clients: accept, pick a backend, pipe bytes. Once the doors are open, it never waits on a file read or a health check.
- **CHILL** is the selfless workhorse backstage. It watches `backends.yaml`, pings backends and tells HOT what to add or remove, and never asks for applause.

HOT owns the live backend list and is the only one who writes to it. Each round, CHILL reads the file, pings every backend in it, compares the healthy ones with a fresh copy of the live list, and sends HOT its advice: what to add and what to remove. HOT trusts that advice and only changes the list when CHILL says so. HOT may be the star, but CHILL is the real backbone.

```mermaid
flowchart TB
    Y[(backends.yaml)] --> BOOT

    subgraph HOT[HOT: live traffic]
        BOOT[Before opening: read file, first ping] -->|register| LIVE
        C[Client] --> ACC[Accept] --> PICK[Pick a backend] --> PIPE[Pipe bytes]
        LIVE[(Live backends)] -->|read| PICK
    end

    subgraph CHILL[CHILL: background]
        W[Every 30s] --> PING[Read file, ping backends in it]
        PING -->|healthy ones| CMP[Compare with live copy]
    end

    Y -.-> PING
    LIVE -.fresh copy.-> CMP
    CMP -->|advice: add / remove| LIVE
    PIPE <--> B[Backend]
```

This is the target design. Today the file is read once at boot, every backend in it is registered without a ping, and the pinger only logs.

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
        P -.starts at registration.-> H[Health pinger<br/>proxy.go]
    end
    Y[(backends.yaml)] -.loaded at startup.-> P
    E[(.env / env vars)] -.strategy, port.-> R
    subgraph BE[Backends]
        B1[backend_1<br/>traffic :8081<br/>health :9091]
        B2[backend_2<br/>traffic :8082<br/>health :9092]
        B3[backend_3<br/>traffic :8083<br/>health :9093]
    end
    S <-->|TCP| B1
    S <-->|TCP| B2
    S <-->|TCP| B3
    H -.HTTP GET every 30s.-> B1
    H -.-> B2
    H -.-> B3
```

Traffic and health checks use separate ports. Client bytes go to each backend's `port`; the pinger sends `GET` requests to its `healthPort` and `healthRoute`.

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

## Health checks

```mermaid
sequenceDiagram
    participant H as Health pinger
    participant B as Backend health endpoint
    loop every 30s
        loop each backend, one at a time
            H->>B: GET http://host:healthPort/healthRoute
            alt 200 OK within 50ms
                B-->>H: 200
            else error, timeout or non-200
                H->>H: log "Backend ... unhealthy"
            end
        end
    end
```

The pinger starts as a goroutine when the backends are registered. It uses one shared `http.Client` with a 50ms timeout, so a backend that never answers can't stall the loop. It only logs results so far: the router does not skip unhealthy backends yet.

## Components

- **`main.go`**: loads config, starts the router and pool, accepts connections
- **`pool.go`**: reads `backends.yaml` into `Registry`, starts the health pinger, `Acquire()` returns a backend address
- **`router.go`**: validates the strategy, `GetRoutingIndex()` dispatches to an algorithm
- **`algorithms.go`**: routing algorithms (random, round robin)
- **`proxy.go`**: dials the backend and pipes bytes in both directions; `ProxyPinger()` runs the periodic health checks
- **`utils.go`**: `ReadYaml()` reads a config file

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
    healthPort: 9091
    healthRoute: "/healthb1"
```

| Field | Description |
|---|---|
| `name` | Backend name |
| `host` | Backend host |
| `port` | Port that client traffic is proxied to |
| `healthPort` | Port of the backend's HTTP health endpoint |
| `healthRoute` | Path of the health endpoint; must return `200` when healthy |

## Running

```sh
go run .
# or
docker build -t cute-lb .
docker run -p 8080:8080 cute-lb
```

In Docker, `127.0.0.1` means the container itself. Point `backends.yaml` at `host.docker.internal` or at service names. The health ports must be reachable from the container too.

The image ships with a default `backends.yaml`. To use your own without rebuilding, put it in a folder and mount that folder:

```sh
docker run -v "$PWD/config:/app/config:ro" -p 8080:8080 cute-lb
```

The folder must contain a `backends.yaml`. Edits show up inside the running container, but cute-lb only reads the file at startup for now.

## Tradeoffs

- **HOT owns the list, CHILL works from a copy** *(planned)*: CHILL may act on slightly old information, in exchange for a single writer and HOT never waiting on CHILL. A wrong guess is corrected in the next round.
- **HOT only listens to CHILL** *(planned)*: a backend that dies between rounds keeps getting clients for up to 30s, in exchange for one simple source of advice.

## Roadmap

- [x] Load backends from `backends.yaml`
- [x] Routing strategies: random, round robin
- [x] Active health checks: periodic HTTP probe per backend (logs only)
- [ ] Membership control (reload, drain on deregister) + runtime backend state and safe concurrency *(in progress)*
- [ ] Connection lifecycle (release on session end)
- [ ] Health monitoring: store results, rise/fall thresholds, passive checks, router skips unhealthy backends
- [ ] Later: flow control, admission queue
