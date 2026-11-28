# redis-go

A small Redis-compatible server written in Go with only the standard library. It speaks RESP, so the real `redis-cli` and `redis-benchmark` can talk to it.

v1 scope: `PING`, `ECHO`, `GET`, `SET` (with `PX` / `PXAT` expiry), many clients at once, and an append-only file (AOF) so data survives a restart.

> 🚧 Work in progress. Benchmark results and design notes are coming.

## Run

```bash
go run . -port 6380
redis-cli -p 6380 ping
```
