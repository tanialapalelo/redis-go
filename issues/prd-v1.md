# PRD: redis-go v1

Approved 2026-11-28. (The original, with an Indonesian glossary, lives in Tania's notes.)

## Problem
Tania wants one portfolio project that (1) teaches her how Redis really works, by writing the core herself, and (2) practises an AI-agent workflow (grill → PRD → issues → agent loop → review → QA) without letting the agent take over the learning. It also feeds a Medium article: *"I built Redis in Go in 2 days with an AI agent, without letting it do my learning for me."*

## Solution
A small Redis-compatible TCP server in Go that the real `redis-cli` and `redis-benchmark` can talk to. It supports `PING`, `ECHO`, `GET`, `SET` (with `PX` / `PXAT` expiry), serves many clients at once, persists writes to an append-only file (AOF), and ships with a benchmark against real Redis and a README. Built in 1–2 days as 5 vertical slices.

## Goals / anti-goals
- Works with unmodified `redis-cli` and `redis-benchmark`.
- Tania can explain every line of LEARN code and every decision in AFK+TEACHBACK code.
- **Failure even if it works:** the agent wrote the core and Tania can't explain it; overengineering (frameworks, deep folders, abstractions for features that don't exist); a copy of the codecrafters tutorial.

## User stories
1. As a developer, I can run `redis-cli -p 6380 ping` and get `PONG`.
2. As a developer, I can `SET` a key in one `redis-cli` and `GET` it from another.
3. As a developer, I can `SET otp 123 PX 5000` and the key is gone after 5 seconds.
4. As a developer, I can restart the server and my keys are still there, and expired keys stay expired.
5. As a reader of the README, I can see how fast it is compared to real Redis and why.

## Who writes what
| Tag | Who codes | Done when |
|---|---|---|
| LEARN | Tania. Claude only tutors (`tutor` skill) and never writes the implementation. | Tests pass + build log written |
| AFK+TEACHBACK | Agent via `ralph/once.sh` | Tests pass + Tania passes `teach-back` |
| AFK | Agent | Tests/output pass + Tania's QA |

Rule: the first time a concept appears → LEARN; repeats and less central chunks → agent.

## Modules
| Package | Interface | Notes |
|---|---|---|
| `resp` | `Read(*bufio.Reader) (Value, error)`, `Write(io.Writer, Value) error` | The deep module most worth testing |
| `store` | `New(now func() time.Time)`, `Get(key) (string, bool)`, `Set(key, val string, expireAt time.Time)` | Injected clock so expiry tests don't sleep |
| `aof` | `Open(path)`, `Append(resp.Value)`, `Close()`, `Replay(path, apply func(resp.Value)) error` | Reuses `resp` as the file format, like real Redis |
| `server` | `New(store, aof, now)`, `Apply(resp.Value) resp.Value`, `Serve(net.Listener)`, `ListenAndServe(addr)` | Thin: read → dispatch → reply |
| `main.go` | flags `-port` (6380), `-aof` (`appendonly.aof`, `""` = off) | Wiring |

## Implementation decisions
- Go 1.26, standard library only. Default port 6380 so real Redis can stay on 6379.
- **AOF stores absolute expiry:** `SET k v PX 100` is logged as `SET k v PXAT <unix-ms>`, so replaying after a restart doesn't extend the TTL. `SET` therefore also accepts `PXAT`.
- **No fsync** in v1: writes go through the OS buffer. A documented trade-off; fsync policies are v2.
- **Passive expiry:** expired keys are removed when read. Active (background) expiry is v2.
- **Pipelining works from slice 01:** each connection keeps reading commands from one `bufio.Reader` and replies in order.
- Unknown command → `-ERR unknown command '<name>'`. `COMMAND DOCS` and `CONFIG GET` → empty array (stubs for redis-cli / redis-benchmark).
- **Truncated AOF tail** (half-written last command after a crash): load all complete commands, log a warning, ignore the tail (like Redis's `aof-load-truncated yes`). Garbage in the middle → refuse to start.
- Command names are case-insensitive. Error texts follow real Redis.

## Testing decisions
- Feedback loop: `go test ./... && go test -race ./...`. TDD on every slice.
- Test at module boundaries: `resp` (round-trip, partial reads), `store` (fake clock), `aof` (write → replay into a fresh store), `server` (end-to-end over a real TCP port).
- Manual QA with `redis-cli` after every slice.

## Out of scope (v1)
Replication · pub/sub · lists/hashes/sorted sets · `DEL`/`INCR`/`EXISTS` and other commands · AOF rewrite · fsync policies · active expiry · RDB snapshots · CI · Docker · auth · config file · RESP3.
