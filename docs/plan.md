---
tags: [redis-go, plan]
created: 2026-11-28
spec: "[[00 Design (PRD)]]"
---

# Redis in Go v1: Implementation Plan

> **For agentic workers:** Only **Task 0, 3, and 5** may be implemented by an agent. **Task 1, 2, and 4 are 🧠 LEARN: Tania writes the code.** An agent in those tasks runs the `tutor` skill only (hints, questions, explaining errors, writing *tests* on request) and **must never write the implementation code**. Steps use checkbox (`- [ ]`) syntax.

**Goal:** A Redis-compatible TCP server in Go (`PING`, `ECHO`, `GET`, `SET` + `PX`/`PXAT`, AOF) that `redis-cli` and `redis-benchmark` can use, built in 1–2 days with Matt Pocock's workflow.

**Architecture:** Four small packages with narrow interfaces: `resp` (protocol), `store` (map + mutex + expiry, injected clock), `aof` (append + replay, reusing `resp`), `server` (accept loop + dispatch). `main.go` wires them together with flags.

**Tech Stack:** Go 1.26, standard library only, `go test` / `go test -race`, `redis-cli` / `redis-benchmark` 7.x for manual QA.

**Spec:** [[00 Design (PRD)]] (approved 2026-11-28). In the repo: `issues/prd-v1.md`.

## Global Constraints

- Go 1.26, **standard library only** (no third-party Redis or RESP libraries).
- Default port **6380**, flag `-port`. Default AOF file `appendonly.aof`, flag `-aof`; `-aof ""` disables AOF.
- Module: `github.com/tanialapalelo/redis-go`. Local path: `~/Projects/redis-go`.
- No CI, no Docker, no config files, no third-party deps.
- Error text follows real Redis: `ERR unknown command '<name>'`, `ERR wrong number of arguments for '<cmd>' command`, `ERR value is not an integer or out of range`, `ERR invalid expire time in 'set' command`, `ERR syntax error`.
- Command names are **case-insensitive**.
- Every task ends with `go test ./...` and `go test -race ./...` green, a manual check with `redis-cli -p 6380`, a commit, and (Task 1–5) a build log in the vault: `Redis Go/Build Log/NN - <slice>.md`.
- **Commits follow Conventional Commits** (see "Commit convention" below). **Never add `Co-Authored-By` or any AI attribution line**, for agents and humans alike. The `commit-msg` hook from Task 0 rejects them.

## Commit convention (Conventional Commits)

```
<type>(<scope>): <subject>

<body: WHY this change, wrapped at 72 chars, optional for tiny changes>

Refs: issue-NN
```

| Part | Rule | Example |
|---|---|---|
| `type` | one of `feat` (new behaviour), `fix` (bug), `test` (tests only), `refactor` (no behaviour change), `docs`, `chore` (setup/tooling), `perf` | `feat` |
| `scope` | the package or area touched: `resp`, `store`, `server`, `aof`, `bench`, `repo`, `workflow` | `resp` |
| `subject` | imperative ("add", not "added"), lowercase, no period, whole first line ≤ 72 chars | `add RESP reader and writer` |
| `Refs:` | which issue file this belongs to | `Refs: issue-01` |

One slice can be several small commits (e.g. `test(resp): …` then `feat(resp): …`). That's encouraged: the TDD red/green steps show up in the history.

## Review Focus

Inputs the spec doesn't spell out but that will bite someone using this:
1. **Client disconnects in the middle of a command** → the connection goroutine exits quietly, the server keeps running, other clients are unaffected. *(test in Task 1)*
2. **Wrong number of arguments** (`GET`, `SET k`, `ECHO`) → `-ERR wrong number of arguments for '<cmd>' command`, and the connection **stays open**. *(tests in Task 1, 2)*
3. **Lowercase / mixed-case commands** (`ping`, `Set`) → work exactly like uppercase. *(test in Task 1)*
4. **Values containing spaces, `\r\n`, or binary bytes** → stored and returned byte-for-byte, because bulk strings are length-prefixed. *(tests in Task 1, 2)*
5. **`SET` without `PX` on a key that had a TTL** → the TTL is cleared (real Redis behaviour); **invalid `PX`** (`abc`, `0`, `-5`) → error, key not written. *(tests in Task 3)*

