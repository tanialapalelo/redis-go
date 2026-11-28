# 04: AOF append and replay

Tag: LEARN
Blocked by: 02

## What
Every successful `SET` from a client is appended to `appendonly.aof` in RESP. On startup the server replays the file before accepting connections. Expiry is always logged as absolute `PXAT`, never `PX`. No fsync.

## Interfaces this issue produces
```go
package aof
func Open(path string) (*AOF, error)          // O_APPEND|O_CREATE|O_WRONLY, 0644
func (a *AOF) Append(cmd resp.Value) error
func (a *AOF) Close() error
func Replay(path string, apply func(resp.Value)) error
// missing file → nil; trailing io.ErrUnexpectedEOF → log "aof: ignoring truncated tail", return nil;
// ErrProtocol anywhere → return the error

package server
func New(st *store.Store, log *aof.AOF, now func() time.Time) *Server // log == nil means AOF off
```
Replay calls `srv.Apply`, which never appends; only the connection path appends.
`main.go`: flag `-aof` (default `appendonly.aof`, `""` = off) → `aof.Replay(path, func(c resp.Value) { srv.Apply(c) })` (exit on error) → `aof.Open(path)`.

## Tests to write first
- `TestAppendReplay`: append `SET a 1`, `SET b 2` → Replay sees both in order
- `TestReplayMissingFile`: → `nil`, nothing applied
- `TestReplayTruncatedTail`: one full command + `"*3\r\n$3\r\nSET\r\n$1\r\nb"` → `nil`, exactly 1 applied
- `TestReplayGarbageInMiddle`: `"hello\r\n"` + a full command → `errors.Is(err, resp.ErrProtocol)`
- `TestServerLogsPXAT`: client sends `SET otp 123 PX 5000` at t0 → file contains `SET otp 123 PXAT <t0+5000 unix ms>`
- `TestRestartKeepsData`: server 1 `SET a 1`, `SET otp 1 PX 1000`; server 2 with clock at t0+2s replays → `GET a` = `"1"`, `GET otp` = null

## Done when
- [ ] Tests pass, plus `go test -race ./...`
- [ ] `SET a 1`, Ctrl-C, restart, `GET a` → `"1"`; `cat appendonly.aof` shows RESP
- [ ] Build log `04 - AOF` written
