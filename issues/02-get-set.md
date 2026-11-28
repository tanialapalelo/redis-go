# 02: GET and SET with concurrent clients

Tag: LEARN
Blocked by: 01

## What
Add a `store` package (map + `sync.RWMutex`) and the `GET` / `SET` commands. One goroutine per connection already exists from 01; this makes shared data safe.

## Interfaces this issue produces
```go
package store
func New(now func() time.Time) *Store
func (s *Store) Get(key string) (string, bool)
func (s *Store) Set(key, val string, expireAt time.Time) // zero expireAt = no expiry

package server
func New(st *store.Store, now func() time.Time) *Server // replaces New() from 01
```

## Tests to write first
- `TestSetGet`: set `a=1` → `Get("a")` = `"1", true`; `Get("missing")` = `"", false`
- `TestOverwrite`: `a=1` then `a=2` → `"2"`
- `TestConcurrentSetGet`: 100 goroutines, own keys, all correct, passes `-race`
- `TestApplyGetSet`: `SET a "hello world"` → `Simple("OK")`; `GET a` → `Bulk("hello world")`; `GET nope` → `NullBulk()`
- `TestApplyArgCount`: `GET` → `ERR wrong number of arguments for 'get' command`; `SET k` → same for `'set'`
- `TestServeTwoClients`: client A `SET x 1`, client B `GET x` → `$1\r\n1`

## Done when
- [ ] Tests pass, plus `go test -race ./...`
- [ ] Two terminals with `redis-cli -p 6380`: SET in one, GET in the other
- [ ] Build log `02 - Get Set` written
