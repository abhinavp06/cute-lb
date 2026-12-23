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

## Architecture

```mermaid
flowchart TB
    CL[Clients] --> ACC

    subgraph LB[cute-lb, one process]
        MAIN["main.go<br/>wires HOT and CHILL together"]

        subgraph HOT["internal/hot"]
            ACC["acceptClients<br/>goroutine"] ==>|clients| LOOP{{"Serve: select loop<br/>owns the live list"}}
            LOOP -->|one goroutine per client| SES["sessionHandler<br/>dial, then pipe both ways"]
        end

        subgraph CHILL["internal/chill"]
            ROUND["round, every 30s<br/>load, ping, diff"]
        end

        LOOP ==>|liveSnapshots| ROUND
        ROUND ==>|advice: add / remove| LOOP
    end

    MAIN -.starts.-> HOT
    MAIN -.starts.-> CHILL
    Y[(backends.yaml)] -->|at boot| HOT
    Y -->|every round| ROUND
    SES <-->|TCP, port| B["Backends"]
    ROUND -.->|HTTP GET, healthPort| B
```

Thick arrows are Go channels. HOT and CHILL never import each other, they only meet through these:

| Channel | From -> to | Carries |
|---|---|---|
| `clients` | accept goroutine -> HOT | a new client connection |
| `liveSnapshots` | HOT -> CHILL | a copy of the live list |
| `advice` | CHILL -> HOT | one backend and what to do with it (`add` or `remove`) |

All three are unbuffered, so the sender waits until the other side is ready. HOT handles one message at a time, so picking a backend and changing the list can never collide, and no lock is needed.

### Packages

| Package | What it does | Imports |
|---|---|---|
| `main` | loads the env, sets the strategy, starts HOT and CHILL. The only one that connects the two | `backend`, `chill`, `hot`, `routing` |
| `internal/backend` | the `Backend` struct, its address, and `RegistryAdvice` | - |
| `internal/config` | reads and validates `backends.yaml`, returns errors instead of exiting | `backend` |
| `internal/health` | pings one backend or all of them | `backend` |
| `internal/routing` | random and round robin | - |
| `internal/hot` | live list, select loop, sessions | `backend`, `config`, `health`, `routing` |
| `internal/chill` | the 30s round and the diff | `backend`, `config`, `health` |

## Flows

### Boot

```mermaid
flowchart LR
    E["load env,<br/>set strategy"] --> R["read<br/>backends.yaml"]
    R -->|bad file| X[exit]
    R -->|ok| P["ping every backend"]
    P --> L["register the<br/>healthy ones"]
    L --> C["start CHILL"] --> O["open the port"]
```

If no backend is healthy, cute-lb still starts. Clients are closed until CHILL finds a backend.

### A client connects

```mermaid
sequenceDiagram
    participant C as Client
    participant A as Accept goroutine
    participant H as HOT loop
    participant S as Session goroutine
    participant B as Backend
    C->>A: TCP connect
    A->>H: clients
    H->>H: pick a backend (routing)
    alt live list is empty
        H-->>C: close
    else
        H->>S: go sessionHandler
        S->>B: dial
        alt dial fails
            S-->>C: close
        else
            C-->>B: bytes piped both ways
        end
    end
```

### A CHILL round

```mermaid
sequenceDiagram
    participant F as backends.yaml
    participant C as CHILL
    participant B as Backends
    participant H as HOT loop
    loop every 30s
        C->>F: read and validate
        Note over C,F: bad file: log it, skip the round
        C->>B: GET healthRoute, one at a time
        B-->>C: 200 within 50ms means healthy
        H->>C: liveSnapshots
        C->>C: diff healthy with live
        C->>H: advice, one per change
        H->>H: update the live list
    end
```

| In the file | Ping | Live now | Advice |
|---|---|---|---|
| yes | ok | no | add |
| yes | ok | yes | - |
| yes | fails | yes | remove |
| yes | fails | no | - |
| no | not pinged | yes | remove |

Two backends are the same if their `host:port` is the same. Removing a backend only affects new clients, open sessions carry on until they end.

### Admission control (planned)

Not built yet, this is the agreed design. The idea is trust: a client that got in is either connected or told no within 5 seconds, and a short blip (like a backend restarting during a deploy) only looks like a slow start.

```mermaid
flowchart TB
    A["client accepted<br/>5s starts"] --> E{"live list empty?"}
    E -->|no| D1["pick a backend, dial"]
    D1 -->|ok| S[session]
    D1 -->|fails| D2["pick another, dial"]
    D2 -->|ok| S
    D2 -->|fails| F{"queue full?"}
    E -->|yes| F
    F -->|yes| X[close]
    F -->|no| Q["holding queue"]
    Q -->|5s are up| X
    Q -->|"CHILL: round done,<br/>live list not empty"| E
```

While someone is waiting, HOT tells CHILL, and CHILL runs its normal round early instead of waiting for the 30s:

```mermaid
flowchart TB
    W["wait for whichever comes first:<br/>30s passed, or HOT says someone is waiting"] --> R["read file, ping, diff with live copy"]
    R --> V["advice to HOT: add / remove"]
    V --> N["tell HOT: round done"]
    N --> W
```

| Limit | Value |
|---|---|
| Longest wait, counted from accept and including dials | 5s |
| One dial | 1s |
| Clients in the queue | 1,024, then new ones are closed |
| Early CHILL rounds while someone waits | at most every 200ms |

HOT owns the queue and the 5s limit, CHILL owns the knocking. New clients take the normal path and don't line up behind the queue, so a few dead backends can't stall everyone else.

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

The file can be edited while cute-lb is running, changes are picked up within about 30s. A file that is broken, empty, or uses the same `host:port` twice is rejected: at boot cute-lb exits, later it logs the error and keeps the current list.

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

The folder must contain a `backends.yaml`. Edits to it are picked up by the running container.

## Tradeoffs

- **HOT owns the list, CHILL works from a copy**: CHILL may act on slightly old information, in exchange for a single writer and HOT never waiting on CHILL. A wrong guess is corrected in the next round.
- **HOT only listens to CHILL**: a backend that dies between rounds keeps getting clients for up to 30s, in exchange for one simple source of advice.
- **Picking a backend is blind**: cute-lb has no max connections per backend and looks at no backend metrics. A swamped backend that still accepts connections keeps getting clients, in exchange for simple routing.

## Roadmap

- [x] Routing strategies: random, round robin
- [x] Membership control: register healthy backends at boot, add and remove them while running
- [ ] Admission control: try another backend when a dial fails, then hold the client for a short while
- [ ] Flow control: read vs write speed differences

Hardening:

- [ ] Raise the 50ms ping timeout, or only remove a backend after a few failed pings
- [ ] Add a timeout to the backend dial
- [ ] Ping in parallel
- [ ] Clean shutdown
- [ ] Keep a panic in CHILL from taking HOT down
- [ ] Health metrics


**NOTE:** This document is entirely AI-generated (except this Note :).