---

## File map

| File | Responsibility | Task |
|---|---|---|
| `resp/resp.go`, `resp/resp_test.go` | `Value` type, `Read`, `Write`, constructors | 1 |
| `server/server.go`, `server/server_test.go` | Listener, per-connection loop, `Apply` dispatch | 1, 2, 3, 4 |
| `main.go` | Flags, wiring | 1, 4 |
| `store/store.go`, `store/store_test.go` | Key-value map, mutex, passive expiry | 2, 3 |
| `aof/aof.go`, `aof/aof_test.go` | Append, Replay | 4 |
| `bench/bench.sh` | Benchmark script | 5 |
| `README.md` | Usage, design, benchmark results | 0 (stub), 5 |
| `CLAUDE.md`, `.claude/skills/*`, `issues/*`, `ralph/*` | Workflow | 0 |

---

### Task 0: Repo + Matt Pocock workflow setup (🤖 AFK, Claude does this)

**Files:** create `~/Projects/redis-go/` with `go.mod`, `.gitmessage`, `.githooks/commit-msg`, `.github/pull_request_template.md`, `.gitignore` (`appendonly.aof`, `*.aof`, `/redis-go`), `README.md` (stub: one paragraph + "work in progress"), `CLAUDE.md`, `.claude/skills/{grill-me,write-a-prd,prd-to-issues,tdd,tutor,teach-back}/SKILL.md`, `issues/prd-v1.md`, `issues/01-ping-echo.md` … `issues/05-benchmark.md`, `ralph/once.sh`, `ralph/prompt.md`, `docs/plan.md` (copy of this plan). Vault: `Redis Go/Build Log/` folder + `Redis Go/Build Log/_template.md`.

**Produces:** a repo where `go test ./...` runs (0 packages is fine), and where `ralph/once.sh` can be pointed at an AFK issue.

