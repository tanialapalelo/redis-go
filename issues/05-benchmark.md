# 05: Benchmark against real Redis + README

Tag: AFK
Blocked by: 01, 02, 03, 04

## What
A script that compares redis-go with real Redis on the same machine, and a README that shows the results honestly.

## Steps
- `bench/bench.sh` starts real Redis on 6379 and redis-go on 6380, runs, stops both, and saves output to `bench/results.txt`. Each run: `redis-benchmark -p <port> -t set,get -n 100000 -q`, once without and once with `-P 16`.
  - A. Persistence off: redis-go `-aof ""`; Redis `redis-server --port 6379 --save "" --appendonly no`
  - B. AOF on: redis-go `-aof <tmp file>`; Redis `--save "" --appendonly yes --appendfsync no --dir <tmp dir>`
- README: what it is · how to run · design (4 packages, one line each) · results tables A and B · "Why the gap" (3–5 honest bullets) · out of scope / v2 ideas.

## Done when
- [ ] `bash bench/bench.sh` finishes and `bench/results.txt` has SET/GET requests-per-second lines for all 8 runs
- [ ] README updated; Tania read it and reran the script once
