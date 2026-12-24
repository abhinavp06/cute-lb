# Architecture

## The big picture

```mermaid
flowchart TB
    CL["Clients"] <--> HOT

    subgraph LB["cute-lb, one process"]
        HOT["HOT<br/>live traffic"]
        CHILL["CHILL<br/>background checks"]
        CHILL ==>|"advice, roundDone"| HOT
        HOT ==>|"liveSnapshots, waiting"| CHILL
    end

    HOT <-->|"TCP"| B["Backends"]
    CHILL -.->|"health pings"| B
    Y[("backends.yaml")] -.-> CHILL
```

- **HOT** serves clients: accept, pick a backend, pipe bytes.
- **CHILL** checks backends and advises HOT on who should be in the live list.
- Thick arrows are Go channels, the only way the two talk.

## Packages

```mermaid
flowchart TB
    main --> hot
    main --> chill
    main --> routing
    hot --> routing
    hot --> config
    hot --> health
    chill --> config
    chill --> health
    config --> backend
    health --> backend
```

- `main` loads the settings and connects HOT to CHILL.
- `hot` owns the live list, the sessions and the holding queue.
- `chill` runs the rounds and works out what changed.
- `routing` picks a backend: random or round robin.
- `config` reads and validates `backends.yaml`.
- `health` pings backends.
- `backend` holds the shared types, so `main`, `hot` and `chill` import it too.

## Startup

```mermaid
flowchart LR
    A["load env,<br/>set strategy"] --> B["read backends.yaml"]
    B -->|"bad file"| X["exit"]
    B -->|"ok"| C["ping backends,<br/>fill the live list"]
    C --> D["start CHILL"] --> E["open the port"]
```

- The live list is filled before the port opens, so the first client already has somewhere to go.
- With no healthy backend, cute-lb still starts and clients wait in the queue.

## Rules

- Only HOT writes to the live list and the queue.
- HOT changes the live list only on CHILL's advice.
- Once the port is open, HOT never waits on a file, a ping or a dial.
- `hot` and `chill` never import each other.
- Picking a backend never looks at backend metrics.

## Read next

- [Interactive version](index.html): open it in a browser to see all of this move.
- [Socket lifecycle](socket-lifecycle.md): what happens to a connection from accept to close.
- [Membership control](membership-control.md): how backends join and leave.
- [Admission control](admission-control.md): what happens when a backend can't be reached.
- [Flow control](flow-control.md): how a session flows, and how it ends.
- [Goroutines and channels](goroutines-and-channels.md): what runs at the same time, and why.