- [ ] **Step 1:** `mkdir ~/Projects/redis-go && cd ~/Projects/redis-go && git init -b main && go mod init github.com/tanialapalelo/redis-go`
- [ ] **Step 2:** Write `CLAUDE.md` (≤ 20 lines): what the project is; `go test ./... && go test -race ./...` is the feedback loop; port 6380; **"Issues tagged LEARN: never write implementation code, use the tutor skill"**; "standard library only"; **"Commits: Conventional Commits per `.gitmessage`; never add Co-Authored-By or AI attribution"**.
- [ ] **Step 2b: Commit template, hook, PR template.**
  - `.gitmessage`: the format from "Commit convention" as `#` comment lines, plus this checklist as comments (git strips `#` lines, so it's a reminder shown every time `git commit` opens the editor):
    ```
    # Before committing:
    # [ ] go test ./... and go test -race ./... pass
    # [ ] tried it with redis-cli -p 6380 (if behaviour changed)
    # [ ] LEARN issue: I wrote this code myself
    # [ ] AFK+TEACHBACK issue: teach-back passed
    # [ ] subject is imperative, lowercase, no period, <= 72 chars
    # [ ] no Co-Authored-By line
    ```
  - `.githooks/commit-msg` (bash, executable): skip messages starting with `Merge `; otherwise take the first non-comment line and reject unless it matches `^(feat|fix|test|refactor|docs|chore|perf)(\([a-z0-9-]+\))?!?: [^A-Z].{0,70}[^.]$`; also reject if any line matches `^co-authored-by:` (case-insensitive). On rejection print the expected format and exit 1.
  - `.github/pull_request_template.md` (used once the repo is on GitHub): sections *What* · *Why* · *Issue* (`issue-NN`) · *How I tested* · checklist (tests + race pass · tried with redis-cli · build log written · LEARN written by me / teach-back passed · commits follow Conventional Commits, no Co-Authored-By).
  - Activate locally: `git config commit.template .gitmessage && git config core.hooksPath .githooks`.
  - Verify: `git commit --allow-empty -m "Added stuff."` → **rejected**; `git commit --allow-empty -m "chore(repo): test hook" -m "Co-Authored-By: x <x@y>"` → **rejected**; `git commit --allow-empty -m "chore(repo): test hook"` → accepted, then `git reset --soft HEAD~1` to drop it. *(Only after the first real commit exists; otherwise run these checks after Step 8.)*
- [ ] **Step 3:** Write the six skills (each ≤ 25 lines, own wording):
  - `grill-me`: Matt's text (relentless interview, one question at a time, give a recommended answer, walk the design tree).
  - `write-a-prd`: template Problem · Solution · User stories · Implementation decisions · Modules · Testing decisions · Out of scope.
  - `prd-to-issues`: vertical slices / tracer bullets; each issue has `Tag: LEARN | AFK+TEACHBACK | AFK`, `Blocked by:`, `Done when:`.
  - `tdd`: red → green → refactor, one failing test at a time, test through the package's exported functions only.
  - `tutor`: **never write implementation code**; answer with a question or a hint first, then a smaller hint, then point at Go docs; may explain compiler/test errors; may write test cases if asked; at the end, suggest 2–3 build log bullet points.
  - `teach-back`: read the diff of the issue's commits; ask Tania 5 questions one at a time (why this design, what breaks if X, edge cases); grade each answer; issue can be closed only when all 5 are answered well; output the Q&A as markdown for the build log.
- [ ] **Step 4:** Write `issues/prd-v1.md` (English translation of the spec, sections 1–3, 6–9, 12) and the five issue files from Tasks 1–5 below (title, tag, blocked by, done-when, Review Focus items owned).
- [ ] **Step 5:** Write `ralph/prompt.md` (work only on the issue file passed in; must be tagged AFK or AFK+TEACHBACK, otherwise print `NOT AN AFK ISSUE` and stop; explore; TDD; run `go test ./... && go test -race ./...`; commit using Conventional Commits per `.gitmessage` with `Refs: issue-NN`, never a Co-Authored-By line; print a summary; print `NO MORE TASKS` if the issue is already done) and `ralph/once.sh`:

```bash
#!/usr/bin/env bash
# usage: ralph/once.sh issues/03-expiry.md
set -euo pipefail
issue="$1"
claude --permission-mode acceptEdits "$(cat ralph/prompt.md)

## Issue
$(cat "$issue")

## PRD
$(cat issues/prd-v1.md)

## Last 5 commits
$(git log -n 5 --oneline 2>/dev/null || echo none)"
```

- [ ] **Step 6:** `chmod +x ralph/once.sh && go vet ./... && go test ./...` → no errors.
- [ ] **Step 7:** Create vault `Build Log/_template.md` (sections: What I built · Bug that bit me · Teach-back Q&A · Time spent · Screenshot ideas).
- [ ] **Step 8:** Commit `chore(repo): set up Go module and Matt Pocock workflow` (body: why; no Co-Authored-By). **Do not push.** Creating the public GitHub repo waits for Tania's go-ahead.

---

### Task 1: Slice 01 — TCP + RESP + `PING`/`ECHO` (🧠 LEARN, Tania writes it)

**Files:** create `resp/resp.go`, `resp/resp_test.go`, `server/server.go`, `server/server_test.go`, `main.go`.

**Interfaces — Produces:**
```go
package resp
type Type byte
const (SimpleString Type = '+'; Error Type = '-'; Integer Type = ':'; BulkString Type = '$'; Array Type = '*')
type Value struct { Type Type; Str string; Int int64; Array []Value; Null bool }
var ErrProtocol = errors.New("resp: protocol error")
func Read(r *bufio.Reader) (Value, error)   // io.EOF if stream ends cleanly before a value; io.ErrUnexpectedEOF if it ends mid-value; wraps ErrProtocol if malformed
func Write(w io.Writer, v Value) error
func Simple(s string) Value; func Err(msg string) Value; func Int(n int64) Value
func Bulk(s string) Value; func NullBulk() Value; func Arr(vs ...Value) Value

package server
type Server struct{ /* … */ }
func New() *Server                         // Task 2 extends this signature
func (s *Server) Apply(cmd resp.Value) resp.Value   // runs one command, returns the reply, never writes AOF
func (s *Server) Serve(l net.Listener) error         // accept loop; one goroutine per connection
func (s *Server) ListenAndServe(addr string) error
```

**Tests to write first (red), with these assertions:**
- `TestReadArrayOfBulk`: input `"*2\r\n$4\r\nECHO\r\n$2\r\nhi\r\n"` → `Arr(Bulk("ECHO"), Bulk("hi"))`.
- `TestRoundTrip`: for each of `Simple("OK")`, `Err("ERR x")`, `Int(42)`, `Bulk("a b\r\nc")`, `NullBulk()`, `Arr()`, `Arr(Bulk("x"), Int(1))`: `Write` then `Read` → equal value. *(Review Focus 4)*
- `TestReadCleanEOF`: empty input → `io.EOF`. `TestReadPartial`: `"*2\r\n$4\r\nEC"` → `io.ErrUnexpectedEOF`. `TestReadGarbage`: `"hello\r\n"` → `errors.Is(err, ErrProtocol)`.
- `TestApplyPing`: `Apply(Arr(Bulk("PING")))` → `Simple("PONG")`; `Apply(Arr(Bulk("ping")))` → `Simple("PONG")`. *(Review Focus 3)*
- `TestApplyEcho`: `ECHO hi` → `Bulk("hi")`; `ECHO` with no args → `Err("ERR wrong number of arguments for 'echo' command")`. *(Review Focus 2)*
- `TestApplyUnknown`: `FOO` → `Err("ERR unknown command 'FOO'")`. `COMMAND DOCS` → `Arr()`. `CONFIG GET save` → `Arr()`.
- `TestServePipelined` (end-to-end): listen on `127.0.0.1:0`, dial, write `PING` + `ECHO hi` in **one** write, read two replies in order: `+PONG`, `$2\r\nhi`.
- `TestServeClientDisconnectsMidCommand`: dial, write `"*2\r\n$4\r\nEC"`, close; then a **second** client's `PING` still gets `+PONG`. *(Review Focus 1)*

- [ ] **Step 1:** Ask the tutor to explain the RESP format with 2 examples, then write the `resp` tests above → `go test ./resp/` fails.
- [ ] **Step 2:** Implement `resp.Read` / `resp.Write` yourself → `go test ./resp/` passes.
- [ ] **Step 3:** Write the `server` tests → fail. Implement `Apply` (uppercase the command name with `strings.ToUpper` for matching; the error message uses the name as the client sent it, lowercased for arg-count errors), then `Serve` (one `bufio.Reader` + `bufio.Writer` per connection; loop `Read` → `Apply` → `Write`; flush when the reader has no buffered bytes left, so pipelining works; on any read error close the connection and return from the goroutine).
- [ ] **Step 4:** `main.go`: flag `-port` (default `6380`), `server.New().ListenAndServe(":"+port)`.
- [ ] **Step 5:** `go test ./... && go test -race ./...` green. Manual: `go run . &` then `redis-cli -p 6380 ping` → `PONG`, `redis-cli -p 6380 echo "hi there"` → `"hi there"`.
- [ ] **Step 6:** Commit (can be several): e.g. `test(resp): add RESP round-trip tests`, `feat(resp): add RESP reader and writer`, `feat(server): answer PING and ECHO`, each with `Refs: issue-01`. Write `Build Log/01 - Ping Echo.md`.

---

### Task 2: Slice 02 — `GET`/`SET` with concurrent clients (🧠 LEARN, Tania writes it)

**Files:** create `store/store.go`, `store/store_test.go`; modify `server/server.go`, `server/server_test.go`, `main.go`.

**Interfaces — Produces:**
```go
package store
type Store struct{ /* map[string]entry + sync.RWMutex */ }
func New(now func() time.Time) *Store
func (s *Store) Get(key string) (string, bool)
func (s *Store) Set(key, val string, expireAt time.Time) // zero expireAt = no expiry; Task 3 adds expiry logic

package server
func New(st *store.Store, now func() time.Time) *Server // replaces New() from Task 1; Task 4 adds an AOF parameter
```

**Tests first:**
- `TestSetGet`: `Set("a","1",time.Time{})`; `Get("a")` → `"1", true`. `Get("missing")` → `"", false`.
- `TestOverwrite`: set `a=1`, then `a=2` → `Get` returns `"2"`.
- `TestConcurrentSetGet`: 100 goroutines each `Set` and `Get` their own key → all values correct; **must pass with `-race`**.
- `TestApplyGetSet`: `SET a "hello world"` → `Simple("OK")`; `GET a` → `Bulk("hello world")`; `GET nope` → `NullBulk()`. *(Review Focus 4)*
- `TestApplyArgCount`: `GET` → `ERR wrong number of arguments for 'get' command`; `SET k` → same for `'set'`. *(Review Focus 2)*
- `TestServeTwoClients`: client A `SET x 1`, client B `GET x` → `$1\r\n1`.

- [ ] **Step 1:** Write the `store` tests → fail. Implement `store` yourself (tutor: ask *why* `RWMutex` instead of `Mutex`) → pass, including `go test -race ./store/`.
- [ ] **Step 2:** Write the `server` tests → fail. Add `GET`/`SET` to `Apply`; change `server.New` and `main.go` to `store.New(time.Now)`. → pass.
- [ ] **Step 3:** `go test ./... && go test -race ./...` green. Manual: two terminals with `redis-cli -p 6380`, `SET` in one, `GET` in the other.
- [ ] **Step 4:** Commit: e.g. `feat(store): add thread-safe key-value store`, `feat(server): support GET and SET`, with `Refs: issue-02`. Write `Build Log/02 - Get Set.md`.

---

### Task 3: Slice 03 — `SET … PX` / `PXAT` with passive expiry (🔁 AFK + teach-back)

Run with: `ralph/once.sh issues/03-expiry.md` (Tania watches), then the `teach-back` skill.

**Files:** modify `store/store.go`, `store/store_test.go`, `server/server.go`, `server/server_test.go`.

**Interfaces:** Consumes `store.Set(key, val, expireAt)`, `server.Apply`. Produces: `SET` accepts `PX <ms>` and `PXAT <unix-ms>` (case-insensitive option names); `Server` exposes no new functions. Task 4 relies on: after `Apply` of a `SET` with `PX`, the expiry time is `now() + ms` (so Task 4 can log it as `PXAT`).

**Tests first (fake clock: a `now` variable the test moves forward):**
- `TestExpiryPassive`: at `t0`, `Set("otp","123", t0.Add(5*time.Second))`; at `t0+3s` `Get` → `"123", true`; at `t0+6s` `Get` → `"", false`; and the key is gone from the map (expose nothing new: check via a second `Get` and an unexported-field test in the same package).
- `TestApplySetPX`: `SET otp 123 PX 5000` at `t0`; `GET otp` at `t0+4999ms` → `Bulk("123")`; at `t0+5000ms` → `NullBulk()`.
- `TestApplySetPXAT`: `SET k v PXAT <t0+1000 in unix ms>` → expires at `t0+1s`. `PXAT` in the past → `GET` returns null right away.
- `TestSetWithoutPXClearsTTL`: `SET k v PX 1000`, then `SET k v2`, then at `t0+2s` `GET k` → `Bulk("v2")`. *(Review Focus 5)*
- `TestSetInvalidPX`: `PX abc` → `ERR value is not an integer or out of range`; `PX 0` and `PX -5` → `ERR invalid expire time in 'set' command`; `PX` with no number → `ERR syntax error`; in every case the key is **not** written. *(Review Focus 5)*

- [ ] **Step 1:** `ralph/once.sh issues/03-expiry.md` → agent writes tests (red), then code (green), runs `go test ./... && go test -race ./...`, commits e.g. `feat(store): expire keys passively on read` + `feat(server): accept PX and PXAT on SET`, with `Refs: issue-03`.
- [ ] **Step 2:** Tania reviews the tests first, then the code. Manual: `SET a 1 PX 3000`, `GET a` right away and after 3 s.
- [ ] **Step 3:** Run `teach-back` → pass all 5 questions. Paste the Q&A into `Build Log/03 - Expiry.md`.

---

### Task 4: Slice 04 — AOF append + replay (🧠 LEARN, Tania writes it)

**Files:** create `aof/aof.go`, `aof/aof_test.go`; modify `server/server.go`, `server/server_test.go`, `main.go`.

**Interfaces — Produces:**
```go
package aof
type AOF struct{ /* *os.File */ }
func Open(path string) (*AOF, error)          // os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644
func (a *AOF) Append(cmd resp.Value) error    // resp.Write to the file; no fsync
func (a *AOF) Close() error
func Replay(path string, apply func(resp.Value)) error
// missing file → nil; complete commands applied in order;
// io.ErrUnexpectedEOF at the end → log "aof: ignoring truncated tail" and return nil;
// ErrProtocol anywhere → return the error (server must not start)

package server
func New(st *store.Store, log *aof.AOF, now func() time.Time) *Server // log == nil means AOF off
```
Server rule: after a `SET` succeeds in a **connection** (not during replay), append `SET <key> <val>` or `SET <key> <val> PXAT <unix-ms>` (always absolute, never `PX`). Replay calls `Apply` directly, which never appends.

**Tests first:**
- `TestAppendReplay`: open temp file, append `SET a 1` and `SET b 2`, close; `Replay` collects 2 commands in order.
- `TestReplayMissingFile`: path that doesn't exist → `nil`, no commands.
- `TestReplayTruncatedTail`: file = one full `SET a 1` + `"*3\r\n$3\r\nSET\r\n$1\r\nb"` → `nil`, exactly 1 command applied.
- `TestReplayGarbageInMiddle`: `"hello\r\n"` followed by a full command → error, `errors.Is(err, resp.ErrProtocol)`.
- `TestServerLogsPXAT`: server with AOF at `t0`; client sends `SET otp 123 PX 5000` → AOF file contains `SET otp 123 PXAT <t0+5000 unix ms>`.
- `TestRestartKeepsData`: server 1 with AOF: `SET a 1`, `SET otp 1 PX 1000`; close. Server 2 (new store, clock at `t0+2s`) replays the same file → `GET a` = `"1"`, `GET otp` = null.

- [ ] **Step 1:** Write the `aof` tests → fail. Implement `aof` yourself (tutor: ask how `Replay` can tell "truncated at the end" from "garbage in the middle" using the errors from Task 1) → pass.
- [ ] **Step 2:** Write the server tests → fail. Add AOF to `server.New` and the connection path; in `main.go`: flag `-aof` (default `appendonly.aof`), if non-empty: `aof.Replay(path, func(c resp.Value) { srv.Apply(c) })` (exit with the error if it fails), then `aof.Open(path)`. → pass.
- [ ] **Step 3:** `go test ./... && go test -race ./...` green. Manual: `SET a 1`, Ctrl-C the server, start it again, `GET a` → `"1"`. `cat appendonly.aof` to see the RESP inside.
- [ ] **Step 4:** Commit: e.g. `feat(aof): append writes and replay on startup`, `feat(server): log SET with absolute PXAT`, with `Refs: issue-04`. Write `Build Log/04 - AOF.md`.

---

### Task 5: Slice 05 — Benchmark + README (🤖 AFK)

Run with: `ralph/once.sh issues/05-benchmark.md`.

**Files:** create `bench/bench.sh`; modify `README.md`.

- [ ] **Step 1:** `bench/bench.sh` starts real Redis on 6379 and ours on 6380, runs, stops both. Four configurations, each `redis-benchmark -p <port> -t set,get -n 100000 -q`, once without and once with `-P 16`:
  - A. Persistence off: ours `-aof ""`; Redis `redis-server --port 6379 --save "" --appendonly no`.
  - B. AOF on: ours `-aof /tmp/bench.aof` (deleted first); Redis `--save "" --appendonly yes --appendfsync no --dir /tmp`.
  Output is saved to `bench/results.txt`.
- [ ] **Step 2:** Run it: `bash bench/bench.sh` → finishes, `bench/results.txt` has 16 lines of `SET`/`GET: N requests per second`.
- [ ] **Step 3:** README: what it is · how to run (`go run .`, `redis-cli -p 6380`) · design (the 4 packages, one line each) · results table A and B · "Why the gap" (3–5 honest bullet points: e.g. Redis's single-threaded event loop vs our goroutine + mutex, allocations in our parser, Redis's own optimisations) · what's out of scope (v2).
- [ ] **Step 4:** Commit: `perf(bench): add benchmark script against real Redis` + `docs(readme): add benchmark results`, with `Refs: issue-05`. Tania does QA: reads the README and reruns the script once.

---

### Task 6: After the build (Tania + Claude)

- [ ] Create the public GitHub repo and push (only once Tania says go).
- [ ] Add an `improve-codebase-architecture` skill (scan for shallow modules and untested areas), run it once, and note the candidates for v2.
- [ ] Draft `Article Draft.md` in the vault from the 5 build logs (angle A).
