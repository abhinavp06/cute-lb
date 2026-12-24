# Admission control

## The promise

- A client that got in is connected or told no within about 5 seconds.
- A short blip, like a backend restarting, only looks like a slow start.

## A client's path

```mermaid
flowchart TB
    A["client accepted<br/>5s starts"] --> E{"live list empty?"}
    E -->|"no"| D1["pick a backend, dial"]
    D1 -->|"ok"| S["session"]
    D1 -->|"fails"| D2["pick again, dial"]
    D2 -->|"ok"| S
    D2 -->|"fails"| F{"queue full?"}
    E -->|"yes"| F
    F -->|"yes"| X["close"]
    F -->|"no"| Q["holding queue"]
    Q -->|"5s are up"| X
    Q -->|"round done,<br/>live list not empty"| E
```

- The second pick uses the owner's routing strategy, so it can land on the same backend.
- New clients don't line up behind the queue, so a few dead backends can't stall everyone.
- Clients leaving the queue keep their original deadline and get two fresh tries.

## Getting out of the queue

```mermaid
sequenceDiagram
    participant H as HOT
    participant C as CHILL
    participant B as Backends
    Note over H: a client joins the queue
    H->>C: waiting
    C->>B: ping
    C->>H: advice: add or remove
    C->>H: roundDone
    alt live list has backends
        H->>H: everyone in the queue tries again
    else live list is empty
        H->>H: keep waiting
    end
    Note over H,C: repeats after a 200ms rest while someone waits
```

- CHILL does the knocking, so waiting clients don't hammer a backend that is just coming back.
- All advice arrives before `roundDone`, so the queue spreads over every backend that returned.

## The limits

- **5s in total:** starts at accept, and covers the dials and the queue.
- **1s per dial:** one silent backend can't use up all the time.
- **2 dials before the queue:** a quick second chance without waiting for CHILL.
- **1,024 in the queue:** a full queue means a quick no instead of a long wait for nothing.
- **200ms between rounds:** quick enough to catch a restart, gentle on the backends.
- **100ms tick:** how often HOT looks for expired clients, so a close can be slightly late.

## Why it works this way

- **Clients come first:** a failed dial is not their fault, so cute-lb tries again for them.
- **Retrying is safe here:** nothing has been forwarded yet.
- **No max connections per backend:** that would be a backend metric in the routing decision.

## Known gaps

- A swamped backend that still accepts connections keeps getting clients.
- With a dead traffic port behind a healthy health port, clients redial after every round until their 5s are up.
