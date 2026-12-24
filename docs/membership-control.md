# Membership control

## The idea

```mermaid
flowchart LR
    F[("backends.yaml<br/>who may join")] --> P["ping<br/>who is healthy"] --> D["diff<br/>what changed"] --> L[("live list<br/>who gets clients")]
```

- The file says who may join, a successful ping lets them in.
- Only backends in the live list get clients.
- CHILL works out what changed, HOT makes the change.

## A round

```mermaid
sequenceDiagram
    participant F as backends.yaml
    participant C as CHILL
    participant B as Backends
    participant H as HOT
    loop every 30s, or when clients are waiting
        C->>F: read and validate
        alt file is fine
            C->>B: ping, one at a time
            B-->>C: 200 within 500ms means healthy
            H->>C: liveSnapshots: copy of the live list
            C->>C: diff healthy with live
            C->>H: advice: add or remove, one at a time
        else file is broken
            C->>C: log it, change nothing
        end
        C->>H: roundDone
        C->>C: rest for 200ms
    end
```

- The file is read every round, so edits are picked up without a restart.
- The copy is taken after the pings, so it is as fresh as possible.
- A broken file never empties the live list.

## Who gets added or removed

```mermaid
flowchart TB
    A{"in the file?"} -->|"no"| B{"live now?"}
    B -->|"yes"| R["remove"]
    B -->|"no"| N["do nothing"]
    A -->|"yes"| P{"ping ok?"}
    P -->|"yes"| C{"live now?"}
    P -->|"no"| B
    C -->|"no"| ADD["add"]
    C -->|"yes"| N
```

- Two backends are the same if their `host:port` is the same.
- One failed ping is enough to be removed, one good ping is enough to come back.
- Removing a backend only affects new clients, open sessions carry on.

## What counts as a broken file

- It can't be read, or it isn't valid YAML.
- It has no backends.
- It uses the same `host:port` twice.
- At boot a broken file stops cute-lb, later it only skips the round.

## Why it works this way

- **One writer:** only HOT changes the live list, so no lock is needed.
- **Advice, not a new list:** HOT makes small changes and never loses track of its own list.
- **Checks in the background:** a slow ping delays CHILL, never HOT.

## Known gaps

- A dead backend can stay in the live list until the next round.
- Pings run one at a time, so many slow backends make a round long.
- A backend with a working health port but a dead traffic port stays in the live list.
