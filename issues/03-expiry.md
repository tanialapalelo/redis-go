# 03: SET with PX / PXAT and passive expiry

Tag: AFK+TEACHBACK
Blocked by: 02

## What
`SET key val PX <ms>` (relative) and `SET key val PXAT <unix-ms>` (absolute) set an expiry time. The store removes an expired key when it is read (passive expiry). No background cleanup.

## Interfaces
Consumes `store.Set(key, val, expireAt)` and `server.Apply` from 02. No new exported functions. Issue 04 relies on: a `SET ... PX ms` applied at time `now()` expires at `now() + ms`.

## Tests to write first (fake clock the test moves forward)
- `TestExpiryPassive`: at t0 `Set("otp","123", t0+5s)`; at t0+3s `Get` → `"123", true`; at t0+6s → `"", false`, and the entry is removed from the map
- `TestApplySetPX`: `SET otp 123 PX 5000` at t0; `GET` at t0+4999ms → `Bulk("123")`; at t0+5000ms → `NullBulk()`
- `TestApplySetPXAT`: `PXAT <t0+1000 unix ms>` → expires at t0+1s; a PXAT in the past → `GET` returns null right away
- `TestSetWithoutPXClearsTTL`: `SET k v PX 1000`, then `SET k v2`, at t0+2s `GET k` → `Bulk("v2")`
- `TestSetInvalidPX`: `PX abc` → `ERR value is not an integer or out of range`; `PX 0` / `PX -5` → `ERR invalid expire time in 'set' command`; `PX` with no number → `ERR syntax error`; the key is never written in these cases
- Option names `px` / `pxat` are case-insensitive

## Done when
- [ ] Tests pass, plus `go test -race ./...`
- [ ] `redis-cli -p 6380`: `SET a 1 PX 3000`, `GET a` now → `"1"`, after 3 s → `(nil)`
- [ ] Tania passed the `teach-back` skill; Q&A pasted into build log `03 - Expiry`
