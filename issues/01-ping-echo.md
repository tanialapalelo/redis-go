# 01: TCP server, RESP, PING and ECHO

Tag: LEARN
Blocked by: none

## What
Accept TCP connections on port 6380, read commands in RESP, and reply in RESP. Support `PING`, `ECHO`, and the stubs `COMMAND DOCS` / `CONFIG GET`. Pipelined commands work because each connection keeps reading from one `bufio.Reader`.

## Interfaces this issue produces
```go
package resp
type Type byte // SimpleString '+', Error '-', Integer ':', BulkString '$', Array '*'
type Value struct { Type Type; Str string; Int int64; Array []Value; Null bool }
var ErrProtocol = errors.New("resp: protocol error")
func Read(r *bufio.Reader) (Value, error) // io.EOF clean end; io.ErrUnexpectedEOF mid-value; wraps ErrProtocol if malformed
func Write(w io.Writer, v Value) error
func Simple(s string) Value; func Err(msg string) Value; func Int(n int64) Value
func Bulk(s string) Value; func NullBulk() Value; func Arr(vs ...Value) Value

package server
func New() *Server // extended in 02 and 04
func (s *Server) Apply(cmd resp.Value) resp.Value
func (s *Server) Serve(l net.Listener) error
func (s *Server) ListenAndServe(addr string) error
```

## Tests to write first
- `TestReadArrayOfBulk`: `"*2\r\n$4\r\nECHO\r\n$2\r\nhi\r\n"` → `Arr(Bulk("ECHO"), Bulk("hi"))`
- `TestRoundTrip`: `Simple("OK")`, `Err("ERR x")`, `Int(42)`, `Bulk("a b\r\nc")`, `NullBulk()`, `Arr()`, `Arr(Bulk("x"), Int(1))` survive Write → Read
- `TestReadCleanEOF` (empty → `io.EOF`), `TestReadPartial` (`"*2\r\n$4\r\nEC"` → `io.ErrUnexpectedEOF`), `TestReadGarbage` (`"hello\r\n"` → `errors.Is(err, ErrProtocol)`)
- `TestApplyPing`: `PING` and `ping` → `Simple("PONG")`
- `TestApplyEcho`: `ECHO hi` → `Bulk("hi")`; `ECHO` → `Err("ERR wrong number of arguments for 'echo' command")`
- `TestApplyUnknown`: `FOO` → `Err("ERR unknown command 'FOO'")`; `COMMAND DOCS` → `Arr()`; `CONFIG GET save` → `Arr()`
- `TestServePipelined`: one write with `PING` + `ECHO hi` → replies `+PONG` then `$2\r\nhi` in order
- `TestServeClientDisconnectsMidCommand`: client 1 sends half a command and closes; client 2's `PING` still gets `+PONG`

## Done when
- [ ] All tests above pass, plus `go test -race ./...`
- [ ] `go run .` then `redis-cli -p 6380 ping` → `PONG`; `redis-cli -p 6380 echo "hi there"` → `"hi there"`
- [ ] Build log `01 - Ping Echo` written
